package middleware_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"backend/platform/router"
	"backend/platform/router/middleware"
	"backend/platform/terrors"
)

type logCapture struct {
	buf *bytes.Buffer
}

func captureLogs(t *testing.T) *logCapture {
	t.Helper()
	buf := &bytes.Buffer{}
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &logCapture{buf: buf}
}

func (c *logCapture) entries(t *testing.T) []map[string]any {
	t.Helper()
	text := strings.TrimSpace(c.buf.String())
	if text == "" {
		return nil
	}
	var entries []map[string]any
	for _, line := range strings.Split(text, "\n") {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("invalid log line %q: %v", line, err)
		}
		entries = append(entries, entry)
	}
	return entries
}

func findEntry(t *testing.T, entries []map[string]any, msg string) map[string]any {
	t.Helper()
	for _, entry := range entries {
		if entry["msg"] == msg {
			return entry
		}
	}
	t.Fatalf("log message %q not found in %+v", msg, entries)
	return nil
}

func TestRequestIDGeneratesAndPropagates(t *testing.T) {
	rt := router.New(middleware.RequestID())
	rt.Get("/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, router.GetRequestID(r.Context()))
	})

	tests := []struct {
		name       string
		incoming   string
		wantSame   bool
		validateID func(string) bool
	}{
		{
			name:     "generates when absent",
			incoming: "",
			wantSame: false,
			validateID: func(id string) bool {
				return regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(id)
			},
		},
		{
			name:     "preserves valid incoming id",
			incoming: "req-123_ABC.45",
			wantSame: true,
		},
		{
			name:     "replaces id with spaces",
			incoming: "bad id",
			wantSame: false,
			validateID: func(id string) bool {
				return regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(id)
			},
		},
		{
			name:     "replaces id over max length",
			incoming: strings.Repeat("a", 129),
			wantSame: false,
			validateID: func(id string) bool {
				return regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(id)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
			if tt.incoming != "" {
				req.Header.Set(router.RequestIDHeader, tt.incoming)
			}
			rt.ServeHTTP(rec, req)

			headerID := rec.Header().Get(router.RequestIDHeader)
			bodyID := rec.Body.String()
			if headerID == "" || headerID != bodyID {
				t.Fatalf("header id %q != context id %q", headerID, bodyID)
			}
			if tt.wantSame && headerID != tt.incoming {
				t.Fatalf("id = %q, want incoming %q", headerID, tt.incoming)
			}
			if !tt.wantSame && headerID == tt.incoming {
				t.Fatalf("id %q was not replaced", headerID)
			}
			if tt.validateID != nil && !tt.validateID(headerID) {
				t.Fatalf("generated id %q has unexpected format", headerID)
			}
		})
	}
}

func TestRecoverWritesJSON500AndLogs(t *testing.T) {
	capture := captureLogs(t)
	rt := router.New(middleware.RequestID(), middleware.AccessLog(), middleware.Recover())
	rt.Get("/panic", func(_ http.ResponseWriter, _ *http.Request) {
		panic("boom")
	})

	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panic", http.NoBody))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", ct)
	}
	var envelope router.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode error body: %v; body=%s", err, rec.Body.String())
	}
	if envelope.Error.Code != terrors.ErrCodeInternalError || envelope.Error.Message != "internal server error" {
		t.Fatalf("envelope = %+v", envelope)
	}
	requestID := rec.Header().Get(router.RequestIDHeader)

	entries := capture.entries(t)
	recovered := findEntry(t, entries, "panic recovered")
	if recovered["level"] != "ERROR" {
		t.Fatalf("recover level = %v, want ERROR", recovered["level"])
	}
	if recovered["traceId"] != requestID {
		t.Fatalf("recover traceId = %v, want %q", recovered["traceId"], requestID)
	}
	if recovered["panic"] != "boom" {
		t.Fatalf("recover panic = %v, want boom", recovered["panic"])
	}
	if stack, _ := recovered["stack"].(string); !strings.Contains(stack, "goroutine") {
		t.Fatalf("recover stack missing goroutine trace: %q", stack)
	}

	access := findEntry(t, entries, "http request")
	if access["status"] != float64(http.StatusInternalServerError) || access["level"] != "ERROR" {
		t.Fatalf("access log = %+v", access)
	}
}

