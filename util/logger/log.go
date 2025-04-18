package logger

import (
	"context"
	"fmt"
	"log/slog"
	"os"
)

var levelDefault slog.Level = slog.LevelDebug

type customHandler struct {
	name  string
	level slog.Level
}

func (h *customHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level
}

func (h *customHandler) Handle(_ context.Context, r slog.Record) error {
	timestamp := r.Time.Format("2006-01-02 15:04:05")
	level := r.Level.String()
	msg := r.Message
	name := h.name
	if r.Level < slog.LevelError {
		fmt.Fprintf(os.Stdout, "%s\t%s\t%s\t%s\n", timestamp, level, name, msg)
	} else {
		fmt.Fprintf(os.Stderr, "%s\t%s\t%s\t%s\n", timestamp, level, name, msg)
	}
	return nil
}

func (h *customHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h
}

func (h *customHandler) WithGroup(name string) slog.Handler {
	return h
}

func SetDefaultLogger(level slog.Level) {
	levelDefault = level
}

func GetLogger(name string) *slog.Logger {
	return slog.New(&customHandler{name: name, level: levelDefault})
}
