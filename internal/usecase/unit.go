package usecase

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
)

// UnitRepository defines persistence operations for units.
type UnitRepository interface {
	Create(ctx context.Context, unit *entity.Unit) (*entity.Unit, error)
	ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]entity.Unit, error)
}

// CreateUnitInput carries validated parameters for creating a unit.
type CreateUnitInput struct {
	TenantID uuid.UUID
	Block    string
	Number   string
}

// CreateUnit handles unit creation scoped to a tenant.
type CreateUnit struct {
	repo UnitRepository
}

// NewCreateUnit constructs a CreateUnit use case.
func NewCreateUnit(repo UnitRepository) *CreateUnit {
	return &CreateUnit{repo: repo}
}

// Execute validates input, generates a UUID v7, and persists the unit.
func (uc *CreateUnit) Execute(ctx context.Context, input CreateUnitInput) (*entity.Unit, error) {
	block := strings.TrimSpace(input.Block)
	number := strings.TrimSpace(input.Number)

	if input.TenantID == uuid.Nil || block == "" || number == "" || len(block) > 32 || len(number) > 32 {
		return nil, entity.ErrInvalidInput
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	return uc.repo.Create(ctx, &entity.Unit{
		ID:       id,
		TenantID: input.TenantID,
		Block:    block,
		Number:   number,
	})
}

// ListUnits handles listing units scoped to a tenant.
type ListUnits struct {
	repo UnitRepository
}

// NewListUnits constructs a ListUnits use case.
func NewListUnits(repo UnitRepository) *ListUnits {
	return &ListUnits{repo: repo}
}

// Execute returns all units belonging to the given tenant.
func (uc *ListUnits) Execute(ctx context.Context, tenantID uuid.UUID) ([]entity.Unit, error) {
	if tenantID == uuid.Nil {
		return nil, entity.ErrInvalidInput
	}
	return uc.repo.ListByTenant(ctx, tenantID)
}
