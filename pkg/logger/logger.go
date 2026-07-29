// Package logger provides structured JSON logging configuration using log/slog.
package logger

import (
	"log/slog"
	"os"
	"strings"
)

// Config holds configuration parameters for initializing the logger.
type Config struct {
	// Level specifies the minimum log level: "debug", "info", "warn", "error".
	Level string

	// AddSource attaches the source code file name and line number to log records.
	AddSource bool
}

// Init initializes a new JSON logger, sets it as the system-wide default,
// and returns the logger instance.
func Init(cfg Config) *slog.Logger {
	opts := &slog.HandlerOptions{
		Level:     parseLevel(cfg.Level),
		AddSource: cfg.AddSource,
	}

	l := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	slog.SetDefault(l)

	return l
}

func parseLevel(level string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
