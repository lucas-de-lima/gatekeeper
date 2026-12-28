package logger_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/lucas-de-lima/gatekeeper/internal/infra/logger"
)

func TestNew_DevelopmentUsesTextHandler(t *testing.T) {
	var buf bytes.Buffer
	log, err := logger.New("development", "info", &buf)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	log.Info("hello", "key", "value")
	out := buf.String()
	if !strings.Contains(out, "level=INFO") || !strings.Contains(out, "msg=hello") || !strings.Contains(out, "key=value") {
		t.Errorf("expected text handler output, got %q", out)
	}
}

func TestNew_ProductionUsesJSONHandler(t *testing.T) {
	var buf bytes.Buffer
	log, err := logger.New("production", "info", &buf)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	log.Info("hello", "key", "value")
	var record map[string]any
	if err := json.Unmarshal(buf.Bytes(), &record); err != nil {
		t.Fatalf("expected valid JSON output, got error %v for %q", err, buf.String())
	}
	if record["msg"] != "hello" || record["level"] != "INFO" || record["key"] != "value" {
		t.Errorf("unexpected JSON record: %+v", record)
	}
}

func TestNew_InvalidLevel(t *testing.T) {
	var buf bytes.Buffer
	_, err := logger.New("production", "trace", &buf)
	if err == nil {
		t.Fatal("expected error for unknown log level, got nil")
	}
}

func TestNew_LevelFiltering(t *testing.T) {
	var buf bytes.Buffer
	log, err := logger.New("production", "warn", &buf)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	log.Info("should be dropped")
	if buf.Len() != 0 {
		t.Errorf("expected info log to be filtered out at warn level, got %q", buf.String())
	}

	log.Warn("should be kept")
	if !strings.Contains(buf.String(), "should be kept") {
		t.Errorf("expected warn log to be emitted, got %q", buf.String())
	}
}

func TestContextHelpers(t *testing.T) {
	ctx := context.Background()

	if got := logger.RequestIDFromContext(ctx); got != "" {
		t.Errorf("expected empty request_id, got %q", got)
	}
	if got := logger.TenantIDFromContext(ctx); got != "" {
		t.Errorf("expected empty tenant_id, got %q", got)
	}

	ctx = logger.WithRequestID(ctx, "req-123")
	ctx = logger.WithTenantID(ctx, "ten-456")

	if got := logger.RequestIDFromContext(ctx); got != "req-123" {
		t.Errorf("expected request_id=req-123, got %q", got)
	}
	if got := logger.TenantIDFromContext(ctx); got != "ten-456" {
		t.Errorf("expected tenant_id=ten-456, got %q", got)
	}
}
