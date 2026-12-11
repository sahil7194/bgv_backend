-- Employees are the people being verified; they never sign in, so they no longer
-- get a password. The column stays (nullable) so existing rows keep their data.
ALTER TABLE employees ALTER COLUMN password DROP NOT NULL;
