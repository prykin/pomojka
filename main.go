package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"pomojka/config"
	"pomojka/scheduler"
	"pomojka/storage/postgres"
	"syscall"
	"time"
)

var globalStorage *postgres.Storage

func main() {
	cfg := config.Load()

	store, err := postgres.New(fmt.Sprintf("postgres://%s:%s@%s:5432/%s?sslmode=disable",
		cfg.DbUser,
		cfg.DbPassword,
		cfg.DbHost,
		cfg.DbName))
	if err != nil {
		log.Fatalf("Failed to connect to db: %v\n", err)
	}
	defer store.Close()
	globalStorage = store

	go func() {
		http.HandleFunc("/", statusHandler)
		log.Printf("Serving status on :%s\n", cfg.HTTPPort)
		log.Fatal(http.ListenAndServe(":"+cfg.HTTPPort, nil))
	}()

	sched := scheduler.New(cfg.ScanRoot, cfg.ScanInterval, store)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		cancel()
	}()

	log.Println("File indexer started. Press Ctrl+C to stop.")
	sched.Start(ctx)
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
