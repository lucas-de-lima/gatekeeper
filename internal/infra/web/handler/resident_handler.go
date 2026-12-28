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

const maxResidentBodyBytes = 16 << 10 // 16 KiB

// ResidentCreatorExecutor defines the resident creation use-case interface consumed by ResidentHandler.
type ResidentCreatorExecutor interface {
	Execute(ctx context.Context, input usecase.CreateResidentInput) (*entity.Resident, error)
}

// ResidentListerExecutor defines the resident listing use-case interface consumed by ResidentHandler.
type ResidentListerExecutor interface {
	Execute(ctx context.Context, tenantID uuid.UUID, filter usecase.ResidentListFilter) ([]entity.Resident, error)
}

// ResidentHandler handles resident management HTTP endpoints.
type ResidentHandler struct {
	creator ResidentCreatorExecutor
	lister  ResidentListerExecutor
	log     *slog.Logger
}

// NewResidentHandler constructs a ResidentHandler.
func NewResidentHandler(creator ResidentCreatorExecutor, lister ResidentListerExecutor, log *slog.Logger) *ResidentHandler {
	return &ResidentHandler{
		creator: creator,
		lister:  lister,
		log:     log,
	}
}

type createResidentRequest struct {
	UnitID string `json:"unit_id"`
	Name   string `json:"name"`
	CPF    string `json:"cpf"`
	Phone  string `json:"phone"`
}

type residentResponse struct {
	ID        uuid.UUID `json:"id"`
	TenantID  uuid.UUID `json:"tenant_id"`
	UnitID    uuid.UUID `json:"unit_id"`
	Name      string    `json:"name"`
	CPF       string    `json:"cpf"`
	Phone     string    `json:"phone"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func toResidentResponse(res entity.Resident) residentResponse {
	return residentResponse{
		ID:        res.ID,
		TenantID:  res.TenantID,
		UnitID:    res.UnitID,
		Name:      res.Name,
		CPF:       res.CPF,
		Phone:     res.Phone,
		CreatedAt: res.CreatedAt,
		UpdatedAt: res.UpdatedAt,
	}
}

// Create handles POST /api/v1/residents.
func (h *ResidentHandler) Create(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(middleware.TenantIDFromContext(r.Context()))
	if err != nil || tenantID == uuid.Nil {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxResidentBodyBytes)
	defer func() {
		_ = r.Body.Close()
	}()

	var req createResidentRequest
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

	out, err := h.creator.Execute(r.Context(), usecase.CreateResidentInput{
		TenantID: tenantID,
		UnitID:   unitID,
		Name:     req.Name,
		CPF:      req.CPF,
		Phone:    req.Phone,
	})
	if err != nil {
		switch {
		case errors.Is(err, entity.ErrInvalidInput):
			writeJSONError(w, http.StatusBadRequest, "invalid resident input")
		case errors.Is(err, entity.ErrNotFound):
			writeJSONError(w, http.StatusNotFound, "unit not found")
		case errors.Is(err, entity.ErrConflict):
			writeJSONError(w, http.StatusConflict, "resident already exists")
		default:
			if h.log != nil {
				h.log.ErrorContext(r.Context(), "create resident failed", "error", err)
			}
			writeJSONError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(toResidentResponse(*out))
}

// List handles GET /api/v1/residents with optional query params unit_id and q.
func (h *ResidentHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(middleware.TenantIDFromContext(r.Context()))
	if err != nil || tenantID == uuid.Nil {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var filter usecase.ResidentListFilter
	if rawUnitID := r.URL.Query().Get("unit_id"); rawUnitID != "" {
		uid, err := uuid.Parse(rawUnitID)
		if err != nil || uid == uuid.Nil {
			writeJSONError(w, http.StatusBadRequest, "invalid unit_id")
			return
		}
		filter.UnitID = &uid
	}
	filter.Query = r.URL.Query().Get("q")

	residents, err := h.lister.Execute(r.Context(), tenantID, filter)
	if err != nil {
		if h.log != nil {
			h.log.ErrorContext(r.Context(), "list residents failed", "error", err)
		}
		writeJSONError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	resp := make([]residentResponse, 0, len(residents))
	for _, res := range residents {
		resp = append(resp, toResidentResponse(res))
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
