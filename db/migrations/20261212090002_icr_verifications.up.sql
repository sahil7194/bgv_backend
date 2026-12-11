-- ICR verification: new table, same base shape as the other verifications
-- (including deleted_at and the soft-delete triggers).
-- "Client Remarks" is client_review; "Created At" is created_at.
CREATE TABLE IF NOT EXISTS icr_verifications (
    id SERIAL PRIMARY KEY,
    employee_id INTEGER NOT NULL REFERENCES employees (id),
    verification_status_id INTEGER NOT NULL REFERENCES verification_statuses (id),
    client_review TEXT,
    initiated_at TIMESTAMP,
    remarks TEXT,
    qa_required BOOLEAN NOT NULL DEFAULT FALSE,
    icr_type VARCHAR(100),
    address TEXT,
    state_id INTEGER REFERENCES states (id),
    district_id INTEGER REFERENCES districts (id),
    landmark VARCHAR(255),
    pincode VARCHAR(20),
    internal_notes TEXT,
    completed_at TIMESTAMP,
    insufficiency_raised_on TIMESTAMP,
    insufficiency_cleared_on TIMESTAMP,
    front_file TEXT,
    back_file TEXT,
    proof_screenshots JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_icr_verifications_employee_id ON icr_verifications (employee_id);
CREATE INDEX IF NOT EXISTS idx_icr_verifications_verification_status_id ON icr_verifications (verification_status_id);
CREATE INDEX IF NOT EXISTS idx_icr_verifications_state_id ON icr_verifications (state_id);
CREATE INDEX IF NOT EXISTS idx_icr_verifications_district_id ON icr_verifications (district_id);

DROP TRIGGER IF EXISTS icr_verifications_soft_delete_guard ON icr_verifications;
CREATE TRIGGER icr_verifications_soft_delete_guard BEFORE UPDATE OF deleted_at ON icr_verifications
    FOR EACH ROW EXECUTE FUNCTION soft_delete_block_if_referenced();

DROP TRIGGER IF EXISTS icr_verifications_live_parents ON icr_verifications;
CREATE TRIGGER icr_verifications_live_parents BEFORE INSERT OR UPDATE ON icr_verifications
    FOR EACH ROW EXECUTE FUNCTION soft_delete_require_live_parents();
