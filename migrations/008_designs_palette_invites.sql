-- +goose Up
-- Forward-only: only adds columns and tables; existing rows keep their values.

-- Accent colour (third palette colour) and the stored QR code style of each card.
ALTER TABLE contact_cards
  ADD COLUMN IF NOT EXISTS accent_color TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS qr_style JSONB NOT NULL DEFAULT '{}',
  -- Optional logo for dark backgrounds; the regular logo is used when it is missing.
  ADD COLUMN IF NOT EXISTS logo_dark_path TEXT,
  -- Saved virtual background template and options.
  ADD COLUMN IF NOT EXISTS vbg_options JSONB NOT NULL DEFAULT '{}';

-- Personal designs shared by several cards. A linked card follows its design;
-- unlinking (design_id = NULL) keeps the card's current look.
CREATE TABLE IF NOT EXISTS card_designs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    theme TEXT NOT NULL DEFAULT 'modern',
    color_mode TEXT NOT NULL DEFAULT 'light',
    color1 TEXT NOT NULL DEFAULT '#1d4ed8',
    color2 TEXT NOT NULL DEFAULT '#0ea5e9',
    accent_color TEXT NOT NULL DEFAULT '',
    font_family TEXT NOT NULL DEFAULT 'system',
    include_logo BOOLEAN NOT NULL DEFAULT false,
    include_banner BOOLEAN NOT NULL DEFAULT false,
    logo_path TEXT,
    logo_dark_path TEXT,
    banner_path TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS card_designs_owner ON card_designs (owner_user_id);

ALTER TABLE contact_cards
  ADD COLUMN IF NOT EXISTS design_id UUID REFERENCES card_designs(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS contact_cards_design ON contact_cards (design_id);

-- Invitation e-mail language and cards handed over when the invitation is accepted.
ALTER TABLE invitations
  ADD COLUMN IF NOT EXISTS locale TEXT NOT NULL DEFAULT 'fr';

CREATE TABLE IF NOT EXISTS invitation_cards (
    invitation_id UUID NOT NULL REFERENCES invitations(id) ON DELETE CASCADE,
    card_id UUID NOT NULL REFERENCES contact_cards(id) ON DELETE CASCADE,
    PRIMARY KEY (invitation_id, card_id)
);
CREATE INDEX IF NOT EXISTS invitation_cards_card ON invitation_cards (card_id);

-- +goose Down
-- Intentionally empty: production migrations are forward-only.
