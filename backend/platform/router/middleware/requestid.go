package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	"backend/platform/router"
)

const maxRequestIDLength = 128

var fallbackRequestIDCounter atomic.Uint64

// RequestID propagates a valid incoming X-Request-ID or generates a new one,
// stores it in the request context, and echoes it on the response.
func RequestID() router.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestID := r.Header.Get(router.RequestIDHeader)
			if !validRequestID(requestID) {
				requestID = generateRequestID()
			}
			r = r.WithContext(router.WithRequestID(r.Context(), requestID))
			w.Header().Set(router.RequestIDHeader, requestID)
			next.ServeHTTP(w, r)
		})
	}
}

func validRequestID(id string) bool {
	if id == "" || len(id) > maxRequestIDLength {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		switch {
		case c >= 'a' && c <= 'z',
			c >= 'A' && c <= 'Z',
			c >= '0' && c <= '9',
			c == '-', c == '_', c == '.':
		default:
			return false
		}
	}
	return true
}

func generateRequestID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err == nil {
		return hex.EncodeToString(b)
	}
	counter := fallbackRequestIDCounter.Add(1)
	return fmt.Sprintf("%x-%x", time.Now().UnixNano(), counter)
}
