package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/web/middleware"
	"github.com/lucas-de-lima/gatekeeper/internal/usecase"
)

const maxUnitBodyBytes = 16 << 10 // 16 KiB

// UnitCreatorExecutor defines the unit creation use-case interface consumed by UnitHandler.
type UnitCreatorExecutor interface {
	Execute(ctx context.Context, input usecase.CreateUnitInput) (*entity.Unit, error)
}

// UnitListerExecutor defines the unit listing use-case interface consumed by UnitHandler.
type UnitListerExecutor interface {
	Execute(ctx context.Context, tenantID uuid.UUID) ([]entity.Unit, error)
}

// UnitHandler handles unit management HTTP endpoints.
type UnitHandler struct {
	creator UnitCreatorExecutor
	lister  UnitListerExecutor
	log     *slog.Logger
}

// NewUnitHandler constructs a UnitHandler.
func NewUnitHandler(creator UnitCreatorExecutor, lister UnitListerExecutor, log *slog.Logger) *UnitHandler {
	return &UnitHandler{
		creator: creator,
		lister:  lister,
		log:     log,
	}
}

type createUnitRequest struct {
	Block  string `json:"block"`
	Number string `json:"number"`
}

type unitResponse struct {
	ID        uuid.UUID `json:"id"`
	TenantID  uuid.UUID `json:"tenant_id"`
	Block     string    `json:"block"`
	Number    string    `json:"number"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func toUnitResponse(u entity.Unit) unitResponse {
	return unitResponse{
		ID:        u.ID,
		TenantID:  u.TenantID,
		Block:     u.Block,
		Number:    u.Number,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

// Create handles POST /api/v1/units.
func (h *UnitHandler) Create(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(middleware.TenantIDFromContext(r.Context()))
	if err != nil || tenantID == uuid.Nil {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUnitBodyBytes)
	defer func() {
		_ = r.Body.Close()
	}()

	var req createUnitRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	out, err := h.creator.Execute(r.Context(), usecase.CreateUnitInput{
		TenantID: tenantID,
		Block:    req.Block,
		Number:   req.Number,
	})
	if err != nil {
		switch {
		case errors.Is(err, entity.ErrInvalidInput):
			writeJSONError(w, http.StatusBadRequest, "invalid unit input")
		case errors.Is(err, entity.ErrConflict):
			writeJSONError(w, http.StatusConflict, "unit already exists")
		default:
			if h.log != nil {
				h.log.ErrorContext(r.Context(), "create unit failed", "error", err)
			}
			writeJSONError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(toUnitResponse(*out))
}

// List handles GET /api/v1/units.
func (h *UnitHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(middleware.TenantIDFromContext(r.Context()))
	if err != nil || tenantID == uuid.Nil {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	units, err := h.lister.Execute(r.Context(), tenantID)
	if err != nil {
		if h.log != nil {
			h.log.ErrorContext(r.Context(), "list units failed", "error", err)
		}
		writeJSONError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	resp := make([]unitResponse, 0, len(units))
	for _, u := range units {
		resp = append(resp, toUnitResponse(u))
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
