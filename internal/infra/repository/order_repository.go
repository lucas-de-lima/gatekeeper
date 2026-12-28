package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/repository/db"
	"github.com/lucas-de-lima/gatekeeper/internal/usecase"
)

// OrderRepository implements order persistence using sqlc-generated queries.
type OrderRepository struct {
	queries *db.Queries
}

// NewOrderRepository constructs an OrderRepository wrapping sqlc Queries.
func NewOrderRepository(queries *db.Queries) *OrderRepository {
	return &OrderRepository{queries: queries}
}

func mapDBOrder(row db.Order) entity.Order {
	o := entity.Order{
		ID:         row.ID,
		TenantID:   row.TenantID,
		UnitID:     row.UnitID,
		ReceivedBy: row.ReceivedBy,
		Origin:     row.Origin,
		Status:     row.Status,
		CreatedAt:  row.CreatedAt,
		UpdatedAt:  row.UpdatedAt,
	}
	if row.ResidentID.Valid {
		id := uuid.UUID(row.ResidentID.Bytes)
		o.ResidentID = &id
	}
	if row.TrackingCode.Valid {
		o.TrackingCode = row.TrackingCode.String
	}
	if row.ReceiverName.Valid {
		o.ReceiverName = row.ReceiverName.String
	}
	if row.ReceiverDoc.Valid {
		o.ReceiverDoc = row.ReceiverDoc.String
	}
	if row.DeliveredAt.Valid {
		t := row.DeliveredAt.Time
		o.DeliveredAt = &t
	}
	return o
}

// Create inserts a new order scoped to a tenant.
func (r *OrderRepository) Create(ctx context.Context, order *entity.Order) (*entity.Order, error) {
	var residentID pgtype.UUID
	if order.ResidentID != nil && *order.ResidentID != uuid.Nil {
		residentID = pgtype.UUID{Bytes: *order.ResidentID, Valid: true}
	}
	var trackingCode pgtype.Text
	if order.TrackingCode != "" {
		trackingCode = pgtype.Text{String: order.TrackingCode, Valid: true}
	}

	row, err := r.queries.CreateOrder(ctx, db.CreateOrderParams{
		ID:           order.ID,
		TenantID:     order.TenantID,
		UnitID:       order.UnitID,
		ResidentID:   residentID,
		ReceivedBy:   order.ReceivedBy,
		Origin:       order.Origin,
		TrackingCode: trackingCode,
		Status:       order.Status,
	})
	if err != nil {
		return nil, err
	}
	mapped := mapDBOrder(row)
	return &mapped, nil
}

// GetByID retrieves an order by ID within a tenant scope.
func (r *OrderRepository) GetByID(ctx context.Context, tenantID, orderID uuid.UUID) (*entity.Order, error) {
	row, err := r.queries.GetOrderByID(ctx, db.GetOrderByIDParams{
		TenantID: tenantID,
		ID:       orderID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, entity.ErrNotFound
		}
		return nil, err
	}
	mapped := mapDBOrder(row)
	return &mapped, nil
}

// ListByTenant returns orders belonging to the given tenant matching optional filters.
func (r *OrderRepository) ListByTenant(ctx context.Context, tenantID uuid.UUID, filter usecase.OrderListFilter) ([]entity.Order, error) {
	var status pgtype.Text
	if filter.Status != "" {
		status = pgtype.Text{String: filter.Status, Valid: true}
	}
	var unitID pgtype.UUID
	if filter.UnitID != nil && *filter.UnitID != uuid.Nil {
		unitID = pgtype.UUID{Bytes: *filter.UnitID, Valid: true}
	}
	var startDate pgtype.Timestamptz
	if filter.StartDate != nil {
		startDate = pgtype.Timestamptz{Time: *filter.StartDate, Valid: true}
	}
	var endDate pgtype.Timestamptz
	if filter.EndDate != nil {
		endDate = pgtype.Timestamptz{Time: *filter.EndDate, Valid: true}
	}

	rows, err := r.queries.ListOrdersByTenant(ctx, db.ListOrdersByTenantParams{
		TenantID:  tenantID,
		Status:    status,
		UnitID:    unitID,
		StartDate: startDate,
		EndDate:   endDate,
	})
	if err != nil {
		return nil, err
	}

	orders := make([]entity.Order, 0, len(rows))
	for _, row := range rows {
		orders = append(orders, mapDBOrder(row))
	}
	return orders, nil
}

// Deliver marks a PENDING order as DELIVERED within a tenant scope.
func (r *OrderRepository) Deliver(ctx context.Context, tenantID, orderID uuid.UUID, receiverName, receiverDoc string) (*entity.Order, error) {
	row, err := r.queries.DeliverOrder(ctx, db.DeliverOrderParams{
		TenantID:     tenantID,
		ID:           orderID,
		ReceiverName: pgtype.Text{String: receiverName, Valid: true},
		ReceiverDoc:  pgtype.Text{String: receiverDoc, Valid: true},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, entity.ErrConflict
		}
		return nil, err
	}
	mapped := mapDBOrder(row)
	return &mapped, nil
}
