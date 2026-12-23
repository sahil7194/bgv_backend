UPDATE employees SET verification_status_id = NULL
WHERE verification_status_id IN (SELECT id FROM verification_statuses WHERE title = 'Submitted' AND status_type = 'employee');
DELETE FROM verification_statuses WHERE title = 'Submitted' AND status_type = 'employee';

ALTER TABLE employment_verifications DROP COLUMN IF EXISTS is_current;
ALTER TABLE address_verifications DROP COLUMN IF EXISTS residing_to, DROP COLUMN IF EXISTS residing_from;
ALTER TABLE employees
    DROP COLUMN IF EXISTS photo_file,
    DROP COLUMN IF EXISTS nationality,
    DROP COLUMN IF EXISTS marital_status,
    DROP COLUMN IF EXISTS father_name;

DROP TABLE IF EXISTS candidate_invite_events;
DROP TABLE IF EXISTS candidate_uploads;
DROP TABLE IF EXISTS candidate_form_steps;
DROP TABLE IF EXISTS candidate_invites;
