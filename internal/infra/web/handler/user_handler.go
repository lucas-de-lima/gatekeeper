package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/web/middleware"
	"github.com/lucas-de-lima/gatekeeper/internal/usecase"
)

const maxUserBodyBytes = 16 << 10 // 16 KiB

// UserCreatorExecutor defines the user creation use-case interface consumed by UserHandler.
type UserCreatorExecutor interface {
	Execute(ctx context.Context, input usecase.CreateUserInput) (*usecase.CreateUserOutput, error)
}

// UserLister defines the user listing interface consumed by UserHandler.
type UserLister interface {
	ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]entity.User, error)
}

// UserHandler handles backoffice user management HTTP endpoints.
type UserHandler struct {
	creator UserCreatorExecutor
	lister  UserLister
	log     *slog.Logger
}

// NewUserHandler constructs a UserHandler.
func NewUserHandler(creator UserCreatorExecutor, lister UserLister, log *slog.Logger) *UserHandler {
	return &UserHandler{
		creator: creator,
		lister:  lister,
		log:     log,
	}
}

type createUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

// Create handles POST /api/v1/users.
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(middleware.TenantIDFromContext(r.Context()))
	if err != nil || tenantID == uuid.Nil {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUserBodyBytes)
	defer func() {
		_ = r.Body.Close()
	}()

	var req createUserRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	out, err := h.creator.Execute(r.Context(), usecase.CreateUserInput{
		TenantID: tenantID,
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
		Role:     req.Role,
	})
	if err != nil {
		switch {
		case errors.Is(err, entity.ErrInvalidInput):
			writeJSONError(w, http.StatusBadRequest, "invalid user input")
		case errors.Is(err, entity.ErrConflict):
			writeJSONError(w, http.StatusConflict, "user already exists")
		default:
			if h.log != nil {
				h.log.ErrorContext(r.Context(), "create user failed", "error", err)
			}
			writeJSONError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(out)
}

// List handles GET /api/v1/users.
func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(middleware.TenantIDFromContext(r.Context()))
	if err != nil || tenantID == uuid.Nil {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	users, err := h.lister.ListByTenant(r.Context(), tenantID)
	if err != nil {
		if h.log != nil {
			h.log.ErrorContext(r.Context(), "list users failed", "error", err)
		}
		writeJSONError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(users)
}
