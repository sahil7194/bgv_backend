-- ==========================================
-- REFERENCE_VERIFICATIONS
-- ==========================================

-- name: CreateReferenceVerification :one
INSERT INTO reference_verifications (
    employee_id,
    verification_status_id,
    client_review,
    initiated_at
) VALUES (
    $1, $2, $3, $4
)
RETURNING *;

-- name: GetReferenceVerificationByID :one
SELECT *
FROM reference_verifications
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListReferenceVerifications :many
-- Paginated list. All filters are optional (pass NULL to skip).
-- trashed: NULL = live rows, 'only' = soft-deleted rows, 'with' = both.
SELECT *
FROM reference_verifications
WHERE CASE sqlc.narg('trashed')::text
        WHEN 'only' THEN deleted_at IS NOT NULL
        WHEN 'with' THEN TRUE
        ELSE deleted_at IS NULL
      END
  AND (sqlc.narg('employee_id')::int IS NULL OR employee_id = sqlc.narg('employee_id'))
  AND (sqlc.narg('verification_status_id')::int IS NULL OR verification_status_id = sqlc.narg('verification_status_id'))
  AND (sqlc.narg('is_initiated')::boolean IS NULL OR (initiated_at IS NOT NULL) = sqlc.narg('is_initiated'))
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountReferenceVerifications :one
-- Total rows for the same filters as ListReferenceVerifications (for pagination metadata).
SELECT COUNT(*)
FROM reference_verifications
WHERE CASE sqlc.narg('trashed')::text
        WHEN 'only' THEN deleted_at IS NOT NULL
        WHEN 'with' THEN TRUE
        ELSE deleted_at IS NULL
      END
  AND (sqlc.narg('employee_id')::int IS NULL OR employee_id = sqlc.narg('employee_id'))
  AND (sqlc.narg('verification_status_id')::int IS NULL OR verification_status_id = sqlc.narg('verification_status_id'))
  AND (sqlc.narg('is_initiated')::boolean IS NULL OR (initiated_at IS NOT NULL) = sqlc.narg('is_initiated'));

-- name: UpdateReferenceVerification :one
-- Partial update: NULL params keep the existing value.
UPDATE reference_verifications
SET employee_id = COALESCE(sqlc.narg('employee_id'), employee_id),
    verification_status_id = COALESCE(sqlc.narg('verification_status_id'), verification_status_id),
    client_review = COALESCE(sqlc.narg('client_review'), client_review),
    initiated_at = COALESCE(sqlc.narg('initiated_at'), initiated_at),
    updated_at = NOW()
WHERE id = sqlc.arg('id') AND deleted_at IS NULL
RETURNING *;

-- name: DeleteReferenceVerification :exec
-- Soft delete: sets deleted_at; every other query skips the row.
UPDATE reference_verifications
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetReferenceVerificationStats :one
SELECT
    COUNT(*) AS total,
    COUNT(*) FILTER (WHERE initiated_at IS NOT NULL) AS initiated,
    COUNT(*) FILTER (WHERE initiated_at IS NULL) AS not_initiated,
    COUNT(*) FILTER (WHERE created_at >= date_trunc('day', NOW())) AS created_today,
    COUNT(*) FILTER (WHERE created_at >= date_trunc('week', NOW())) AS created_this_week,
    COUNT(*) FILTER (WHERE created_at >= date_trunc('month', NOW())) AS created_this_month
FROM reference_verifications
WHERE deleted_at IS NULL;

-- name: CountReferenceVerificationsByStatus :many
SELECT p.id AS verification_status_id, p.title AS verification_status_title, COUNT(c.id) AS reference_verifications_count
FROM verification_statuses p
LEFT JOIN reference_verifications c ON c.verification_status_id = p.id AND c.deleted_at IS NULL
WHERE p.deleted_at IS NULL AND p.status_type = 'verification'
GROUP BY p.id, p.title
ORDER BY reference_verifications_count DESC, p.title;

-- name: GetReferenceVerificationsByEmployee :many
SELECT *
FROM reference_verifications
WHERE employee_id = $1 AND deleted_at IS NULL
ORDER BY created_at DESC, id DESC;

-- name: RestoreReferenceVerification :execrows
-- Undo a soft delete. 0 rows: no soft-deleted row with this id.
UPDATE reference_verifications
SET deleted_at = NULL,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NOT NULL;

-- name: ForceDeleteReferenceVerification :execrows
-- Permanent delete, only for a row that is already soft-deleted.
DELETE FROM reference_verifications
WHERE id = $1 AND deleted_at IS NOT NULL;
