-- Identity verification form fields.
-- "Client Remarks" is the existing client_review column.
ALTER TABLE identity_verifications
    ADD COLUMN IF NOT EXISTS qa_required BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS document_type VARCHAR(100),
    ADD COLUMN IF NOT EXISTS doc_number VARCHAR(100),
    ADD COLUMN IF NOT EXISTS name VARCHAR(255),
    ADD COLUMN IF NOT EXISTS father_name VARCHAR(255),
    ADD COLUMN IF NOT EXISTS dob DATE,
    ADD COLUMN IF NOT EXISTS address TEXT,
    ADD COLUMN IF NOT EXISTS state_id INTEGER REFERENCES states (id),
    ADD COLUMN IF NOT EXISTS district_id INTEGER REFERENCES districts (id),
    ADD COLUMN IF NOT EXISTS pincode VARCHAR(20),
    ADD COLUMN IF NOT EXISTS internal_notes TEXT,
    ADD COLUMN IF NOT EXISTS completed_at TIMESTAMP,
    ADD COLUMN IF NOT EXISTS front_file TEXT,
    ADD COLUMN IF NOT EXISTS back_file TEXT,
    ADD COLUMN IF NOT EXISTS proof_file TEXT;

CREATE INDEX IF NOT EXISTS idx_identity_verifications_state_id ON identity_verifications (state_id);
CREATE INDEX IF NOT EXISTS idx_identity_verifications_district_id ON identity_verifications (district_id);
