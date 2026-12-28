package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/logger"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/web/handler"
	"github.com/lucas-de-lima/gatekeeper/internal/usecase"
)

type fakeCreateUserExecutor struct {
	gotInput usecase.CreateUserInput
	out      *usecase.CreateUserOutput
	err      error
}

func (f *fakeCreateUserExecutor) Execute(_ context.Context, input usecase.CreateUserInput) (*usecase.CreateUserOutput, error) {
	f.gotInput = input
	if f.err != nil {
		return nil, f.err
	}
	return f.out, nil
}

type fakeUserLister struct {
	gotTenantID uuid.UUID
	users       []entity.User
	err         error
}

func (f *fakeUserLister) ListByTenant(_ context.Context, tenantID uuid.UUID) ([]entity.User, error) {
	f.gotTenantID = tenantID
	if f.err != nil {
		return nil, f.err
	}
	return f.users, nil
}

func TestUserHandler_Create_Success(t *testing.T) {
	tenantID := uuid.New()
	userID := uuid.New()
	now := time.Date(2026, 12, 28, 3, 0, 0, 0, time.UTC)

	creator := &fakeCreateUserExecutor{
		out: &usecase.CreateUserOutput{
			ID:        userID,
			TenantID:  tenantID,
			Name:      "Maria Silva",
			Email:     "maria@example.com",
			Role:      "GATEKEEPER",
			Active:    true,
			CreatedAt: now,
			UpdatedAt: now,
		},
	}
	h := handler.NewUserHandler(creator, &fakeUserLister{}, nil)

	body := `{"name":"Maria Silva","email":"maria@example.com","password":"strongpassword","role":"GATEKEEPER"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewBufferString(body))
	req = req.WithContext(logger.WithTenantID(req.Context(), tenantID.String()))
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", rec.Code, rec.Body.String())
	}
	if creator.gotInput.TenantID != tenantID {
		t.Fatalf("expected tenant_id from context %s, got %s", tenantID, creator.gotInput.TenantID)
	}
	var got usecase.CreateUserOutput
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if got.ID != userID {
		t.Fatalf("expected user id %s, got %s", userID, got.ID)
	}
}

func TestUserHandler_Create_RejectsUnknownFields(t *testing.T) {
	tenantID := uuid.New()
	h := handler.NewUserHandler(&fakeCreateUserExecutor{}, &fakeUserLister{}, nil)

	// Attempting to pass tenant_id in body must be rejected by DisallowUnknownFields.
	body := `{"tenant_id":"` + uuid.NewString() + `","name":"Maria","email":"m@x.com","password":"password123","role":"ADMIN"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewBufferString(body))
	req = req.WithContext(logger.WithTenantID(req.Context(), tenantID.String()))
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request, got %d", rec.Code)
	}
}

func TestUserHandler_Create_ConflictAndValidation(t *testing.T) {
	tenantID := uuid.New()
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"validation error", entity.ErrInvalidInput, http.StatusBadRequest},
		{"conflict", entity.ErrConflict, http.StatusConflict},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := handler.NewUserHandler(&fakeCreateUserExecutor{err: tc.err}, &fakeUserLister{}, nil)
			body := `{"name":"Maria","email":"m@x.com","password":"password123","role":"ADMIN"}`
			req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewBufferString(body))
			req = req.WithContext(logger.WithTenantID(req.Context(), tenantID.String()))
			rec := httptest.NewRecorder()

			h.Create(rec, req)

			if rec.Code != tc.want {
				t.Fatalf("expected %d, got %d", tc.want, rec.Code)
			}
		})
	}
}

func TestUserHandler_List_Success(t *testing.T) {
	tenantID := uuid.New()
	lister := &fakeUserLister{
		users: []entity.User{
			{ID: uuid.New(), TenantID: tenantID, Name: "Alice", Email: "alice@example.com", Role: "ADMIN", Active: true},
		},
	}
	h := handler.NewUserHandler(&fakeCreateUserExecutor{}, lister, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	req = req.WithContext(logger.WithTenantID(req.Context(), tenantID.String()))
	rec := httptest.NewRecorder()

	h.List(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rec.Code)
	}
	if lister.gotTenantID != tenantID {
		t.Fatalf("expected tenant %s, got %s", tenantID, lister.gotTenantID)
	}
	var got []entity.User
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(got) != 1 || got[0].Email != "alice@example.com" {
		t.Fatalf("unexpected users response: %+v", got)
	}
}
