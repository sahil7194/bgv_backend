-- ==========================================
-- EMPLOYEES
-- ==========================================

-- name: CreateEmployee :one
INSERT INTO employees (
    first_name,
    last_name,
    gender,
    date_of_birth,
    email,
    mobile,
    company_id,
    lot_id,
    verification_status_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING id, first_name, last_name, gender, date_of_birth, email, mobile, company_id, lot_id, is_active, created_at, updated_at, deleted_at, verification_status_id, father_name, marital_status, nationality, photo_file;

-- name: GetEmployeeByID :one
SELECT id, first_name, last_name, gender, date_of_birth, email, mobile, company_id, lot_id, is_active, created_at, updated_at, deleted_at, verification_status_id, father_name, marital_status, nationality, photo_file
FROM employees
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListEmployees :many
-- Paginated list. All filters are optional (pass NULL to skip).
-- trashed: NULL = live rows, 'only' = soft-deleted rows, 'with' = both.
SELECT id, first_name, last_name, gender, date_of_birth, email, mobile, company_id, lot_id, is_active, created_at, updated_at, deleted_at, verification_status_id, father_name, marital_status, nationality, photo_file
FROM employees
WHERE CASE sqlc.narg('trashed')::text
        WHEN 'only' THEN deleted_at IS NOT NULL
        WHEN 'with' THEN TRUE
        ELSE deleted_at IS NULL
      END
  AND (sqlc.narg('search')::text IS NULL
       OR first_name ILIKE '%' || sqlc.narg('search') || '%'
       OR last_name ILIKE '%' || sqlc.narg('search') || '%'
       OR email ILIKE '%' || sqlc.narg('search') || '%'
       OR mobile ILIKE '%' || sqlc.narg('search') || '%')
  AND (sqlc.narg('company_id')::int IS NULL OR company_id = sqlc.narg('company_id'))
  AND (sqlc.narg('lot_id')::int IS NULL OR lot_id = sqlc.narg('lot_id'))
  AND (sqlc.narg('lot_ids')::int[] IS NULL OR lot_id = ANY (sqlc.narg('lot_ids')::int[]))
  AND (sqlc.narg('verification_status_id')::int IS NULL OR verification_status_id = sqlc.narg('verification_status_id'))
  AND (sqlc.narg('is_active')::boolean IS NULL OR is_active = sqlc.narg('is_active'))
  -- Overall check status: worst rank in verification_check_ranks, 0 = no checks yet.
  AND (sqlc.narg('check_rank')::int IS NULL
       OR COALESCE((SELECT MAX(r.rank) FROM verification_check_ranks r WHERE r.employee_id = employees.id), 0) = sqlc.narg('check_rank'))
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountEmployees :one
-- Total rows for the same filters as ListEmployees (for pagination metadata).
SELECT COUNT(*)
FROM employees
WHERE CASE sqlc.narg('trashed')::text
        WHEN 'only' THEN deleted_at IS NOT NULL
        WHEN 'with' THEN TRUE
        ELSE deleted_at IS NULL
      END
  AND (sqlc.narg('search')::text IS NULL
       OR first_name ILIKE '%' || sqlc.narg('search') || '%'
       OR last_name ILIKE '%' || sqlc.narg('search') || '%'
       OR email ILIKE '%' || sqlc.narg('search') || '%'
       OR mobile ILIKE '%' || sqlc.narg('search') || '%')
  AND (sqlc.narg('company_id')::int IS NULL OR company_id = sqlc.narg('company_id'))
  AND (sqlc.narg('lot_id')::int IS NULL OR lot_id = sqlc.narg('lot_id'))
  AND (sqlc.narg('lot_ids')::int[] IS NULL OR lot_id = ANY (sqlc.narg('lot_ids')::int[]))
  AND (sqlc.narg('verification_status_id')::int IS NULL OR verification_status_id = sqlc.narg('verification_status_id'))
  AND (sqlc.narg('is_active')::boolean IS NULL OR is_active = sqlc.narg('is_active'))
  -- Overall check status: worst rank in verification_check_ranks, 0 = no checks yet.
  AND (sqlc.narg('check_rank')::int IS NULL
       OR COALESCE((SELECT MAX(r.rank) FROM verification_check_ranks r WHERE r.employee_id = employees.id), 0) = sqlc.narg('check_rank'));

-- name: UpdateEmployee :one
-- Partial update: NULL params keep the existing value.
UPDATE employees
SET first_name = COALESCE(sqlc.narg('first_name'), first_name),
    last_name = COALESCE(sqlc.narg('last_name'), last_name),
    gender = COALESCE(sqlc.narg('gender'), gender),
    date_of_birth = COALESCE(sqlc.narg('date_of_birth'), date_of_birth),
    email = COALESCE(sqlc.narg('email'), email),
    mobile = COALESCE(sqlc.narg('mobile'), mobile),
    company_id = COALESCE(sqlc.narg('company_id'), company_id),
    lot_id = COALESCE(sqlc.narg('lot_id'), lot_id),
    verification_status_id = COALESCE(sqlc.narg('verification_status_id'), verification_status_id),
    updated_at = NOW()
WHERE id = sqlc.arg('id') AND deleted_at IS NULL
RETURNING id, first_name, last_name, gender, date_of_birth, email, mobile, company_id, lot_id, is_active, created_at, updated_at, deleted_at, verification_status_id, father_name, marital_status, nationality, photo_file;

-- name: SetEmployeeActive :exec
-- Soft delete (false) / restore (true).
UPDATE employees
SET is_active = $2,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;

-- name: DeleteEmployee :exec
-- Soft delete: sets deleted_at; every other query skips the row.
UPDATE employees
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetEmployeeStats :one
SELECT
    COUNT(*) AS total,
    COUNT(*) FILTER (WHERE is_active) AS active,
    COUNT(*) FILTER (WHERE NOT is_active) AS inactive,
    COUNT(*) FILTER (WHERE created_at >= date_trunc('day', NOW())) AS created_today,
    COUNT(*) FILTER (WHERE created_at >= date_trunc('week', NOW())) AS created_this_week,
    COUNT(*) FILTER (WHERE created_at >= date_trunc('month', NOW())) AS created_this_month
FROM employees
WHERE deleted_at IS NULL;

-- name: CountEmployeesByCompany :many
SELECT p.id AS company_id, p.name AS company_name, COUNT(c.id) AS employees_count
FROM companies p
LEFT JOIN employees c ON c.company_id = p.id AND c.deleted_at IS NULL
WHERE p.deleted_at IS NULL
GROUP BY p.id, p.name
ORDER BY employees_count DESC, p.name;

-- name: CountEmployeesByLot :many
SELECT p.id AS lot_id, p.name AS lot_name, COUNT(c.id) AS employees_count
FROM lots p
LEFT JOIN employees c ON c.lot_id = p.id AND c.deleted_at IS NULL
WHERE p.deleted_at IS NULL
GROUP BY p.id, p.name
ORDER BY employees_count DESC, p.name;

-- name: GetEmployeeByEmail :one
SELECT id, first_name, last_name, gender, date_of_birth, email, mobile,
       company_id, lot_id, is_active, created_at, updated_at, deleted_at, verification_status_id, father_name, marital_status, nationality, photo_file
FROM employees
WHERE email = $1 AND deleted_at IS NULL;

-- name: GetEmployeeByIDWithTrashed :one
-- Includes soft-deleted rows: for nested relations and trash actions.
SELECT id, first_name, last_name, gender, date_of_birth, email, mobile, company_id, lot_id, is_active, created_at, updated_at, deleted_at, verification_status_id, father_name, marital_status, nationality, photo_file
FROM employees
WHERE id = $1;

-- name: RestoreEmployee :execrows
-- Undo a soft delete. 0 rows: no soft-deleted row with this id.
UPDATE employees
SET deleted_at = NULL,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NOT NULL;

-- name: ForceDeleteEmployee :execrows
-- Permanent delete, only for a row that is already soft-deleted.
DELETE FROM employees
WHERE id = $1 AND deleted_at IS NOT NULL;

-- name: EmployeeCheckRanks :many
-- Worst rank per employee and check type, for the employees in scope (verification summary).
SELECT r.employee_id, r.kind, MAX(r.rank)::int AS rank
FROM verification_check_ranks r
JOIN employees e ON e.id = r.employee_id AND e.deleted_at IS NULL
WHERE (sqlc.narg('company_id')::int IS NULL OR e.company_id = sqlc.narg('company_id'))
  AND (sqlc.narg('lot_id')::int IS NULL OR e.lot_id = sqlc.narg('lot_id'))
  AND (sqlc.narg('lot_ids')::int[] IS NULL OR e.lot_id = ANY (sqlc.narg('lot_ids')::int[]))
GROUP BY r.employee_id, r.kind;

-- name: CountEmployeesInScope :one
SELECT COUNT(*)
FROM employees
WHERE deleted_at IS NULL
  AND (sqlc.narg('company_id')::int IS NULL OR company_id = sqlc.narg('company_id'))
  AND (sqlc.narg('lot_id')::int IS NULL OR lot_id = sqlc.narg('lot_id'))
  AND (sqlc.narg('lot_ids')::int[] IS NULL OR lot_id = ANY (sqlc.narg('lot_ids')::int[]));

-- name: FilterEmployeeIDsInLots :many
-- The given employees that are live and in one of the given lots (client scope).
SELECT id FROM employees
WHERE id = ANY (sqlc.arg('ids')::int[]) AND deleted_at IS NULL AND lot_id = ANY (sqlc.arg('lot_ids')::int[]);
