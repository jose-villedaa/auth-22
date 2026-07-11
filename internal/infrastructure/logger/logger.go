package logger

import (
	"io"
	"log/slog"
)

// NewLogger builds a structured JSON logger for the given writer and level.
func NewLogger(w io.Writer, level slog.Level) *slog.Logger {
	handler := slog.NewJSONHandler(w, &slog.HandlerOptions{
		AddSource: true,
		Level:     level,
	})
	return slog.New(handler)
}
