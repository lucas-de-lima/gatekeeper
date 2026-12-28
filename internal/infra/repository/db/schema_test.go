package db_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/repository/db"
)

func TestGeneratedSchemaTypes(t *testing.T) {
	id := uuid.New()
	tenantID := uuid.New()
	now := time.Now()

	tenant := db.Tenant{
		ID:        id,
		Name:      "Acme Condos",
		Document:  "12345678000199",
		Status:    "ACTIVE",
		CreatedAt: now,
		UpdatedAt: now,
	}

	if tenant.ID != id || tenant.Status != "ACTIVE" {
		t.Fatalf("unexpected tenant fields: %+v", tenant)
	}

	user := db.User{
		ID:           id,
		TenantID:     tenantID,
		Name:         "Jane Gatekeeper",
		Email:        "jane@acme.example",
		PasswordHash: "hashed",
		Role:         "GATEKEEPER",
		Active:       true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if user.TenantID != tenantID || user.Role != "GATEKEEPER" || !user.Active {
		t.Fatalf("unexpected user fields: %+v", user)
	}

	createTenant := db.CreateTenantParams{
		ID:       id,
		Name:     tenant.Name,
		Document: tenant.Document,
		Status:   tenant.Status,
	}
	if createTenant.Document != tenant.Document {
		t.Fatalf("unexpected CreateTenantParams: %+v", createTenant)
	}

	createUser := db.CreateUserParams{
		ID:           id,
		TenantID:     tenantID,
		Name:         user.Name,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		Role:         user.Role,
		Active:       user.Active,
	}
	if createUser.Email != user.Email {
		t.Fatalf("unexpected CreateUserParams: %+v", createUser)
	}

	var _ *db.Queries
}
