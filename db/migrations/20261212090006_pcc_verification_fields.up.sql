-- PCC verification form fields.
-- portal_password is the applicant's police-portal password. Operators need to
-- read it back, so it cannot be hashed: encrypt it in the application before
-- storing and never return it in list responses.
ALTER TABLE pcc_verifications
    ADD COLUMN IF NOT EXISTS address TEXT,
    ADD COLUMN IF NOT EXISTS state_id INTEGER REFERENCES states (id),
    ADD COLUMN IF NOT EXISTS district_id INTEGER REFERENCES districts (id),
    ADD COLUMN IF NOT EXISTS landmark VARCHAR(255),
    ADD COLUMN IF NOT EXISTS pincode VARCHAR(20),
    ADD COLUMN IF NOT EXISTS police_station VARCHAR(150),
    ADD COLUMN IF NOT EXISTS pcc_application_number VARCHAR(100),
    ADD COLUMN IF NOT EXISTS payment_reference_number VARCHAR(100),
    ADD COLUMN IF NOT EXISTS official_fees NUMERIC(12, 2),
    ADD COLUMN IF NOT EXISTS payment_mode VARCHAR(50),
    ADD COLUMN IF NOT EXISTS portal_login_id VARCHAR(150),
    ADD COLUMN IF NOT EXISTS portal_password TEXT,
    ADD COLUMN IF NOT EXISTS application_date DATE,
    ADD COLUMN IF NOT EXISTS report_date DATE,
    ADD COLUMN IF NOT EXISTS india_post_id_application VARCHAR(100),
    ADD COLUMN IF NOT EXISTS india_post_id_report VARCHAR(100),
    ADD COLUMN IF NOT EXISTS document_type VARCHAR(100),
    ADD COLUMN IF NOT EXISTS authority VARCHAR(150),
    ADD COLUMN IF NOT EXISTS vendor_name VARCHAR(150),
    ADD COLUMN IF NOT EXISTS sent_to_vendor_on TIMESTAMP,
    ADD COLUMN IF NOT EXISTS reference_details TEXT,
    ADD COLUMN IF NOT EXISTS marital_status VARCHAR(30),
    ADD COLUMN IF NOT EXISTS designation VARCHAR(150),
    ADD COLUMN IF NOT EXISTS mother_name VARCHAR(255),
    ADD COLUMN IF NOT EXISTS sub_division VARCHAR(150),
    ADD COLUMN IF NOT EXISTS block VARCHAR(150),
    ADD COLUMN IF NOT EXISTS tehsil VARCHAR(150),
    ADD COLUMN IF NOT EXISTS patwar_circle VARCHAR(150),
    ADD COLUMN IF NOT EXISTS email VARCHAR(255),
    ADD COLUMN IF NOT EXISTS residing_from DATE,
    ADD COLUMN IF NOT EXISTS residing_to DATE,
    ADD COLUMN IF NOT EXISTS payment_screenshot_file TEXT,
    ADD COLUMN IF NOT EXISTS application_screenshot_file TEXT,
    ADD COLUMN IF NOT EXISTS pcc_report_file TEXT,
    ADD COLUMN IF NOT EXISTS signature_file TEXT,
    ADD COLUMN IF NOT EXISTS photo_file TEXT,
    ADD COLUMN IF NOT EXISTS authority_document_file TEXT,
    ADD COLUMN IF NOT EXISTS birth_certificate_file TEXT,
    ADD COLUMN IF NOT EXISTS attachments JSONB NOT NULL DEFAULT '[]'::jsonb;

CREATE INDEX IF NOT EXISTS idx_pcc_verifications_state_id ON pcc_verifications (state_id);
CREATE INDEX IF NOT EXISTS idx_pcc_verifications_district_id ON pcc_verifications (district_id);
