package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/lucas-de-lima/gatekeeper/internal/infra/logger"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/service"
)

type userIDKey struct{}
type roleKey struct{}

// TokenParser verifies a signed JWT string and returns its parsed claims.
type TokenParser interface {
	Parse(tokenString string) (*service.JWTClaims, error)
}

// UserIDFromContext returns the authenticated user ID stored in ctx, or an empty string if absent.
func UserIDFromContext(ctx context.Context) string {
	if id, ok := ctx.Value(userIDKey{}).(string); ok {
		return id
	}
	return ""
}

// RoleFromContext returns the authenticated role stored in ctx, or an empty string if absent.
func RoleFromContext(ctx context.Context) string {
	if role, ok := ctx.Value(roleKey{}).(string); ok {
		return role
	}
	return ""
}

// TenantIDFromContext returns the authenticated tenant ID stored in ctx, or an empty string if absent.
func TenantIDFromContext(ctx context.Context) string {
	return logger.TenantIDFromContext(ctx)
}

// RequireAuth validates a Bearer JWT token and injects tenant_id, user_id, and role into the request context.
// It fails closed with HTTP 401 when the header is missing/malformed, the token is invalid, or required claims are empty.
func RequireAuth(parser TokenParser) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := extractBearerToken(r.Header.Get("Authorization"))
			if !ok {
				writeJSONError(w, http.StatusUnauthorized, `{"error":"unauthorized"}`)
				return
			}

			claims, err := parser.Parse(token)
			if err != nil || claims == nil {
				writeJSONError(w, http.StatusUnauthorized, `{"error":"unauthorized"}`)
				return
			}

			tenantID := strings.TrimSpace(claims.TenantID)
			userID := strings.TrimSpace(claims.UserID)
			role := strings.TrimSpace(claims.Role)
			if tenantID == "" || userID == "" || role == "" {
				writeJSONError(w, http.StatusUnauthorized, `{"error":"unauthorized"}`)
				return
			}

			ctx := logger.WithTenantID(r.Context(), tenantID)
			ctx = context.WithValue(ctx, userIDKey{}, userID)
			ctx = context.WithValue(ctx, roleKey{}, role)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole allows the request only when the authenticated role in context matches one of allowed.
// Otherwise it responds with HTTP 403.
func RequireRole(allowed ...string) func(http.Handler) http.Handler {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, r := range allowed {
		allowedSet[r] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role := RoleFromContext(r.Context())
			if role == "" {
				writeJSONError(w, http.StatusForbidden, `{"error":"forbidden"}`)
				return
			}
			if _, ok := allowedSet[role]; !ok {
				writeJSONError(w, http.StatusForbidden, `{"error":"forbidden"}`)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func extractBearerToken(header string) (string, bool) {
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
		return "", false
	}
	return parts[1], true
}

func writeJSONError(w http.ResponseWriter, status int, payload string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(payload + "\n"))
}
