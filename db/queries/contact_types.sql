-- ==========================================
-- CONTACT_TYPES
-- ==========================================

-- name: CreateContactType :one
INSERT INTO contact_types (
    name
) VALUES (
    $1
)
RETURNING *;

-- name: GetContactTypeByID :one
SELECT *
FROM contact_types
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListContactTypes :many
-- Paginated list. All filters are optional (pass NULL to skip).
-- trashed: NULL = live rows, 'only' = soft-deleted rows, 'with' = both.
SELECT *
FROM contact_types
WHERE CASE sqlc.narg('trashed')::text
        WHEN 'only' THEN deleted_at IS NOT NULL
        WHEN 'with' THEN TRUE
        ELSE deleted_at IS NULL
      END
  AND (sqlc.narg('search')::text IS NULL
       OR name ILIKE '%' || sqlc.narg('search') || '%')
  AND (sqlc.narg('is_active')::boolean IS NULL OR is_active = sqlc.narg('is_active'))
ORDER BY name, id
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountContactTypes :one
-- Total rows for the same filters as ListContactTypes (for pagination metadata).
SELECT COUNT(*)
FROM contact_types
WHERE CASE sqlc.narg('trashed')::text
        WHEN 'only' THEN deleted_at IS NOT NULL
        WHEN 'with' THEN TRUE
        ELSE deleted_at IS NULL
      END
  AND (sqlc.narg('search')::text IS NULL
       OR name ILIKE '%' || sqlc.narg('search') || '%')
  AND (sqlc.narg('is_active')::boolean IS NULL OR is_active = sqlc.narg('is_active'));

-- name: UpdateContactType :one
-- Partial update: NULL params keep the existing value.
UPDATE contact_types
SET name = COALESCE(sqlc.narg('name'), name),
    updated_at = NOW()
WHERE id = sqlc.arg('id') AND deleted_at IS NULL
RETURNING *;

-- name: SetContactTypeActive :exec
-- Soft delete (false) / restore (true).
UPDATE contact_types
SET is_active = $2,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;

-- name: DeleteContactType :exec
-- Soft delete: sets deleted_at; every other query skips the row.
UPDATE contact_types
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetContactTypeStats :one
SELECT
    COUNT(*) AS total,
    COUNT(*) FILTER (WHERE is_active) AS active,
    COUNT(*) FILTER (WHERE NOT is_active) AS inactive,
    COUNT(*) FILTER (WHERE created_at >= date_trunc('day', NOW())) AS created_today,
    COUNT(*) FILTER (WHERE created_at >= date_trunc('week', NOW())) AS created_this_week,
    COUNT(*) FILTER (WHERE created_at >= date_trunc('month', NOW())) AS created_this_month
FROM contact_types
WHERE deleted_at IS NULL;

-- name: GetContactTypeByIDWithTrashed :one
-- Includes soft-deleted rows: for nested relations and trash actions.
SELECT *
FROM contact_types
WHERE id = $1;

-- name: RestoreContactType :execrows
-- Undo a soft delete. 0 rows: no soft-deleted row with this id.
UPDATE contact_types
SET deleted_at = NULL,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NOT NULL;

-- name: ForceDeleteContactType :execrows
-- Permanent delete, only for a row that is already soft-deleted.
DELETE FROM contact_types
WHERE id = $1 AND deleted_at IS NOT NULL;
