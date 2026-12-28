package entity

import (
	"time"

	"github.com/google/uuid"
)

// Resident represents a resident living in a unit, scoped to a tenant.
type Resident struct {
	ID        uuid.UUID
	TenantID  uuid.UUID
	UnitID    uuid.UUID
	Name      string
	CPF       string
	Phone     string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}
