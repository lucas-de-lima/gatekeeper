package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/web/handler"
	"github.com/lucas-de-lima/gatekeeper/internal/usecase"
)

type fakeAuthExecutor struct {
	out *usecase.AuthenticateUserOutput
	err error
}

func (f *fakeAuthExecutor) Execute(_ context.Context, _ usecase.AuthenticateUserInput) (*usecase.AuthenticateUserOutput, error) {
	return f.out, f.err
}

func TestAuthHandler_LoginSuccess(t *testing.T) {
	uid := uuid.New()
	tid := uuid.New()
	h := handler.NewAuthHandler(&fakeAuthExecutor{
		out: &usecase.AuthenticateUserOutput{
			AccessToken: "jwt.token.here",
			TokenType:   "Bearer",
			ExpiresIn:   86400,
			User: usecase.UserSummary{
				ID:       uid,
				TenantID: tid,
				Name:     "Alice",
				Email:    "alice@example.com",
				Role:     "admin",
			},
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/login", strings.NewReader(`{"email":"alice@example.com","password":"secret"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.Login(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Errorf("expected application/json Content-Type, got %q", ct)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("expected Cache-Control: no-store, got %q", cc)
	}
	if pragma := rec.Header().Get("Pragma"); pragma != "no-cache" {
		t.Errorf("expected Pragma: no-cache, got %q", pragma)
	}
	body := rec.Body.String()
	if strings.Contains(body, "password_hash") {
		t.Errorf("response must not contain password_hash: %s", body)
	}

	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json response: %v", err)
	}
	if resp["access_token"] != "jwt.token.here" {
		t.Errorf("unexpected access_token: %v", resp["access_token"])
	}
	if resp["token_type"] != "Bearer" {
		t.Errorf("unexpected token_type: %v", resp["token_type"])
	}
}

func TestAuthHandler_MalformedJSON(t *testing.T) {
	h := handler.NewAuthHandler(&fakeAuthExecutor{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/login", strings.NewReader(`{invalid`))
	rec := httptest.NewRecorder()

	h.Login(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestAuthHandler_InvalidInput(t *testing.T) {
	h := handler.NewAuthHandler(&fakeAuthExecutor{err: entity.ErrInvalidInput}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/login", bytes.NewBufferString(`{"email":"","password":""}`))
	rec := httptest.NewRecorder()

	h.Login(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestAuthHandler_UnauthorizedGenericMessage(t *testing.T) {
	h := handler.NewAuthHandler(&fakeAuthExecutor{err: entity.ErrUnauthorized}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/login", bytes.NewBufferString(`{"email":"alice@example.com","password":"wrong"}`))
	rec := httptest.NewRecorder()

	h.Login(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if resp["error"] != "invalid email or password" {
		t.Errorf("expected generic error message, got %q", resp["error"])
	}
}

func TestAuthHandler_InternalError(t *testing.T) {
	h := handler.NewAuthHandler(&fakeAuthExecutor{err: errors.New("db down")}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/login", bytes.NewBufferString(`{"email":"alice@example.com","password":"secret"}`))
	rec := httptest.NewRecorder()

	h.Login(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

func TestAuthHandler_BodyTooLarge(t *testing.T) {
	h := handler.NewAuthHandler(&fakeAuthExecutor{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	oversized := `{"email":"a@b.com","password":"` + strings.Repeat("x", 16<<10) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/login", strings.NewReader(oversized))
	rec := httptest.NewRecorder()

	h.Login(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for body exceeding 16 KiB, got %d", rec.Code)
	}
}
