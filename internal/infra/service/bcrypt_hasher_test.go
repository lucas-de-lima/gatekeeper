package service_test

import (
	"testing"

	"github.com/lucas-de-lima/gatekeeper/internal/infra/service"
)

func TestBcryptHasher_HashAndCompare(t *testing.T) {
	hasher, err := service.NewBcryptHasher()
	if err != nil {
		t.Fatalf("expected no error creating hasher, got %v", err)
	}

	hash, err := hasher.Hash("correct-horse-battery-staple")
	if err != nil {
		t.Fatalf("expected no error hashing password, got %v", err)
	}
	if hash == "" || hash == "correct-horse-battery-staple" {
		t.Fatalf("expected non-empty bcrypt hash different from plaintext, got %q", hash)
	}

	if err := hasher.Compare(hash, "correct-horse-battery-staple"); err != nil {
		t.Fatalf("expected matching password to succeed, got %v", err)
	}

	if err := hasher.Compare(hash, "wrong-password"); err == nil {
		t.Fatal("expected wrong password to fail comparison, got nil")
	}
}

func TestBcryptHasher_EmptyInputs(t *testing.T) {
	hasher, err := service.NewBcryptHasher()
	if err != nil {
		t.Fatalf("expected no error creating hasher, got %v", err)
	}

	if _, err := hasher.Hash(""); err == nil {
		t.Fatal("expected error hashing empty password, got nil")
	}
	if err := hasher.Compare("", "password"); err == nil {
		t.Fatal("expected error comparing empty hash, got nil")
	}
	if err := hasher.Compare(hasher.DummyHash(), ""); err == nil {
		t.Fatal("expected error comparing empty password, got nil")
	}
	if err := hasher.Compare(hasher.DummyHash(), "wrong-password"); err == nil {
		t.Fatal("expected dummy hash compare to fail, got nil")
	}
}
