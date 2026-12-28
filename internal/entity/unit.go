package entity

import (
	"time"

	"github.com/google/uuid"
)

// Unit represents a condominium unit scoped to a tenant.
type Unit struct {
	ID        uuid.UUID
	TenantID  uuid.UUID
	Block     string
	Number    string
	CreatedAt time.Time
	UpdatedAt time.Time
}
