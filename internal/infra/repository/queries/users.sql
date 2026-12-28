-- name: CreateUser :one
INSERT INTO users (id, tenant_id, name, email, password_hash, role, active)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, tenant_id, name, email, password_hash, role, active, created_at, updated_at, deleted_at;

-- name: GetUserByID :one
SELECT id, tenant_id, name, email, password_hash, role, active, created_at, updated_at, deleted_at
FROM users
WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL;

-- name: GetUserByEmail :one
SELECT id, tenant_id, name, email, password_hash, role, active, created_at, updated_at, deleted_at
FROM users
WHERE email = $1 AND deleted_at IS NULL;

-- name: ListUsersByTenant :many
SELECT id, tenant_id, name, email, password_hash, role, active, created_at, updated_at, deleted_at
FROM users
WHERE tenant_id = $1 AND deleted_at IS NULL
ORDER BY name ASC;
