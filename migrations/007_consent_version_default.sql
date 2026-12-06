-- +goose Up
-- Align the column default with the consent wording version used by the application
-- (internal/httpapi/leads.go consentVersion). Existing rows keep their recorded version.
ALTER TABLE lead_submissions ALTER COLUMN consent_version SET DEFAULT '2026-12-v1';

-- +goose Down
-- Intentionally empty: production migrations are forward-only.
