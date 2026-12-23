-- ==========================================
-- DASHBOARD, RECENT VERIFICATIONS, SEARCH
-- ==========================================

-- name: DashboardCheckCounts :many
-- Live verification records per check type and rank (see verification_check_ranks),
-- for employees in scope.
SELECT r.kind, r.rank, COUNT(*) AS total
FROM verification_check_ranks r
JOIN employees e ON e.id = r.employee_id AND e.deleted_at IS NULL
WHERE (sqlc.narg('company_id')::int IS NULL OR e.company_id = sqlc.narg('company_id'))
  AND (sqlc.narg('lot_id')::int IS NULL OR e.lot_id = sqlc.narg('lot_id'))
  AND (sqlc.narg('lot_ids')::int[] IS NULL OR e.lot_id = ANY (sqlc.narg('lot_ids')::int[]))
GROUP BY r.kind, r.rank;

-- name: CountCompaniesInScope :one
-- Live companies; narrowed to the given company, or to the company owning the given lot.
SELECT COUNT(*)
FROM companies c
WHERE c.deleted_at IS NULL
  AND (sqlc.narg('company_id')::int IS NULL OR c.id = sqlc.narg('company_id'))
  AND (sqlc.narg('lot_id')::int IS NULL
       OR c.id IN (SELECT l.company_id FROM lots l WHERE l.id = sqlc.narg('lot_id') AND l.deleted_at IS NULL));

-- name: RecentVerifications :many
-- Newest live verification records across all eight check types.
WITH v AS (
    SELECT 'identity'::text AS kind, id, employee_id, verification_status_id, client_review, initiated_at, created_at FROM identity_verifications WHERE deleted_at IS NULL
    UNION ALL
    SELECT 'education'::text, id, employee_id, verification_status_id, client_review, initiated_at, created_at FROM education_verifications WHERE deleted_at IS NULL
    UNION ALL
    SELECT 'address'::text, id, employee_id, verification_status_id, client_review, initiated_at, created_at FROM address_verifications WHERE deleted_at IS NULL
    UNION ALL
    SELECT 'icr'::text, id, employee_id, verification_status_id, client_review, initiated_at, created_at FROM icr_verifications WHERE deleted_at IS NULL
    UNION ALL
    SELECT 'pcc'::text, id, employee_id, verification_status_id, client_review, initiated_at, created_at FROM pcc_verifications WHERE deleted_at IS NULL
    UNION ALL
    SELECT 'employment'::text, id, employee_id, verification_status_id, client_review, initiated_at, created_at FROM employment_verifications WHERE deleted_at IS NULL
    UNION ALL
    SELECT 'reference'::text, id, employee_id, verification_status_id, client_review, initiated_at, created_at FROM reference_verifications WHERE deleted_at IS NULL
    UNION ALL
    SELECT 'document'::text, id, employee_id, verification_status_id, client_review, initiated_at, created_at FROM document_verifications WHERE deleted_at IS NULL
)
SELECT v.kind,
       v.id,
       v.client_review,
       v.initiated_at,
       e.id AS employee_id,
       e.first_name,
       e.last_name,
       e.email,
       e.mobile,
       c.id AS company_id,
       c.name AS company_name,
       l.id AS lot_id,
       l.name AS lot_name,
       s.id AS status_id,
       s.title AS status_title
FROM v
JOIN employees e ON e.id = v.employee_id AND e.deleted_at IS NULL
JOIN companies c ON c.id = e.company_id
LEFT JOIN lots l ON l.id = e.lot_id
JOIN verification_statuses s ON s.id = v.verification_status_id
WHERE (sqlc.narg('company_id')::int IS NULL OR e.company_id = sqlc.narg('company_id'))
  AND (sqlc.narg('lot_id')::int IS NULL OR e.lot_id = sqlc.narg('lot_id'))
  AND (sqlc.narg('lot_ids')::int[] IS NULL OR e.lot_id = ANY (sqlc.narg('lot_ids')::int[]))
ORDER BY COALESCE(v.initiated_at, v.created_at) DESC, v.created_at DESC, v.id DESC
LIMIT sqlc.arg('limit');

-- name: EmployeeCheckProgress :many
-- Per check type: an employee's live records and how many are cleared (rank 1).
SELECT kind, COUNT(*) AS total, COUNT(*) FILTER (WHERE rank = 1) AS cleared
FROM verification_check_ranks
WHERE employee_id = $1
GROUP BY kind;

-- name: SearchEmployees :many
-- pattern is an ILIKE pattern, e.g. '%asha%'.
SELECT e.id, e.first_name, e.last_name, e.email, c.id AS company_id, c.name AS company_name
FROM employees e
JOIN companies c ON c.id = e.company_id
WHERE e.deleted_at IS NULL
  AND (e.first_name || ' ' || COALESCE(e.last_name, '') ILIKE sqlc.arg('pattern')
       OR e.email ILIKE sqlc.arg('pattern')
       OR e.mobile ILIKE sqlc.arg('pattern'))
ORDER BY e.first_name, e.last_name, e.id
LIMIT sqlc.arg('limit');

-- name: SearchCompanies :many
SELECT id, name
FROM companies
WHERE deleted_at IS NULL
  AND (name ILIKE sqlc.arg('pattern') OR official_name ILIKE sqlc.arg('pattern'))
ORDER BY name, id
LIMIT sqlc.arg('limit');

-- name: SearchLots :many
SELECT l.id, l.name, c.id AS company_id, c.name AS company_name
FROM lots l
JOIN companies c ON c.id = l.company_id
WHERE l.deleted_at IS NULL
  AND l.name ILIKE sqlc.arg('pattern')
ORDER BY l.name, l.id
LIMIT sqlc.arg('limit');
