// Package handler provides HTTP handlers for the Gatekeeper API.
package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/lucas-de-lima/gatekeeper/internal/entity"
	"github.com/lucas-de-lima/gatekeeper/internal/usecase"
)

const maxLoginBodyBytes = 16 << 10 // 16 KiB

// AuthExecutor defines the authentication use-case interface consumed by AuthHandler.
type AuthExecutor interface {
	Execute(ctx context.Context, input usecase.AuthenticateUserInput) (*usecase.AuthenticateUserOutput, error)
}

// AuthHandler handles authentication HTTP endpoints.
type AuthHandler struct {
	auth AuthExecutor
	log  *slog.Logger
}

// NewAuthHandler constructs an AuthHandler.
func NewAuthHandler(auth AuthExecutor, log *slog.Logger) *AuthHandler {
	return &AuthHandler{
		auth: auth,
		log:  log,
	}
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Login handles POST /api/v1/login.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxLoginBodyBytes)
	defer func() {
		_ = r.Body.Close()
	}()

	var req loginRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	out, err := h.auth.Execute(r.Context(), usecase.AuthenticateUserInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		switch {
		case errors.Is(err, entity.ErrInvalidInput):
			writeJSONError(w, http.StatusBadRequest, "email and password are required")
		case errors.Is(err, entity.ErrUnauthorized):
			writeJSONError(w, http.StatusUnauthorized, "invalid email or password")
		default:
			if h.log != nil {
				h.log.ErrorContext(r.Context(), "login failed", "error", err)
			}
			writeJSONError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(out)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
