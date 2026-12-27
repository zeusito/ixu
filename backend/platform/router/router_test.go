package router_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"backend/platform/router"
)

func TestRouterMethodRoutingAndPathValues(t *testing.T) {
	rt := router.New()
	rt.Get("/users/{id}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "get:%s", r.PathValue("id"))
	})
	rt.Post("/users", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("created"))
	})
	rt.Put("/users/{id}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "put:%s", r.PathValue("id"))
	})
	rt.Patch("/users/{id}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "patch:%s", r.PathValue("id"))
	})
	rt.Delete("/users/{id}", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	rt.Head("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	rt.Options("/users", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Allow", "GET, POST")
		w.WriteHeader(http.StatusNoContent)
	})
	rt.Handle("GET /raw", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("raw"))
	}))

	tests := []struct {
		method string
		path   string
		status int
		body   string
	}{
		{http.MethodGet, "/users/42", http.StatusOK, "get:42"},
		{http.MethodPost, "/users", http.StatusCreated, "created"},
		{http.MethodPut, "/users/7", http.StatusOK, "put:7"},
		{http.MethodPatch, "/users/8", http.StatusOK, "patch:8"},
		{http.MethodDelete, "/users/9", http.StatusNoContent, ""},
		{http.MethodHead, "/health", http.StatusNoContent, ""},
		{http.MethodOptions, "/users", http.StatusNoContent, ""},
		{http.MethodGet, "/raw", http.StatusOK, "raw"},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.path, http.NoBody)
			rt.ServeHTTP(rec, req)

			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d", rec.Code, tt.status)
			}
			if rec.Body.String() != tt.body {
				t.Fatalf("body = %q, want %q", rec.Body.String(), tt.body)
			}
		})
	}
}

func TestRouterServeMux404And405(t *testing.T) {
	rt := router.New()
	rt.Get("/users/{id}", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})

	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/missing", http.NoBody))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("404 status = %d, want %d", rec.Code, http.StatusNotFound)
	}

	rec = httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/users/1", http.NoBody))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("405 status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
	if allow := rec.Header().Get("Allow"); !strings.Contains(allow, http.MethodGet) {
		t.Fatalf("Allow = %q, want it to contain GET", allow)
	}
}

func TestGlobalMiddlewareRunsFor404And405(t *testing.T) {
	rt := router.New(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Global", "yes")
			next.ServeHTTP(w, r)
		})
	})
	rt.Get("/exists", func(_ http.ResponseWriter, _ *http.Request) {})

	for _, tt := range []struct {
		method string
		path   string
		status int
	}{
		{http.MethodGet, "/missing", http.StatusNotFound},
		{http.MethodPost, "/exists", http.StatusMethodNotAllowed},
	} {
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, http.NoBody))
		if rec.Code != tt.status {
			t.Fatalf("%s %s status = %d, want %d", tt.method, tt.path, rec.Code, tt.status)
		}
		if got := rec.Header().Get("X-Global"); got != "yes" {
			t.Fatalf("%s %s X-Global = %q, want yes", tt.method, tt.path, got)
		}
	}
}

func TestMiddlewareOrder(t *testing.T) {
	var events []string
	tag := func(name string) router.Middleware {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				events = append(events, name+">")
				next.ServeHTTP(w, r)
				events = append(events, "<"+name)
			})
		}
	}

	rt := router.New(tag("global1"), tag("global2"))
	rt.Get("/order", func(_ http.ResponseWriter, _ *http.Request) {
		events = append(events, "handler")
	}, tag("route1"), tag("route2"))

	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/order", http.NoBody))

	want := []string{
		"global1>", "global2>", "route1>", "route2>", "handler",
		"<route2", "<route1", "<global2", "<global1",
	}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

func TestGroupPrefixAndMiddleware(t *testing.T) {
	var events []string
	tag := func(name string) router.Middleware {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				events = append(events, name+">")
				next.ServeHTTP(w, r)
				events = append(events, "<"+name)
			})
		}
	}

	rt := router.New(tag("global"))
	api := rt.Group("/api/v1/", tag("api"))
	v2 := api.Group("/v2", tag("v2"))
	v2.Get("/items/{id}", func(w http.ResponseWriter, r *http.Request) {
		events = append(events, "handler:"+r.PathValue("id"))
		_, _ = w.Write([]byte("item"))
	}, tag("route"))
	api.HandleFunc("/health", func(_ http.ResponseWriter, _ *http.Request) {
		events = append(events, "health")
	})

	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/v2/items/99", http.NoBody))
	if rec.Code != http.StatusOK || rec.Body.String() != "item" {
		t.Fatalf("status/body = %d/%q, want 200/item", rec.Code, rec.Body.String())
	}
	want := []string{
		"global>", "api>", "v2>", "route>", "handler:99",
		"<route", "<v2", "<api", "<global",
	}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}

	events = nil
	rec = httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/health", http.NoBody))
	if rec.Code != http.StatusOK {
		t.Fatalf("health status = %d, want 200", rec.Code)
	}
	want = []string{"global>", "api>", "health", "<api", "<global"}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("health events = %v, want %v", events, want)
	}
}

func TestChain(t *testing.T) {
	var events []string
	tag := func(name string) router.Middleware {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				events = append(events, name+">")
				next.ServeHTTP(w, r)
				events = append(events, "<"+name)
			})
		}
	}

	h := router.Chain(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		events = append(events, "handler")
	}), tag("a"), tag("b"))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", http.NoBody))

	want := []string{"a>", "b>", "handler", "<b", "<a"}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

func TestInvalidRegistrationPanics(t *testing.T) {
	noop := func(_ http.ResponseWriter, _ *http.Request) {}

	tests := []struct {
		name string
		fn   func()
	}{
		{"router method path without slash", func() {
			router.New().Get("users", noop)
		}},
		{"router handle nil handler", func() {
			router.New().Handle("/x", nil)
		}},
		{"group prefix without slash", func() {
			router.New().Group("api")
		}},
		{"group path without slash", func() {
			router.New().Group("/api").Get("users", noop)
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertPanics(t, tt.fn)
		})
	}
}

func assertPanics(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatalf("expected panic")
		}
	}()
	fn()
}

func TestRequestIDContextHelpers(t *testing.T) {
	if got := router.GetRequestID(context.Background()); got != "" {
		t.Fatalf("GetRequestID(background) = %q, want empty", got)
	}
	if got := router.GetRequestID(nil); got != "" { //nolint:staticcheck // GetRequestID intentionally supports nil contexts.
		t.Fatalf("GetRequestID(nil) = %q, want empty", got)
	}

	ctx := router.WithRequestID(context.Background(), "req-123")
	if got := router.GetRequestID(ctx); got != "req-123" {
		t.Fatalf("GetRequestID = %q, want req-123", got)
	}

	// Ensure the context value does not leak through a plain string key.
	if got := ctx.Value("requestID"); got != nil {
		t.Fatalf("unexpected string-keyed context value %v", got)
	}
}

func TestHandleFuncViaHandler(t *testing.T) {
	rt := router.New()
	rt.HandleFunc("POST /echo", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_, _ = w.Write(body)
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/echo", strings.NewReader("hello"))
	rt.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "hello" {
		t.Fatalf("status/body = %d/%q, want 200/hello", rec.Code, rec.Body.String())
	}
}
