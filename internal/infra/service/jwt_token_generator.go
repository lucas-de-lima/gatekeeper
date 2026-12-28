package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// JWTClaims represents the custom and registered claims stored in a Gatekeeper JWT.
type JWTClaims struct {
	UserID   string `json:"user_id"`
	TenantID string `json:"tenant_id"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// JWTTokenGenerator signs and parses HS256 JWT tokens.
type JWTTokenGenerator struct {
	secret []byte
	ttl    time.Duration
}

// NewJWTTokenGenerator creates a new HS256 JWTTokenGenerator.
func NewJWTTokenGenerator(secret string, ttl time.Duration) (*JWTTokenGenerator, error) {
	trimmed := strings.TrimSpace(secret)
	if len([]byte(trimmed)) < 32 {
		return nil, errors.New("jwt: secret must be at least 32 bytes")
	}
	if ttl <= 0 {
		return nil, errors.New("jwt: ttl must be positive")
	}
	return &JWTTokenGenerator{
		secret: []byte(trimmed),
		ttl:    ttl,
	}, nil
}

// Generate creates a signed HS256 JWT containing user_id, tenant_id, role, sub, iat, and exp.
func (g *JWTTokenGenerator) Generate(userID, tenantID uuid.UUID, role string) (string, error) {
	now := time.Now().UTC()
	claims := JWTClaims{
		UserID:   userID.String(),
		TenantID: tenantID.String(),
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(g.ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(g.secret)
	if err != nil {
		return "", fmt.Errorf("jwt: failed to sign token: %w", err)
	}
	return signed, nil
}

// Parse verifies an HS256 JWT token string and returns its claims.
// It rejects any signing algorithm other than HS256 to prevent algorithm confusion.
func (g *JWTTokenGenerator) Parse(tokenString string) (*JWTClaims, error) {
	claims := &JWTClaims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(_ *jwt.Token) (any, error) {
			return g.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil || !token.Valid {
		return nil, errors.New("jwt: invalid token")
	}
	return claims, nil
}
