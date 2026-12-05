-- Soft deletes: a row with deleted_at set is treated as gone by every query.
-- password_resets is left out: its tokens are short-lived and expire on their own.

ALTER TABLE teams                    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;
ALTER TABLE levels                   ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;
ALTER TABLE users                    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;
ALTER TABLE countries                ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;
ALTER TABLE states                   ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;
ALTER TABLE districts                ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;
ALTER TABLE talukas                  ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;
ALTER TABLE address_types            ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;
ALTER TABLE addresses                ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;
ALTER TABLE companies                ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;
ALTER TABLE lots                     ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;
ALTER TABLE contact_types            ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;
ALTER TABLE contacts                 ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;
ALTER TABLE employees                ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;
ALTER TABLE verification_statuses    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;
ALTER TABLE identity_verifications   ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;
ALTER TABLE education_verifications  ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;
ALTER TABLE address_verifications    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;
ALTER TABLE pcc_verifications        ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;
ALTER TABLE employment_verifications ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;
ALTER TABLE reference_verifications  ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;

-- A deleted user or employee must not block a new one with the same email.
-- The index keeps the old constraint name so API errors still name the "email" field.
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_email_key;
CREATE UNIQUE INDEX IF NOT EXISTS users_email_key ON users (email) WHERE deleted_at IS NULL;

ALTER TABLE employees DROP CONSTRAINT IF EXISTS employees_email_key;
CREATE UNIQUE INDEX IF NOT EXISTS employees_email_key ON employees (email) WHERE deleted_at IS NULL;

-- Foreign keys only see hard deletes. These two triggers give soft deletes the
-- same rules, raising the same foreign_key_violation (23503) error:
--   * a row cannot be soft-deleted while live rows still reference it;
--   * a live row (including one being restored) cannot point at a soft-deleted row.
-- Both read the table's single-column foreign keys from pg_constraint, so a new
-- foreign key is covered without changing them.

CREATE OR REPLACE FUNCTION soft_delete_block_if_referenced() RETURNS trigger AS $$
DECLARE
    fk RECORD;
    referenced BOOLEAN;
BEGIN
    IF OLD.deleted_at IS NOT NULL OR NEW.deleted_at IS NULL THEN
        RETURN NEW;
    END IF;

    FOR fk IN
        SELECT c.conname, c.conrelid::regclass AS child, cl.relname AS child_name, a.attname AS col
        FROM pg_constraint c
        JOIN pg_class cl ON cl.oid = c.conrelid
        JOIN pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = c.conkey[1]
        WHERE c.contype = 'f'
          AND c.confrelid = TG_RELID
          AND array_length(c.conkey, 1) = 1
          AND EXISTS (SELECT 1 FROM pg_attribute d
                      WHERE d.attrelid = c.conrelid AND d.attname = 'deleted_at' AND NOT d.attisdropped)
    LOOP
        EXECUTE format('SELECT EXISTS (SELECT 1 FROM %s WHERE %I = $1 AND deleted_at IS NULL)', fk.child, fk.col)
            INTO referenced USING OLD.id;
        IF referenced THEN
            RAISE EXCEPTION '% % is still referenced from %', TG_TABLE_NAME, OLD.id, fk.child_name
                USING ERRCODE = 'foreign_key_violation', CONSTRAINT = fk.conname, TABLE = fk.child_name;
        END IF;
    END LOOP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION soft_delete_require_live_parents() RETURNS trigger AS $$
DECLARE
    fk RECORD;
    new_val TEXT;
    live BOOLEAN;
BEGIN
    IF NEW.deleted_at IS NOT NULL THEN
        RETURN NEW;
    END IF;

    FOR fk IN
        SELECT c.conname, c.confrelid::regclass AS parent, a.attname AS col
        FROM pg_constraint c
        JOIN pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = c.conkey[1]
        WHERE c.contype = 'f'
          AND c.conrelid = TG_RELID
          AND array_length(c.conkey, 1) = 1
          AND EXISTS (SELECT 1 FROM pg_attribute d
                      WHERE d.attrelid = c.confrelid AND d.attname = 'deleted_at' AND NOT d.attisdropped)
    LOOP
        new_val := to_jsonb(NEW) ->> fk.col;
        CONTINUE WHEN new_val IS NULL;
        -- On a plain update only changed columns are checked; a restore checks them all.
        CONTINUE WHEN TG_OP = 'UPDATE' AND OLD.deleted_at IS NULL
                      AND new_val IS NOT DISTINCT FROM (to_jsonb(OLD) ->> fk.col);

        EXECUTE format('SELECT EXISTS (SELECT 1 FROM %s WHERE id = $1::int AND deleted_at IS NULL)', fk.parent)
            INTO live USING new_val;
        IF NOT live THEN
            RAISE EXCEPTION '% % points at deleted or missing %', TG_TABLE_NAME, fk.col, fk.parent
                USING ERRCODE = 'foreign_key_violation', CONSTRAINT = fk.conname, TABLE = TG_TABLE_NAME;
        END IF;
    END LOOP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DO $$
DECLARE
    t TEXT;
BEGIN
    FOREACH t IN ARRAY ARRAY[
        'teams', 'levels', 'users', 'countries', 'states', 'districts', 'talukas',
        'address_types', 'addresses', 'companies', 'lots', 'contact_types', 'contacts',
        'employees', 'verification_statuses', 'identity_verifications',
        'education_verifications', 'address_verifications', 'pcc_verifications',
        'employment_verifications', 'reference_verifications'
    ] LOOP
        EXECUTE format('DROP TRIGGER IF EXISTS %I ON %I', t || '_soft_delete_guard', t);
        EXECUTE format(
            'CREATE TRIGGER %I BEFORE UPDATE OF deleted_at ON %I
             FOR EACH ROW EXECUTE FUNCTION soft_delete_block_if_referenced()',
            t || '_soft_delete_guard', t);

        EXECUTE format('DROP TRIGGER IF EXISTS %I ON %I', t || '_live_parents', t);
        EXECUTE format(
            'CREATE TRIGGER %I BEFORE INSERT OR UPDATE ON %I
             FOR EACH ROW EXECUTE FUNCTION soft_delete_require_live_parents()',
            t || '_live_parents', t);
    END LOOP;
END;
$$;
