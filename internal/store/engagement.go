package store

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// --- analytics ---

func (s *Store) TrackEvent(ctx context.Context, orgID uuid.UUID, cardID *uuid.UUID, eventType string, meta map[string]interface{}) error {
	b, _ := json.Marshal(meta)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO analytics_events (organization_id, card_id, event_type, meta)
		VALUES ($1, $2, $3, $4)`, orgID, cardID, eventType, b)
	return err
}

type AnalyticsSummary struct {
	Views       int64          `json:"views"`
	VCardSaves  int64          `json:"vcard_saves"`
	WalletSaves int64          `json:"wallet_saves"`
	Leads       int64          `json:"leads"`
	Daily       []DailyPoint   `json:"daily"`
	Sources     map[string]int `json:"sources"`
	TopCards    []TopCard      `json:"top_cards,omitempty"`
}

type DailyPoint struct {
	Day   string `json:"day"`
	Views int64  `json:"views"`
	Saves int64  `json:"saves"`
	Leads int64  `json:"leads"`
}

type TopCard struct {
	CardID uuid.UUID `json:"card_id"`
	Name   string    `json:"name"`
	Views  int64     `json:"views"`
}

type AnalyticsScope struct {
	OrgID  *uuid.UUID
	CardID *uuid.UUID
	// CardIDs restricts an organisation scope to a set of cards (members).
	CardIDs []uuid.UUID
}

const scopeWhere = `($1::uuid IS NULL OR organization_id = $1) AND ($2::uuid IS NULL OR card_id = $2)
	AND (cardinality($3::uuid[]) = 0 OR card_id = ANY($3)) AND created_at >= $4`

func (s *Store) Analytics(ctx context.Context, sc AnalyticsScope, days int) (AnalyticsSummary, error) {
	if days <= 0 || days > 365 {
		days = 30
	}
	if sc.CardIDs == nil {
		sc.CardIDs = []uuid.UUID{}
	}
	since := time.Now().AddDate(0, 0, -days+1).Truncate(24 * time.Hour)
	sum := AnalyticsSummary{Sources: map[string]int{}, Daily: []DailyPoint{}}
	rows, err := s.pool.Query(ctx, `
		SELECT to_char(date_trunc('day', created_at), 'YYYY-MM-DD'), event_type, count(*)
		FROM analytics_events WHERE `+scopeWhere+`
		GROUP BY 1, 2`, sc.OrgID, sc.CardID, sc.CardIDs, since)
	if err != nil {
		return sum, err
	}
	byDay := map[string]*DailyPoint{}
	for rows.Next() {
		var day, t string
		var n int64
		if err := rows.Scan(&day, &t, &n); err != nil {
			rows.Close()
			return sum, err
		}
		p := byDay[day]
		if p == nil {
			p = &DailyPoint{Day: day}
			byDay[day] = p
		}
		switch t {
		case "card.view":
			sum.Views += n
			p.Views += n
		case "vcard.download":
			sum.VCardSaves += n
			p.Saves += n
		case "wallet.apple", "wallet.google":
			sum.WalletSaves += n
			p.Saves += n
		case "lead.created":
			sum.Leads += n
			p.Leads += n
		}
	}
	rows.Close()
	for i := 0; i < days; i++ {
		d := since.AddDate(0, 0, i).Format("2006-01-02")
		if p, ok := byDay[d]; ok {
			sum.Daily = append(sum.Daily, *p)
		} else {
			sum.Daily = append(sum.Daily, DailyPoint{Day: d})
		}
	}
	srcRows, err := s.pool.Query(ctx, `
		SELECT COALESCE(NULLIF(meta->>'src', ''), 'direct'), count(*) FROM analytics_events
		WHERE event_type = 'card.view' AND `+scopeWhere+` GROUP BY 1`, sc.OrgID, sc.CardID, sc.CardIDs, since)
	if err != nil {
		return sum, err
	}
	for srcRows.Next() {
		var k string
		var n int
		if err := srcRows.Scan(&k, &n); err != nil {
			srcRows.Close()
			return sum, err
		}
		sum.Sources[k] = n
	}
	srcRows.Close()
	if sc.CardID == nil {
		top, err := s.pool.Query(ctx, `
			SELECT e.card_id, COALESCE(NULLIF(trim(concat(c.data->>'firstname', ' ', c.data->>'lastname')), ''), c.data->>'company', c.public_id), count(*)
			FROM analytics_events e JOIN contact_cards c ON c.id = e.card_id
			WHERE e.event_type = 'card.view' AND ($1::uuid IS NULL OR e.organization_id = $1) AND ($2::uuid IS NULL OR e.card_id = $2)
			  AND (cardinality($3::uuid[]) = 0 OR e.card_id = ANY($3)) AND e.created_at >= $4
			GROUP BY 1, 2 ORDER BY 3 DESC LIMIT 5`, sc.OrgID, sc.CardID, sc.CardIDs, since)
		if err != nil {
			return sum, err
		}
		for top.Next() {
			var t TopCard
			if err := top.Scan(&t.CardID, &t.Name, &t.Views); err != nil {
				top.Close()
				return sum, err
			}
			sum.TopCards = append(sum.TopCards, t)
		}
		top.Close()
	}
	return sum, nil
}

// --- leads / contacts ---

func (s *Store) CreateLead(ctx context.Context, orgID, cardID uuid.UUID, payload map[string]interface{}, consentText, consentVersion, locale string) (uuid.UUID, error) {
	b, _ := json.Marshal(payload)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer tx.Rollback(ctx)
	var id uuid.UUID
	if err := tx.QueryRow(ctx, `
		INSERT INTO lead_submissions (organization_id, card_id, payload, consent_text, consent_version, locale)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`, orgID, cardID, b, consentText, consentVersion, locale).Scan(&id); err != nil {
		return uuid.Nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO org_contacts (organization_id, lead_id, card_id, data) VALUES ($1, $2, $3, $4)`, orgID, id, cardID, b); err != nil {
		return uuid.Nil, err
	}
	return id, tx.Commit(ctx)
}

