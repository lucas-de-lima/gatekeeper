-- name: CreateResident :one
INSERT INTO residents (id, tenant_id, unit_id, name, cpf, phone)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, tenant_id, unit_id, name, cpf, phone, created_at, updated_at, deleted_at;

-- name: ListResidentsByTenant :many
SELECT id, tenant_id, unit_id, name, cpf, phone, created_at, updated_at, deleted_at
FROM residents
WHERE tenant_id = $1
  AND deleted_at IS NULL
  AND (sqlc.narg('unit_id')::uuid IS NULL OR unit_id = sqlc.narg('unit_id')::uuid)
  AND (sqlc.narg('query')::text IS NULL OR name ILIKE '%' || sqlc.narg('query')::text || '%')
ORDER BY name ASC;
