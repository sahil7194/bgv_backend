-- Counts behind the stats endpoints (GET /api/companies/{id}/stats, /api/lots/stats,
-- /api/verifications/{type}/status-counts). Ranks come from verification_check_ranks:
-- 0 = no records yet, 1 cleared … 7 discrepancy.

-- name: EmployeeRankCountsByLot :many
-- Live employees per lot and worst check rank (0 when they have no records), for one
-- company and/or the given lots. Pass NULL to skip a filter.
SELECT e.lot_id,
       COALESCE(w.rank, 0)::int AS rank,
       COUNT(*)::bigint AS employees
FROM employees e
LEFT JOIN LATERAL (
    SELECT MAX(r.rank) AS rank
    FROM verification_check_ranks r
    WHERE r.employee_id = e.id
) w ON TRUE
WHERE e.deleted_at IS NULL
  AND (sqlc.narg('company_id')::int IS NULL OR e.company_id = sqlc.narg('company_id'))
  AND (sqlc.narg('lot_ids')::int[] IS NULL OR e.lot_id = ANY (sqlc.narg('lot_ids')::int[]))
GROUP BY e.lot_id, COALESCE(w.rank, 0);

-- name: VerificationRecordCountsByStatus :many
-- Live records of one check type per verification status, for an employee, company
-- and/or lot (NULL skips a filter). Records of deleted employees are left out.
SELECT v.verification_status_id, COUNT(*)::bigint AS records
FROM (
    SELECT 'identity'::text AS kind, employee_id, verification_status_id FROM identity_verifications WHERE deleted_at IS NULL
    UNION ALL
    SELECT 'education'::text, employee_id, verification_status_id FROM education_verifications WHERE deleted_at IS NULL
    UNION ALL
    SELECT 'address'::text, employee_id, verification_status_id FROM address_verifications WHERE deleted_at IS NULL
    UNION ALL
    SELECT 'icr'::text, employee_id, verification_status_id FROM icr_verifications WHERE deleted_at IS NULL
    UNION ALL
    SELECT 'pcc'::text, employee_id, verification_status_id FROM pcc_verifications WHERE deleted_at IS NULL
    UNION ALL
    SELECT 'employment'::text, employee_id, verification_status_id FROM employment_verifications WHERE deleted_at IS NULL
    UNION ALL
    SELECT 'reference'::text, employee_id, verification_status_id FROM reference_verifications WHERE deleted_at IS NULL
    UNION ALL
    SELECT 'document'::text, employee_id, verification_status_id FROM document_verifications WHERE deleted_at IS NULL
) v
JOIN employees e ON e.id = v.employee_id AND e.deleted_at IS NULL
WHERE v.kind = sqlc.arg('kind')::text
  AND (sqlc.narg('employee_id')::int IS NULL OR v.employee_id = sqlc.narg('employee_id'))
  AND (sqlc.narg('company_id')::int IS NULL OR e.company_id = sqlc.narg('company_id'))
  AND (sqlc.narg('lot_id')::int IS NULL OR e.lot_id = sqlc.narg('lot_id'))
GROUP BY v.verification_status_id;

-- name: ListActiveVerificationStatuses :many
-- Every active check status (status_type 'verification'), in the order the
-- status tabs show them. Employee statuses never apply to a check.
SELECT id, title, type
FROM verification_statuses
WHERE deleted_at IS NULL AND is_active AND status_type = 'verification'
ORDER BY title, id;
