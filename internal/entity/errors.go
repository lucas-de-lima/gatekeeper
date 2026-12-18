// Package entity defines core domain entities and sentinel errors.
package entity

import "errors"

var (
	// ErrInvalidInput indicates that the provided input violates domain validation rules.
	ErrInvalidInput = errors.New("invalid input")
	// ErrNotFound indicates that a requested domain resource does not exist.
	ErrNotFound = errors.New("not found")
	// ErrUnauthorized indicates that the caller lacks authentication or permission.
	ErrUnauthorized = errors.New("unauthorized")
	// ErrConflict indicates a state or uniqueness conflict with an existing resource.
	ErrConflict = errors.New("conflict")
)
