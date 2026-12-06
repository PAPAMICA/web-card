package store

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/PAPAMICA/web-card/internal/models"
)

func (s *Store) TrackEvent(ctx context.Context, orgID uuid.UUID, cardID *uuid.UUID, eventType string, meta map[string]interface{}) error {
	b, _ := json.Marshal(meta)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO analytics_events (organization_id, card_id, event_type, meta)
		VALUES ($1, $2, $3, $4)`, orgID, cardID, eventType, b)
	return err
}

type AnalyticsSummary struct {
	Views        int64 `json:"views"`
	VCardSaves   int64 `json:"vcard_saves"`
	WalletSaves  int64 `json:"wallet_saves"`
	Leads        int64 `json:"leads"`
}

func (s *Store) OrgAnalytics(ctx context.Context, orgID uuid.UUID, since time.Time) (AnalyticsSummary, error) {
	var sum AnalyticsSummary
	rows, err := s.pool.Query(ctx, `
		SELECT event_type, count(*) FROM analytics_events
		WHERE organization_id = $1 AND created_at >= $2
		GROUP BY event_type`, orgID, since)
	if err != nil {
		return sum, err
	}
	defer rows.Close()
	for rows.Next() {
		var t string
		var n int64
		if err := rows.Scan(&t, &n); err != nil {
			return sum, err
		}
		switch t {
		case "card.view":
			sum.Views = n
		case "vcard.download":
			sum.VCardSaves = n
		case "wallet.apple", "wallet.google":
			sum.WalletSaves += n
		case "lead.created":
			sum.Leads = n
		}
	}
	return sum, nil
}

func (s *Store) CardAnalytics(ctx context.Context, cardID uuid.UUID, since time.Time) (AnalyticsSummary, error) {
	var sum AnalyticsSummary
	rows, err := s.pool.Query(ctx, `
		SELECT event_type, count(*) FROM analytics_events
		WHERE card_id = $1 AND created_at >= $2
		GROUP BY event_type`, cardID, since)
	if err != nil {
		return sum, err
	}
	defer rows.Close()
	for rows.Next() {
		var t string
		var n int64
		if err := rows.Scan(&t, &n); err != nil {
			return sum, err
		}
		switch t {
		case "card.view":
			sum.Views = n
		case "vcard.download":
			sum.VCardSaves = n
		case "wallet.apple", "wallet.google":
			sum.WalletSaves += n
		case "lead.created":
			sum.Leads = n
		}
	}
	return sum, nil
}

func (s *Store) CreateLead(ctx context.Context, orgID, cardID uuid.UUID, payload map[string]interface{}, consent string) (uuid.UUID, error) {
	b, _ := json.Marshal(payload)
	var id uuid.UUID
	err := s.pool.QueryRow(ctx, `
		INSERT INTO lead_submissions (organization_id, card_id, payload, consent_text)
		VALUES ($1, $2, $3, $4) RETURNING id`, orgID, cardID, b, consent).Scan(&id)
	if err != nil {
		return uuid.Nil, err
	}
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO org_contacts (organization_id, lead_id, data)
		VALUES ($1, $2, $3)`, orgID, id, b)
	return id, nil
}

func (s *Store) ListOrgContacts(ctx context.Context, orgID uuid.UUID) ([]map[string]interface{}, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, data, notes, tags, created_at, updated_at
		FROM org_contacts WHERE organization_id = $1 ORDER BY updated_at DESC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []map[string]interface{}
	for rows.Next() {
		var id uuid.UUID
		var data []byte
		var notes string
		var tags []string
		var created, updated time.Time
		if err := rows.Scan(&id, &data, &notes, &tags, &created, &updated); err != nil {
			return nil, err
		}
		var payload map[string]interface{}
		_ = json.Unmarshal(data, &payload)
		out = append(out, map[string]interface{}{
			"id": id.String(), "data": payload, "notes": notes, "tags": tags,
			"created_at": created, "updated_at": updated,
		})
	}
	return out, rows.Err()
}

func (s *Store) UpdateOrgContact(ctx context.Context, orgID, contactID uuid.UUID, notes string, tags []string) error {
	ct, err := s.pool.Exec(ctx, `
		UPDATE org_contacts SET notes = $3, tags = $4, updated_at = now()
		WHERE id = $2 AND organization_id = $1`, orgID, contactID, notes, tags)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (s *Store) GetOrgWebhook(ctx context.Context, orgID uuid.UUID) (url, secret string, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT url, secret FROM org_webhooks
		WHERE organization_id = $1 AND enabled = true LIMIT 1`, orgID).Scan(&url, &secret)
	return
}

func (s *Store) UpsertOrgWebhook(ctx context.Context, orgID uuid.UUID, url, secret string) error {
	_, _ = s.pool.Exec(ctx, `DELETE FROM org_webhooks WHERE organization_id = $1`, orgID)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO org_webhooks (organization_id, url, secret, enabled)
		VALUES ($1, $2, $3, true)`, orgID, url, secret)
	return err
}

