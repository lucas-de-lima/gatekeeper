package service_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/service"
)

func TestWhatsAppAdapter_SendSuccess(t *testing.T) {
	var received map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("expected application/json, got %s", ct)
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Errorf("decode payload: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	adapter := service.NewWhatsAppAdapter(srv.URL, &http.Client{Timeout: 2 * time.Second})
	msg := entity.OrderNotification{
		TenantID:      uuid.NewString(),
		OrderID:       uuid.NewString(),
		ResidentName:  "João",
		ResidentPhone: "+5511988887777",
		Origin:        "Mercado Livre",
	}

	if err := adapter.Send(context.Background(), msg); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if received["phone"] != msg.ResidentPhone {
		t.Fatalf("expected phone %q, got %q", msg.ResidentPhone, received["phone"])
	}
	if received["order_id"] != msg.OrderID {
		t.Fatalf("expected order_id %q, got %q", msg.OrderID, received["order_id"])
	}
	if received["tenant_id"] != msg.TenantID {
		t.Fatalf("expected tenant_id %q, got %q", msg.TenantID, received["tenant_id"])
	}
	wantMsg := "Olá João, chegou uma encomenda da Mercado Livre na portaria."
	if received["message"] != wantMsg {
		t.Fatalf("expected message %q, got %q", wantMsg, received["message"])
	}
}

func TestWhatsAppAdapter_SendNon2xxReturnsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	adapter := service.NewWhatsAppAdapter(srv.URL, srv.Client())
	err := adapter.Send(context.Background(), entity.OrderNotification{
		TenantID:      uuid.NewString(),
		OrderID:       uuid.NewString(),
		ResidentName:  "Ana",
		ResidentPhone: "+5511977776666",
		Origin:        "Shopee",
	})
	if err == nil {
		t.Fatal("expected error on non-2xx response, got nil")
	}
}
