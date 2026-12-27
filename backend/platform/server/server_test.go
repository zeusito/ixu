package server

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"backend/platform/router"
	"backend/platform/terrors"
)

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return buf
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Port != DefaultPort {
		t.Fatalf("Port = %q, want %q", cfg.Port, DefaultPort)
	}
	if cfg.ReadTimeout != 20*time.Second || cfg.ReadHeaderTimeout != 5*time.Second ||
		cfg.WriteTimeout != 20*time.Second || cfg.IdleTimeout != 60*time.Second ||
		cfg.RequestTimeout != 20*time.Second {
		t.Fatalf("unexpected default timeouts: %+v", cfg)
	}
}

func TestNewDefaultServerAppliesDefaults(t *testing.T) {
	s := NewDefaultServer(Config{})
	if s.Router == nil {
		t.Fatal("Router is nil")
	}
	if s.Addr() != ":8080" {
		t.Fatalf("Addr = %q, want :8080", s.Addr())
	}
	if s.httpServer.Handler != s.Router {
		t.Fatal("http.Server.Handler is not the router")
	}
	if s.httpServer.ReadTimeout != 20*time.Second ||
		s.httpServer.ReadHeaderTimeout != 5*time.Second ||
		s.httpServer.WriteTimeout != 20*time.Second ||
		s.httpServer.IdleTimeout != 60*time.Second {
		t.Fatalf("unexpected server timeouts: %+v", s.httpServer)
	}
}

func TestNewDefaultServerCustomPortAndNegativeTimeout(t *testing.T) {
	s := NewDefaultServer(Config{
		Port:        "3000",
		ReadTimeout: -1,
	})
	if s.Addr() != ":3000" {
		t.Fatalf("Addr = %q, want :3000", s.Addr())
	}
	if s.httpServer.ReadTimeout != -1 {
		t.Fatalf("ReadTimeout = %v, want -1", s.httpServer.ReadTimeout)
	}
}

func TestNewDefaultRouterStack(t *testing.T) {
	logs := captureLogs(t)
	rt := NewDefaultRouter(Config{
		RequestTimeout: 20 * time.Millisecond,
		ClientIPHeader: "CF-Connecting-IP",
		CORS: CORSConfig{
			AllowedOrigins: []string{"https://app.example.com"},
		},
	})

	rt.Get("/ip", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(r.RemoteAddr))
	})
	rt.Get("/panic", func(_ http.ResponseWriter, _ *http.Request) {
		panic("boom")
	})
	rt.Get("/slow", func(_ http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	})
	rt.Get("/ok", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})

	// RequestID + ClientIP + AccessLog + CORS on a normal request.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ip", http.NoBody)
	req.Header.Set("CF-Connecting-IP", "203.0.113.7")
	req.Header.Set("Origin", "https://app.example.com")
	rt.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "203.0.113.7" {
		t.Fatalf("status/body = %d/%q", rec.Code, rec.Body.String())
	}
	requestID := rec.Header().Get(router.RequestIDHeader)
	if requestID == "" {
		t.Fatal("missing request ID header")
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://app.example.com" {
		t.Fatalf("Allow-Origin = %q", got)
	}
	if !strings.Contains(logs.String(), `"msg":"http request"`) || !strings.Contains(logs.String(), requestID) {
		t.Fatalf("access log missing request id: %s", logs.String())
	}

	// Recover converts panics into the JSON 500 envelope.
	rec = httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panic", http.NoBody))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("panic status = %d, want 500", rec.Code)
	}
	var envelope router.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode panic body: %v", err)
	}
	if envelope.Error.Code != terrors.ErrCodeInternalError {
		t.Fatalf("panic code = %q", envelope.Error.Code)
	}

	// Timeout converts an expired cooperative request into a JSON 504.
	rec = httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/slow", http.NoBody))
	if rec.Code != http.StatusGatewayTimeout {
		t.Fatalf("slow status = %d, want 504; body=%s", rec.Code, rec.Body.String())
	}
	envelope = router.ErrorResponse{}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode timeout body: %v", err)
	}
	if envelope.Error.Code != terrors.ErrCodeRequestTimeout {
		t.Fatalf("timeout code = %q", envelope.Error.Code)
	}

	// CORS preflight is handled before the mux.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodOptions, "/ok", http.NoBody)
	req.Header.Set("Origin", "https://app.example.com")
	req.Header.Set("Access-Control-Request-Method", http.MethodGet)
	rt.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("preflight status = %d, want 204; body=%s", rec.Code, rec.Body.String())
	}
}

func TestNewDefaultRouterCORSOnlyWhenConfigured(t *testing.T) {
	captureLogs(t)
	rt := NewDefaultRouter(Config{})
	rt.Get("/ok", func(_ http.ResponseWriter, _ *http.Request) {})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ok", http.NoBody)
	req.Header.Set("Origin", "https://app.example.com")
	rt.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("unexpected CORS header when not configured: %q", got)
	}
}