func TestRecoverDoesNotRewriteStartedResponse(t *testing.T) {
	capture := captureLogs(t)
	rt := router.New(middleware.Recover())
	rt.Get("/partial", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("partial"))
		panic("late")
	})

	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/partial", http.NoBody))

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202", rec.Code)
	}
	if rec.Body.String() != "partial" {
		t.Fatalf("body = %q, want partial", rec.Body.String())
	}
	entries := capture.entries(t)
	entry := findEntry(t, entries, "panic recovered")
	if _, hasTraceID := entry["traceId"]; hasTraceID {
		t.Fatalf("unexpected traceId without RequestID middleware: %+v", entry)
	}
}

func TestRecoverRepanicsAbortHandler(t *testing.T) {
	var recovered any
	func() {
		defer func() {
			recovered = recover()
		}()
		handler := middleware.Recover()(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
			panic(http.ErrAbortHandler)
		}))
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", http.NoBody))
	}()
	recoveredErr, ok := recovered.(error)
	if !ok || !errors.Is(recoveredErr, http.ErrAbortHandler) {
		t.Fatalf("recovered = %v, want http.ErrAbortHandler", recovered)
	}
}

func TestAccessLogFieldsAndLevels(t *testing.T) {
	capture := captureLogs(t)
	rt := router.New(middleware.RequestID(), middleware.AccessLog())
	rt.Get("/users/{id}", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("hello"))
	})
	rt.Get("/fail", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})

	okRec := httptest.NewRecorder()
	rt.ServeHTTP(okRec, httptest.NewRequest(http.MethodGet, "/users/42", http.NoBody))
	if okRec.Code != http.StatusCreated {
		t.Fatalf("ok status = %d", okRec.Code)
	}

	notFoundRec := httptest.NewRecorder()
	rt.ServeHTTP(notFoundRec, httptest.NewRequest(http.MethodGet, "/missing", http.NoBody))
	if notFoundRec.Code != http.StatusNotFound {
		t.Fatalf("404 status = %d", notFoundRec.Code)
	}

	failRec := httptest.NewRecorder()
	rt.ServeHTTP(failRec, httptest.NewRequest(http.MethodGet, "/fail", http.NoBody))

	entries := capture.entries(t)
	if len(entries) != 3 {
		t.Fatalf("log entries = %d, want 3: %+v", len(entries), entries)
	}

	okEntry := entries[0]
	if okEntry["msg"] != "http request" || okEntry["level"] != "INFO" {
		t.Fatalf("ok entry = %+v", okEntry)
	}
	if okEntry["traceId"] != okRec.Header().Get(router.RequestIDHeader) {
		t.Fatalf("traceId = %v, want %q", okEntry["traceId"], okRec.Header().Get(router.RequestIDHeader))
	}
	if okEntry["method"] != http.MethodGet || okEntry["path"] != "/users/42" {
		t.Fatalf("method/path = %v/%v", okEntry["method"], okEntry["path"])
	}
	if okEntry["pattern"] != "GET /users/{id}" {
		t.Fatalf("pattern = %v, want GET /users/{id}", okEntry["pattern"])
	}
	if okEntry["status"] != float64(http.StatusCreated) || okEntry["bytes"] != float64(5) {
		t.Fatalf("status/bytes = %v/%v", okEntry["status"], okEntry["bytes"])
	}
	if _, ok := okEntry["duration_ms"]; !ok {
		t.Fatalf("missing duration_ms: %+v", okEntry)
	}

	notFoundEntry := entries[1]
	if notFoundEntry["level"] != "WARN" || notFoundEntry["status"] != float64(http.StatusNotFound) {
		t.Fatalf("not found entry = %+v", notFoundEntry)
	}
	if _, hasPattern := notFoundEntry["pattern"]; hasPattern {
		t.Fatalf("unexpected pattern for 404: %+v", notFoundEntry)
	}

	failEntry := entries[2]
	if failEntry["level"] != "ERROR" || failEntry["status"] != float64(http.StatusInternalServerError) {
		t.Fatalf("fail entry = %+v", failEntry)
	}
}

