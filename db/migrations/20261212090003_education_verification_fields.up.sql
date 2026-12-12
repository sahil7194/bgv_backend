-- Education verification form fields.
-- "Client Remarks" is the existing client_review column.
ALTER TABLE education_verifications
    ADD COLUMN IF NOT EXISTS qa_required BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS internal_notes TEXT,
    ADD COLUMN IF NOT EXISTS college_name VARCHAR(255),
    ADD COLUMN IF NOT EXISTS institute VARCHAR(255),
    ADD COLUMN IF NOT EXISTS sub_institute VARCHAR(255),
    ADD COLUMN IF NOT EXISTS course_name VARCHAR(255),
    ADD COLUMN IF NOT EXISTS course_level VARCHAR(50),
    ADD COLUMN IF NOT EXISTS course_status VARCHAR(50),
    ADD COLUMN IF NOT EXISTS education_discipline VARCHAR(100),
    ADD COLUMN IF NOT EXISTS enrollment_number VARCHAR(100),
    ADD COLUMN IF NOT EXISTS cgpa VARCHAR(20),
    ADD COLUMN IF NOT EXISTS passing_year SMALLINT,
    ADD COLUMN IF NOT EXISTS methodology VARCHAR(50),
    ADD COLUMN IF NOT EXISTS country_id INTEGER REFERENCES countries (id),
    ADD COLUMN IF NOT EXISTS payment_reference_number VARCHAR(100),
    ADD COLUMN IF NOT EXISTS india_post_id VARCHAR(100),
    ADD COLUMN IF NOT EXISTS vendor_name VARCHAR(150),
    ADD COLUMN IF NOT EXISTS sent_on TIMESTAMP,
    ADD COLUMN IF NOT EXISTS completed_at TIMESTAMP,
    ADD COLUMN IF NOT EXISTS insufficiency_raised_on TIMESTAMP,
    ADD COLUMN IF NOT EXISTS insufficiency_cleared_on TIMESTAMP,
    ADD COLUMN IF NOT EXISTS payment_reference_proof_file TEXT,
    ADD COLUMN IF NOT EXISTS proof_file TEXT,
    ADD COLUMN IF NOT EXISTS degree_file TEXT,
    ADD COLUMN IF NOT EXISTS marksheet_file TEXT,
    ADD COLUMN IF NOT EXISTS documents JSONB NOT NULL DEFAULT '[]'::jsonb;

CREATE INDEX IF NOT EXISTS idx_education_verifications_country_id ON education_verifications (country_id);
