package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
	"github.com/lucas-de-lima/gatekeeper/internal/usecase"
)

type fakeUserCreator struct {
	created *entity.User
	err     error
}

func (f *fakeUserCreator) Create(_ context.Context, user *entity.User) (*entity.User, error) {
	if f.err != nil {
		return nil, f.err
	}
	now := time.Date(2026, 12, 28, 3, 0, 0, 0, time.UTC)
	u := *user
	u.CreatedAt = now
	u.UpdatedAt = now
	f.created = &u
	return &u, nil
}

type fakePasswordEncoder struct {
	hash string
	err  error
}

func (f *fakePasswordEncoder) Hash(_ string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return f.hash, nil
}

func TestCreateUser_Execute_Success(t *testing.T) {
	repo := &fakeUserCreator{}
	hasher := &fakePasswordEncoder{hash: "$2a$10$hashedvalue"}
	uc := usecase.NewCreateUser(repo, hasher)

	tenantID := uuid.New()
	out, err := uc.Execute(context.Background(), usecase.CreateUserInput{
		TenantID: tenantID,
		Name:     "  Maria Silva  ",
		Email:    "  MARIA@Example.COM ",
		Password: "strongpassword123",
		Role:     "gatekeeper",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.ID == uuid.Nil {
		t.Fatal("expected generated UUID, got nil UUID")
	}
	if out.ID.Version() != 7 {
		t.Fatalf("expected UUID v7, got v%d", out.ID.Version())
	}
	if out.TenantID != tenantID {
		t.Fatalf("expected tenant %s, got %s", tenantID, out.TenantID)
	}
	if out.Name != "Maria Silva" {
		t.Fatalf("expected trimmed name, got %q", out.Name)
	}
	if out.Email != "maria@example.com" {
		t.Fatalf("expected normalized email, got %q", out.Email)
	}
	if out.Role != "GATEKEEPER" {
		t.Fatalf("expected uppercase role GATEKEEPER, got %q", out.Role)
	}
	if !out.Active {
		t.Fatal("expected user to be active")
	}
	if repo.created == nil || repo.created.PasswordHash != "$2a$10$hashedvalue" {
		t.Fatal("expected password to be hashed before persistence")
	}
}

func TestCreateUser_Execute_ValidationErrors(t *testing.T) {
	tenantID := uuid.New()
	cases := []struct {
		name  string
		input usecase.CreateUserInput
	}{
		{
			name: "missing tenant id",
			input: usecase.CreateUserInput{
				Name: "Maria", Email: "maria@example.com", Password: "password123", Role: "ADMIN",
			},
		},
		{
			name: "empty name",
			input: usecase.CreateUserInput{
				TenantID: tenantID, Name: "   ", Email: "maria@example.com", Password: "password123", Role: "ADMIN",
			},
		},
		{
			name: "empty email",
			input: usecase.CreateUserInput{
				TenantID: tenantID, Name: "Maria", Email: "", Password: "password123", Role: "ADMIN",
			},
		},
		{
			name: "invalid email",
			input: usecase.CreateUserInput{
				TenantID: tenantID, Name: "Maria", Email: "not-an-email", Password: "password123", Role: "ADMIN",
			},
		},
		{
			name: "short password",
			input: usecase.CreateUserInput{
				TenantID: tenantID, Name: "Maria", Email: "maria@example.com", Password: "short", Role: "ADMIN",
			},
		},
		{
			name: "invalid role",
			input: usecase.CreateUserInput{
				TenantID: tenantID, Name: "Maria", Email: "maria@example.com", Password: "password123", Role: "SUPERUSER",
			},
		},
	}

	uc := usecase.NewCreateUser(&fakeUserCreator{}, &fakePasswordEncoder{hash: "h"})
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := uc.Execute(context.Background(), tc.input)
			if !errors.Is(err, entity.ErrInvalidInput) {
				t.Fatalf("expected ErrInvalidInput, got %v", err)
			}
		})
	}
}

func TestCreateUser_Execute_Conflict(t *testing.T) {
	repo := &fakeUserCreator{err: entity.ErrConflict}
	uc := usecase.NewCreateUser(repo, &fakePasswordEncoder{hash: "h"})

	_, err := uc.Execute(context.Background(), usecase.CreateUserInput{
		TenantID: uuid.New(),
		Name:     "Maria",
		Email:    "maria@example.com",
		Password: "password123",
		Role:     "ADMIN",
	})
	if !errors.Is(err, entity.ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
}
