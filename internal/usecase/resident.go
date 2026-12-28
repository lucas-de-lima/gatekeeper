package usecase

import (
	"context"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
)

var (
	cpfPattern   = regexp.MustCompile(`^(\d{11}|\d{3}\.\d{3}\.\d{3}-\d{2})$`)
	phonePattern = regexp.MustCompile(`^\+?\d{10,15}$`)
)

// ResidentListFilter holds optional filters for listing residents.
type ResidentListFilter struct {
	UnitID *uuid.UUID
	Query  string
}

// ResidentRepository defines persistence operations for residents.
type ResidentRepository interface {
	Create(ctx context.Context, resident *entity.Resident) (*entity.Resident, error)
	ListByTenant(ctx context.Context, tenantID uuid.UUID, filter ResidentListFilter) ([]entity.Resident, error)
}

// UnitLookup checks unit existence within a tenant scope.
type UnitLookup interface {
	GetByID(ctx context.Context, tenantID, unitID uuid.UUID) (*entity.Unit, error)
}

// CreateResidentInput carries parameters for creating a resident.
type CreateResidentInput struct {
	TenantID uuid.UUID
	UnitID   uuid.UUID
	Name     string
	CPF      string
	Phone    string
}

// CreateResident handles resident creation scoped to a tenant and unit.
type CreateResident struct {
	repo       ResidentRepository
	unitLookup UnitLookup
}

// NewCreateResident constructs a CreateResident use case.
func NewCreateResident(repo ResidentRepository, unitLookup UnitLookup) *CreateResident {
	return &CreateResident{
		repo:       repo,
		unitLookup: unitLookup,
	}
}

// Execute validates input, verifies unit ownership for the tenant, generates a UUID v7, and persists the resident.
func (uc *CreateResident) Execute(ctx context.Context, input CreateResidentInput) (*entity.Resident, error) {
	name := strings.TrimSpace(input.Name)
	cpf := strings.TrimSpace(input.CPF)
	phone := strings.TrimSpace(input.Phone)
	normalizedPhone := stripPhonePunctuation(phone)

	if input.TenantID == uuid.Nil || input.UnitID == uuid.Nil || name == "" || len(name) > 255 {
		return nil, entity.ErrInvalidInput
	}
	if !cpfPattern.MatchString(cpf) {
		return nil, entity.ErrInvalidInput
	}
	if !phonePattern.MatchString(normalizedPhone) {
		return nil, entity.ErrInvalidInput
	}

	if _, err := uc.unitLookup.GetByID(ctx, input.TenantID, input.UnitID); err != nil {
		return nil, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	return uc.repo.Create(ctx, &entity.Resident{
		ID:       id,
		TenantID: input.TenantID,
		UnitID:   input.UnitID,
		Name:     name,
		CPF:      cpf,
		Phone:    phone,
	})
}

// ListResidents handles listing residents scoped to a tenant with optional filters.
type ListResidents struct {
	repo ResidentRepository
}

// NewListResidents constructs a ListResidents use case.
func NewListResidents(repo ResidentRepository) *ListResidents {
	return &ListResidents{repo: repo}
}

// Execute returns residents matching the tenant and optional filters.
func (uc *ListResidents) Execute(ctx context.Context, tenantID uuid.UUID, filter ResidentListFilter) ([]entity.Resident, error) {
	if tenantID == uuid.Nil {
		return nil, entity.ErrInvalidInput
	}
	filter.Query = strings.TrimSpace(filter.Query)
	return uc.repo.ListByTenant(ctx, tenantID, filter)
}

func stripPhonePunctuation(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == ' ' || r == '-' || r == '(' || r == ')' {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