func varySet(rec *httptest.ResponseRecorder) map[string]bool {
	set := make(map[string]bool)
	for _, value := range rec.Header().Values("Vary") {
		for _, part := range strings.Split(value, ",") {
			part = strings.TrimSpace(part)
			if part != "" {
				set[strings.ToLower(part)] = true
			}
		}
	}
	return set
}

func TestCORSPreflightSuccess(t *testing.T) {
	called := false
	handler := middleware.CORS(middleware.CORSConfig{
		AllowedOrigins:   []string{"https://app.example.com"},
		AllowedMethods:   []string{http.MethodGet, http.MethodPost},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		ExposedHeaders:   []string{"X-Total-Count"},
		AllowCredentials: true,
		MaxAge:           600,
	})(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		called = true
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/users", http.NoBody)
	req.Header.Set("Origin", "https://app.example.com")
	req.Header.Set("Access-Control-Request-Method", "POST")
	req.Header.Set("Access-Control-Request-Headers", "content-type, authorization")
	handler.ServeHTTP(rec, req)

	if called {
		t.Fatal("handler was called for preflight")
	}
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	wantHeaders := map[string]string{
		"Access-Control-Allow-Origin":      "https://app.example.com",
		"Access-Control-Allow-Credentials": "true",
		"Access-Control-Allow-Methods":     "GET, POST",
		"Access-Control-Allow-Headers":     "Content-Type, Authorization",
		"Access-Control-Max-Age":           "600",
	}
	for header, want := range wantHeaders {
		if got := rec.Header().Get(header); got != want {
			t.Fatalf("%s = %q, want %q", header, got, want)
		}
	}
	vary := varySet(rec)
	for _, field := range []string{"origin", "access-control-request-method", "access-control-request-headers"} {
		if !vary[field] {
			t.Fatalf("Vary missing %q: %+v", field, vary)
		}
	}
}

func TestCORSSimpleAllowedRequest(t *testing.T) {
	called := false
	handler := middleware.CORS(middleware.CORSConfig{
		AllowedOrigins:   []string{"https://app.example.com"},
		AllowCredentials: true,
		ExposedHeaders:   []string{"X-Total-Count"},
	})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/users", http.NoBody)
	req.Header.Set("Origin", "https://app.example.com")
	handler.ServeHTTP(rec, req)

	if !called || rec.Code != http.StatusOK || rec.Body.String() != "ok" {
		t.Fatalf("called=%v status=%d body=%q", called, rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://app.example.com" {
		t.Fatalf("Allow-Origin = %q", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Fatalf("Allow-Credentials = %q", got)
	}
	if got := rec.Header().Get("Access-Control-Expose-Headers"); got != "X-Total-Count" {
		t.Fatalf("Expose-Headers = %q", got)
	}
	if !varySet(rec)["origin"] {
		t.Fatalf("Vary missing origin: %v", rec.Header().Values("Vary"))
	}
}

func TestCORSErrors(t *testing.T) {
	called := false
	mw := middleware.CORS(middleware.CORSConfig{
		AllowedOrigins: []string{"https://app.example.com"},
		AllowedMethods: []string{http.MethodGet, http.MethodPost},
		AllowedHeaders: []string{"Content-Type"},
	})
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		_, _ = w.Write([]byte("ok"))
	}))

	t.Run("disallowed origin preflight", func(t *testing.T) {
		called = false
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodOptions, "/users", http.NoBody)
		req.Header.Set("Origin", "https://evil.example.com")
		req.Header.Set("Access-Control-Request-Method", "GET")
		handler.ServeHTTP(rec, req)

		if called || rec.Code != http.StatusForbidden {
			t.Fatalf("called=%v status=%d, want false/403", called, rec.Code)
		}
		if rec.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Fatalf("unexpected Allow-Origin")
		}
		var envelope router.ErrorResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if envelope.Error.Code != terrors.ErrCodeCORSOriginNotAllowed {
			t.Fatalf("code = %q", envelope.Error.Code)
		}
	})

	t.Run("disallowed origin simple request still reaches handler", func(t *testing.T) {
		called = false
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/users", http.NoBody)
		req.Header.Set("Origin", "https://evil.example.com")
		handler.ServeHTTP(rec, req)

		if !called || rec.Code != http.StatusOK {
			t.Fatalf("called=%v status=%d, want true/200", called, rec.Code)
		}
		if rec.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Fatalf("unexpected Allow-Origin")
		}
		if !varySet(rec)["origin"] {
			t.Fatalf("Vary missing origin")
		}
	})

	t.Run("disallowed method preflight", func(t *testing.T) {
		called = false
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodOptions, "/users", http.NoBody)
		req.Header.Set("Origin", "https://app.example.com")
		req.Header.Set("Access-Control-Request-Method", "DELETE")
		handler.ServeHTTP(rec, req)

		if called || rec.Code != http.StatusForbidden {
			t.Fatalf("called=%v status=%d, want false/403", called, rec.Code)
		}
		var envelope router.ErrorResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if envelope.Error.Code != terrors.ErrCodeCORSMethodNotAllowed {
			t.Fatalf("code = %q", envelope.Error.Code)
		}
	})

	t.Run("disallowed header preflight", func(t *testing.T) {
		called = false
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodOptions, "/users", http.NoBody)
		req.Header.Set("Origin", "https://app.example.com")
		req.Header.Set("Access-Control-Request-Method", "POST")
		req.Header.Set("Access-Control-Request-Headers", "X-Evil")
		handler.ServeHTTP(rec, req)

		if called || rec.Code != http.StatusForbidden {
			t.Fatalf("called=%v status=%d, want false/403", called, rec.Code)
		}
		var envelope router.ErrorResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if envelope.Error.Code != terrors.ErrCodeCORSHeaderNotAllowed {
			t.Fatalf("code = %q", envelope.Error.Code)
		}
	})
}

