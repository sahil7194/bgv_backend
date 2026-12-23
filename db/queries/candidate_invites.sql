-- ==========================================
-- CANDIDATE INVITES (candidate form)
-- ==========================================

-- name: CreateCandidateInvite :one
-- sent_by is the staff user who sent it, sent_by_client_id the client (one of them).
INSERT INTO candidate_invites (employee_id, token_hash, expires_at, sent_by, sent_by_client_id)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ReplaceOpenCandidateInvites :exec
-- A new invite replaces the employee's older open ones: their links stop working.
UPDATE candidate_invites
SET status = 'replaced', updated_at = NOW()
WHERE employee_id = $1 AND status = 'open';

-- name: GetCandidateInviteByTokenHash :one
-- The invite a link points at. Replaced invites and deleted employees are not found.
SELECT ci.*
FROM candidate_invites ci
JOIN employees e ON e.id = ci.employee_id AND e.deleted_at IS NULL
WHERE ci.token_hash = $1 AND ci.status <> 'replaced';

-- name: GetLatestCandidateInvite :one
SELECT *
FROM candidate_invites
WHERE employee_id = $1
ORDER BY id DESC
LIMIT 1;

-- name: SubmitCandidateInvite :one
UPDATE candidate_invites
SET status = 'submitted',
    submitted_at = NOW(),
    reference = sqlc.arg('reference'),
    consent_text_version = sqlc.arg('consent_text_version'),
    consent_ip = sqlc.arg('consent_ip'),
    consent_user_agent = sqlc.arg('consent_user_agent'),
    updated_at = NOW()
WHERE id = sqlc.arg('id') AND status = 'open'
RETURNING *;

-- name: ListInviteCandidates :many
-- Employees waiting for the candidate form (overall status = status_id, i.e.
-- Created), with their latest invite. invite_id is 0 when none was sent yet.
SELECT e.id AS employee_id,
       e.first_name,
       e.last_name,
       e.email,
       e.company_id,
       e.lot_id,
       COALESCE(li.id, 0)::int AS invite_id,
       COALESCE(li.status, '')::text AS invite_status,
       li.sent_at,
       li.expires_at,
       COALESCE(li.email_status, 'not_sent')::text AS email_status,
       li.email_error,
       COALESCE(li.sent_by_name, '')::text AS sent_by_name,
       COALESCE(li.send_count, 0)::int AS send_count
FROM employees e
LEFT JOIN LATERAL (
    SELECT ci.id, ci.status, ci.sent_at, ci.expires_at, ci.email_status, ci.email_error,
           COALESCE(TRIM(u.first_name || ' ' || COALESCE(u.last_name, '')), TRIM(cl.first_name || ' ' || COALESCE(cl.last_name, '')))::text AS sent_by_name,
           (SELECT COUNT(*) FROM candidate_invites c2 WHERE c2.employee_id = e.id) AS send_count
    FROM candidate_invites ci
    LEFT JOIN users u ON u.id = ci.sent_by
    LEFT JOIN clients cl ON cl.id = ci.sent_by_client_id
    WHERE ci.employee_id = e.id
    ORDER BY ci.id DESC
    LIMIT 1
) li ON TRUE
WHERE e.deleted_at IS NULL
  AND e.verification_status_id = sqlc.arg('status_id')
  AND (sqlc.narg('search')::text IS NULL
       OR e.first_name ILIKE '%' || sqlc.narg('search') || '%'
       OR e.last_name ILIKE '%' || sqlc.narg('search') || '%'
       OR e.email ILIKE '%' || sqlc.narg('search') || '%')
  AND (sqlc.narg('company_id')::int IS NULL OR e.company_id = sqlc.narg('company_id'))
  AND (sqlc.narg('lot_id')::int IS NULL OR e.lot_id = sqlc.narg('lot_id'))
  AND (sqlc.narg('lot_ids')::int[] IS NULL OR e.lot_id = ANY (sqlc.narg('lot_ids')::int[]))
  AND (sqlc.narg('sent')::boolean IS NULL OR (li.id IS NOT NULL) = sqlc.narg('sent'))
ORDER BY e.created_at DESC, e.id DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountInviteCandidates :one
-- Rows for the same filters as ListInviteCandidates, split by sent / not sent.
SELECT COUNT(*) AS total,
       COUNT(*) FILTER (WHERE EXISTS (SELECT 1 FROM candidate_invites ci WHERE ci.employee_id = e.id)) AS sent
