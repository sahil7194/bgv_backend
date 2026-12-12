-- Employees are the people being verified and never sign in: drop the password
-- column (made nullable in 20261212090008, unused since).
ALTER TABLE employees DROP COLUMN IF EXISTS password;