type Contact struct {
	ID          uuid.UUID              `json:"id"`
	CardID      *uuid.UUID             `json:"card_id,omitempty"`
	CardName    string                 `json:"card_name"`
	Data        map[string]interface{} `json:"data"`
	Notes       string                 `json:"notes"`
	Tags        []string               `json:"tags"`
	ConsentText string                 `json:"consent_text"`
	ConsentVer  string                 `json:"consent_version"`
	ConsentedAt *time.Time             `json:"consented_at,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// ListContacts lists the leads of an organisation; cardIDs restricts to some cards (members).
func (s *Store) ListContacts(ctx context.Context, orgID uuid.UUID, cardID *uuid.UUID, cardIDs []uuid.UUID, q string) ([]Contact, error) {
	if cardIDs == nil {
		cardIDs = []uuid.UUID{}
	}
	rows, err := s.pool.Query(ctx, `
		SELECT oc.id, oc.card_id,
			COALESCE(NULLIF(trim(concat(c.data->>'firstname', ' ', c.data->>'lastname')), ''), c.data->>'company', c.public_id, ''),
			oc.data, oc.notes, oc.tags, COALESCE(ls.consent_text, ''), COALESCE(ls.consent_version, ''), ls.consented_at, oc.created_at, oc.updated_at
		FROM org_contacts oc
		LEFT JOIN contact_cards c ON c.id = oc.card_id
		LEFT JOIN lead_submissions ls ON ls.id = oc.lead_id
		WHERE oc.organization_id = $1 AND ($2::uuid IS NULL OR oc.card_id = $2)
		  AND (cardinality($3::uuid[]) = 0 OR oc.card_id = ANY($3))
		  AND ($4 = '' OR oc.data::text ILIKE '%' || $4 || '%' OR oc.notes ILIKE '%' || $4 || '%')
		ORDER BY oc.created_at DESC LIMIT 2000`, orgID, cardID, cardIDs, strings.TrimSpace(q))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Contact{}
	for rows.Next() {
		var c Contact
		var data []byte
		if err := rows.Scan(&c.ID, &c.CardID, &c.CardName, &data, &c.Notes, &c.Tags, &c.ConsentText, &c.ConsentVer, &c.ConsentedAt, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(data, &c.Data)
		if c.Tags == nil {
			c.Tags = []string{}
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

type ContactSummary struct {
	Total  int `json:"total"`
	Unseen int `json:"unseen"`
}

// ContactSummary counts contacts visible to the user in an organisation.
// cardIDs restricts to some cards (empty slice = no restriction).
func (s *Store) ContactSummary(ctx context.Context, orgID, userID uuid.UUID, cardIDs []uuid.UUID) (ContactSummary, error) {
	if cardIDs == nil {
		cardIDs = []uuid.UUID{}
	}
	var sum ContactSummary
	err := s.pool.QueryRow(ctx, `
		SELECT count(*)::int,
			count(*) FILTER (WHERE oc.created_at > COALESCE(om.contacts_seen_at, '-infinity'::timestamptz))::int
		FROM org_contacts oc
		JOIN organization_members om ON om.organization_id = oc.organization_id AND om.user_id = $2
		WHERE oc.organization_id = $1
		  AND (cardinality($3::uuid[]) = 0 OR oc.card_id = ANY($3))`, orgID, userID, cardIDs).Scan(&sum.Total, &sum.Unseen)
	return sum, err
}

func (s *Store) MarkContactsSeen(ctx context.Context, orgID, userID uuid.UUID) error {
	ct, err := s.pool.Exec(ctx, `
		UPDATE organization_members SET contacts_seen_at = now()
		WHERE organization_id = $1 AND user_id = $2`, orgID, userID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (s *Store) GetContactCard(ctx context.Context, orgID, contactID uuid.UUID) (*uuid.UUID, error) {
	var card *uuid.UUID
	err := s.pool.QueryRow(ctx, `SELECT card_id FROM org_contacts WHERE id = $2 AND organization_id = $1`, orgID, contactID).Scan(&card)
	return card, err
}

func (s *Store) UpdateContact(ctx context.Context, orgID, contactID uuid.UUID, notes string, tags []string) error {
	if tags == nil {
		tags = []string{}
	}
	ct, err := s.pool.Exec(ctx, `
		UPDATE org_contacts SET notes = $3, tags = $4, updated_at = now()
		WHERE id = $2 AND organization_id = $1`, orgID, contactID, notes, tags)
	if err == nil && ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

// DeleteContact erases a lead and its submission (GDPR right to erasure).
func (s *Store) DeleteContact(ctx context.Context, orgID, contactID uuid.UUID) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var leadID *uuid.UUID
	if err := tx.QueryRow(ctx, `DELETE FROM org_contacts WHERE id = $2 AND organization_id = $1 RETURNING lead_id`, orgID, contactID).Scan(&leadID); err != nil {
		return err
	}
	if leadID != nil {
		if _, err := tx.Exec(ctx, `DELETE FROM lead_submissions WHERE id = $1`, *leadID); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// --- webhooks ---

func (s *Store) GetOrgWebhook(ctx context.Context, orgID uuid.UUID) (url, secret string, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT url, secret FROM org_webhooks
		WHERE organization_id = $1 AND enabled = true ORDER BY created_at DESC LIMIT 1`, orgID).Scan(&url, &secret)
	return
}

