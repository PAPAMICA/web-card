-- +goose Up
-- Forward-only: only adds nullable or defaulted columns; existing rows are untouched.

-- Optional logo for dark backgrounds; the regular logo is used when it is missing.
ALTER TABLE contact_cards
  ADD COLUMN IF NOT EXISTS logo_dark_path TEXT,
  -- Saved virtual background template and options.
  ADD COLUMN IF NOT EXISTS vbg_options JSONB NOT NULL DEFAULT '{}';

ALTER TABLE card_designs
  ADD COLUMN IF NOT EXISTS logo_dark_path TEXT;

-- +goose Down
-- Intentionally empty: production migrations are forward-only.
