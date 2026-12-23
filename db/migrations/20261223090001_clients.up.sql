-- Client portal logins: people at a client company who see their own
-- candidates' verification progress. Kept apart from staff (users).
CREATE TABLE IF NOT EXISTS clients (
    id SERIAL PRIMARY KEY,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100),
    email VARCHAR(255) NOT NULL,
    mobile VARCHAR(20),
    password VARCHAR(255) NOT NULL,
    company_id INTEGER NOT NULL REFERENCES companies (id),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    last_login_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP
);

-- A deleted client must not block a new one with the same email. The index is
-- named like a unique constraint so API errors name the "email" field.
CREATE UNIQUE INDEX IF NOT EXISTS clients_email_key ON clients (email) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_clients_company_id ON clients (company_id);

-- The lots a client can see. Every lot must belong to the client's company
-- (checked by the API when lots are set).
CREATE TABLE IF NOT EXISTS client_lots (
    client_id INTEGER NOT NULL REFERENCES clients (id) ON DELETE CASCADE,
    lot_id INTEGER NOT NULL REFERENCES lots (id) ON DELETE CASCADE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    PRIMARY KEY (client_id, lot_id)
);

CREATE INDEX IF NOT EXISTS idx_client_lots_lot_id ON client_lots (lot_id);

-- Password resets for clients, apart from staff ones so a client's token can
-- never reset a staff account with the same email. Only the token's hash is stored.
CREATE TABLE IF NOT EXISTS client_password_resets (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL,
    token VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMP NOT NULL,
    used_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_client_password_resets_email ON client_password_resets (email);

-- Who sent an invite when a client sent it (sent_by is a staff user).
ALTER TABLE candidate_invites
    ADD COLUMN IF NOT EXISTS sent_by_client_id INTEGER REFERENCES clients (id);

-- Soft-delete rules, as for the other tables (see 20261205090000_soft_deletes):
-- a client cannot point at a deleted company.
DROP TRIGGER IF EXISTS clients_soft_delete_guard ON clients;
CREATE TRIGGER clients_soft_delete_guard BEFORE UPDATE OF deleted_at ON clients
    FOR EACH ROW EXECUTE FUNCTION soft_delete_block_if_referenced();
DROP TRIGGER IF EXISTS clients_live_parents ON clients;
CREATE TRIGGER clients_live_parents BEFORE INSERT OR UPDATE ON clients
    FOR EACH ROW EXECUTE FUNCTION soft_delete_require_live_parents();
