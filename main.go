package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"pomojka/api"
	"pomojka/config"
	"pomojka/logger"
	"pomojka/scanner"
	"pomojka/scheduler"
	"pomojka/storage/postgres"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	log := logger.Get()
	cfg := config.Load()

	store, err := postgres.New(cfg, log)
	if err != nil {
		log.Error("Failed to connect to db", "error", err)
		return
	}
	defer store.Close()

	go func() {
		apiHandlers := api.NewHandlers(store)

		http.Handle("/metrics", promhttp.Handler())
		http.HandleFunc("/", apiHandlers.GetStats)
		http.HandleFunc("/files", apiHandlers.FindFilesByMinSize)

		log.Info("Serving web frontend", "port", cfg.HTTPPort)

		if err := http.ListenAndServe(":"+cfg.HTTPPort, nil); !errors.Is(err, http.ErrServerClosed) {
			log.Error("HTTP server failed", "error", err)
		}
	}()

	sched := scheduler.New(cfg.ScanRoot, cfg.ScanInterval, store, scanner.NewScanner(store, log), log)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Info("Received shutdown signal, shutting down gracefully...")
		cancel()
	}()

	log.Info("File indexer started. Press Ctrl+C to stop.",
		"scan_root", cfg.ScanRoot,
		"interval", cfg.ScanInterval)
	sched.Start(ctx)

	log.Info("File indexer stopped")
}
