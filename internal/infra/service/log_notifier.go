package service

import (
	"context"
	"log/slog"

	"github.com/lucas-de-lima/gatekeeper/internal/entity"
)

// LogNotifier implements entity.Notifier and usecase.OrderNotifier by emitting structured logs.
type LogNotifier struct {
	logger *slog.Logger
}

// NewLogNotifier constructs a LogNotifier. If logger is nil, slog.Default() is used.
func NewLogNotifier(logger *slog.Logger) *LogNotifier {
	if logger == nil {
		logger = slog.Default()
	}
	return &LogNotifier{logger: logger}
}

// Send logs the notification message using structured attributes without exposing secrets.
func (n *LogNotifier) Send(_ context.Context, msg entity.OrderNotification) error {
	if n == nil || n.logger == nil {
		return nil
	}
	text := entity.FormatArrivalMessage(msg.ResidentName, msg.Origin)
	n.logger.Info("order notification dispatched",
		"channel", "log",
		"tenant_id", msg.TenantID,
		"order_id", msg.OrderID,
		"notification_message", text,
	)
	return nil
}

// NotifyOrderReceived adapts entity.Order to the LogNotifier so it can be wired into RegisterOrder.
func (n *LogNotifier) NotifyOrderReceived(ctx context.Context, order *entity.Order) error {
	if n == nil || order == nil {
		return nil
	}
	return n.Send(ctx, entity.OrderNotification{
		TenantID: order.TenantID.String(),
		OrderID:  order.ID.String(),
		Origin:   order.Origin,
	})
}
