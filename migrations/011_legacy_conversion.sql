-- +goose Up
-- Forward-only: legacy → v2 conversion metadata (no automatic conversion).

ALTER TABLE contact_cards
  ADD COLUMN IF NOT EXISTS legacy_converted_at TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS legacy_converted_to UUID REFERENCES contact_cards(id) ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS legacy_from_id UUID REFERENCES contact_cards(id) ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS public_url_id TEXT;

CREATE UNIQUE INDEX IF NOT EXISTS contact_cards_public_url_id_key
  ON contact_cards (public_url_id) WHERE public_url_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS contact_cards_legacy_from ON contact_cards (legacy_from_id)
  WHERE legacy_from_id IS NOT NULL;

-- +goose Down
-- Intentionally empty: production migrations are forward-only.