-- +goose Up
CREATE TYPE card_profile AS ENUM ('personal', 'professional');

ALTER TABLE contact_cards
  ADD COLUMN IF NOT EXISTS profile card_profile NOT NULL DEFAULT 'professional',
  ADD COLUMN IF NOT EXISTS owner_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS font_family TEXT NOT NULL DEFAULT 'system',
  ADD COLUMN IF NOT EXISTS video_url TEXT;

CREATE INDEX IF NOT EXISTS contact_cards_owner ON contact_cards (owner_user_id);
CREATE INDEX IF NOT EXISTS contact_cards_org_profile ON contact_cards (organization_id, profile);

CREATE TABLE analytics_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    card_id UUID REFERENCES contact_cards(id) ON DELETE SET NULL,
    event_type TEXT NOT NULL,
    meta JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX analytics_events_org_time ON analytics_events (organization_id, created_at DESC);
CREATE INDEX analytics_events_card ON analytics_events (card_id, event_type);

CREATE TABLE lead_submissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    card_id UUID NOT NULL REFERENCES contact_cards(id) ON DELETE CASCADE,
    payload JSONB NOT NULL,
    consent_text TEXT NOT NULL,
    consented_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE org_contacts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    lead_id UUID REFERENCES lead_submissions(id) ON DELETE SET NULL,
    data JSONB NOT NULL,
    notes TEXT NOT NULL DEFAULT '',
    tags TEXT[] NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX org_contacts_org ON org_contacts (organization_id, updated_at DESC);

CREATE TABLE org_webhooks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    url TEXT NOT NULL,
    secret TEXT NOT NULL,
    events TEXT[] NOT NULL DEFAULT '{lead.created}',
    enabled BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);


ALTER TABLE organizations
  ADD COLUMN IF NOT EXISTS brand JSONB NOT NULL DEFAULT '{}';

CREATE TABLE banner_campaigns (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    image_path TEXT,
    link_url TEXT NOT NULL,
    tracking_code TEXT NOT NULL DEFAULT '',
    starts_at TIMESTAMPTZ,
    ends_at TIMESTAMPTZ,
    active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS banner_campaigns;
ALTER TABLE organizations DROP COLUMN IF EXISTS brand;
DROP TABLE IF EXISTS org_webhooks;
DROP TABLE IF EXISTS org_contacts;
DROP TABLE IF EXISTS lead_submissions;
DROP TABLE IF EXISTS analytics_events;
ALTER TABLE contact_cards DROP COLUMN IF EXISTS video_url;
ALTER TABLE contact_cards DROP COLUMN IF EXISTS font_family;
ALTER TABLE contact_cards DROP COLUMN IF EXISTS owner_user_id;
ALTER TABLE contact_cards DROP COLUMN IF EXISTS profile;
DROP TYPE IF EXISTS card_profile;