FROM employees e
WHERE e.deleted_at IS NULL
  AND e.verification_status_id = sqlc.arg('status_id')
  AND (sqlc.narg('search')::text IS NULL
       OR e.first_name ILIKE '%' || sqlc.narg('search') || '%'
       OR e.last_name ILIKE '%' || sqlc.narg('search') || '%'
       OR e.email ILIKE '%' || sqlc.narg('search') || '%')
  AND (sqlc.narg('company_id')::int IS NULL OR e.company_id = sqlc.narg('company_id'))
  AND (sqlc.narg('lot_id')::int IS NULL OR e.lot_id = sqlc.narg('lot_id'))
  AND (sqlc.narg('lot_ids')::int[] IS NULL OR e.lot_id = ANY (sqlc.narg('lot_ids')::int[]));

-- name: GetEmployeeStatusByTitle :one
SELECT id
FROM verification_statuses
WHERE deleted_at IS NULL AND status_type = 'employee' AND title = $1
ORDER BY id
LIMIT 1;

-- name: SetEmployeeVerificationStatus :exec
UPDATE employees
SET verification_status_id = $2, updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;

-- name: UpdateEmployeeProfile :exec
-- Personal details from the candidate form.
UPDATE employees
SET first_name = sqlc.arg('first_name'),
    last_name = sqlc.arg('last_name'),
    father_name = sqlc.narg('father_name'),
    date_of_birth = sqlc.narg('date_of_birth'),
    gender = sqlc.narg('gender'),
    marital_status = sqlc.narg('marital_status'),
    nationality = sqlc.narg('nationality'),
    mobile = sqlc.narg('mobile'),
    photo_file = sqlc.narg('photo_file'),
    updated_at = NOW()
WHERE id = sqlc.arg('id') AND deleted_at IS NULL;

-- ==========================================
-- CANDIDATE FORM STEPS
-- ==========================================

-- name: ListCandidateFormSteps :many
SELECT *
FROM candidate_form_steps
WHERE employee_id = $1
ORDER BY id;

-- name: GetCandidateFormStep :one
SELECT *
FROM candidate_form_steps
WHERE employee_id = $1 AND step = $2;

-- name: UpsertCandidateFormStep :one
INSERT INTO candidate_form_steps (employee_id, step, status, data, invite_id, saved_at)
VALUES ($1, $2, $3, $4, $5, NOW())
ON CONFLICT (employee_id, step) DO UPDATE
SET status = EXCLUDED.status,
    data = EXCLUDED.data,
    invite_id = EXCLUDED.invite_id,
    saved_at = NOW()
RETURNING *;

-- ==========================================
-- CANDIDATE UPLOADS
-- ==========================================

-- name: CreateCandidateUpload :one
INSERT INTO candidate_uploads (employee_id, invite_id, path, name, size, content_type)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: ListCandidateUploadsByPaths :many
SELECT *
FROM candidate_uploads
WHERE employee_id = $1 AND path = ANY(sqlc.arg('paths')::text[]);

-- name: CountCandidateUploadsSince :one
SELECT COUNT(*)
FROM candidate_uploads
WHERE invite_id = $1 AND created_at > $2;

-- ==========================================
-- AUDIT
-- ==========================================

-- name: CreateCandidateInviteEvent :exec
INSERT INTO candidate_invite_events (invite_id, action, step, ip, user_agent)
VALUES ($1, $2, $3, $4, $5);

-- ==========================================
-- LOOKUPS for the form's dropdowns: live, active rows, id and name only
-- ==========================================

-- name: LookupStates :many
SELECT id, name FROM states WHERE deleted_at IS NULL AND is_active ORDER BY name;

-- name: LookupDistricts :many
SELECT id, name FROM districts WHERE deleted_at IS NULL AND is_active AND state_id = $1 ORDER BY name;

-- name: LookupCountries :many
SELECT id, name FROM countries WHERE deleted_at IS NULL AND is_active ORDER BY name;

-- name: DistrictInState :one
SELECT EXISTS (
    SELECT 1 FROM districts WHERE id = $1 AND state_id = $2 AND deleted_at IS NULL
)::boolean;

-- name: GetCompanyHRContact :one
-- Who the candidate can ask for help: the company's HR contact, else its
-- Primary SPOC, else any active contact with an email.
SELECT c.name, c.email
FROM contacts c
JOIN contact_types t ON t.id = c.contact_type_id
WHERE c.company_id = $1 AND c.deleted_at IS NULL AND c.is_active AND c.email IS NOT NULL
ORDER BY CASE t.name WHEN 'HR' THEN 0 WHEN 'Primary SPOC' THEN 1 ELSE 2 END, c.id
LIMIT 1;

-- name: CountCandidateInvitesForEmployee :one
SELECT COUNT(*)::int FROM candidate_invites WHERE employee_id = $1;
