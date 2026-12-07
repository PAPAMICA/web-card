ALTER TABLE contact_cards
  ADD COLUMN IF NOT EXISTS signature_options JSONB NOT NULL DEFAULT '{}',
  ADD COLUMN IF NOT EXISTS sig_photo_path TEXT,
  ADD COLUMN IF NOT EXISTS sig_logo_path TEXT;