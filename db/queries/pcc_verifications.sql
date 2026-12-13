-- ==========================================
-- PCC_VERIFICATIONS
-- ==========================================

-- name: CreatePccVerification :one
INSERT INTO pcc_verifications (
    employee_id,
    verification_status_id,
    client_review,
    initiated_at
) VALUES (
    $1, $2, $3, $4
)
RETURNING *;

-- name: GetPccVerificationByID :one
SELECT *
FROM pcc_verifications
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListPccVerifications :many
-- Paginated list. All filters are optional (pass NULL to skip).
-- trashed: NULL = live rows, 'only' = soft-deleted rows, 'with' = both.
SELECT *
FROM pcc_verifications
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

-- name: CountPccVerifications :one
-- Total rows for the same filters as ListPccVerifications (for pagination metadata).
SELECT COUNT(*)
FROM pcc_verifications
WHERE CASE sqlc.narg('trashed')::text
        WHEN 'only' THEN deleted_at IS NOT NULL
        WHEN 'with' THEN TRUE
        ELSE deleted_at IS NULL
      END
  AND (sqlc.narg('employee_id')::int IS NULL OR employee_id = sqlc.narg('employee_id'))
  AND (sqlc.narg('verification_status_id')::int IS NULL OR verification_status_id = sqlc.narg('verification_status_id'))
  AND (sqlc.narg('is_initiated')::boolean IS NULL OR (initiated_at IS NOT NULL) = sqlc.narg('is_initiated'));

-- name: UpdatePccVerification :one
-- Partial update: NULL params keep the existing value.
UPDATE pcc_verifications
SET employee_id = COALESCE(sqlc.narg('employee_id'), employee_id),
    verification_status_id = COALESCE(sqlc.narg('verification_status_id'), verification_status_id),
    client_review = COALESCE(sqlc.narg('client_review'), client_review),
    initiated_at = COALESCE(sqlc.narg('initiated_at'), initiated_at),
    updated_at = NOW()
WHERE id = sqlc.arg('id') AND deleted_at IS NULL
RETURNING *;

-- name: DeletePccVerification :exec
-- Soft delete: sets deleted_at; every other query skips the row.
UPDATE pcc_verifications
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetPccVerificationStats :one
SELECT
    COUNT(*) AS total,
    COUNT(*) FILTER (WHERE initiated_at IS NOT NULL) AS initiated,
    COUNT(*) FILTER (WHERE initiated_at IS NULL) AS not_initiated,
    COUNT(*) FILTER (WHERE created_at >= date_trunc('day', NOW())) AS created_today,
    COUNT(*) FILTER (WHERE created_at >= date_trunc('week', NOW())) AS created_this_week,
    COUNT(*) FILTER (WHERE created_at >= date_trunc('month', NOW())) AS created_this_month
FROM pcc_verifications
WHERE deleted_at IS NULL;

-- name: CountPccVerificationsByStatus :many
SELECT p.id AS verification_status_id, p.title AS verification_status_title, COUNT(c.id) AS pcc_verifications_count
FROM verification_statuses p
LEFT JOIN pcc_verifications c ON c.verification_status_id = p.id AND c.deleted_at IS NULL
WHERE p.deleted_at IS NULL AND p.status_type = 'verification'
GROUP BY p.id, p.title
ORDER BY pcc_verifications_count DESC, p.title;

-- name: GetPccVerificationsByEmployee :many
SELECT *
FROM pcc_verifications
WHERE employee_id = $1 AND deleted_at IS NULL
ORDER BY created_at DESC, id DESC;

-- name: RestorePccVerification :execrows
-- Undo a soft delete. 0 rows: no soft-deleted row with this id.
UPDATE pcc_verifications
SET deleted_at = NULL,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NOT NULL;

-- name: ForceDeletePccVerification :execrows
-- Permanent delete, only for a row that is already soft-deleted.
DELETE FROM pcc_verifications
WHERE id = $1 AND deleted_at IS NOT NULL;
