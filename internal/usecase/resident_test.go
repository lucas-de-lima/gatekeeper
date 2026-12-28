package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
	"github.com/lucas-de-lima/gatekeeper/internal/usecase"
)

type fakeResidentRepo struct {
	createFn func(ctx context.Context, resident *entity.Resident) (*entity.Resident, error)
	listFn   func(ctx context.Context, tenantID uuid.UUID, filter usecase.ResidentListFilter) ([]entity.Resident, error)
}

func (f *fakeResidentRepo) Create(ctx context.Context, resident *entity.Resident) (*entity.Resident, error) {
	if f.createFn != nil {
		return f.createFn(ctx, resident)
	}
	return resident, nil
}

func (f *fakeResidentRepo) ListByTenant(ctx context.Context, tenantID uuid.UUID, filter usecase.ResidentListFilter) ([]entity.Resident, error) {
	if f.listFn != nil {
		return f.listFn(ctx, tenantID, filter)
	}
	return nil, nil
}

type fakeUnitLookup struct {
	getFn func(ctx context.Context, tenantID, unitID uuid.UUID) (*entity.Unit, error)
}

func (f *fakeUnitLookup) GetByID(ctx context.Context, tenantID, unitID uuid.UUID) (*entity.Unit, error) {
	if f.getFn != nil {
		return f.getFn(ctx, tenantID, unitID)
	}
	return &entity.Unit{ID: unitID, TenantID: tenantID}, nil
}

func TestCreateResident_Success(t *testing.T) {
	tenantID := uuid.Must(uuid.NewV7())
	unitID := uuid.Must(uuid.NewV7())
	var captured *entity.Resident
	repo := &fakeResidentRepo{
		createFn: func(_ context.Context, r *entity.Resident) (*entity.Resident, error) {
			captured = r
			return r, nil
		},
	}

	uc := usecase.NewCreateResident(repo, &fakeUnitLookup{})
	out, err := uc.Execute(context.Background(), usecase.CreateResidentInput{
		TenantID: tenantID,
		UnitID:   unitID,
		Name:     " Maria Silva ",
		CPF:      "123.456.789-01",
		Phone:    "(11) 99999-1234",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.ID == uuid.Nil || out.ID.Version() != 7 {
		t.Fatalf("expected UUID v7, got %v (version %d)", out.ID, out.ID.Version())
	}
	if captured.Name != "Maria Silva" || captured.TenantID != tenantID || captured.UnitID != unitID {
		t.Fatalf("unexpected captured resident: %+v", captured)
	}
}

func TestCreateResident_CrossTenantUnitNotFound(t *testing.T) {
	tenantID := uuid.Must(uuid.NewV7())
	unitID := uuid.Must(uuid.NewV7())
	lookup := &fakeUnitLookup{
		getFn: func(_ context.Context, _, _ uuid.UUID) (*entity.Unit, error) {
			return nil, entity.ErrNotFound
		},
	}

	uc := usecase.NewCreateResident(&fakeResidentRepo{}, lookup)
	_, err := uc.Execute(context.Background(), usecase.CreateResidentInput{
		TenantID: tenantID,
		UnitID:   unitID,
		Name:     "Maria Silva",
		CPF:      "12345678901",
		Phone:    "11999991234",
	})
	if !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestCreateResident_InvalidInput(t *testing.T) {
	tenantID := uuid.Must(uuid.NewV7())
	unitID := uuid.Must(uuid.NewV7())
	uc := usecase.NewCreateResident(&fakeResidentRepo{}, &fakeUnitLookup{})

	tests := []struct {
		name  string
		input usecase.CreateResidentInput
	}{
		{"nil tenant", usecase.CreateResidentInput{UnitID: unitID, Name: "Maria", CPF: "12345678901", Phone: "11999991234"}},
		{"nil unit", usecase.CreateResidentInput{TenantID: tenantID, Name: "Maria", CPF: "12345678901", Phone: "11999991234"}},
		{"empty name", usecase.CreateResidentInput{TenantID: tenantID, UnitID: unitID, Name: "  ", CPF: "12345678901", Phone: "11999991234"}},
		{"invalid cpf", usecase.CreateResidentInput{TenantID: tenantID, UnitID: unitID, Name: "Maria", CPF: "abc", Phone: "11999991234"}},
		{"invalid phone", usecase.CreateResidentInput{TenantID: tenantID, UnitID: unitID, Name: "Maria", CPF: "12345678901", Phone: "123"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := uc.Execute(context.Background(), tc.input); !errors.Is(err, entity.ErrInvalidInput) {
				t.Fatalf("expected ErrInvalidInput, got %v", err)
			}
		})
	}
}

func TestListResidents_Success(t *testing.T) {
	tenantID := uuid.Must(uuid.NewV7())
	unitID := uuid.Must(uuid.NewV7())
	expected := []entity.Resident{{ID: uuid.Must(uuid.NewV7()), TenantID: tenantID, UnitID: unitID, Name: "Maria"}}
	repo := &fakeResidentRepo{
		listFn: func(_ context.Context, tid uuid.UUID, filter usecase.ResidentListFilter) ([]entity.Resident, error) {
			if tid != tenantID || filter.UnitID == nil || *filter.UnitID != unitID || filter.Query != "mar" {
				t.Fatalf("unexpected filter args: tid=%v filter=%+v", tid, filter)
			}
			return expected, nil
		},
	}

	uc := usecase.NewListResidents(repo)
	got, err := uc.Execute(context.Background(), tenantID, usecase.ResidentListFilter{
		UnitID: &unitID,
		Query:  " mar ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0].Name != "Maria" {
		t.Fatalf("unexpected residents: %+v", got)
	}
}
