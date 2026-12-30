-- ==========================================
-- CLIENTS (client portal logins)
-- Reads exclude the password column; use GetClientByEmailForAuth for login.
-- ==========================================

-- name: CreateClient :one
INSERT INTO clients (first_name, last_name, email, mobile, password, company_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, first_name, last_name, email, mobile, company_id, is_active, last_login_at, created_at, updated_at, deleted_at;

-- name: GetClientByID :one
SELECT id, first_name, last_name, email, mobile, company_id, is_active, last_login_at, created_at, updated_at, deleted_at
FROM clients
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetClientByEmailForAuth :one
SELECT id, email, password, is_active
FROM clients
WHERE email = $1 AND deleted_at IS NULL;

-- name: ListClients :many
-- Paginated list. All filters are optional (pass NULL to skip).
-- trashed: NULL = live rows, 'only' = soft-deleted rows, 'with' = both.
SELECT id, first_name, last_name, email, mobile, company_id, is_active, last_login_at, created_at, updated_at, deleted_at
FROM clients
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
  AND (sqlc.narg('lot_id')::int IS NULL
       OR id IN (SELECT cl.client_id FROM client_lots cl
                 JOIN lots l ON l.id = cl.lot_id AND l.deleted_at IS NULL
                 WHERE cl.lot_id = sqlc.narg('lot_id') AND l.company_id = clients.company_id))
  AND (sqlc.narg('is_active')::boolean IS NULL OR is_active = sqlc.narg('is_active'))
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountClients :one
SELECT COUNT(*)
FROM clients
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
  AND (sqlc.narg('lot_id')::int IS NULL
       OR id IN (SELECT cl.client_id FROM client_lots cl
                 JOIN lots l ON l.id = cl.lot_id AND l.deleted_at IS NULL
                 WHERE cl.lot_id = sqlc.narg('lot_id') AND l.company_id = clients.company_id))
  AND (sqlc.narg('is_active')::boolean IS NULL OR is_active = sqlc.narg('is_active'));

-- name: ClientStats :one
-- Clients per status for the same search, company_id and lot_id filters as ListClients.
SELECT COUNT(*) FILTER (WHERE deleted_at IS NULL) AS total,
       COUNT(*) FILTER (WHERE deleted_at IS NULL AND is_active) AS active,
       COUNT(*) FILTER (WHERE deleted_at IS NULL AND NOT is_active) AS inactive,
       COUNT(*) FILTER (WHERE deleted_at IS NOT NULL) AS deleted,
       COUNT(*) FILTER (WHERE deleted_at IS NULL AND last_login_at IS NULL) AS never_signed_in
FROM clients
WHERE (sqlc.narg('search')::text IS NULL
       OR first_name ILIKE '%' || sqlc.narg('search') || '%'
       OR last_name ILIKE '%' || sqlc.narg('search') || '%'
       OR email ILIKE '%' || sqlc.narg('search') || '%'
       OR mobile ILIKE '%' || sqlc.narg('search') || '%')
  AND (sqlc.narg('company_id')::int IS NULL OR company_id = sqlc.narg('company_id'))
  AND (sqlc.narg('lot_id')::int IS NULL
       OR id IN (SELECT cl.client_id FROM client_lots cl
                 JOIN lots l ON l.id = cl.lot_id AND l.deleted_at IS NULL
                 WHERE cl.lot_id = sqlc.narg('lot_id') AND l.company_id = clients.company_id));

-- name: UpdateClient :one
-- Partial update: NULL params keep the existing value; clear_* empties an optional one.
UPDATE clients
SET first_name = COALESCE(sqlc.narg('first_name'), first_name),
    last_name = CASE WHEN sqlc.arg('clear_last_name')::boolean THEN NULL ELSE COALESCE(sqlc.narg('last_name'), last_name) END,
    email = COALESCE(sqlc.narg('email'), email),
    mobile = CASE WHEN sqlc.arg('clear_mobile')::boolean THEN NULL ELSE COALESCE(sqlc.narg('mobile'), mobile) END,
    company_id = COALESCE(sqlc.narg('company_id'), company_id),
    updated_at = NOW()
WHERE id = sqlc.arg('id') AND deleted_at IS NULL
RETURNING id, first_name, last_name, email, mobile, company_id, is_active, last_login_at, created_at, updated_at, deleted_at;

-- name: UpdateClientPassword :exec
UPDATE clients SET password = $2, updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL;

-- name: SetClientActive :exec
UPDATE clients SET is_active = $2, updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL;

-- name: SetClientLastLogin :exec
UPDATE clients SET last_login_at = NOW() WHERE id = $1;

-- name: DeleteClient :exec
UPDATE clients SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL;

-- name: RestoreClient :execrows
UPDATE clients SET deleted_at = NULL, updated_at = NOW() WHERE id = $1 AND deleted_at IS NOT NULL;

-- name: ForceDeleteClient :execrows
DELETE FROM clients WHERE id = $1 AND deleted_at IS NOT NULL;

-- ==========================================
-- CLIENT LOTS
-- ==========================================

-- name: ListClientLots :many
-- The live lots a client can see, that still belong to the client's company.
SELECT l.id, l.name
FROM client_lots cl
JOIN clients c ON c.id = cl.client_id
JOIN lots l ON l.id = cl.lot_id AND l.deleted_at IS NULL AND l.company_id = c.company_id
WHERE cl.client_id = $1
ORDER BY l.name, l.id;

-- name: DeleteClientLots :exec
DELETE FROM client_lots WHERE client_id = $1;

-- name: AddClientLot :exec
INSERT INTO client_lots (client_id, lot_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: ClientCountsByLot :many
-- Live clients who can see each live lot of a company, 0 included, in the order
-- of ListLots. lot_ids (NULL skips it) narrows it to some of the lots.
SELECT l.id AS lot_id,
       COUNT(c.id) AS clients,
       COUNT(c.id) FILTER (WHERE c.is_active) AS active_clients
FROM lots l
LEFT JOIN client_lots cl ON cl.lot_id = l.id
LEFT JOIN clients c ON c.id = cl.client_id AND c.deleted_at IS NULL AND c.company_id = l.company_id
WHERE l.deleted_at IS NULL
  AND l.company_id = sqlc.arg('company_id')
  AND (sqlc.narg('lot_ids')::int[] IS NULL OR l.id = ANY (sqlc.narg('lot_ids')::int[]))
GROUP BY l.id
ORDER BY l.created_at DESC, l.id DESC;

-- name: ListLotClients :many
-- The live clients who can see a lot.
SELECT c.id, c.first_name, c.last_name, c.is_active
FROM client_lots cl
JOIN lots l ON l.id = cl.lot_id
JOIN clients c ON c.id = cl.client_id AND c.deleted_at IS NULL AND c.company_id = l.company_id
WHERE cl.lot_id = $1
ORDER BY c.first_name, c.last_name, c.id;

-- name: LockLot :one
-- Makes concurrent changes of one lot's access wait for each other.
SELECT id, company_id FROM lots WHERE id = $1 AND deleted_at IS NULL FOR NO KEY UPDATE;

-- name: LockClientsByIDs :many
-- Live clients among the given ids; they can't be deleted or moved until the
-- transaction ends.
SELECT id, company_id FROM clients
WHERE id = ANY (sqlc.arg('ids')::int[]) AND deleted_at IS NULL
ORDER BY id
FOR SHARE;

-- name: RemoveOtherLotClients :exec
-- Takes a lot away from every live client not in client_ids (which must not be
-- NULL). Deleted clients keep their lots, so a restore brings them back.
DELETE FROM client_lots cl
USING clients c
WHERE c.id = cl.client_id
  AND c.deleted_at IS NULL
  AND cl.lot_id = sqlc.arg('lot_id')
  AND NOT (cl.client_id = ANY (sqlc.arg('client_ids')::int[]));

-- name: AddLotClients :exec
INSERT INTO client_lots (client_id, lot_id)
SELECT unnest(sqlc.arg('client_ids')::int[]), sqlc.arg('lot_id')::int
ON CONFLICT DO NOTHING;

-- name: ListLotsByIDs :many
-- Live lots among the given ids, to check they belong to a company.
SELECT id, company_id FROM lots WHERE id = ANY (sqlc.arg('ids')::int[]) AND deleted_at IS NULL;

-- ==========================================
-- CLIENT PASSWORD RESETS (only the token's SHA-256 is stored)
-- ==========================================

-- name: CreateClientPasswordReset :exec
INSERT INTO client_password_resets (email, token, expires_at) VALUES ($1, $2, $3);

-- name: GetValidClientPasswordReset :one
SELECT * FROM client_password_resets
WHERE token = $1 AND used_at IS NULL AND expires_at > NOW();

-- name: InvalidateClientPasswordResets :exec
UPDATE client_password_resets SET used_at = NOW() WHERE email = $1 AND used_at IS NULL;
