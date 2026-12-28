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
	"github.com/lucas-de-lima/gatekeeper/internal/infra/web/handler"
	"github.com/lucas-de-lima/gatekeeper/internal/usecase"
)

type fakeResidentCreator struct {
	fn func(ctx context.Context, input usecase.CreateResidentInput) (*entity.Resident, error)
}

func (f *fakeResidentCreator) Execute(ctx context.Context, input usecase.CreateResidentInput) (*entity.Resident, error) {
	return f.fn(ctx, input)
}

type fakeResidentLister struct {
	fn func(ctx context.Context, tenantID uuid.UUID, filter usecase.ResidentListFilter) ([]entity.Resident, error)
}

func (f *fakeResidentLister) Execute(ctx context.Context, tenantID uuid.UUID, filter usecase.ResidentListFilter) ([]entity.Resident, error) {
	return f.fn(ctx, tenantID, filter)
}

func TestResidentHandler_Create_SuccessAndNotFound(t *testing.T) {
	tenantID := uuid.Must(uuid.NewV7())
	unitID := uuid.Must(uuid.NewV7())
	residentID := uuid.Must(uuid.NewV7())

	h := handler.NewResidentHandler(
		&fakeResidentCreator{fn: func(_ context.Context, in usecase.CreateResidentInput) (*entity.Resident, error) {
			return &entity.Resident{
				ID:       residentID,
				TenantID: in.TenantID,
				UnitID:   in.UnitID,
				Name:     in.Name,
				CPF:      in.CPF,
				Phone:    in.Phone,
			}, nil
		}},
		&fakeResidentLister{fn: func(_ context.Context, _ uuid.UUID, _ usecase.ResidentListFilter) ([]entity.Resident, error) { return nil, nil }},
		nil,
	)

	body, _ := json.Marshal(map[string]string{
		"unit_id": unitID.String(),
		"name":    "Maria Silva",
		"cpf":     "123.456.789-01",
		"phone":   "11999991234",
	})
	req := withTenantContext(httptest.NewRequest(http.MethodPost, "/api/v1/residents", bytes.NewReader(body)), tenantID.String())
	rec := httptest.NewRecorder()
	h.Create(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	hNotFound := handler.NewResidentHandler(
		&fakeResidentCreator{fn: func(_ context.Context, _ usecase.CreateResidentInput) (*entity.Resident, error) {
			return nil, entity.ErrNotFound
		}},
		&fakeResidentLister{fn: func(_ context.Context, _ uuid.UUID, _ usecase.ResidentListFilter) ([]entity.Resident, error) { return nil, nil }},
		nil,
	)
	req2 := withTenantContext(httptest.NewRequest(http.MethodPost, "/api/v1/residents", bytes.NewReader(body)), tenantID.String())
	rec2 := httptest.NewRecorder()
	hNotFound.Create(rec2, req2)

	if rec2.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", rec2.Code, rec2.Body.String())
	}
}

func TestResidentHandler_List_WithFilters(t *testing.T) {
	tenantID := uuid.Must(uuid.NewV7())
	unitID := uuid.Must(uuid.NewV7())

	h := handler.NewResidentHandler(
		&fakeResidentCreator{fn: func(_ context.Context, _ usecase.CreateResidentInput) (*entity.Resident, error) { return nil, nil }},
		&fakeResidentLister{fn: func(_ context.Context, tid uuid.UUID, filter usecase.ResidentListFilter) ([]entity.Resident, error) {
			if tid != tenantID || filter.UnitID == nil || *filter.UnitID != unitID || filter.Query != "maria" {
				t.Fatalf("unexpected filter: tid=%s filter=%+v", tid, filter)
			}
			return []entity.Resident{{ID: uuid.Must(uuid.NewV7()), TenantID: tid, UnitID: unitID, Name: "Maria Silva"}}, nil
		}},
		nil,
	)

	req := withTenantContext(httptest.NewRequest(http.MethodGet, "/api/v1/residents?unit_id="+unitID.String()+"&q=maria", nil), tenantID.String())
	rec := httptest.NewRecorder()
	h.List(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}
