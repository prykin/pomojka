package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"pomojka/api"
	"pomojka/scanner"
	"syscall"
	"time"

	"pomojka/config"
	"pomojka/logger"
	"pomojka/scheduler"
	"pomojka/storage/postgres"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var globalStorage *postgres.Storage

func main() {
	log := logger.Get()

	cfg := config.Load()

	store, err := postgres.New(fmt.Sprintf("postgres://%s:%s@%s:5432/%s?sslmode=disable",
		cfg.DbUser,
		cfg.DbPassword,
		cfg.DbHost,
		cfg.DbName))
	if err != nil {
		log.Error("Failed to connect to db", "error", err)
	}
	defer store.Close()
	globalStorage = store
	http.Handle("/metrics", promhttp.Handler())

	go func() {
		http.HandleFunc("/", statusHandler)
		log.Info("Serving", "port", cfg.HTTPPort)

		apiHandlers := api.NewHandlers(store)
		http.HandleFunc("/files", apiHandlers.FindFilesByMinSize)
		
		if err := http.ListenAndServe(":"+cfg.HTTPPort, nil); !errors.Is(err, http.ErrServerClosed) {
			log.Error("HTTP server failed", "error", err)
		}
	}()

	sched := scheduler.New(cfg.ScanRoot, cfg.ScanInterval, store, scanner.NewScanner(store))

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

func statusHandler(w http.ResponseWriter, r *http.Request) {
	count, err := globalStorage.GetStats()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	cfg := config.Load()
	json.NewEncoder(w).Encode(map[string]interface{}{
		"scan_root":   cfg.ScanRoot,
		"total_files": count,
		"timestamp":   time.Now().Unix(),
	})
}
