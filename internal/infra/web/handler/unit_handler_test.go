package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/logger"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/web/handler"
	"github.com/lucas-de-lima/gatekeeper/internal/usecase"
)

type fakeUnitCreator struct {
	fn func(ctx context.Context, input usecase.CreateUnitInput) (*entity.Unit, error)
}

func (f *fakeUnitCreator) Execute(ctx context.Context, input usecase.CreateUnitInput) (*entity.Unit, error) {
	return f.fn(ctx, input)
}

type fakeUnitLister struct {
	fn func(ctx context.Context, tenantID uuid.UUID) ([]entity.Unit, error)
}

func (f *fakeUnitLister) Execute(ctx context.Context, tenantID uuid.UUID) ([]entity.Unit, error) {
	return f.fn(ctx, tenantID)
}

func withTenantContext(r *http.Request, tenantID string) *http.Request {
	return r.WithContext(logger.WithTenantID(r.Context(), tenantID))
}

func TestUnitHandler_Create_SuccessAndConflict(t *testing.T) {
	tenantID := uuid.Must(uuid.NewV7())
	unitID := uuid.Must(uuid.NewV7())

	h := handler.NewUnitHandler(
		&fakeUnitCreator{fn: func(_ context.Context, in usecase.CreateUnitInput) (*entity.Unit, error) {
			if in.TenantID != tenantID || in.Block != "A" || in.Number != "101" {
				return nil, entity.ErrInvalidInput
			}
			return &entity.Unit{ID: unitID, TenantID: tenantID, Block: "A", Number: "101"}, nil
		}},
		&fakeUnitLister{fn: func(_ context.Context, _ uuid.UUID) ([]entity.Unit, error) { return nil, nil }},
		nil,
	)

	body, _ := json.Marshal(map[string]string{"block": "A", "number": "101"})
	req := withTenantContext(httptest.NewRequest(http.MethodPost, "/api/v1/units", bytes.NewReader(body)), tenantID.String())
	rec := httptest.NewRecorder()
	h.Create(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	hConflict := handler.NewUnitHandler(
		&fakeUnitCreator{fn: func(_ context.Context, _ usecase.CreateUnitInput) (*entity.Unit, error) {
			return nil, entity.ErrConflict
		}},
		&fakeUnitLister{fn: func(_ context.Context, _ uuid.UUID) ([]entity.Unit, error) { return nil, nil }},
		nil,
	)
	req2 := withTenantContext(httptest.NewRequest(http.MethodPost, "/api/v1/units", bytes.NewReader(body)), tenantID.String())
	rec2 := httptest.NewRecorder()
	hConflict.Create(rec2, req2)

	if rec2.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d: %s", rec2.Code, rec2.Body.String())
	}
}

func TestUnitHandler_List_Success(t *testing.T) {
	tenantID := uuid.Must(uuid.NewV7())
	h := handler.NewUnitHandler(
		&fakeUnitCreator{fn: func(_ context.Context, _ usecase.CreateUnitInput) (*entity.Unit, error) { return nil, nil }},
		&fakeUnitLister{fn: func(_ context.Context, tid uuid.UUID) ([]entity.Unit, error) {
			if tid != tenantID {
				t.Fatalf("unexpected tenantID: %s", tid)
			}
			return []entity.Unit{{ID: uuid.Must(uuid.NewV7()), TenantID: tid, Block: "B", Number: "202"}}, nil
		}},
		nil,
	)

	req := withTenantContext(httptest.NewRequest(http.MethodGet, "/api/v1/units", nil), tenantID.String())
	rec := httptest.NewRecorder()
	h.List(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}
