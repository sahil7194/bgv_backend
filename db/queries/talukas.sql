-- ==========================================
-- TALUKAS
-- ==========================================

-- name: CreateTaluka :one
INSERT INTO talukas (
    name,
    district_id
) VALUES (
    $1, $2
)
RETURNING *;

-- name: GetTalukaByID :one
SELECT *
FROM talukas
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListTalukas :many
-- Paginated list. All filters are optional (pass NULL to skip).
-- trashed: NULL = live rows, 'only' = soft-deleted rows, 'with' = both.
SELECT *
FROM talukas
WHERE CASE sqlc.narg('trashed')::text
        WHEN 'only' THEN deleted_at IS NOT NULL
        WHEN 'with' THEN TRUE
        ELSE deleted_at IS NULL
      END
  AND (sqlc.narg('search')::text IS NULL
       OR name ILIKE '%' || sqlc.narg('search') || '%')
  AND (sqlc.narg('district_id')::int IS NULL OR district_id = sqlc.narg('district_id'))
  AND (sqlc.narg('is_active')::boolean IS NULL OR is_active = sqlc.narg('is_active'))
ORDER BY name, id
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountTalukas :one
-- Total rows for the same filters as ListTalukas (for pagination metadata).
SELECT COUNT(*)
FROM talukas
WHERE CASE sqlc.narg('trashed')::text
        WHEN 'only' THEN deleted_at IS NOT NULL
        WHEN 'with' THEN TRUE
        ELSE deleted_at IS NULL
      END
  AND (sqlc.narg('search')::text IS NULL
       OR name ILIKE '%' || sqlc.narg('search') || '%')
  AND (sqlc.narg('district_id')::int IS NULL OR district_id = sqlc.narg('district_id'))
  AND (sqlc.narg('is_active')::boolean IS NULL OR is_active = sqlc.narg('is_active'));

-- name: UpdateTaluka :one
-- Partial update: NULL params keep the existing value.
UPDATE talukas
SET name = COALESCE(sqlc.narg('name'), name),
    district_id = COALESCE(sqlc.narg('district_id'), district_id),
    updated_at = NOW()
WHERE id = sqlc.arg('id') AND deleted_at IS NULL
RETURNING *;

-- name: SetTalukaActive :exec
-- Soft delete (false) / restore (true).
UPDATE talukas
SET is_active = $2,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;

-- name: DeleteTaluka :exec
-- Soft delete: sets deleted_at; every other query skips the row.
UPDATE talukas
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetTalukaStats :one
SELECT
    COUNT(*) AS total,
    COUNT(*) FILTER (WHERE is_active) AS active,
    COUNT(*) FILTER (WHERE NOT is_active) AS inactive,
    COUNT(*) FILTER (WHERE created_at >= date_trunc('day', NOW())) AS created_today,
    COUNT(*) FILTER (WHERE created_at >= date_trunc('week', NOW())) AS created_this_week,
    COUNT(*) FILTER (WHERE created_at >= date_trunc('month', NOW())) AS created_this_month
FROM talukas
WHERE deleted_at IS NULL;

-- name: CountTalukasByDistrict :many
SELECT p.id AS district_id, p.name AS district_name, COUNT(c.id) AS talukas_count
FROM districts p
LEFT JOIN talukas c ON c.district_id = p.id AND c.deleted_at IS NULL
WHERE p.deleted_at IS NULL
GROUP BY p.id, p.name
ORDER BY talukas_count DESC, p.name;

-- name: GetTalukaByIDWithTrashed :one
-- Includes soft-deleted rows: for nested relations and trash actions.
SELECT *
FROM talukas
WHERE id = $1;

-- name: RestoreTaluka :execrows
-- Undo a soft delete. 0 rows: no soft-deleted row with this id.
UPDATE talukas
SET deleted_at = NULL,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NOT NULL;

-- name: ForceDeleteTaluka :execrows
-- Permanent delete, only for a row that is already soft-deleted.
DELETE FROM talukas
WHERE id = $1 AND deleted_at IS NOT NULL;
