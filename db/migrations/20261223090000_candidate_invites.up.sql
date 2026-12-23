-- Candidate form: invites sent to an employee, the steps they save, the files
-- they upload, and an audit trail of what they did. See
-- invite_form/docs/candidate-api-contract.md.

-- One row per invite. Sending a new invite marks the employee's older open
-- invites 'replaced', so their links stop working. 'expired' is not stored: an
-- open invite past expires_at is expired.
CREATE TABLE IF NOT EXISTS candidate_invites (
    id SERIAL PRIMARY KEY,
    employee_id INTEGER NOT NULL REFERENCES employees (id),
    -- SHA-256 (hex) of the token in the link; the token itself is never stored.
    token_hash CHAR(64) NOT NULL UNIQUE,
    status VARCHAR(20) NOT NULL DEFAULT 'open',
    sent_at TIMESTAMP NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMP NOT NULL,
    submitted_at TIMESTAMP,
    reference VARCHAR(30) UNIQUE,
    consent_text_version VARCHAR(50),
    consent_ip VARCHAR(64),
    consent_user_agent TEXT,
    sent_by INTEGER REFERENCES users (id),
    -- Delivery of the invite email (sending is added later).
    email_status VARCHAR(20) NOT NULL DEFAULT 'not_sent',
    email_error TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT candidate_invites_status_check CHECK (status IN ('open', 'submitted', 'replaced')),
    CONSTRAINT candidate_invites_email_status_check CHECK (email_status IN ('not_sent', 'sending', 'sent', 'failed'))
);

CREATE INDEX IF NOT EXISTS idx_candidate_invites_employee_id ON candidate_invites (employee_id);

-- The candidate's answers, one row per step. Keyed by employee so a new invite
-- carries the drafts of an expired or replaced one over.
CREATE TABLE IF NOT EXISTS candidate_form_steps (
    id SERIAL PRIMARY KEY,
    employee_id INTEGER NOT NULL REFERENCES employees (id),
    step VARCHAR(30) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'draft',
    data JSONB NOT NULL DEFAULT '{}'::jsonb,
    invite_id INTEGER REFERENCES candidate_invites (id),
    saved_at TIMESTAMP NOT NULL DEFAULT NOW(),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT candidate_form_steps_status_check CHECK (status IN ('draft', 'complete')),
    CONSTRAINT candidate_form_steps_employee_step_key UNIQUE (employee_id, step)
);

-- Files a candidate uploaded. A step may only reference these.
CREATE TABLE IF NOT EXISTS candidate_uploads (
    id SERIAL PRIMARY KEY,
    employee_id INTEGER NOT NULL REFERENCES employees (id),
    invite_id INTEGER NOT NULL REFERENCES candidate_invites (id),
    path TEXT NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    size BIGINT NOT NULL,
    content_type VARCHAR(100) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_candidate_uploads_employee_id ON candidate_uploads (employee_id);

-- Audit: every step save and the submit, with time, IP and user agent.
CREATE TABLE IF NOT EXISTS candidate_invite_events (
    id BIGSERIAL PRIMARY KEY,
    invite_id INTEGER NOT NULL REFERENCES candidate_invites (id),
    action VARCHAR(30) NOT NULL,
    step VARCHAR(30),
    ip VARCHAR(64),
    user_agent TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_candidate_invite_events_invite_id ON candidate_invite_events (invite_id);

-- Personal details step: fields that feed PCC and the report.
ALTER TABLE employees
    ADD COLUMN IF NOT EXISTS father_name VARCHAR(120),
    ADD COLUMN IF NOT EXISTS marital_status VARCHAR(20),
    ADD COLUMN IF NOT EXISTS nationality VARCHAR(60),
    ADD COLUMN IF NOT EXISTS photo_file TEXT;

-- Address history: month the candidate moved in and out (first day of the month).
-- duration_of_stay keeps being written from residing_from.
ALTER TABLE address_verifications
    ADD COLUMN IF NOT EXISTS residing_from DATE,
    ADD COLUMN IF NOT EXISTS residing_to DATE;

ALTER TABLE employment_verifications
    ADD COLUMN IF NOT EXISTS is_current BOOLEAN NOT NULL DEFAULT FALSE;

-- Employee status after the candidate submits the form. The seeder keeps it up
-- to date too; this makes it exist without a re-seed. Type in_progress, not
-- pending: new employees start in the first pending employee status (Created).
INSERT INTO verification_statuses (title, description, type, show_on_report, status_type)
SELECT 'Submitted', 'Candidate submitted the verification form', 'in_progress', 'Submitted', 'employee'
WHERE NOT EXISTS (
    SELECT 1 FROM verification_statuses WHERE title = 'Submitted' AND status_type = 'employee'
);
