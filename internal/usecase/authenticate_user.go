// Package usecase implements application use cases.
package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
)

// UserRepository defines the persistence operations required for user authentication.
type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
}

// PasswordHasher verifies plaintext passwords against stored hashes.
type PasswordHasher interface {
	Compare(hash, password string) error
}

// TokenGenerator creates signed access tokens for authenticated users.
type TokenGenerator interface {
	Generate(userID, tenantID uuid.UUID, role string) (string, error)
}

// AuthenticateUserInput holds login credentials.
type AuthenticateUserInput struct {
	Email    string
	Password string
}

// UserSummary exposes non-sensitive user fields in authentication responses.
type UserSummary struct {
	ID       uuid.UUID `json:"id"`
	TenantID uuid.UUID `json:"tenant_id"`
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	Role     string    `json:"role"`
}

// AuthenticateUserOutput is returned on successful authentication.
type AuthenticateUserOutput struct {
	AccessToken string      `json:"access_token"`
	TokenType   string      `json:"token_type"`
	ExpiresIn   int64       `json:"expires_in"`
	User        UserSummary `json:"user"`
}

// AuthenticateUser validates credentials and issues a JWT access token.
type AuthenticateUser struct {
	repo      UserRepository
	hasher    PasswordHasher
	tokens    TokenGenerator
	ttl       time.Duration
	dummyHash string
}

// NewAuthenticateUser constructs an AuthenticateUser use case.
func NewAuthenticateUser(
	repo UserRepository,
	hasher PasswordHasher,
	tokens TokenGenerator,
	ttl time.Duration,
	dummyHash string,
) *AuthenticateUser {
	return &AuthenticateUser{
		repo:      repo,
		hasher:    hasher,
		tokens:    tokens,
		ttl:       ttl,
		dummyHash: dummyHash,
	}
}

// Execute authenticates a user by normalized email and password.
func (uc *AuthenticateUser) Execute(ctx context.Context, input AuthenticateUserInput) (*AuthenticateUserOutput, error) {
	email := strings.TrimSpace(strings.ToLower(input.Email))
	if email == "" || input.Password == "" {
		return nil, entity.ErrInvalidInput
	}

	user, err := uc.repo.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, entity.ErrNotFound) {
			if uc.dummyHash != "" {
				_ = uc.hasher.Compare(uc.dummyHash, input.Password)
			}
			return nil, entity.ErrUnauthorized
		}
		return nil, err
	}

	if !user.Active || user.TenantStatus != "ACTIVE" {
		if uc.dummyHash != "" {
			_ = uc.hasher.Compare(uc.dummyHash, input.Password)
		}
		return nil, entity.ErrUnauthorized
	}

	if err := uc.hasher.Compare(user.PasswordHash, input.Password); err != nil {
		return nil, entity.ErrUnauthorized
	}

	token, err := uc.tokens.Generate(user.ID, user.TenantID, user.Role)
	if err != nil {
		return nil, err
	}

	return &AuthenticateUserOutput{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   int64(uc.ttl.Seconds()),
		User: UserSummary{
			ID:       user.ID,
			TenantID: user.TenantID,
			Name:     user.Name,
			Email:    user.Email,
			Role:     user.Role,
		},
	}, nil
}
