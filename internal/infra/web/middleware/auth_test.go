package middleware

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lucas-de-lima/gatekeeper/internal/infra/logger"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/service"
)

type stubTokenParser struct {
	claims *service.JWTClaims
	err    error
}

func (s *stubTokenParser) Parse(_ string) (*service.JWTClaims, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.claims, nil
}

func TestRequireAuth(t *testing.T) {
	validClaims := &service.JWTClaims{
		UserID:   "user-123",
		TenantID: "tenant-456",
		Role:     "admin",
	}

	tests := []struct {
		name       string
		authHeader string
		parser     TokenParser
		wantStatus int
		wantError  string
		wantNext   bool
	}{
		{
			name:       "valid bearer token",
			authHeader: "Bearer valid.jwt.token",
			parser:     &stubTokenParser{claims: validClaims},
			wantStatus: http.StatusOK,
			wantNext:   true,
		},
		{
			name:       "valid lowercase bearer scheme",
			authHeader: "bearer valid.jwt.token",
			parser:     &stubTokenParser{claims: validClaims},
			wantStatus: http.StatusOK,
			wantNext:   true,
		},
		{
			name:       "missing authorization header",
			authHeader: "",
			parser:     &stubTokenParser{claims: validClaims},
			wantStatus: http.StatusUnauthorized,
			wantError:  "unauthorized",
		},
		{
			name:       "wrong scheme",
			authHeader: "Basic dXNlcjpwYXNz",
			parser:     &stubTokenParser{claims: validClaims},
			wantStatus: http.StatusUnauthorized,
			wantError:  "unauthorized",
		},
		{
			name:       "empty token",
			authHeader: "Bearer   ",
			parser:     &stubTokenParser{claims: validClaims},
			wantStatus: http.StatusUnauthorized,
			wantError:  "unauthorized",
		},
		{
			name:       "invalid or expired token",
			authHeader: "Bearer bad.jwt.token",
			parser:     &stubTokenParser{err: errors.New("jwt: invalid token")},
			wantStatus: http.StatusUnauthorized,
			wantError:  "unauthorized",
		},
		{
			name:       "missing tenant_id claim",
			authHeader: "Bearer valid.jwt.token",
			parser: &stubTokenParser{claims: &service.JWTClaims{
				UserID: "user-123",
				Role:   "admin",
			}},
			wantStatus: http.StatusUnauthorized,
			wantError:  "unauthorized",
		},
		{
			name:       "missing user_id claim",
			authHeader: "Bearer valid.jwt.token",
			parser: &stubTokenParser{claims: &service.JWTClaims{
				TenantID: "tenant-456",
				Role:     "admin",
			}},
			wantStatus: http.StatusUnauthorized,
			wantError:  "unauthorized",
		},
		{
			name:       "missing role claim",
			authHeader: "Bearer valid.jwt.token",
			parser: &stubTokenParser{claims: &service.JWTClaims{
				UserID:   "user-123",
				TenantID: "tenant-456",
			}},
			wantStatus: http.StatusUnauthorized,
			wantError:  "unauthorized",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			var gotTenantID, gotLoggerTenantID, gotUserID, gotRole string

			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				gotTenantID = TenantIDFromContext(r.Context())
				gotLoggerTenantID = logger.TenantIDFromContext(r.Context())
				gotUserID = UserIDFromContext(r.Context())
				gotRole = RoleFromContext(r.Context())
				w.WriteHeader(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}
			rr := httptest.NewRecorder()

			RequireAuth(tc.parser)(next).ServeHTTP(rr, req)

			if rr.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d (body: %s)", rr.Code, tc.wantStatus, rr.Body.String())
			}
			if called != tc.wantNext {
				t.Fatalf("next called = %v, want %v", called, tc.wantNext)
			}
			if tc.wantNext {
				if gotTenantID != validClaims.TenantID || gotLoggerTenantID != validClaims.TenantID {
					t.Errorf("tenant_id = (%q, %q), want %q", gotTenantID, gotLoggerTenantID, validClaims.TenantID)
				}
				if gotUserID != validClaims.UserID {
					t.Errorf("user_id = %q, want %q", gotUserID, validClaims.UserID)
				}
				if gotRole != validClaims.Role {
					t.Errorf("role = %q, want %q", gotRole, validClaims.Role)
				}
			} else if tc.wantError != "" {
				var body map[string]string
				if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
					t.Fatalf("failed to decode error JSON: %v", err)
				}
				if body["error"] != tc.wantError {
					t.Errorf("error = %q, want %q", body["error"], tc.wantError)
				}
			}
		})
	}
}

func TestRequireRole(t *testing.T) {
	tests := []struct {
		name       string
		claims     *service.JWTClaims
		allowed    []string
		wantStatus int
		wantError  string
		wantNext   bool
	}{
		{
			name: "allowed role passes",
			claims: &service.JWTClaims{
				UserID:   "user-1",
				TenantID: "tenant-1",
				Role:     "admin",
			},
			allowed:    []string{"admin", "owner"},
			wantStatus: http.StatusOK,
			wantNext:   true,
		},
		{
			name: "disallowed role forbidden",
			claims: &service.JWTClaims{
				UserID:   "user-1",
				TenantID: "tenant-1",
				Role:     "member",
			},
			allowed:    []string{"admin", "owner"},
			wantStatus: http.StatusForbidden,
			wantError:  "forbidden",
		},
		{
			name:       "missing role in context forbidden",
			claims:     nil,
			allowed:    []string{"admin"},
			wantStatus: http.StatusForbidden,
			wantError:  "forbidden",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				called = true
				w.WriteHeader(http.StatusOK)
			})

			handler := RequireRole(tc.allowed...)(next)
			if tc.claims != nil {
				handler = RequireAuth(&stubTokenParser{claims: tc.claims})(handler)
			}

			req := httptest.NewRequest(http.MethodGet, "/api/v1/admin", nil)
			if tc.claims != nil {
				req.Header.Set("Authorization", "Bearer valid.jwt.token")
			}
			rr := httptest.NewRecorder()

			handler.ServeHTTP(rr, req)

			if rr.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d (body: %s)", rr.Code, tc.wantStatus, rr.Body.String())
			}
			if called != tc.wantNext {
				t.Fatalf("next called = %v, want %v", called, tc.wantNext)
			}
			if tc.wantError != "" {
				var body map[string]string
				if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
					t.Fatalf("failed to decode error JSON: %v", err)
				}
				if body["error"] != tc.wantError {
					t.Errorf("error = %q, want %q", body["error"], tc.wantError)
				}
			}
		})
	}
}
