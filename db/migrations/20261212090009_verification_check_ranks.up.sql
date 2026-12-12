-- One row per live verification record with its status ranked from best to worst,
-- for per-check and overall employee status (GET /api/verification-summary and
-- the check_status filter on /api/employees):
--   1 cleared, 2 closed (unable to verify, stopped), 3 initiated, 4 in progress,
--   5 on hold, 6 insufficient, 7 discrepancy.
-- Ranked by verification_statuses.type, falling back to the title when type is unset.
CREATE OR REPLACE VIEW verification_check_ranks AS
SELECT v.kind,
       v.employee_id,
       (CASE
            WHEN s.type = 'pending' THEN 3
            WHEN s.type = 'in_progress' THEN 4
            WHEN s.type = 'on_hold' THEN 5
            WHEN s.type = 'insufficient' THEN 6
            WHEN s.type = 'closed' AND (s.title || ' ' || COALESCE(s.show_on_report, '')) ILIKE '%discrepan%' THEN 7
            WHEN s.type = 'closed' AND (s.title || ' ' || COALESCE(s.show_on_report, '')) ILIKE '%clear%' THEN 1
            WHEN s.type = 'closed' THEN 2
            WHEN s.title ILIKE '%discrepan%' THEN 7
            WHEN s.title ILIKE '%insufficien%' THEN 6
            WHEN s.title ILIKE '%hold%' THEN 5
            WHEN s.title ILIKE '%progress%' THEN 4
            WHEN s.title ILIKE '%clear%' OR s.title ILIKE '%verified%' THEN 1
            ELSE 3
        END)::int AS rank
FROM (
    SELECT 'identity'::text AS kind, employee_id, verification_status_id FROM identity_verifications WHERE deleted_at IS NULL
    UNION ALL
    SELECT 'education'::text AS kind, employee_id, verification_status_id FROM education_verifications WHERE deleted_at IS NULL
    UNION ALL
    SELECT 'address'::text AS kind, employee_id, verification_status_id FROM address_verifications WHERE deleted_at IS NULL
    UNION ALL
    SELECT 'icr'::text AS kind, employee_id, verification_status_id FROM icr_verifications WHERE deleted_at IS NULL
    UNION ALL
    SELECT 'pcc'::text AS kind, employee_id, verification_status_id FROM pcc_verifications WHERE deleted_at IS NULL
    UNION ALL
    SELECT 'employment'::text AS kind, employee_id, verification_status_id FROM employment_verifications WHERE deleted_at IS NULL
    UNION ALL
    SELECT 'reference'::text AS kind, employee_id, verification_status_id FROM reference_verifications WHERE deleted_at IS NULL
    UNION ALL
    SELECT 'document'::text AS kind, employee_id, verification_status_id FROM document_verifications WHERE deleted_at IS NULL
) v
JOIN verification_statuses s ON s.id = v.verification_status_id;
