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

type fakeUserRepo struct {
	user  *entity.User
	err   error
	email string
}

func (f *fakeUserRepo) FindByEmail(_ context.Context, email string) (*entity.User, error) {
	f.email = email
	return f.user, f.err
}

type fakeHasher struct {
	err    error
	called bool
	hash   string
	pass   string
}

func (f *fakeHasher) Compare(hash, password string) error {
	f.called = true
	f.hash = hash
	f.pass = password
	return f.err
}

type fakeTokenGen struct {
	token string
	err   error
}

func (f *fakeTokenGen) Generate(_, _ uuid.UUID, _ string) (string, error) {
	return f.token, f.err
}

func TestAuthenticateUser_Success(t *testing.T) {
	user := &entity.User{
		ID:           uuid.New(),
		TenantID:     uuid.New(),
		TenantStatus: "ACTIVE",
		Name:         "Alice",
		Email:        "alice@example.com",
		PasswordHash: "$2a$10$hashed",
		Role:         "admin",
		Active:       true,
	}
	repo := &fakeUserRepo{user: user}
	hasher := &fakeHasher{}
	tokens := &fakeTokenGen{token: "signed.jwt.token"}

	uc := usecase.NewAuthenticateUser(repo, hasher, tokens, 24*time.Hour, "dummy-hash")
	out, err := uc.Execute(context.Background(), usecase.AuthenticateUserInput{
		Email:    "  ALICE@Example.COM ",
		Password: "secret",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if repo.email != "alice@example.com" {
		t.Errorf("expected normalized email alice@example.com, got %q", repo.email)
	}
	if out.AccessToken != "signed.jwt.token" {
		t.Errorf("unexpected access token: %q", out.AccessToken)
	}
	if out.TokenType != "Bearer" {
		t.Errorf("expected TokenType=Bearer, got %q", out.TokenType)
	}
	if out.ExpiresIn != int64((24 * time.Hour).Seconds()) {
		t.Errorf("expected ExpiresIn=86400, got %d", out.ExpiresIn)
	}
	if out.User.Email != user.Email || out.User.ID != user.ID {
		t.Errorf("unexpected user summary: %+v", out.User)
	}
}

func TestAuthenticateUser_InvalidInput(t *testing.T) {
	uc := usecase.NewAuthenticateUser(&fakeUserRepo{}, &fakeHasher{}, &fakeTokenGen{}, time.Hour, "dummy")
	for _, in := range []usecase.AuthenticateUserInput{
		{Email: "", Password: "secret"},
		{Email: "   ", Password: "secret"},
		{Email: "alice@example.com", Password: ""},
	} {
		_, err := uc.Execute(context.Background(), in)
		if !errors.Is(err, entity.ErrInvalidInput) {
			t.Errorf("expected ErrInvalidInput for %+v, got %v", in, err)
		}
	}
}

func TestAuthenticateUser_UserNotFoundRunsDummyCompare(t *testing.T) {
	repo := &fakeUserRepo{err: entity.ErrNotFound}
	hasher := &fakeHasher{err: errors.New("mismatch")}
	uc := usecase.NewAuthenticateUser(repo, hasher, &fakeTokenGen{}, time.Hour, "dummy-hash")

	_, err := uc.Execute(context.Background(), usecase.AuthenticateUserInput{
		Email:    "nobody@example.com",
		Password: "secret",
	})
	if !errors.Is(err, entity.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized, got %v", err)
	}
	if !hasher.called || hasher.hash != "dummy-hash" {
		t.Errorf("expected dummy hash compare to run, got called=%v hash=%q", hasher.called, hasher.hash)
	}
}

func TestAuthenticateUser_InactiveUser(t *testing.T) {
	repo := &fakeUserRepo{user: &entity.User{
		ID:           uuid.New(),
		TenantID:     uuid.New(),
		TenantStatus: "ACTIVE",
		Email:        "alice@example.com",
		PasswordHash: "hashed",
		Active:       false,
	}}
	hasher := &fakeHasher{err: errors.New("mismatch")}
	uc := usecase.NewAuthenticateUser(repo, hasher, &fakeTokenGen{}, time.Hour, "dummy-hash")

	_, err := uc.Execute(context.Background(), usecase.AuthenticateUserInput{
		Email:    "alice@example.com",
		Password: "secret",
	})
	if !errors.Is(err, entity.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for inactive user, got %v", err)
	}
	if !hasher.called || hasher.hash != "dummy-hash" {
		t.Errorf("expected dummy hash compare to run for inactive user, got called=%v hash=%q", hasher.called, hasher.hash)
	}
}

func TestAuthenticateUser_SuspendedTenant(t *testing.T) {
	repo := &fakeUserRepo{user: &entity.User{
		ID:           uuid.New(),
		TenantID:     uuid.New(),
		TenantStatus: "SUSPENDED",
		Email:        "alice@example.com",
		PasswordHash: "hashed",
		Active:       true,
	}}
	hasher := &fakeHasher{err: errors.New("mismatch")}
	uc := usecase.NewAuthenticateUser(repo, hasher, &fakeTokenGen{}, time.Hour, "dummy-hash")

	_, err := uc.Execute(context.Background(), usecase.AuthenticateUserInput{
		Email:    "alice@example.com",
		Password: "secret",
	})
	if !errors.Is(err, entity.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for suspended tenant, got %v", err)
	}
	if !hasher.called || hasher.hash != "dummy-hash" {
		t.Errorf("expected dummy hash compare to run for suspended tenant, got called=%v hash=%q", hasher.called, hasher.hash)
	}
}

func TestAuthenticateUser_WrongPassword(t *testing.T) {
	repo := &fakeUserRepo{user: &entity.User{
		ID:           uuid.New(),
		TenantID:     uuid.New(),
		TenantStatus: "ACTIVE",
		Email:        "alice@example.com",
		PasswordHash: "hashed",
		Active:       true,
	}}
	hasher := &fakeHasher{err: errors.New("mismatch")}
	uc := usecase.NewAuthenticateUser(repo, hasher, &fakeTokenGen{}, time.Hour, "dummy")

	_, err := uc.Execute(context.Background(), usecase.AuthenticateUserInput{
		Email:    "alice@example.com",
		Password: "wrong",
	})
	if !errors.Is(err, entity.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for wrong password, got %v", err)
	}
}
