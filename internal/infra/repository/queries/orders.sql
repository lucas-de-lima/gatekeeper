-- name: CreateOrder :one
INSERT INTO orders (
    id, tenant_id, unit_id, resident_id, received_by, origin, tracking_code, status
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, tenant_id, unit_id, resident_id, received_by, origin, tracking_code, status, receiver_name, receiver_doc, delivered_at, created_at, updated_at;

-- name: GetOrderByID :one
SELECT id, tenant_id, unit_id, resident_id, received_by, origin, tracking_code, status, receiver_name, receiver_doc, delivered_at, created_at, updated_at
FROM orders
WHERE tenant_id = $1 AND id = $2;

-- name: ListOrdersByTenant :many
SELECT id, tenant_id, unit_id, resident_id, received_by, origin, tracking_code, status, receiver_name, receiver_doc, delivered_at, created_at, updated_at
FROM orders
WHERE tenant_id = $1
  AND (sqlc.narg('status')::varchar IS NULL OR status = sqlc.narg('status')::varchar)
  AND (sqlc.narg('unit_id')::uuid IS NULL OR unit_id = sqlc.narg('unit_id')::uuid)
  AND (sqlc.narg('start_date')::timestamptz IS NULL OR created_at >= sqlc.narg('start_date')::timestamptz)
  AND (sqlc.narg('end_date')::timestamptz IS NULL OR created_at <= sqlc.narg('end_date')::timestamptz)
ORDER BY created_at ASC;

-- name: DeliverOrder :one
UPDATE orders
SET status = 'DELIVERED',
    receiver_name = $3,
    receiver_doc = $4,
    delivered_at = NOW(),
    updated_at = NOW()
WHERE tenant_id = $1
  AND id = $2
  AND status = 'PENDING'
RETURNING id, tenant_id, unit_id, resident_id, received_by, origin, tracking_code, status, receiver_name, receiver_doc, delivered_at, created_at, updated_at;
