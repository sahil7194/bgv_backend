-- ==========================================
-- COUNTRIES
-- ==========================================

-- name: CreateCountry :one
INSERT INTO countries (
    name
) VALUES (
    $1
)
RETURNING *;

-- name: GetCountryByID :one
SELECT *
FROM countries
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListCountries :many
-- Paginated list. All filters are optional (pass NULL to skip).
-- trashed: NULL = live rows, 'only' = soft-deleted rows, 'with' = both.
SELECT *
FROM countries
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

-- name: CountCountries :one
-- Total rows for the same filters as ListCountries (for pagination metadata).
SELECT COUNT(*)
FROM countries
WHERE CASE sqlc.narg('trashed')::text
        WHEN 'only' THEN deleted_at IS NOT NULL
        WHEN 'with' THEN TRUE
        ELSE deleted_at IS NULL
      END
  AND (sqlc.narg('search')::text IS NULL
       OR name ILIKE '%' || sqlc.narg('search') || '%')
  AND (sqlc.narg('is_active')::boolean IS NULL OR is_active = sqlc.narg('is_active'));

-- name: UpdateCountry :one
-- Partial update: NULL params keep the existing value.
UPDATE countries
SET name = COALESCE(sqlc.narg('name'), name),
    updated_at = NOW()
WHERE id = sqlc.arg('id') AND deleted_at IS NULL
RETURNING *;

-- name: SetCountryActive :exec
-- Soft delete (false) / restore (true).
UPDATE countries
SET is_active = $2,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;

-- name: DeleteCountry :exec
-- Soft delete: sets deleted_at; every other query skips the row.
UPDATE countries
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetCountryStats :one
SELECT
    COUNT(*) AS total,
    COUNT(*) FILTER (WHERE is_active) AS active,
    COUNT(*) FILTER (WHERE NOT is_active) AS inactive,
    COUNT(*) FILTER (WHERE created_at >= date_trunc('day', NOW())) AS created_today,
    COUNT(*) FILTER (WHERE created_at >= date_trunc('week', NOW())) AS created_this_week,
    COUNT(*) FILTER (WHERE created_at >= date_trunc('month', NOW())) AS created_this_month
FROM countries
WHERE deleted_at IS NULL;

-- name: GetCountryByIDWithTrashed :one
-- Includes soft-deleted rows: for nested relations and trash actions.
SELECT *
FROM countries
WHERE id = $1;

-- name: RestoreCountry :execrows
-- Undo a soft delete. 0 rows: no soft-deleted row with this id.
UPDATE countries
SET deleted_at = NULL,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NOT NULL;

-- name: ForceDeleteCountry :execrows
-- Permanent delete, only for a row that is already soft-deleted.
DELETE FROM countries
WHERE id = $1 AND deleted_at IS NOT NULL;
