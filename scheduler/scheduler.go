package scheduler

import (
	"context"
	"log/slog"
	"time"

	"pomojka/model"
	"pomojka/scanner"
	"pomojka/storage/postgres"

	"github.com/prometheus/client_golang/prometheus"
)

type Scheduler struct {
	scanRoot string
	interval time.Duration
	storage  *postgres.Storage
	scanner  *scanner.Scanner
	log      *slog.Logger
}

var scanCounter = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "fileindexer_scans_total",
		Help: "Total number of scans",
	},
	[]string{"status"}, // "success", "error"
)
var overallFilesCount = prometheus.NewGauge(
	prometheus.GaugeOpts{
		Name: "fileindexer_files_total",
		Help: "Total number of files in index",
	},
)
var updatedFilesCount = prometheus.NewGauge(
	prometheus.GaugeOpts{
		Name: "fileindexer_files_updated_total",
		Help: "Total number of added/updated files",
	},
)
var scanErrors = prometheus.NewCounter(
	prometheus.CounterOpts{
		Name: "fileindexer_scan_errors_total",
		Help: "Total scan errors",
	},
)
var scanDuration = prometheus.NewHistogramVec(
	prometheus.HistogramOpts{
		Name:    "fileindexer_scan_duration_seconds",
		Help:    "Duration of scan operations",
		Buckets: prometheus.ExponentialBuckets(1, 2, 10), // 1s, 2s, 4s, ..., ~17min
	},
	[]string{"phase"}, // "full", "walk", "save"
)

func init() {
	prometheus.MustRegister(scanCounter, overallFilesCount, updatedFilesCount, scanErrors, scanDuration)
}

func New(scanRoot string, interval time.Duration, store *postgres.Storage, scanner *scanner.Scanner, logger *slog.Logger) *Scheduler {
	return &Scheduler{
		scanRoot: scanRoot,
		interval: interval,
		storage:  store,
		scanner:  scanner,
		log:      logger,
	}
}

func (s *Scheduler) Start(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	s.runScan()

	for {
		select {
		case <-ticker.C:
			s.runScan()
		case <-ctx.Done():
			s.log.Info("Shutting down scheduler...")
			return
		}
	}
}

func (s *Scheduler) runScan() {
	startTimestamp := time.Now()
	s.log.Info("Starting scan", "root", s.scanRoot)

	scannerTimestamp := time.Now()
	files, err := s.scanner.Scan(s.scanRoot)
	if err != nil {
		s.log.Error("Scan failed", "error", err)
		scanCounter.WithLabelValues("error").Inc()
		return
	}
	scanTime := time.Since(scannerTimestamp)
	scanDuration.WithLabelValues("scan").Observe(scanTime.Seconds())

	s.log.Info("Scan completed", "files_found", len(files), "duration", scanTime.Seconds())

	saveTimestamp := time.Now()
	knownFiles, err := s.storage.GetAllFileRecords()
	if err != nil {
		s.log.Error("Failed to load DB states", "error", err)
		scanCounter.WithLabelValues("error").Inc()
		return
	}
	saveTime := time.Since(saveTimestamp)
	scanDuration.WithLabelValues("save").Observe(saveTime.Seconds())

	var filesToSave []model.FileMeta

	for _, curr := range files {
		if curr.FileID == 0 {
			// TODO: fallback
			continue
		}

		if prevState, exists := knownFiles[curr.FileID]; exists {
			if prevState.MTime.Equal(curr.MTime) && prevState.Size == curr.Size && prevState.Path == curr.Path {
				continue
			}
			filesToSave = append(filesToSave, curr)
		} else {
			filesToSave = append(filesToSave, curr)
		}
	}

	s.log.Info("Saving files...", "files_processed", len(filesToSave))

	err = s.storage.Save(filesToSave)
	if err != nil {
		scanErrors.Inc()
		scanCounter.WithLabelValues("error").Inc()
		s.log.Error("Storage save error", "error", err)
		return
	}
	scanCounter.WithLabelValues("success").Inc()
	overallFilesCount.Set(float64(len(files)))
	updatedFilesCount.Set(float64(len(filesToSave)))
	fullTime := time.Since(startTimestamp)
	scanDuration.WithLabelValues("scan_full").Observe(fullTime.Seconds())

	s.log.Info("Scan completed successfully",
		"total_duration", fullTime.Seconds(),
		"scan_duration", scanTime.Seconds(),
		"save_duration", saveTime.Seconds(),
		"files_found", len(files),
		"files_processed", len(filesToSave))
}
