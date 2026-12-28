package service_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/service"
)

func TestLogNotifier_Send(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	notifier := service.NewLogNotifier(logger)

	msg := entity.OrderNotification{
		TenantID:      uuid.NewString(),
		OrderID:       uuid.NewString(),
		ResidentName:  "Maria",
		ResidentPhone: "+5511999999999",
		Origin:        "Amazon",
	}

	if err := notifier.Send(context.Background(), msg); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("expected valid JSON log line, got %q: %v", buf.String(), err)
	}

	if got, _ := entry["order_id"].(string); got != msg.OrderID {
		t.Fatalf("expected order_id %q, got %q", msg.OrderID, got)
	}
	if got, _ := entry["tenant_id"].(string); got != msg.TenantID {
		t.Fatalf("expected tenant_id %q, got %q", msg.TenantID, got)
	}
	if got, _ := entry["notification_message"].(string); !strings.Contains(got, "Olá Maria, chegou uma encomenda da Amazon na portaria.") {
		t.Fatalf("unexpected notification_message: %q", got)
	}
}

func TestLogNotifier_NilLoggerDoesNotPanic(t *testing.T) {
	notifier := service.NewLogNotifier(nil)
	if err := notifier.Send(context.Background(), entity.OrderNotification{}); err != nil {
		t.Fatalf("expected no error with nil logger, got %v", err)
	}
	if err := notifier.NotifyOrderReceived(context.Background(), nil); err != nil {
		t.Fatalf("expected no error with nil order, got %v", err)
	}
}
