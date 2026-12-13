-- Which record a status applies to: an employee (overall case status) or a
-- single verification check. Existing statuses are all check statuses.
ALTER TABLE verification_statuses
    ADD COLUMN IF NOT EXISTS status_type VARCHAR(20) NOT NULL DEFAULT 'verification';

ALTER TABLE verification_statuses DROP CONSTRAINT IF EXISTS verification_statuses_status_type_check;
ALTER TABLE verification_statuses
    ADD CONSTRAINT verification_statuses_status_type_check CHECK (status_type IN ('employee', 'verification'));

CREATE INDEX IF NOT EXISTS idx_verification_statuses_status_type ON verification_statuses (status_type);

-- Overall status of an employee's case (Created, Insufficient, Pending, Verified):
-- a verification_statuses row with status_type 'employee'.
ALTER TABLE employees
    ADD COLUMN IF NOT EXISTS verification_status_id INTEGER REFERENCES verification_statuses (id);

CREATE INDEX IF NOT EXISTS idx_employees_verification_status_id ON employees (verification_status_id);
