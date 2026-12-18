package entity_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/lucas-de-lima/gatekeeper/internal/entity"
)

func TestSentinelErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		err     error
		other   error
		wantMsg string
	}{
		{
			name:    "ErrInvalidInput",
			err:     entity.ErrInvalidInput,
			other:   entity.ErrNotFound,
			wantMsg: "invalid input",
		},
		{
			name:    "ErrNotFound",
			err:     entity.ErrNotFound,
			other:   entity.ErrUnauthorized,
			wantMsg: "not found",
		},
		{
			name:    "ErrUnauthorized",
			err:     entity.ErrUnauthorized,
			other:   entity.ErrConflict,
			wantMsg: "unauthorized",
		},
		{
			name:    "ErrConflict",
			err:     entity.ErrConflict,
			other:   entity.ErrInvalidInput,
			wantMsg: "conflict",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if tc.err == nil {
				t.Fatalf("%s must not be nil", tc.name)
			}

			if tc.err.Error() != tc.wantMsg {
				t.Errorf("got error message %q, want %q", tc.err.Error(), tc.wantMsg)
			}

			if !errors.Is(tc.err, tc.err) {
				t.Errorf("errors.Is(%s, %s) = false, want true", tc.name, tc.name)
			}

			wrapped := fmt.Errorf("operation failed: %w", tc.err)
			if !errors.Is(wrapped, tc.err) {
				t.Errorf("errors.Is(wrapped, %s) = false, want true", tc.name)
			}

			if errors.Is(wrapped, tc.other) {
				t.Errorf("errors.Is(wrapped(%s), %v) = true, want false", tc.name, tc.other)
			}
		})
	}
}
