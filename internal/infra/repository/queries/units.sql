-- name: CreateUnit :one
INSERT INTO units (id, tenant_id, block, number)
VALUES ($1, $2, $3, $4)
RETURNING id, tenant_id, block, number, created_at, updated_at;

-- name: ListUnitsByTenant :many
SELECT id, tenant_id, block, number, created_at, updated_at
FROM units
WHERE tenant_id = $1
ORDER BY block ASC, number ASC;

-- name: GetUnitByID :one
SELECT id, tenant_id, block, number, created_at, updated_at
FROM units
WHERE tenant_id = $1 AND id = $2;
