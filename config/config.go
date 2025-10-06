package config

import (
	"os"
	"time"
)

type Config struct {
	ScanRoot     string
	ScanInterval time.Duration
	HTTPPort     string
	DbHost       string
	DbName       string
	DbUser       string
	DbPassword   string
}

const daily = time.Hour * 24

func Load() *Config {
	return &Config{
		ScanRoot:     getEnv("SCAN_ROOT", "/data/"),
		ScanInterval: getDurationEnv("SCAN_INTERVAL", daily),
		HTTPPort:     getEnv("HTTP_PORT", "9090"),
		DbHost:       getEnv("POSTGRES_HOST", "localhost"),
		DbName:       getEnv("POSTGRES_DB", "pomojka"),
		DbUser:       getEnv("POSTGRES_USER", "pomojka"),
		DbPassword:   getEnv("POSTGRES_PASSWORD", "pomojkapass"),
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func getDurationEnv(key string, fallback time.Duration) time.Duration {
	if value, exists := os.LookupEnv(key); exists {
		if d, err := time.ParseDuration(value); err == nil {
			return d
		}
	}
	return fallback
}
