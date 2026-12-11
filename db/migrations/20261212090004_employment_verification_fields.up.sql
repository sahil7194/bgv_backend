-- Employment verification form fields.
-- "Client Remarks" is client_review; "Initiation Date" is initiated_at.
-- The form's "Employee ID" is employee_code (employee_id is the FK to employees).
ALTER TABLE employment_verifications
    ADD COLUMN IF NOT EXISTS internal_notes TEXT,
    ADD COLUMN IF NOT EXISTS employment_type VARCHAR(50),
    ADD COLUMN IF NOT EXISTS methodology VARCHAR(50),
    ADD COLUMN IF NOT EXISTS country_id INTEGER REFERENCES countries (id),
    ADD COLUMN IF NOT EXISTS company_id INTEGER REFERENCES companies (id),
    ADD COLUMN IF NOT EXISTS company_name VARCHAR(255),
    ADD COLUMN IF NOT EXISTS employee_code VARCHAR(100),
    ADD COLUMN IF NOT EXISTS joining_date DATE,
    ADD COLUMN IF NOT EXISTS last_date DATE,
    ADD COLUMN IF NOT EXISTS designation VARCHAR(150),
    ADD COLUMN IF NOT EXISTS department VARCHAR(150),
    ADD COLUMN IF NOT EXISTS salary VARCHAR(100),
    ADD COLUMN IF NOT EXISTS supervisor_title VARCHAR(150),
    ADD COLUMN IF NOT EXISTS supervisor_name VARCHAR(255),
    ADD COLUMN IF NOT EXISTS supervisor_number VARCHAR(30),
    ADD COLUMN IF NOT EXISTS supervisor_email VARCHAR(255),
    ADD COLUMN IF NOT EXISTS hr_name VARCHAR(255),
    ADD COLUMN IF NOT EXISTS hr_number VARCHAR(30),
    ADD COLUMN IF NOT EXISTS hr_email VARCHAR(255),
    ADD COLUMN IF NOT EXISTS payment_reference_number VARCHAR(100),
    ADD COLUMN IF NOT EXISTS verification_date TIMESTAMP,
    ADD COLUMN IF NOT EXISTS insufficiency_raised_on TIMESTAMP,
    ADD COLUMN IF NOT EXISTS insufficiency_cleared_on TIMESTAMP,
    ADD COLUMN IF NOT EXISTS consent_form_file TEXT,
    ADD COLUMN IF NOT EXISTS payment_reference_proof_file TEXT,
    ADD COLUMN IF NOT EXISTS screenshots JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS proof_file TEXT,
    ADD COLUMN IF NOT EXISTS appointment_letter_file TEXT,
    ADD COLUMN IF NOT EXISTS payslips JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS resignation_letter_file TEXT,
    ADD COLUMN IF NOT EXISTS acceptance_letter_file TEXT;

CREATE INDEX IF NOT EXISTS idx_employment_verifications_country_id ON employment_verifications (country_id);
CREATE INDEX IF NOT EXISTS idx_employment_verifications_company_id ON employment_verifications (company_id);
