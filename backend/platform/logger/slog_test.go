package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"backend/platform/router"
)

func captureDefault(t *testing.T) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(buf, &slog.HandlerOptions{Level: slog.LevelInfo})))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return buf
}

func TestNewWithContextIncludesRequestID(t *testing.T) {
	buf := captureDefault(t)
	ctx := router.WithRequestID(context.Background(), "req-abc")
	NewWithContext(ctx).Info("hello")

	var entry map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &entry); err != nil {
		t.Fatalf("decode log: %v", err)
	}
	if entry["traceId"] != "req-abc" {
		t.Fatalf("traceId = %v, want req-abc", entry["traceId"])
	}
}

func TestNewWithContextWithoutRequestIDDoesNotPanic(t *testing.T) {
	buf := captureDefault(t)
	NewWithContext(context.Background()).Info("hello")

	var entry map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &entry); err != nil {
		t.Fatalf("decode log: %v", err)
	}
	if _, exists := entry["traceId"]; exists {
		t.Fatalf("unexpected traceId: %+v", entry)
	}
}
