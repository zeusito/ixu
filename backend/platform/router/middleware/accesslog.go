package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"backend/platform/logger"
	"backend/platform/router"
)

// AccessLog logs one structured entry per request with method, path, status,
// bytes written, and duration. If an X-Request-ID is present in the context it
// is included by logger.NewWithContext.
func AccessLog() router.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rw := newResponseWriter(w)

			next.ServeHTTP(rw, r)

			attrs := []any{
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", rw.status),
				slog.Int64("bytes", rw.written),
				slog.Int64("duration_ms", time.Since(start).Milliseconds()),
			}
			if r.Pattern != "" {
				attrs = append(attrs, slog.String("pattern", r.Pattern))
			}

			log := logger.NewWithContext(r.Context())
			switch {
			case rw.status >= 500:
				log.Error("http request", attrs...)
			case rw.status >= 400:
				log.Warn("http request", attrs...)
			default:
				log.Info("http request", attrs...)
			}
		})
	}
}
