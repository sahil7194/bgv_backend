DROP INDEX IF EXISTS idx_employees_verification_status_id;
ALTER TABLE employees DROP COLUMN IF EXISTS verification_status_id;

DROP INDEX IF EXISTS idx_verification_statuses_status_type;
ALTER TABLE verification_statuses DROP CONSTRAINT IF EXISTS verification_statuses_status_type_check;
ALTER TABLE verification_statuses DROP COLUMN IF EXISTS status_type;
