-- +goose Up
-- Forward-only: adds columns/tables, never drops or rewrites existing data.
-- The legacy `plans` table and organizations.plan_id are kept untouched but are
-- no longer used to gate features (WebCard is free for all invited clients).

ALTER TYPE org_role ADD VALUE IF NOT EXISTS 'member';

-- Themes are validated by the application; the enum is kept but no longer used by the column.
ALTER TABLE contact_cards ALTER COLUMN theme DROP DEFAULT;
ALTER TABLE contact_cards ALTER COLUMN theme TYPE TEXT USING theme::text;
ALTER TABLE contact_cards ALTER COLUMN theme SET DEFAULT 'legacy';

ALTER TABLE users
  ADD COLUMN IF NOT EXISTS locale TEXT NOT NULL DEFAULT 'fr',
  ADD COLUMN IF NOT EXISTS disabled_at TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS last_login_at TIMESTAMPTZ;

ALTER TABLE organizations
  ADD COLUMN IF NOT EXISTS disabled_at TIMESTAMPTZ;

ALTER TABLE contact_cards
  ADD COLUMN IF NOT EXISTS label TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS source TEXT NOT NULL DEFAULT 'app',
  ADD COLUMN IF NOT EXISTS logo_path TEXT,
  ADD COLUMN IF NOT EXISTS banner_path TEXT,
  ADD COLUMN IF NOT EXISTS disabled_at TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

-- Cards imported by `webcard import-legacy` (original vCard kept, or historical non-UUID id).
UPDATE contact_cards SET source = 'legacy_import'
WHERE source = 'app' AND (
  original_vcard_path IS NOT NULL
  OR public_id = 'template'
  OR public_id !~* '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$'
);

CREATE INDEX IF NOT EXISTS contact_cards_source ON contact_cards (source);

ALTER TABLE invitations
  ADD COLUMN IF NOT EXISTS revoked_at TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS accepted_by UUID REFERENCES users(id) ON DELETE SET NULL;

DROP INDEX IF EXISTS invitations_pending_email;
CREATE UNIQUE INDEX IF NOT EXISTS invitations_pending_email_v2 ON invitations (organization_id, lower(email))
  WHERE accepted_at IS NULL AND revoked_at IS NULL;

ALTER TABLE lead_submissions
  ADD COLUMN IF NOT EXISTS consent_version TEXT NOT NULL DEFAULT '2025-12-06-v1',
  ADD COLUMN IF NOT EXISTS locale TEXT NOT NULL DEFAULT 'fr';

ALTER TABLE org_contacts
  ADD COLUMN IF NOT EXISTS card_id UUID REFERENCES contact_cards(id) ON DELETE SET NULL;

UPDATE org_contacts oc SET card_id = ls.card_id
FROM lead_submissions ls
WHERE oc.lead_id = ls.id AND oc.card_id IS NULL;

CREATE INDEX IF NOT EXISTS org_contacts_card ON org_contacts (card_id);

ALTER TABLE org_webhooks
  ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

CREATE TABLE IF NOT EXISTS webhook_deliveries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    event TEXT NOT NULL,
    status_code INT NOT NULL DEFAULT 0,
    error TEXT NOT NULL DEFAULT '',
    duration_ms INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS webhook_deliveries_org ON webhook_deliveries (organization_id, created_at DESC);

CREATE TABLE IF NOT EXISTS access_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    email TEXT NOT NULL,
    company TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    message TEXT NOT NULL DEFAULT '',
    team_size TEXT NOT NULL DEFAULT '',
    locale TEXT NOT NULL DEFAULT 'fr',
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
    admin_note TEXT NOT NULL DEFAULT '',
    organization_id UUID REFERENCES organizations(id) ON DELETE SET NULL,
    handled_by UUID REFERENCES users(id) ON DELETE SET NULL,
    handled_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS access_requests_status ON access_requests (status, created_at DESC);

CREATE TABLE IF NOT EXISTS contact_messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    email TEXT NOT NULL,
    subject TEXT NOT NULL DEFAULT '',
    message TEXT NOT NULL,
    locale TEXT NOT NULL DEFAULT 'fr',
    status TEXT NOT NULL DEFAULT 'new' CHECK (status IN ('new', 'handled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS contact_messages_status ON contact_messages (status, created_at DESC);

CREATE TABLE IF NOT EXISTS audit_log (
    id BIGSERIAL PRIMARY KEY,
    actor_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    actor_email TEXT NOT NULL DEFAULT '',
    action TEXT NOT NULL,
    target_type TEXT NOT NULL DEFAULT '',
    target_id TEXT NOT NULL DEFAULT '',
    organization_id UUID REFERENCES organizations(id) ON DELETE SET NULL,
    meta JSONB NOT NULL DEFAULT '{}',
    ip TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS audit_log_time ON audit_log (created_at DESC);
CREATE INDEX IF NOT EXISTS audit_log_action ON audit_log (action, created_at DESC);

ALTER TABLE sessions
  ADD COLUMN IF NOT EXISTS user_agent TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS ip TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS analytics_events_card_time ON analytics_events (card_id, created_at DESC);

-- +goose Down
-- Intentionally empty: production migrations are forward-only.