func (s *Store) SetOrgBrand(ctx context.Context, orgID uuid.UUID, brand models.OrgBrand) error {
	b, _ := json.Marshal(brand)
	_, err := s.pool.Exec(ctx, `UPDATE organizations SET brand = $2, updated_at = now() WHERE id = $1`, orgID, b)
	return err
}

func (s *Store) GetOrgBrand(ctx context.Context, orgID uuid.UUID) (models.OrgBrand, error) {
	var raw []byte
	err := s.pool.QueryRow(ctx, `SELECT brand FROM organizations WHERE id = $1`, orgID).Scan(&raw)
	if err != nil {
		return models.OrgBrand{}, err
	}
	var b models.OrgBrand
	_ = json.Unmarshal(raw, &b)
	return b, nil
}

func (s *Store) DirectorySearch(ctx context.Context, orgID uuid.UUID, q string, limit int) ([]models.ContactCard, error) {
	q = strings.TrimSpace(q)
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	pattern := "%" + q + "%"
	rows, err := s.pool.Query(ctx, `
		SELECT `+cardSelectCols+` FROM contact_cards
		WHERE organization_id = $1 AND (
			data->>'firstname' ILIKE $2 OR data->>'lastname' ILIKE $2 OR
			data->>'email' ILIKE $2 OR data->>'company' ILIKE $2 OR slug ILIKE $2
		)
		ORDER BY updated_at DESC LIMIT $3`, orgID, pattern, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCards(rows)
}

func (s *Store) UpdateCardMeta(ctx context.Context, cardID uuid.UUID, profile models.CardProfile, font string, video *string, slug *string, owner *uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE contact_cards SET profile = $2, font_family = $3, video_url = $4, slug = $5, owner_user_id = $6, updated_at = now()
		WHERE id = $1`, cardID, profile, font, video, slug, owner)
	return err
}

func (s *Store) BulkCreateCards(ctx context.Context, orgID uuid.UUID, rows []map[string]string) (int, error) {
	n := 0
	for _, r := range rows {
		data, _ := json.Marshal(map[string]string{
			"firstname": r["firstname"], "lastname": r["lastname"], "email": r["email"],
			"job": r["job"], "company": r["company"], "numbers_mobile": r["phone"],
		})
		wallet, _ := json.Marshal(models.DefaultWalletPassStyle("#0288d1", "#64b5f6"))
		_, err := s.pool.Exec(ctx, `
			INSERT INTO contact_cards (organization_id, public_id, data, wallet, color1, color2)
			VALUES ($1, $2, $3, $4, '#0288d1', '#64b5f6')`,
			orgID, uuid.New().String(), data, wallet)
		if err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

func (s *Store) ListUserCards(ctx context.Context, userID, orgID uuid.UUID) ([]models.ContactCard, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+cardSelectCols+` FROM contact_cards
		WHERE organization_id = $1 AND (owner_user_id = $2 OR owner_user_id IS NULL)
		ORDER BY profile, updated_at DESC`, orgID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCards(rows)
}

func (s *Store) ListBannerCampaigns(ctx context.Context, orgID uuid.UUID) ([]map[string]interface{}, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, link_url, image_path, tracking_code, starts_at, ends_at, active, created_at
		FROM banner_campaigns WHERE organization_id = $1 ORDER BY created_at DESC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []map[string]interface{}
	for rows.Next() {
		var id uuid.UUID
		var name, link, img, track string
		var starts, ends *time.Time
		var active bool
		var created time.Time
		if err := rows.Scan(&id, &name, &link, &img, &track, &starts, &ends, &active, &created); err != nil {
			return nil, err
		}
		out = append(out, map[string]interface{}{
			"id": id.String(), "name": name, "link_url": link, "image_path": img,
			"tracking_code": track, "starts_at": starts, "ends_at": ends, "active": active, "created_at": created,
		})
	}
	return out, rows.Err()
}

func (s *Store) CreateBannerCampaign(ctx context.Context, orgID uuid.UUID, name, linkURL, image string, starts, ends *time.Time) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.pool.QueryRow(ctx, `
		INSERT INTO banner_campaigns (organization_id, name, link_url, image_path, starts_at, ends_at, active)
		VALUES ($1, $2, $3, $4, $5, $6, true) RETURNING id`,
		orgID, name, linkURL, image, starts, ends).Scan(&id)
	return id, err
}

func (s *Store) ActiveBanner(ctx context.Context, orgID uuid.UUID) (map[string]interface{}, error) {
	var id uuid.UUID
	var name, link, img, track string
	err := s.pool.QueryRow(ctx, `
		SELECT id, name, link_url, image_path, tracking_code FROM banner_campaigns
		WHERE organization_id = $1 AND active = true
		  AND (starts_at IS NULL OR starts_at <= now())
		  AND (ends_at IS NULL OR ends_at >= now())
		ORDER BY created_at DESC LIMIT 1`, orgID).Scan(&id, &name, &link, &img, &track)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"id": id.String(), "name": name, "link_url": link, "image_path": img, "tracking_code": track,
	}, nil
}
