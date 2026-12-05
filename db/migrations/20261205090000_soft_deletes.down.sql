-- Rolling back turns soft-deleted rows into real deletes, so they do not come
-- back as live data (and do not break the restored email unique constraints).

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
        EXECUTE format('DROP TRIGGER IF EXISTS %I ON %I', t || '_live_parents', t);
    END LOOP;
END;
$$;

DROP FUNCTION IF EXISTS soft_delete_block_if_referenced();
DROP FUNCTION IF EXISTS soft_delete_require_live_parents();

-- Children before parents.
DELETE FROM identity_verifications   WHERE deleted_at IS NOT NULL;
DELETE FROM education_verifications  WHERE deleted_at IS NOT NULL;
DELETE FROM address_verifications    WHERE deleted_at IS NOT NULL;
DELETE FROM pcc_verifications        WHERE deleted_at IS NOT NULL;
DELETE FROM employment_verifications WHERE deleted_at IS NOT NULL;
DELETE FROM reference_verifications  WHERE deleted_at IS NOT NULL;
DELETE FROM contacts                 WHERE deleted_at IS NOT NULL;
DELETE FROM employees                WHERE deleted_at IS NOT NULL;
DELETE FROM lots                     WHERE deleted_at IS NOT NULL;
DELETE FROM companies                WHERE deleted_at IS NOT NULL;
DELETE FROM addresses                WHERE deleted_at IS NOT NULL;
DELETE FROM talukas                  WHERE deleted_at IS NOT NULL;
DELETE FROM districts                WHERE deleted_at IS NOT NULL;
DELETE FROM states                   WHERE deleted_at IS NOT NULL;
DELETE FROM countries                WHERE deleted_at IS NOT NULL;
DELETE FROM address_types            WHERE deleted_at IS NOT NULL;
DELETE FROM contact_types            WHERE deleted_at IS NOT NULL;
DELETE FROM verification_statuses    WHERE deleted_at IS NOT NULL;
DELETE FROM users                    WHERE deleted_at IS NOT NULL;
DELETE FROM levels                   WHERE deleted_at IS NOT NULL;
DELETE FROM teams                    WHERE deleted_at IS NOT NULL;

DROP INDEX IF EXISTS users_email_key;
ALTER TABLE users ADD CONSTRAINT users_email_key UNIQUE (email);

DROP INDEX IF EXISTS employees_email_key;
ALTER TABLE employees ADD CONSTRAINT employees_email_key UNIQUE (email);

ALTER TABLE teams                    DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE levels                   DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE users                    DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE countries                DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE states                   DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE districts                DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE talukas                  DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE address_types            DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE addresses                DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE companies                DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE lots                     DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE contact_types            DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE contacts                 DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE employees                DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE verification_statuses    DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE identity_verifications   DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE education_verifications  DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE address_verifications    DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE pcc_verifications        DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE employment_verifications DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE reference_verifications  DROP COLUMN IF EXISTS deleted_at;
