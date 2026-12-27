package logger

import (
	"context"
	"log/slog"
	"os"

	"backend/platform/router"
)

func MustConfigureSlog() {
	theLogger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(theLogger)
}

// NewWithContext creates a new child logger with the request ID from the context.
// It returns the default logger when no request ID is present.
func NewWithContext(ctx context.Context) *slog.Logger {
	if requestID := router.GetRequestID(ctx); requestID != "" {
		return slog.With(slog.String("traceId", requestID))
	}
	return slog.Default()
}