func TestCORSWildcardAndDefaults(t *testing.T) {
	t.Run("wildcard origin", func(t *testing.T) {
		called := false
		handler := middleware.CORS(middleware.CORSConfig{
			AllowedOrigins: []string{"*"},
		})(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
			called = true
		}))
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
		req.Header.Set("Origin", "https://anywhere.example.com")
		handler.ServeHTTP(rec, req)

		if !called || rec.Header().Get("Access-Control-Allow-Origin") != "*" {
			t.Fatalf("called=%v Allow-Origin=%q", called, rec.Header().Get("Access-Control-Allow-Origin"))
		}
		if varySet(rec)["origin"] {
			t.Fatalf("wildcard origin should not vary on Origin")
		}

		rec = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodOptions, "/", http.NoBody)
		req.Header.Set("Origin", "https://anywhere.example.com")
		req.Header.Set("Access-Control-Request-Method", "DELETE")
		req.Header.Set("Access-Control-Request-Headers", "content-type, authorization")
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("default preflight status = %d, want 204; body=%s", rec.Code, rec.Body.String())
		}
		if rec.Header().Get("Access-Control-Allow-Methods") == "" {
			t.Fatal("missing default Allow-Methods")
		}
		if rec.Header().Get("Access-Control-Allow-Headers") == "" {
			t.Fatal("missing default Allow-Headers")
		}
	})

	t.Run("wildcard with credentials panics", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic for wildcard origin with credentials")
			}
		}()
		middleware.CORS(middleware.CORSConfig{
			AllowedOrigins:   []string{"*"},
			AllowCredentials: true,
		})
	})

	t.Run("request without origin passes through", func(t *testing.T) {
		called := false
		handler := middleware.CORS(middleware.CORSConfig{
			AllowedOrigins: []string{"https://app.example.com"},
		})(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
			called = true
		}))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodOptions, "/", http.NoBody))
		if !called || rec.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Fatalf("called=%v headers=%v", called, rec.Header())
		}
	})
}

func TestCORSHeaderPreflightWithoutRequestedHeaders(t *testing.T) {
	handler := middleware.CORS(middleware.CORSConfig{
		AllowedOrigins: []string{"https://app.example.com"},
	})(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		t.Fatal("handler should not be called")
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/", http.NoBody)
	req.Header.Set("Origin", "https://app.example.com")
	req.Header.Set("Access-Control-Request-Method", "GET")
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
}
