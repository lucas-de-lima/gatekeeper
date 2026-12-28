package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
	"github.com/lucas-de-lima/gatekeeper/internal/usecase"
)

type fakeUnitRepo struct {
	createFn func(ctx context.Context, unit *entity.Unit) (*entity.Unit, error)
	listFn   func(ctx context.Context, tenantID uuid.UUID) ([]entity.Unit, error)
}

func (f *fakeUnitRepo) Create(ctx context.Context, unit *entity.Unit) (*entity.Unit, error) {
	if f.createFn != nil {
		return f.createFn(ctx, unit)
	}
	return unit, nil
}

func (f *fakeUnitRepo) ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]entity.Unit, error) {
	if f.listFn != nil {
		return f.listFn(ctx, tenantID)
	}
	return nil, nil
}

func TestCreateUnit_Success(t *testing.T) {
	tenantID := uuid.Must(uuid.NewV7())
	var captured *entity.Unit
	repo := &fakeUnitRepo{
		createFn: func(_ context.Context, unit *entity.Unit) (*entity.Unit, error) {
			captured = unit
			return unit, nil
		},
	}

	uc := usecase.NewCreateUnit(repo)
	out, err := uc.Execute(context.Background(), usecase.CreateUnitInput{
		TenantID: tenantID,
		Block:    " A ",
		Number:   " 101 ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.ID == uuid.Nil || out.ID.Version() != 7 {
		t.Fatalf("expected UUID v7, got %v (version %d)", out.ID, out.ID.Version())
	}
	if captured.TenantID != tenantID || captured.Block != "A" || captured.Number != "101" {
		t.Fatalf("unexpected captured unit: %+v", captured)
	}
}

func TestCreateUnit_InvalidInput(t *testing.T) {
	tenantID := uuid.Must(uuid.NewV7())
	uc := usecase.NewCreateUnit(&fakeUnitRepo{})

	tests := []struct {
		name  string
		input usecase.CreateUnitInput
	}{
		{"nil tenant", usecase.CreateUnitInput{Block: "A", Number: "101"}},
		{"empty block", usecase.CreateUnitInput{TenantID: tenantID, Block: "  ", Number: "101"}},
		{"empty number", usecase.CreateUnitInput{TenantID: tenantID, Block: "A", Number: ""}},
		{"block too long", usecase.CreateUnitInput{TenantID: tenantID, Block: "123456789012345678901234567890123", Number: "101"}},
		{"number too long", usecase.CreateUnitInput{TenantID: tenantID, Block: "A", Number: "123456789012345678901234567890123"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := uc.Execute(context.Background(), tc.input); !errors.Is(err, entity.ErrInvalidInput) {
				t.Fatalf("expected ErrInvalidInput, got %v", err)
			}
		})
	}
}

func TestCreateUnit_Conflict(t *testing.T) {
	tenantID := uuid.Must(uuid.NewV7())
	repo := &fakeUnitRepo{
		createFn: func(_ context.Context, _ *entity.Unit) (*entity.Unit, error) {
			return nil, entity.ErrConflict
		},
	}

	uc := usecase.NewCreateUnit(repo)
	if _, err := uc.Execute(context.Background(), usecase.CreateUnitInput{
		TenantID: tenantID,
		Block:    "A",
		Number:   "101",
	}); !errors.Is(err, entity.ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
}

func TestListUnits_SuccessAndInvalidTenant(t *testing.T) {
	tenantID := uuid.Must(uuid.NewV7())
	expected := []entity.Unit{{ID: uuid.Must(uuid.NewV7()), TenantID: tenantID, Block: "A", Number: "101"}}
	repo := &fakeUnitRepo{
		listFn: func(_ context.Context, tid uuid.UUID) ([]entity.Unit, error) {
			if tid != tenantID {
				t.Fatalf("expected tenant %s, got %s", tenantID, tid)
			}
			return expected, nil
		},
	}

	uc := usecase.NewListUnits(repo)
	if _, err := uc.Execute(context.Background(), uuid.Nil); !errors.Is(err, entity.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for nil tenant, got %v", err)
	}

	got, err := uc.Execute(context.Background(), tenantID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0].Number != "101" {
		t.Fatalf("unexpected units: %+v", got)
	}
}
