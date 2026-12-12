UPDATE employees SET password = '' WHERE password IS NULL;
ALTER TABLE employees ALTER COLUMN password SET NOT NULL;
