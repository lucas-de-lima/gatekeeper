package entity

import (
	"time"

	"github.com/google/uuid"
)

const (
	// OrderStatusPending indicates an order awaiting pickup.
	OrderStatusPending = "PENDING"
	// OrderStatusDelivered indicates an order delivered to a receiver.
	OrderStatusDelivered = "DELIVERED"
	// OrderStatusCanceled indicates a canceled order.
	OrderStatusCanceled = "CANCELED"
)

// Order represents a parcel/order received at the gatehouse, scoped to a tenant.
type Order struct {
	ID           uuid.UUID
	TenantID     uuid.UUID
	UnitID       uuid.UUID
	ResidentID   *uuid.UUID
	ReceivedBy   uuid.UUID
	Origin       string
	TrackingCode string
	Status       string
	ReceiverName string
	ReceiverDoc  string
	DeliveredAt  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
