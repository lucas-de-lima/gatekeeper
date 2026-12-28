package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/repository/db"
	"github.com/lucas-de-lima/gatekeeper/internal/usecase"
)

// ResidentRepository implements resident persistence using sqlc-generated queries.
type ResidentRepository struct {
	queries *db.Queries
}

// NewResidentRepository constructs a ResidentRepository wrapping sqlc Queries.
func NewResidentRepository(queries *db.Queries) *ResidentRepository {
	return &ResidentRepository{queries: queries}
}

// Create inserts a new resident scoped to a tenant and unit.
// PostgreSQL unique violations (23505) are mapped to entity.ErrConflict.
func (r *ResidentRepository) Create(ctx context.Context, resident *entity.Resident) (*entity.Resident, error) {
	row, err := r.queries.CreateResident(ctx, db.CreateResidentParams{
		ID:       resident.ID,
		TenantID: resident.TenantID,
		UnitID:   resident.UnitID,
		Name:     resident.Name,
		Cpf:      resident.CPF,
		Phone:    resident.Phone,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, entity.ErrConflict
		}
		return nil, err
	}

	return &entity.Resident{
		ID:        row.ID,
		TenantID:  row.TenantID,
		UnitID:    row.UnitID,
		Name:      row.Name,
		CPF:       row.Cpf,
		Phone:     row.Phone,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}, nil
}

// ListByTenant returns non-deleted residents belonging to the given tenant with optional filters.
func (r *ResidentRepository) ListByTenant(ctx context.Context, tenantID uuid.UUID, filter usecase.ResidentListFilter) ([]entity.Resident, error) {
	var unitID pgtype.UUID
	if filter.UnitID != nil && *filter.UnitID != uuid.Nil {
		unitID = pgtype.UUID{Bytes: *filter.UnitID, Valid: true}
	}

	var query pgtype.Text
	if filter.Query != "" {
		query = pgtype.Text{String: filter.Query, Valid: true}
	}

	rows, err := r.queries.ListResidentsByTenant(ctx, db.ListResidentsByTenantParams{
		TenantID: tenantID,
		UnitID:   unitID,
		Query:    query,
	})
	if err != nil {
		return nil, err
	}

	residents := make([]entity.Resident, 0, len(rows))
	for _, row := range rows {
		residents = append(residents, entity.Resident{
			ID:        row.ID,
			TenantID:  row.TenantID,
			UnitID:    row.UnitID,
			Name:      row.Name,
			CPF:       row.Cpf,
			Phone:     row.Phone,
			CreatedAt: row.CreatedAt,
			UpdatedAt: row.UpdatedAt,
		})
	}
	return residents, nil
}
