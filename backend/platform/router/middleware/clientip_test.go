package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/platform/router/middleware"
)

func TestClientIPFromHeader(t *testing.T) {
	mw := middleware.ClientIPFromHeader("CF-Connecting-IP")
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(r.RemoteAddr))
	}))

	tests := []struct {
		name   string
		header string
		want   string
	}{
		{"ipv4", "203.0.113.7", "203.0.113.7"},
		{"ipv4 with whitespace", " 203.0.113.7 ", "203.0.113.7"},
		{"ipv6", "2001:db8::1", "2001:db8::1"},
		{"invalid ip", "not-an-ip", "192.0.2.1:4321"},
		{"empty header", "", "192.0.2.1:4321"},
		{"header with port", "203.0.113.7:9999", "192.0.2.1:4321"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
			req.RemoteAddr = "192.0.2.1:4321"
			if tt.header != "" {
				req.Header.Set("CF-Connecting-IP", tt.header)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if got := rec.Body.String(); got != tt.want {
				t.Fatalf("RemoteAddr = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestClientIPFromHeaderRejectsEmptyHeaderName(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for empty header name")
		}
	}()
	middleware.ClientIPFromHeader("")
}
