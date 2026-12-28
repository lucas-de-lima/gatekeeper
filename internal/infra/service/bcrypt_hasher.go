// Package service provides infrastructure services for hashing and token management.
package service

import (
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// BcryptHasher hashes and compares passwords using bcrypt.DefaultCost.
type BcryptHasher struct {
	dummyHash string
}

// NewBcryptHasher constructs a BcryptHasher with a precomputed dummy hash for timing parity.
func NewBcryptHasher() (*BcryptHasher, error) {
	dummy, err := bcrypt.GenerateFromPassword([]byte("dummy-timing-parity-password"), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("bcrypt: failed to generate dummy hash: %w", err)
	}
	return &BcryptHasher{
		dummyHash: string(dummy),
	}, nil
}

// Hash hashes a plaintext password with bcrypt.DefaultCost.
func (h *BcryptHasher) Hash(password string) (string, error) {
	if password == "" {
		return "", errors.New("bcrypt: password must not be empty")
	}
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("bcrypt: failed to hash password: %w", err)
	}
	return string(b), nil
}

// Compare verifies a plaintext password against a bcrypt hash.
func (h *BcryptHasher) Compare(hash, password string) error {
	if hash == "" || password == "" {
		return errors.New("bcrypt: hash and password must not be empty")
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

// DummyHash returns the precomputed dummy bcrypt hash used when a user is not found.
func (h *BcryptHasher) DummyHash() string {
	return h.dummyHash
}
