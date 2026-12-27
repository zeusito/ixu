package middleware

import (
	"bufio"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestResponseWriterTracksStatusAndBytes(t *testing.T) {
	rec := httptest.NewRecorder()
	rw := newResponseWriter(rec)

	n, err := rw.Write([]byte("hello"))
	if err != nil || n != 5 {
		t.Fatalf("Write = %d, %v", n, err)
	}
	wrote, err := rw.Write([]byte("!"))
	if err != nil || wrote != 1 {
		t.Fatalf("second Write = %d, %v", wrote, err)
	}
	if rw.status != http.StatusOK {
		t.Fatalf("implicit status = %d, want 200", rw.status)
	}
	if rw.written != 6 {
		t.Fatalf("written = %d, want 6", rw.written)
	}
	if rec.Body.String() != "hello!" {
		t.Fatalf("body = %q", rec.Body.String())
	}
	if rw.Unwrap() != rec {
		t.Fatal("Unwrap did not return underlying writer")
	}

	rec = httptest.NewRecorder()
	rw = newResponseWriter(rec)
	rw.WriteHeader(http.StatusCreated)
	rw.WriteHeader(http.StatusInternalServerError) // ignored
	if rw.status != http.StatusCreated || rec.Code != http.StatusCreated {
		t.Fatalf("status = %d / recorder %d, want 201", rw.status, rec.Code)
	}
	if !rw.wroteHeader {
		t.Fatal("wroteHeader should be true")
	}
}

type hijackWriter struct {
	http.ResponseWriter
	hijacked bool
}

func (w *hijackWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	w.hijacked = true
	return nil, nil, nil
}

func TestResponseWriterPreservesHijacker(t *testing.T) {
	underlying := &hijackWriter{ResponseWriter: httptest.NewRecorder()}
	rw := newResponseWriter(underlying)
	if _, _, err := rw.Hijack(); err != nil {
		t.Fatalf("Hijack error: %v", err)
	}
	if !underlying.hijacked {
		t.Fatal("underlying Hijack was not called")
	}

	rw = newResponseWriter(httptest.NewRecorder())
	if _, _, err := rw.Hijack(); !errors.Is(err, http.ErrNotSupported) {
		t.Fatalf("Hijack error = %v, want ErrNotSupported", err)
	}
}

func TestResponseWriterFlush(t *testing.T) {
	rec := httptest.NewRecorder()
	rw := newResponseWriter(rec)
	rw.Flush()
	if !rec.Flushed {
		t.Fatal("Flush did not reach underlying ResponseRecorder")
	}
}
