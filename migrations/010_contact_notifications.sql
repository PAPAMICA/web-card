-- +goose Up
ALTER TABLE users
    ADD COLUMN IF NOT EXISTS notify_lead_emails BOOLEAN NOT NULL DEFAULT true;

ALTER TABLE organization_members
    ADD COLUMN IF NOT EXISTS contacts_seen_at TIMESTAMPTZ;

-- +goose Down
-- forward-only in production