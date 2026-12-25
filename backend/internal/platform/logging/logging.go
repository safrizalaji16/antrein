// Package logging configures structured process logs.
package logging

import (
	"io"
	"log/slog"
)

// New builds the process logger. Text output is for local terminals only.
func New(output io.Writer, service, environment, level, format string) *slog.Logger {
	var threshold slog.Level
	if err := threshold.UnmarshalText([]byte(level)); err != nil {
		threshold = slog.LevelInfo
	}
	options := &slog.HandlerOptions{Level: threshold}
	var handler slog.Handler = slog.NewJSONHandler(output, options)
	if format == "text" {
		handler = slog.NewTextHandler(output, options)
	}
	return slog.New(handler).With("service", service, "environment", environment)
}
