package middleware_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"backend/platform/router"
	"backend/platform/router/middleware"
	"backend/platform/terrors"
)

func TestTimeoutCompletesBeforeDeadline(t *testing.T) {
	rt := router.New(middleware.Timeout(time.Second))
	rt.Get("/ok", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := r.Context().Deadline(); !ok {
			t.Error("expected request deadline")
		}
		_, _ = w.Write([]byte("ok"))
	})

	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ok", http.NoBody))
	if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
		t.Fatalf("status/body = %d/%q, want 200/ok", rec.Code, rec.Body.String())
	}
}

func TestTimeoutExpiresBeforeResponse(t *testing.T) {
	handlerDone := make(chan struct{})
	rt := router.New(middleware.Timeout(20 * time.Millisecond))
	rt.Get("/slow", func(_ http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
		close(handlerDone)
	})

	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/slow", http.NoBody))
	<-handlerDone

	if rec.Code != http.StatusGatewayTimeout {
		t.Fatalf("status = %d, want 504; body=%s", rec.Code, rec.Body.String())
	}
	var envelope router.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode body: %v; body=%s", err, rec.Body.String())
	}
	if envelope.Error.Code != terrors.ErrCodeRequestTimeout {
		t.Fatalf("code = %q, want %q", envelope.Error.Code, terrors.ErrCodeRequestTimeout)
	}
}

func TestTimeoutAfterResponseStartedDoesNotRewrite(t *testing.T) {
	capture := captureLogs(t)
	rt := router.New(middleware.Timeout(20 * time.Millisecond))
	rt.Get("/partial-slow", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
		<-r.Context().Done()
	})

	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/partial-slow", http.NoBody))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if rec.Body.String() != "ok" {
		t.Fatalf("body = %q, want ok", rec.Body.String())
	}
	entries := capture.entries(t)
	findEntry(t, entries, "request timed out after response started")
}

func TestTimeoutDisabledForNonPositiveDuration(t *testing.T) {
	for _, timeout := range []time.Duration{0, -time.Second} {
		t.Run(timeout.String(), func(t *testing.T) {
			rt := router.New(middleware.Timeout(timeout))
			rt.Get("/", func(w http.ResponseWriter, r *http.Request) {
				if _, ok := r.Context().Deadline(); ok {
					t.Error("unexpected context deadline with timeout disabled")
				}
				w.WriteHeader(http.StatusNoContent)
			})

			rec := httptest.NewRecorder()
			rt.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", http.NoBody))
			if rec.Code != http.StatusNoContent {
				t.Fatalf("status = %d, want 204", rec.Code)
			}
		})
	}
}

func TestTimeoutPropagatesParentCancellationWithout504(t *testing.T) {
	rt := router.New(middleware.Timeout(time.Second))
	rt.Get("/cancel", func(_ http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	})
	ctx, cancel := context.WithCancel(context.Background())
	req := httptest.NewRequest(http.MethodGet, "/cancel", http.NoBody).WithContext(ctx)
	cancel()

	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want default 200 (no 504)", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("unexpected body %q", rec.Body.String())
	}
}