func (s *Store) UpsertOrgWebhook(ctx context.Context, orgID uuid.UUID, url, secret string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `DELETE FROM org_webhooks WHERE organization_id = $1`, orgID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO org_webhooks (organization_id, url, secret, enabled) VALUES ($1, $2, $3, true)`, orgID, url, secret); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) DeleteOrgWebhook(ctx context.Context, orgID uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM org_webhooks WHERE organization_id = $1`, orgID)
	return err
}

type WebhookDelivery struct {
	Event      string    `json:"event"`
	StatusCode int       `json:"status_code"`
	Error      string    `json:"error"`
	DurationMS int       `json:"duration_ms"`
	CreatedAt  time.Time `json:"created_at"`
}

func (s *Store) LogWebhookDelivery(ctx context.Context, orgID uuid.UUID, d WebhookDelivery) error {
	if len(d.Error) > 500 {
		d.Error = d.Error[:500]
	}
	_, err := s.pool.Exec(ctx, `INSERT INTO webhook_deliveries (organization_id, event, status_code, error, duration_ms) VALUES ($1, $2, $3, $4, $5)`,
		orgID, d.Event, d.StatusCode, d.Error, d.DurationMS)
	return err
}

func (s *Store) ListWebhookDeliveries(ctx context.Context, orgID uuid.UUID) ([]WebhookDelivery, error) {
	rows, err := s.pool.Query(ctx, `SELECT event, status_code, error, duration_ms, created_at FROM webhook_deliveries
		WHERE organization_id = $1 ORDER BY created_at DESC LIMIT 20`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []WebhookDelivery{}
	for rows.Next() {
		var d WebhookDelivery
		if err := rows.Scan(&d.Event, &d.StatusCode, &d.Error, &d.DurationMS, &d.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}
