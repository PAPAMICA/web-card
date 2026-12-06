-- +goose Up
ALTER TABLE contact_cards
  ALTER COLUMN public_id TYPE TEXT USING public_id::text;

ALTER TABLE contact_cards
  ADD COLUMN IF NOT EXISTS original_vcard_path TEXT,
  ADD COLUMN IF NOT EXISTS vcard_pristine BOOLEAN NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE contact_cards DROP COLUMN IF EXISTS vcard_pristine;
ALTER TABLE contact_cards DROP COLUMN IF EXISTS original_vcard_path;
-- Note: reverting public_id to UUID may fail if legacy ids exist