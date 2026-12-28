package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/service"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/web/handler"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/web/middleware"
	"github.com/lucas-de-lima/gatekeeper/internal/usecase"
)

type stubOrderRegister struct {
	fn func(ctx context.Context, input usecase.RegisterOrderInput) (*entity.Order, error)
}

func (s stubOrderRegister) Execute(ctx context.Context, input usecase.RegisterOrderInput) (*entity.Order, error) {
	return s.fn(ctx, input)
}

type stubOrderLister struct {
	fn func(ctx context.Context, tenantID uuid.UUID, filter usecase.OrderListFilter) ([]entity.Order, error)
}

func (s stubOrderLister) Execute(ctx context.Context, tenantID uuid.UUID, filter usecase.OrderListFilter) ([]entity.Order, error) {
	return s.fn(ctx, tenantID, filter)
}

type stubOrderDeliver struct {
	fn func(ctx context.Context, input usecase.DeliverOrderInput) (*entity.Order, error)
}

func (s stubOrderDeliver) Execute(ctx context.Context, input usecase.DeliverOrderInput) (*entity.Order, error) {
	return s.fn(ctx, input)
}

type staticOrderTokenParser struct {
	claims *service.JWTClaims
}

func (p staticOrderTokenParser) Parse(_ string) (*service.JWTClaims, error) {
	return p.claims, nil
}

func TestOrderHandler_Create_Returns201(t *testing.T) {
	tenantID := uuid.New()
	userID := uuid.New()
	unitID := uuid.New()
	orderID := uuid.New()

	h := handler.NewOrderHandler(
		stubOrderRegister{fn: func(_ context.Context, input usecase.RegisterOrderInput) (*entity.Order, error) {
			return &entity.Order{
				ID:         orderID,
				TenantID:   input.TenantID,
				UnitID:     input.UnitID,
				ReceivedBy: input.ReceivedBy,
				Origin:     input.Origin,
				Status:     entity.OrderStatusPending,
				CreatedAt:  time.Now().UTC(),
				UpdatedAt:  time.Now().UTC(),
			}, nil
		}},
		nil,
		nil,
		nil,
	)

	r := chi.NewRouter()
	r.Use(middleware.RequireAuth(staticOrderTokenParser{claims: &service.JWTClaims{
		UserID:   userID.String(),
		TenantID: tenantID.String(),
		Role:     "GATEKEEPER",
	}}))
	r.Post("/api/v1/orders", h.Create)

	body, _ := json.Marshal(map[string]string{
		"unit_id": unitID.String(),
		"origin":  "Mercado Livre",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/orders", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer test-token")
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestOrderHandler_List_Returns200(t *testing.T) {
	tenantID := uuid.New()
	h := handler.NewOrderHandler(
		nil,
		stubOrderLister{fn: func(_ context.Context, tid uuid.UUID, filter usecase.OrderListFilter) ([]entity.Order, error) {
			return []entity.Order{{ID: uuid.New(), TenantID: tid, Status: entity.OrderStatusPending, Origin: "Amazon"}}, nil
		}},
		nil,
		nil,
	)

	r := chi.NewRouter()
	r.Use(middleware.RequireAuth(staticOrderTokenParser{claims: &service.JWTClaims{
		UserID:   uuid.New().String(),
		TenantID: tenantID.String(),
		Role:     "GATEKEEPER",
	}}))
	r.Get("/api/v1/orders", h.List)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/orders?status=PENDING", nil)
	req.Header.Set("Authorization", "Bearer test-token")
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestOrderHandler_Deliver_StatusCodes(t *testing.T) {
	tenantID := uuid.New()
	orderID := uuid.New()

	cases := []struct {
		name     string
		err      error
		wantCode int
	}{
		{"success", nil, http.StatusOK},
		{"not found", entity.ErrNotFound, http.StatusNotFound},
		{"conflict", entity.ErrConflict, http.StatusConflict},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := handler.NewOrderHandler(
				nil,
				nil,
				stubOrderDeliver{fn: func(_ context.Context, input usecase.DeliverOrderInput) (*entity.Order, error) {
					if tc.err != nil {
						return nil, tc.err
					}
					now := time.Now().UTC()
					return &entity.Order{
						ID:           input.OrderID,
						TenantID:     input.TenantID,
						Status:       entity.OrderStatusDelivered,
						ReceiverName: input.ReceiverName,
						ReceiverDoc:  input.ReceiverDoc,
						DeliveredAt:  &now,
					}, nil
				}},
				nil,
			)

			r := chi.NewRouter()
			r.Use(middleware.RequireAuth(staticOrderTokenParser{claims: &service.JWTClaims{
				UserID:   uuid.New().String(),
				TenantID: tenantID.String(),
				Role:     "ADMIN",
			}}))
			r.Post("/api/v1/orders/{id}/deliver", h.Deliver)

			body, _ := json.Marshal(map[string]string{
				"receiver_name": "João",
				"receiver_doc":  "123456",
			})
			req := httptest.NewRequest(http.MethodPost, "/api/v1/orders/"+orderID.String()+"/deliver", bytes.NewReader(body))
			req.Header.Set("Authorization", "Bearer test-token")
			rec := httptest.NewRecorder()

			r.ServeHTTP(rec, req)
			if rec.Code != tc.wantCode {
				t.Fatalf("expected %d, got %d: %s", tc.wantCode, rec.Code, rec.Body.String())
			}
		})
	}
}
