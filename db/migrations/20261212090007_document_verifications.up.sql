-- Document verification: new table, same base shape as the other verifications
-- (including deleted_at and the soft-delete triggers).
-- "Client Remarks" is client_review.
CREATE TABLE IF NOT EXISTS document_verifications (
    id SERIAL PRIMARY KEY,
    employee_id INTEGER NOT NULL REFERENCES employees (id),
    verification_status_id INTEGER NOT NULL REFERENCES verification_statuses (id),
    client_review TEXT,
    initiated_at TIMESTAMP,
    qa_required BOOLEAN NOT NULL DEFAULT FALSE,
    document_type VARCHAR(100),
    doc_number VARCHAR(100),
    name VARCHAR(255),
    issue_date DATE,
    expiry_date DATE,
    issuing_authority VARCHAR(255),
    internal_notes TEXT,
    completed_at TIMESTAMP,
    insufficiency_raised_on TIMESTAMP,
    insufficiency_cleared_on TIMESTAMP,
    front_file TEXT,
    back_file TEXT,
    proof_file TEXT,
    attachments JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_document_verifications_employee_id ON document_verifications (employee_id);
CREATE INDEX IF NOT EXISTS idx_document_verifications_verification_status_id ON document_verifications (verification_status_id);

DROP TRIGGER IF EXISTS document_verifications_soft_delete_guard ON document_verifications;
CREATE TRIGGER document_verifications_soft_delete_guard BEFORE UPDATE OF deleted_at ON document_verifications
    FOR EACH ROW EXECUTE FUNCTION soft_delete_block_if_referenced();

DROP TRIGGER IF EXISTS document_verifications_live_parents ON document_verifications;
CREATE TRIGGER document_verifications_live_parents BEFORE INSERT OR UPDATE ON document_verifications
    FOR EACH ROW EXECUTE FUNCTION soft_delete_require_live_parents();
