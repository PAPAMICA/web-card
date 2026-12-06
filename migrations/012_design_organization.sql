-- +goose Up
-- Forward-only: org-scoped designs for super-admin theme management.

ALTER TABLE card_designs
  ADD COLUMN IF NOT EXISTS organization_id UUID REFERENCES organizations(id) ON DELETE CASCADE;

CREATE INDEX IF NOT EXISTS card_designs_org ON card_designs (organization_id);

-- Prefer the organisation of linked cards, then the owner's first membership.
UPDATE card_designs d
SET organization_id = COALESCE(
  (SELECT c.organization_id FROM contact_cards c WHERE c.design_id = d.id AND c.deleted_at IS NULL LIMIT 1),
  (SELECT om.organization_id FROM organization_members om WHERE om.user_id = d.owner_user_id ORDER BY om.created_at LIMIT 1)
)
WHERE d.organization_id IS NULL;

-- +goose Down
-- Intentionally empty: production migrations are forward-only.