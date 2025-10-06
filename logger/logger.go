package logger

import (
	"log/slog"
	"os"
)

var defaultLogger *slog.Logger

func init() {
	level := slog.LevelInfo
	if lvl := os.Getenv("LOG_LEVEL"); lvl != "" {
		switch lvl {
		case "DEBUG":
			level = slog.LevelDebug
		case "WARN":
			level = slog.LevelWarn
		case "ERROR":
			level = slog.LevelError
		}
	}

	var handler slog.Handler
	if isTerminal(os.Stdout) {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: level,
		})
	} else {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: level,
		})
	}
	defaultLogger = slog.New(handler)
}

func isTerminal(f *os.File) bool {
	_, err := f.Stat()
	return err == nil
}

func Get() *slog.Logger {
	return defaultLogger
}
