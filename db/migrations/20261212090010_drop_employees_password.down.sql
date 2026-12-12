-- Restores the column as nullable (its state after 20261212090008); the old
-- hashes are gone.
ALTER TABLE employees ADD COLUMN IF NOT EXISTS password VARCHAR(255);
