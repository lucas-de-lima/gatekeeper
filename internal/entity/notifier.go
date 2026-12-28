package entity

import (
	"context"
	"fmt"
	"strings"
)

// OrderNotification carries domain data for notifying a resident about an arrived order.
type OrderNotification struct {
	TenantID      string
	OrderID       string
	ResidentName  string
	ResidentPhone string
	Origin        string
}

// Notifier defines the outbound notification port (US-11).
type Notifier interface {
	Send(ctx context.Context, msg OrderNotification) error
}

// FormatArrivalMessage formats the standard resident arrival notification message.
func FormatArrivalMessage(residentName, origin string) string {
	name := strings.TrimSpace(residentName)
	orig := strings.TrimSpace(origin)
	return fmt.Sprintf("Olá %s, chegou uma encomenda da %s na portaria.", name, orig)
}
