-- Per-card logo display when no uploaded logo: org brand (default) or none.
ALTER TABLE contact_cards
  ADD COLUMN IF NOT EXISTS logo_mode TEXT NOT NULL DEFAULT 'org'
  CHECK (logo_mode IN ('org', 'none'));