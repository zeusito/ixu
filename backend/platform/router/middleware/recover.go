package middleware

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"backend/platform/logger"
	"backend/platform/router"
	"backend/platform/terrors"
)

// Recover converts panics into a logged, standardized JSON 500 response.
//
// If the response has already started, the panic is logged but no new response
// body is written. http.ErrAbortHandler is re-panicked to preserve net/http's
// abort semantics.
func Recover() router.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rw := newResponseWriter(w)
			defer func() {
				recovered := recover()
				if recovered == nil {
					return
				}
				if err, ok := recovered.(error); ok && errors.Is(err, http.ErrAbortHandler) {
					panic(recovered)
				}

				cause, ok := recovered.(error)
				if !ok {
					cause = fmt.Errorf("%v", recovered)
				}
				requestID := router.GetRequestID(r.Context())
				err := terrors.ErrInternalError().
					TraceID(requestID).
					Wrapf(cause, "internal server error")
				terror, _ := terrors.AsTerror(err)

				log := logger.NewWithContext(r.Context())
				log.Error("panic recovered",
					slog.Any("error", terror),
					slog.Any("panic", recovered),
					slog.String("method", r.Method),
					slog.String("path", r.URL.Path),
					slog.String("stack", string(debug.Stack())),
				)

				if !rw.wroteHeader {
					router.WriteError(rw, terror)
				}
			}()

			next.ServeHTTP(rw, r)
		})
	}
}
