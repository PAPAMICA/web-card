-- +goose Up
-- Forward-only: aliases for renamed public path ids and slugs.

CREATE TABLE IF NOT EXISTS card_identifier_aliases (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    card_id UUID NOT NULL REFERENCES contact_cards (id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('public_id', 'slug')),
    value TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS card_identifier_aliases_value_key ON card_identifier_aliases (lower(value));
CREATE INDEX IF NOT EXISTS card_identifier_aliases_card ON card_identifier_aliases (card_id);

-- +goose Down
-- Intentionally empty: production migrations are forward-only.