package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/lucas-de-lima/gatekeeper/internal/entity"
)

const defaultWhatsAppTimeout = 5 * time.Second

type whatsAppPayload struct {
	Phone    string `json:"phone"`
	Message  string `json:"message"`
	OrderID  string `json:"order_id"`
	TenantID string `json:"tenant_id"`
}

// WhatsAppAdapter implements entity.Notifier by posting arrival notifications to a configured HTTP webhook.
type WhatsAppAdapter struct {
	webhookURL string
	client     *http.Client
}

// NewWhatsAppAdapter constructs a WhatsAppAdapter. If client is nil, a default client with a 5s timeout is used.
func NewWhatsAppAdapter(webhookURL string, client *http.Client) *WhatsAppAdapter {
	if client == nil {
		client = &http.Client{Timeout: defaultWhatsAppTimeout}
	}
	return &WhatsAppAdapter{
		webhookURL: strings.TrimSpace(webhookURL),
		client:     client,
	}
}

// Send formats the arrival message and POSTs it to the configured webhook URL.
func (w *WhatsAppAdapter) Send(ctx context.Context, msg entity.OrderNotification) error {
	if w == nil || w.webhookURL == "" {
		return fmt.Errorf("whatsapp adapter: webhook URL is not configured")
	}

	payload := whatsAppPayload{
		Phone:    msg.ResidentPhone,
		Message:  entity.FormatArrivalMessage(msg.ResidentName, msg.Origin),
		OrderID:  msg.OrderID,
		TenantID: msg.TenantID,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("whatsapp adapter: marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.webhookURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("whatsapp adapter: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := w.client.Do(req)
	if err != nil {
		return fmt.Errorf("whatsapp adapter: send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("whatsapp adapter: unexpected status code %d", resp.StatusCode)
	}
	return nil
}
