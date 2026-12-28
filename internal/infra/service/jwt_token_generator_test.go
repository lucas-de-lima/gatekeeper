package service_test

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/service"
)

const testJWTSecret = "0123456789abcdef0123456789abcdef"

func TestJWTTokenGenerator_GenerateAndParse(t *testing.T) {
	ttl := 2 * time.Hour
	gen, err := service.NewJWTTokenGenerator(testJWTSecret, ttl)
	if err != nil {
		t.Fatalf("expected no error creating generator, got %v", err)
	}

	userID := uuid.New()
	tenantID := uuid.New()
	role := "admin"

	tokenStr, err := gen.Generate(userID, tenantID, role)
	if err != nil {
		t.Fatalf("expected no error generating token, got %v", err)
	}

	claims, err := gen.Parse(tokenStr)
	if err != nil {
		t.Fatalf("expected no error parsing token, got %v", err)
	}

	if claims.UserID != userID.String() {
		t.Errorf("expected user_id=%s, got %s", userID, claims.UserID)
	}
	if claims.TenantID != tenantID.String() {
		t.Errorf("expected tenant_id=%s, got %s", tenantID, claims.TenantID)
	}
	if claims.Role != role {
		t.Errorf("expected role=%s, got %s", role, claims.Role)
	}
	if claims.Subject != userID.String() {
		t.Errorf("expected sub=%s, got %s", userID, claims.Subject)
	}
	if claims.IssuedAt == nil || claims.ExpiresAt == nil {
		t.Fatal("expected iat and exp claims to be set")
	}
	diff := claims.ExpiresAt.Time.Sub(claims.IssuedAt.Time)
	if diff != ttl {
		t.Errorf("expected exp-iat=%v, got %v", ttl, diff)
	}
}

func TestJWTTokenGenerator_RejectsInvalidSecretAndTTL(t *testing.T) {
	if _, err := service.NewJWTTokenGenerator("short", time.Hour); err == nil {
		t.Fatal("expected error for short secret, got nil")
	}
	if _, err := service.NewJWTTokenGenerator(testJWTSecret, 0); err == nil {
		t.Fatal("expected error for zero TTL, got nil")
	}
}

func TestJWTTokenGenerator_RejectsWrongAlgorithm(t *testing.T) {
	gen, err := service.NewJWTTokenGenerator(testJWTSecret, time.Hour)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{
		"user_id":   uuid.New().String(),
		"tenant_id": uuid.New().String(),
		"role":      "admin",
		"sub":       uuid.New().String(),
		"iat":       time.Now().Unix(),
		"exp":       time.Now().Add(time.Hour).Unix(),
	})
	unsigned, err := token.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("failed to sign none token: %v", err)
	}

	if _, err := gen.Parse(unsigned); err == nil {
		t.Fatal("expected Parse to reject alg=none token, got nil")
	}
}
