package scheduler

import (
	"context"
	"log"
	"time"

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
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	s.runScan()

	for {
		select {
		case <-ticker.C:
			s.runScan()
		case <-ctx.Done():
			log.Println("Shutting down scheduler...")
			return
		}
	}
}

func (s *Scheduler) runScan() {
	log.Printf("Starting scan of '%s'...\n", s.scanRoot)

	files, err := scanner.Scan(s.scanRoot)
	if err != nil {
		log.Printf("Scan error: %v\n", err)
		return
	}

	log.Printf("Found %d files/dirs\n", len(files))

	err = s.storage.Save(files)
	if err != nil {
		log.Printf("Storage save error: %v\n", err)
		return
	}

	log.Println("Successfully saved to storage")
}
