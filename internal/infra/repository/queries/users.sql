-- name: CreateIdentity :one
INSERT INTO identities (id, name, email, password_hash)
VALUES ($1, $2, $3, $4)
RETURNING id, name, email, password_hash, created_at, updated_at, deleted_at;

-- name: CreateMembership :one
INSERT INTO memberships (id, identity_id, tenant_id, role, active)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, identity_id, tenant_id, role, active, created_at, updated_at, deleted_at;

-- name: GetUserByEmail :one
SELECT
    i.id,
    m.tenant_id,
    t.status AS tenant_status,
    i.name,
    i.email,
    i.password_hash,
    m.role,
    m.active,
    i.created_at,
    i.updated_at
FROM identities i
INNER JOIN memberships m ON m.identity_id = i.id AND m.deleted_at IS NULL
INNER JOIN tenants t ON t.id = m.tenant_id
WHERE LOWER(i.email) = LOWER($1) AND i.deleted_at IS NULL
ORDER BY m.created_at ASC
LIMIT 1;

-- name: ListUsersByTenant :many
SELECT
    i.id,
    m.tenant_id,
    i.name,
    i.email,
    m.role,
    m.active,
    i.created_at,
    i.updated_at
FROM identities i
INNER JOIN memberships m ON m.identity_id = i.id AND m.deleted_at IS NULL
WHERE m.tenant_id = $1 AND i.deleted_at IS NULL
ORDER BY i.name ASC;
