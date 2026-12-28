package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/web/middleware"
	"github.com/lucas-de-lima/gatekeeper/internal/usecase"
)

const maxOrderBodyBytes = 16 << 10 // 16 KiB

// OrderRegisterExecutor defines the order registration use-case interface consumed by OrderHandler.
type OrderRegisterExecutor interface {
	Execute(ctx context.Context, input usecase.RegisterOrderInput) (*entity.Order, error)
}

// OrderListerExecutor defines the order listing use-case interface consumed by OrderHandler.
type OrderListerExecutor interface {
	Execute(ctx context.Context, tenantID uuid.UUID, filter usecase.OrderListFilter) ([]entity.Order, error)
}

// OrderDeliverExecutor defines the order delivery use-case interface consumed by OrderHandler.
type OrderDeliverExecutor interface {
	Execute(ctx context.Context, input usecase.DeliverOrderInput) (*entity.Order, error)
}

// OrderHandler handles order management HTTP endpoints.
type OrderHandler struct {
	register OrderRegisterExecutor
	lister   OrderListerExecutor
	deliver  OrderDeliverExecutor
	log      *slog.Logger
}

// NewOrderHandler constructs an OrderHandler.
func NewOrderHandler(register OrderRegisterExecutor, lister OrderListerExecutor, deliver OrderDeliverExecutor, log *slog.Logger) *OrderHandler {
	return &OrderHandler{
		register: register,
		lister:   lister,
		deliver:  deliver,
		log:      log,
	}
}

type registerOrderRequest struct {
	UnitID       string  `json:"unit_id"`
	ResidentID   *string `json:"resident_id"`
	Origin       string  `json:"origin"`
	TrackingCode string  `json:"tracking_code"`
}

type deliverOrderRequest struct {
	ReceiverName string `json:"receiver_name"`
	ReceiverDoc  string `json:"receiver_doc"`
}

type orderResponse struct {
	ID           uuid.UUID  `json:"id"`
	TenantID     uuid.UUID  `json:"tenant_id"`
	UnitID       uuid.UUID  `json:"unit_id"`
	ResidentID   *uuid.UUID `json:"resident_id,omitempty"`
	ReceivedBy   uuid.UUID  `json:"received_by"`
	Origin       string     `json:"origin"`
	TrackingCode string     `json:"tracking_code,omitempty"`
	Status       string     `json:"status"`
	ReceiverName string     `json:"receiver_name,omitempty"`
	ReceiverDoc  string     `json:"receiver_doc,omitempty"`
	DeliveredAt  *time.Time `json:"delivered_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func toOrderResponse(o entity.Order) orderResponse {
	return orderResponse{
		ID:           o.ID,
		TenantID:     o.TenantID,
		UnitID:       o.UnitID,
		ResidentID:   o.ResidentID,
		ReceivedBy:   o.ReceivedBy,
		Origin:       o.Origin,
		TrackingCode: o.TrackingCode,
		Status:       o.Status,
		ReceiverName: o.ReceiverName,
		ReceiverDoc:  o.ReceiverDoc,
		DeliveredAt:  o.DeliveredAt,
		CreatedAt:    o.CreatedAt,
		UpdatedAt:    o.UpdatedAt,
	}
}

// Create handles POST /api/v1/orders.
func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(middleware.TenantIDFromContext(r.Context()))
	if err != nil || tenantID == uuid.Nil {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	userID, err := uuid.Parse(middleware.UserIDFromContext(r.Context()))
	if err != nil || userID == uuid.Nil {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxOrderBodyBytes)
	defer func() {
		_ = r.Body.Close()
	}()

	var req registerOrderRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	unitID, err := uuid.Parse(req.UnitID)
	if err != nil || unitID == uuid.Nil {
		writeJSONError(w, http.StatusBadRequest, "invalid unit_id")
		return
	}

	var residentID *uuid.UUID
	if req.ResidentID != nil && *req.ResidentID != "" {
		rid, err := uuid.Parse(*req.ResidentID)
		if err != nil || rid == uuid.Nil {
			writeJSONError(w, http.StatusBadRequest, "invalid resident_id")
			return
		}
		residentID = &rid
	}

	out, err := h.register.Execute(r.Context(), usecase.RegisterOrderInput{
		TenantID:     tenantID,
		UnitID:       unitID,
		ResidentID:   residentID,
		ReceivedBy:   userID,
		Origin:       req.Origin,
		TrackingCode: req.TrackingCode,
	})
	if err != nil {
		switch {
		case errors.Is(err, entity.ErrInvalidInput):
			writeJSONError(w, http.StatusBadRequest, "invalid order input")
		case errors.Is(err, entity.ErrNotFound):
			writeJSONError(w, http.StatusNotFound, "unit or resident not found")
		default:
			if h.log != nil {
				h.log.ErrorContext(r.Context(), "register order failed", "error", err)
			}
			writeJSONError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(toOrderResponse(*out))
}

// List handles GET /api/v1/orders with optional query params: status, unit_id, start_date, end_date.
func (h *OrderHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(middleware.TenantIDFromContext(r.Context()))
	if err != nil || tenantID == uuid.Nil {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	q := r.URL.Query()
	filter := usecase.OrderListFilter{
		Status: q.Get("status"),
	}
	if rawUnitID := q.Get("unit_id"); rawUnitID != "" {
		uid, err := uuid.Parse(rawUnitID)
		if err != nil || uid == uuid.Nil {
			writeJSONError(w, http.StatusBadRequest, "invalid unit_id")
			return
		}
		filter.UnitID = &uid
	}
	if rawStart := q.Get("start_date"); rawStart != "" {
		t, err := time.Parse(time.RFC3339, rawStart)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid start_date")
			return
		}
		filter.StartDate = &t
	}
	if rawEnd := q.Get("end_date"); rawEnd != "" {
		t, err := time.Parse(time.RFC3339, rawEnd)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid end_date")
			return
		}
		filter.EndDate = &t
	}

	orders, err := h.lister.Execute(r.Context(), tenantID, filter)
	if err != nil {
		if h.log != nil {
			h.log.ErrorContext(r.Context(), "list orders failed", "error", err)
		}
		writeJSONError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	resp := make([]orderResponse, 0, len(orders))
	for _, o := range orders {
		resp = append(resp, toOrderResponse(o))
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}

// Deliver handles POST /api/v1/orders/{id}/deliver.
func (h *OrderHandler) Deliver(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(middleware.TenantIDFromContext(r.Context()))
	if err != nil || tenantID == uuid.Nil {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil || orderID == uuid.Nil {
		writeJSONError(w, http.StatusBadRequest, "invalid order id")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxOrderBodyBytes)
	defer func() {
		_ = r.Body.Close()
	}()

	var req deliverOrderRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	out, err := h.deliver.Execute(r.Context(), usecase.DeliverOrderInput{
		TenantID:     tenantID,
		OrderID:      orderID,
		ReceiverName: req.ReceiverName,
		ReceiverDoc:  req.ReceiverDoc,
	})
	if err != nil {
		switch {
		case errors.Is(err, entity.ErrInvalidInput):
			writeJSONError(w, http.StatusBadRequest, "invalid delivery input")
		case errors.Is(err, entity.ErrNotFound):
			writeJSONError(w, http.StatusNotFound, "order not found")
		case errors.Is(err, entity.ErrConflict):
			writeJSONError(w, http.StatusConflict, "order is not pending")
		default:
			if h.log != nil {
				h.log.ErrorContext(r.Context(), "deliver order failed", "error", err)
			}
			writeJSONError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(toOrderResponse(*out))
}
