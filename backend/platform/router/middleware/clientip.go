package middleware

import (
	"net"
	"net/http"
	"strings"

	"backend/platform/router"
)

// ClientIPFromHeader replaces r.RemoteAddr with a valid IP taken from the
// configured header (for example "CF-Connecting-IP" behind Cloudflare).
//
// Only enable this when the application is behind a trusted reverse proxy that
// sets or strips the header; otherwise clients can spoof their IP address.
// Invalid or empty header values leave r.RemoteAddr unchanged.
func ClientIPFromHeader(header string) router.Middleware {
	if header == "" {
		panic("middleware: client IP header must not be empty")
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if ip := net.ParseIP(strings.TrimSpace(r.Header.Get(header))); ip != nil {
				r.RemoteAddr = ip.String()
			}
			next.ServeHTTP(w, r)
		})
	}
}
