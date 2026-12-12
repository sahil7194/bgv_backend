-- Address verification form fields.
-- "Client Remarks" is the existing client_review column.
ALTER TABLE address_verifications
    ADD COLUMN IF NOT EXISTS qa_required BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS qa_status VARCHAR(50),
    ADD COLUMN IF NOT EXISTS qa_comments TEXT,
    ADD COLUMN IF NOT EXISTS internal_notes TEXT,
    ADD COLUMN IF NOT EXISTS area_type VARCHAR(50),
    ADD COLUMN IF NOT EXISTS case_type VARCHAR(50),
    ADD COLUMN IF NOT EXISTS current_address TEXT,
    ADD COLUMN IF NOT EXISTS reference_name VARCHAR(255),
    ADD COLUMN IF NOT EXISTS reference_number VARCHAR(30),
    ADD COLUMN IF NOT EXISTS reference_relation VARCHAR(100),
    ADD COLUMN IF NOT EXISTS post_office VARCHAR(150),
    ADD COLUMN IF NOT EXISTS india_post_id VARCHAR(100),
    ADD COLUMN IF NOT EXISTS nearest_police_station VARCHAR(150),
    ADD COLUMN IF NOT EXISTS state_id INTEGER REFERENCES states (id),
    ADD COLUMN IF NOT EXISTS district_id INTEGER REFERENCES districts (id),
    ADD COLUMN IF NOT EXISTS pincode VARCHAR(20),
    ADD COLUMN IF NOT EXISTS landmark VARCHAR(255),
    ADD COLUMN IF NOT EXISTS duration_of_stay VARCHAR(100),
    ADD COLUMN IF NOT EXISTS language VARCHAR(50),
    ADD COLUMN IF NOT EXISTS verification_mode VARCHAR(50),
    ADD COLUMN IF NOT EXISTS vendor_name VARCHAR(150),
    ADD COLUMN IF NOT EXISTS vendor_price NUMERIC(12, 2),
    ADD COLUMN IF NOT EXISTS sent_on TIMESTAMP,
    ADD COLUMN IF NOT EXISTS verification_date TIMESTAMP,
    ADD COLUMN IF NOT EXISTS insufficiency_raised_on TIMESTAMP,
    ADD COLUMN IF NOT EXISTS insufficiency_cleared_on TIMESTAMP,
    ADD COLUMN IF NOT EXISTS proof_file TEXT,
    ADD COLUMN IF NOT EXISTS attachments JSONB NOT NULL DEFAULT '[]'::jsonb;

CREATE INDEX IF NOT EXISTS idx_address_verifications_state_id ON address_verifications (state_id);
CREATE INDEX IF NOT EXISTS idx_address_verifications_district_id ON address_verifications (district_id);
