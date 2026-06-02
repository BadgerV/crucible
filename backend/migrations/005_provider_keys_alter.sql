BEGIN;

-- Fix column name and type to match settings_repo.go expectations
ALTER TABLE provider_keys RENAME COLUMN encrypted_api_key TO encrypted_key;
ALTER TABLE provider_keys ALTER COLUMN encrypted_key TYPE TEXT USING encrypted_key::text;

-- Add columns expected by settings_repo.go
ALTER TABLE provider_keys ADD COLUMN IF NOT EXISTS model TEXT NOT NULL DEFAULT '';
ALTER TABLE provider_keys ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT TRUE;
ALTER TABLE provider_keys ADD COLUMN IF NOT EXISTS key_label TEXT NOT NULL DEFAULT '';

COMMIT;
