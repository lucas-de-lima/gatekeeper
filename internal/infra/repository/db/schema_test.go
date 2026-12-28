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

	identity := db.Identity{
		ID:           id,
		Name:         "Jane Gatekeeper",
		Email:        "jane@acme.example",
		PasswordHash: "hashed",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if identity.Email != "jane@acme.example" {
		t.Fatalf("unexpected identity fields: %+v", identity)
	}

	membership := db.Membership{
		ID:         uuid.New(),
		IdentityID: identity.ID,
		TenantID:   tenantID,
		Role:       "GATEKEEPER",
		Active:     true,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if membership.TenantID != tenantID || membership.Role != "GATEKEEPER" || !membership.Active {
		t.Fatalf("unexpected membership fields: %+v", membership)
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

	createIdentity := db.CreateIdentityParams{
		ID:           identity.ID,
		Name:         identity.Name,
		Email:        identity.Email,
		PasswordHash: identity.PasswordHash,
	}
	if createIdentity.Email != identity.Email {
		t.Fatalf("unexpected CreateIdentityParams: %+v", createIdentity)
	}

	createMembership := db.CreateMembershipParams{
		ID:         membership.ID,
		IdentityID: membership.IdentityID,
		TenantID:   membership.TenantID,
		Role:       membership.Role,
		Active:     membership.Active,
	}
	if createMembership.Role != membership.Role {
		t.Fatalf("unexpected CreateMembershipParams: %+v", createMembership)
	}

	var _ *db.Queries
}
