package scheduler

import (
	"context"
	"log/slog"
	"pomojka/model"
	"time"

	"pomojka/scanner"
	"pomojka/storage/postgres"
)

type Scheduler struct {
	scanRoot string
	interval time.Duration
	storage  *postgres.Storage
	scanner  *scanner.Scanner
	log      *slog.Logger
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
	s.log.Info("Starting scan", "root", s.scanRoot)

	files, err := s.scanner.Scan(s.scanRoot)
	if err != nil {
		s.log.Error("Scan failed", "error", err)
		return
	}

	s.log.Info("Scan completed", "files_found", len(files))

	knownFiles, err := s.storage.GetAllFileRecords()
	if err != nil {
		s.log.Error("Failed to load DB states", "error", err)
		return
	}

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

	s.log.Info("Saving files...", "files_found", len(filesToSave))

	err = s.storage.Save(filesToSave)
	if err != nil {
		s.log.Error("Storage save error", "error", err)
		return
	}

	s.log.Info("Storage updated")
}
