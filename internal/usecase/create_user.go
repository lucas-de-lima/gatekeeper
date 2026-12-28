package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
)

const minPasswordLength = 8

// UserCreator defines the persistence operation required to create a user.
type UserCreator interface {
	Create(ctx context.Context, user *entity.User) (*entity.User, error)
}

// UserPasswordHasher hashes plaintext passwords for new users.
type UserPasswordHasher interface {
	Hash(password string) (string, error)
}

// CreateUserInput holds parameters for creating a new user in a tenant.
type CreateUserInput struct {
	TenantID uuid.UUID
	Name     string
	Email    string
	Password string
	Role     string
}

// CreateUserOutput exposes non-sensitive fields for a newly created user.
type CreateUserOutput struct {
	ID        uuid.UUID `json:"id"`
	TenantID  uuid.UUID `json:"tenant_id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateUser validates input, hashes the password, and persists a new user.
type CreateUser struct {
	repo   UserCreator
	hasher UserPasswordHasher
}

// NewCreateUser constructs a CreateUser use case.
func NewCreateUser(repo UserCreator, hasher UserPasswordHasher) *CreateUser {
	return &CreateUser{
		repo:   repo,
		hasher: hasher,
	}
}

// Execute validates and creates a new tenant-scoped user.
func (uc *CreateUser) Execute(ctx context.Context, input CreateUserInput) (*CreateUserOutput, error) {
	if input.TenantID == uuid.Nil {
		return nil, entity.ErrInvalidInput
	}

	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, entity.ErrInvalidInput
	}

	email := strings.TrimSpace(strings.ToLower(input.Email))
	if email == "" || !strings.Contains(email, "@") {
		return nil, entity.ErrInvalidInput
	}

	if len(input.Password) < minPasswordLength {
		return nil, entity.ErrInvalidInput
	}

	role := strings.TrimSpace(strings.ToUpper(input.Role))
	if role != "ADMIN" && role != "GATEKEEPER" {
		return nil, entity.ErrInvalidInput
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	hash, err := uc.hasher.Hash(input.Password)
	if err != nil {
		return nil, err
	}

	created, err := uc.repo.Create(ctx, &entity.User{
		ID:           id,
		TenantID:     input.TenantID,
		Name:         name,
		Email:        email,
		PasswordHash: hash,
		Role:         role,
		Active:       true,
	})
	if err != nil {
		return nil, err
	}

	return &CreateUserOutput{
		ID:        created.ID,
		TenantID:  created.TenantID,
		Name:      created.Name,
		Email:     created.Email,
		Role:      created.Role,
		Active:    created.Active,
		CreatedAt: created.CreatedAt,
		UpdatedAt: created.UpdatedAt,
	}, nil
}
