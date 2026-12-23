ALTER TABLE candidate_invites DROP COLUMN IF EXISTS sent_by_client_id;
DROP TABLE IF EXISTS client_password_resets;
DROP TABLE IF EXISTS client_lots;
DROP TABLE IF EXISTS clients;
