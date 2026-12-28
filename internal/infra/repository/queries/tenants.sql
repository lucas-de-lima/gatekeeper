-- name: CreateTenant :one
INSERT INTO tenants (id, name, document, status)
VALUES ($1, $2, $3, $4)
RETURNING id, name, document, status, created_at, updated_at;

-- name: GetTenantByID :one
SELECT id, name, document, status, created_at, updated_at
FROM tenants
WHERE id = $1;

-- name: GetTenantByDocument :one
SELECT id, name, document, status, created_at, updated_at
FROM tenants
WHERE document = $1;
