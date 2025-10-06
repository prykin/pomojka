package scheduler

import (
	"context"
	"time"

	"pomojka/logger"
	"pomojka/scanner"
	"pomojka/storage/postgres"
)

type Scheduler struct {
	scanRoot string
	interval time.Duration
	storage  *postgres.Storage
}

func New(scanRoot string, interval time.Duration, store *postgres.Storage) *Scheduler {
	return &Scheduler{
		scanRoot: scanRoot,
		interval: interval,
		storage:  store,
	}
}

func (s *Scheduler) Start(ctx context.Context) {
	log := logger.Get()
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	s.runScan()

	for {
		select {
		case <-ticker.C:
			s.runScan()
		case <-ctx.Done():
			log.Info("Shutting down scheduler...")
			return
		}
	}
}

func (s *Scheduler) runScan() {
	log := logger.Get()
	log.Info("Starting scan", "root", s.scanRoot)

	sc := scanner.NewScanner(s.storage)
	files, err := sc.Scan(s.scanRoot)
	if err != nil {
		log.Error("Scan failed", "error", err)
		return
	}

	log.Info("Scan completed", "files_found", len(files))

	err = s.storage.Save(files)
	if err != nil {
		log.Error("Storage save error", "error", err)
		return
	}

	log.Info("Successfully saved to storage")
}
