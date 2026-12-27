package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"backend/platform/logger"
	"backend/platform/router"
	"backend/platform/terrors"
)

// Timeout adds a deadline to the request context. When the deadline expires and
// the response has not started, it writes a 504 JSON error. Handlers and
// downstream work must honor r.Context().Done() for the timeout to stop them;
// this middleware does not forcibly interrupt a blocked handler.
//
// A timeout <= 0 disables the middleware.
func Timeout(timeout time.Duration) router.Middleware {
	if timeout <= 0 {
		return func(next http.Handler) http.Handler {
			return next
		}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), timeout)
			defer cancel()

			rw := newResponseWriter(w)
			next.ServeHTTP(rw, r.WithContext(ctx))

			if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return
			}
			if !rw.wroteHeader {
				err := terrors.ErrRequestTimeout().
					TraceID(router.GetRequestID(r.Context())).
					Errorf("request timed out")
				router.WriteError(rw, err)
				return
			}

			log := logger.NewWithContext(r.Context())
			log.Warn("request timed out after response started",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
			)
		})
	}
}
