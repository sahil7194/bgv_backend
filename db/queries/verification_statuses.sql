-- ==========================================
-- VERIFICATION_STATUSES
-- ==========================================

-- name: CreateVerificationStatus :one
INSERT INTO verification_statuses (
    title,
    description,
    type,
    show_on_report,
    status_type
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING *;

-- name: GetInitialVerificationStatus :one
-- The status new checks start in: the oldest live, active check status
-- (status_type 'verification') of type 'pending' (seeded as "New").
SELECT id
FROM verification_statuses
WHERE deleted_at IS NULL AND is_active AND status_type = 'verification' AND type = 'pending'
ORDER BY id
LIMIT 1;

-- name: GetInitialEmployeeStatus :one
-- The status new employees start in: the oldest live, active employee status
-- (status_type 'employee') of type 'pending' (seeded as "Created").
SELECT id
FROM verification_statuses
WHERE deleted_at IS NULL AND is_active AND status_type = 'employee' AND type = 'pending'
ORDER BY id
LIMIT 1;

-- name: GetVerificationStatusByID :one
SELECT *
FROM verification_statuses
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListVerificationStatuses :many
-- Paginated list. All filters are optional (pass NULL to skip).
-- trashed: NULL = live rows, 'only' = soft-deleted rows, 'with' = both.
SELECT *
FROM verification_statuses
WHERE CASE sqlc.narg('trashed')::text
        WHEN 'only' THEN deleted_at IS NOT NULL
        WHEN 'with' THEN TRUE
        ELSE deleted_at IS NULL
      END
  AND (sqlc.narg('search')::text IS NULL
       OR title ILIKE '%' || sqlc.narg('search') || '%'
       OR description ILIKE '%' || sqlc.narg('search') || '%')
  AND (sqlc.narg('type')::text IS NULL OR type = sqlc.narg('type'))
  AND (sqlc.narg('status_type')::text IS NULL OR status_type = sqlc.narg('status_type'))
  AND (sqlc.narg('is_active')::boolean IS NULL OR is_active = sqlc.narg('is_active'))
ORDER BY title, id
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountVerificationStatuses :one
-- Total rows for the same filters as ListVerificationStatuses (for pagination metadata).
SELECT COUNT(*)
FROM verification_statuses
WHERE CASE sqlc.narg('trashed')::text
        WHEN 'only' THEN deleted_at IS NOT NULL
        WHEN 'with' THEN TRUE
        ELSE deleted_at IS NULL
      END
  AND (sqlc.narg('search')::text IS NULL
       OR title ILIKE '%' || sqlc.narg('search') || '%'
       OR description ILIKE '%' || sqlc.narg('search') || '%')
  AND (sqlc.narg('type')::text IS NULL OR type = sqlc.narg('type'))
  AND (sqlc.narg('status_type')::text IS NULL OR status_type = sqlc.narg('status_type'))
  AND (sqlc.narg('is_active')::boolean IS NULL OR is_active = sqlc.narg('is_active'));

-- name: UpdateVerificationStatus :one
-- Partial update: NULL params keep the existing value.
UPDATE verification_statuses
SET title = COALESCE(sqlc.narg('title'), title),
    description = COALESCE(sqlc.narg('description'), description),
    type = COALESCE(sqlc.narg('type'), type),
    show_on_report = COALESCE(sqlc.narg('show_on_report'), show_on_report),
    status_type = COALESCE(sqlc.narg('status_type'), status_type),
    updated_at = NOW()
WHERE id = sqlc.arg('id') AND deleted_at IS NULL
RETURNING *;

-- name: SetVerificationStatusActive :exec
-- Soft delete (false) / restore (true).
UPDATE verification_statuses
SET is_active = $2,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;

-- name: DeleteVerificationStatus :exec
-- Soft delete: sets deleted_at; every other query skips the row.
UPDATE verification_statuses
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetVerificationStatusStats :one
SELECT
    COUNT(*) AS total,
    COUNT(*) FILTER (WHERE is_active) AS active,
    COUNT(*) FILTER (WHERE NOT is_active) AS inactive,
    COUNT(*) FILTER (WHERE created_at >= date_trunc('day', NOW())) AS created_today,
    COUNT(*) FILTER (WHERE created_at >= date_trunc('week', NOW())) AS created_this_week,
    COUNT(*) FILTER (WHERE created_at >= date_trunc('month', NOW())) AS created_this_month
FROM verification_statuses
WHERE deleted_at IS NULL;

-- name: CountVerificationStatusesByType :many
SELECT type, COUNT(*) AS verification_statuses_count
FROM verification_statuses
WHERE deleted_at IS NULL
GROUP BY type
ORDER BY verification_statuses_count DESC, type;

-- name: GetVerificationStatusByIDWithTrashed :one
-- Includes soft-deleted rows: for nested relations and trash actions.
SELECT *
FROM verification_statuses
WHERE id = $1;

-- name: RestoreVerificationStatus :execrows
-- Undo a soft delete. 0 rows: no soft-deleted row with this id.
UPDATE verification_statuses
SET deleted_at = NULL,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NOT NULL;

-- name: ForceDeleteVerificationStatus :execrows
-- Permanent delete, only for a row that is already soft-deleted.
DELETE FROM verification_statuses
WHERE id = $1 AND deleted_at IS NOT NULL;
