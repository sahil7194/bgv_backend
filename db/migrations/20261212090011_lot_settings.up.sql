-- Per-lot settings as free-form JSON. Shape used today:
--   {"verifications": {"education_verification": {"count": 2, "price": 20}, ...}}
-- The keys under "verifications" vary by lot, so they are not fixed columns.
ALTER TABLE lots ADD COLUMN IF NOT EXISTS settings JSONB NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE lots DROP CONSTRAINT IF EXISTS lots_settings_is_object;
ALTER TABLE lots ADD CONSTRAINT lots_settings_is_object CHECK (jsonb_typeof(settings) = 'object');
