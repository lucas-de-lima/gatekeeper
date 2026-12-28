package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
)

// OrderListFilter holds optional filters for listing orders.
type OrderListFilter struct {
	Status    string
	UnitID    *uuid.UUID
	StartDate *time.Time
	EndDate   *time.Time
}

// OrderRepository defines persistence operations for orders.
type OrderRepository interface {
	Create(ctx context.Context, order *entity.Order) (*entity.Order, error)
	GetByID(ctx context.Context, tenantID, orderID uuid.UUID) (*entity.Order, error)
	ListByTenant(ctx context.Context, tenantID uuid.UUID, filter OrderListFilter) ([]entity.Order, error)
	Deliver(ctx context.Context, tenantID, orderID uuid.UUID, receiverName, receiverDoc string) (*entity.Order, error)
}

// OrderNotifier defines an optional notification hook triggered when an order is received (US-11).
type OrderNotifier interface {
	NotifyOrderReceived(ctx context.Context, order *entity.Order) error
}

// RegisterOrderInput carries parameters for registering a new order.
type RegisterOrderInput struct {
	TenantID     uuid.UUID
	UnitID       uuid.UUID
	ResidentID   *uuid.UUID
	ReceivedBy   uuid.UUID
	Origin       string
	TrackingCode string
}

// RegisterOrder handles order registration at the gatehouse.
type RegisterOrder struct {
	repo     OrderRepository
	notifier OrderNotifier
}

// NewRegisterOrder constructs a RegisterOrder use case. notifier may be nil.
func NewRegisterOrder(repo OrderRepository, notifier OrderNotifier) *RegisterOrder {
	return &RegisterOrder{
		repo:     repo,
		notifier: notifier,
	}
}

// Execute validates input, generates a UUID v7, persists the order as PENDING, and optionally notifies.
func (uc *RegisterOrder) Execute(ctx context.Context, input RegisterOrderInput) (*entity.Order, error) {
	origin := strings.TrimSpace(input.Origin)
	trackingCode := strings.TrimSpace(input.TrackingCode)

	if input.TenantID == uuid.Nil || input.UnitID == uuid.Nil || input.ReceivedBy == uuid.Nil || origin == "" || len(origin) > 120 {
		return nil, entity.ErrInvalidInput
	}
	if len(trackingCode) > 120 {
		return nil, entity.ErrInvalidInput
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	order, err := uc.repo.Create(ctx, &entity.Order{
		ID:           id,
		TenantID:     input.TenantID,
		UnitID:       input.UnitID,
		ResidentID:   input.ResidentID,
		ReceivedBy:   input.ReceivedBy,
		Origin:       origin,
		TrackingCode: trackingCode,
		Status:       entity.OrderStatusPending,
	})
	if err != nil {
		return nil, err
	}

	if uc.notifier != nil {
		_ = uc.notifier.NotifyOrderReceived(ctx, order)
	}

	return order, nil
}

// ListOrders handles listing orders scoped to a tenant with optional filters.
type ListOrders struct {
	repo OrderRepository
}

// NewListOrders constructs a ListOrders use case.
func NewListOrders(repo OrderRepository) *ListOrders {
	return &ListOrders{repo: repo}
}

// Execute returns orders matching the tenant and optional filters.
// When filter.Status is empty, it defaults to PENDING.
func (uc *ListOrders) Execute(ctx context.Context, tenantID uuid.UUID, filter OrderListFilter) ([]entity.Order, error) {
	if tenantID == uuid.Nil {
		return nil, entity.ErrInvalidInput
	}
	status := strings.ToUpper(strings.TrimSpace(filter.Status))
	if status == "" {
		status = entity.OrderStatusPending
	}
	filter.Status = status
	return uc.repo.ListByTenant(ctx, tenantID, filter)
}

// DeliverOrderInput carries parameters for delivering a pending order.
type DeliverOrderInput struct {
	TenantID     uuid.UUID
	OrderID      uuid.UUID
	ReceiverName string
	ReceiverDoc  string
}

// DeliverOrder handles marking a pending order as delivered.
type DeliverOrder struct {
	repo OrderRepository
}

// NewDeliverOrder constructs a DeliverOrder use case.
func NewDeliverOrder(repo OrderRepository) *DeliverOrder {
	return &DeliverOrder{repo: repo}
}

// Execute validates input, checks that the order exists and is PENDING, and marks it DELIVERED.
func (uc *DeliverOrder) Execute(ctx context.Context, input DeliverOrderInput) (*entity.Order, error) {
	receiverName := strings.TrimSpace(input.ReceiverName)
	receiverDoc := strings.TrimSpace(input.ReceiverDoc)

	if input.TenantID == uuid.Nil || input.OrderID == uuid.Nil || receiverName == "" || receiverDoc == "" {
		return nil, entity.ErrInvalidInput
	}
	if len(receiverName) > 255 || len(receiverDoc) > 64 {
		return nil, entity.ErrInvalidInput
	}

	existing, err := uc.repo.GetByID(ctx, input.TenantID, input.OrderID)
	if err != nil {
		return nil, err
	}
	if existing.Status != entity.OrderStatusPending {
		return nil, entity.ErrConflict
	}

	return uc.repo.Deliver(ctx, input.TenantID, input.OrderID, receiverName, receiverDoc)
}
