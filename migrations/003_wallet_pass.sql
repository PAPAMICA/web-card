-- +goose Up
ALTER TABLE contact_cards
  ADD COLUMN IF NOT EXISTS wallet JSONB NOT NULL DEFAULT '{
    "theme": "classic",
    "background_color": "rgb(2, 136, 209)",
    "foreground_color": "rgb(255, 255, 255)",
    "label_color": "rgb(224, 224, 224)"
  }';

-- +goose Down
ALTER TABLE contact_cards DROP COLUMN IF EXISTS wallet;