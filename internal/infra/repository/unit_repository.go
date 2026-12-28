package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/repository/db"
)

// UnitRepository implements unit persistence using sqlc-generated queries.
type UnitRepository struct {
	queries *db.Queries
}

// NewUnitRepository constructs a UnitRepository wrapping sqlc Queries.
func NewUnitRepository(queries *db.Queries) *UnitRepository {
	return &UnitRepository{queries: queries}
}

// Create inserts a new unit scoped to a tenant.
// PostgreSQL unique violations (23505) are mapped to entity.ErrConflict.
func (r *UnitRepository) Create(ctx context.Context, unit *entity.Unit) (*entity.Unit, error) {
	row, err := r.queries.CreateUnit(ctx, db.CreateUnitParams{
		ID:       unit.ID,
		TenantID: unit.TenantID,
		Block:    unit.Block,
		Number:   unit.Number,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, entity.ErrConflict
		}
		return nil, err
	}

	return &entity.Unit{
		ID:        row.ID,
		TenantID:  row.TenantID,
		Block:     row.Block,
		Number:    row.Number,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}, nil
}

// ListByTenant returns all units belonging to the given tenant.
func (r *UnitRepository) ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]entity.Unit, error) {
	rows, err := r.queries.ListUnitsByTenant(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	units := make([]entity.Unit, 0, len(rows))
	for _, row := range rows {
		units = append(units, entity.Unit{
			ID:        row.ID,
			TenantID:  row.TenantID,
			Block:     row.Block,
			Number:    row.Number,
			CreatedAt: row.CreatedAt,
			UpdatedAt: row.UpdatedAt,
		})
	}
	return units, nil
}

// GetByID retrieves a unit by tenant and ID, mapping pgx.ErrNoRows to entity.ErrNotFound.
func (r *UnitRepository) GetByID(ctx context.Context, tenantID, unitID uuid.UUID) (*entity.Unit, error) {
	row, err := r.queries.GetUnitByID(ctx, db.GetUnitByIDParams{
		TenantID: tenantID,
		ID:       unitID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, entity.ErrNotFound
		}
		return nil, err
	}

	return &entity.Unit{
		ID:        row.ID,
		TenantID:  row.TenantID,
		Block:     row.Block,
		Number:    row.Number,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}, nil
}
