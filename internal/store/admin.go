package store

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// --- audit log ---

type AuditEntry struct {
	ID         int64                  `json:"id"`
	ActorID    *uuid.UUID             `json:"actor_user_id,omitempty"`
	ActorEmail string                 `json:"actor_email"`
	Action     string                 `json:"action"`
	TargetType string                 `json:"target_type"`
	TargetID   string                 `json:"target_id"`
	OrgID      *uuid.UUID             `json:"organization_id,omitempty"`
	Meta       map[string]interface{} `json:"meta"`
	IP         string                 `json:"ip"`
	CreatedAt  time.Time              `json:"created_at"`
}

func (s *Store) Audit(ctx context.Context, e AuditEntry) error {
	if e.Meta == nil {
		e.Meta = map[string]interface{}{}
	}
	b, _ := json.Marshal(e.Meta)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_email, action, target_type, target_id, organization_id, meta, ip)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		e.ActorID, e.ActorEmail, e.Action, e.TargetType, e.TargetID, e.OrgID, b, e.IP)
	return err
}

func (s *Store) ListAudit(ctx context.Context, q string, before int64, limit int) ([]AuditEntry, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, actor_user_id, actor_email, action, target_type, target_id, organization_id, meta, ip, created_at
		FROM audit_log
		WHERE ($1 = '' OR action ILIKE '%' || $1 || '%' OR actor_email ILIKE '%' || $1 || '%' OR target_id ILIKE '%' || $1 || '%')
		  AND ($2 = 0 OR id < $2)
		ORDER BY id DESC LIMIT $3`, strings.TrimSpace(q), before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AuditEntry{}
	for rows.Next() {
		var e AuditEntry
		var meta []byte
		if err := rows.Scan(&e.ID, &e.ActorID, &e.ActorEmail, &e.Action, &e.TargetType, &e.TargetID, &e.OrgID, &meta, &e.IP, &e.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(meta, &e.Meta)
		out = append(out, e)
	}
	return out, rows.Err()
}

// --- access requests ---

type AccessRequest struct {
	ID        uuid.UUID  `json:"id"`
	Name      string     `json:"name"`
	Email     string     `json:"email"`
	Company   string     `json:"company"`
	Phone     string     `json:"phone"`
	Message   string     `json:"message"`
	TeamSize  string     `json:"team_size"`
	Locale    string     `json:"locale"`
	Status    string     `json:"status"`
	AdminNote string     `json:"admin_note"`
	OrgID     *uuid.UUID `json:"organization_id,omitempty"`
	HandledBy string     `json:"handled_by"`
	HandledAt *time.Time `json:"handled_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

func (s *Store) CreateAccessRequest(ctx context.Context, r AccessRequest) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.pool.QueryRow(ctx, `
		INSERT INTO access_requests (name, email, company, phone, message, team_size, locale)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		r.Name, normalizeEmail(r.Email), r.Company, r.Phone, r.Message, r.TeamSize, r.Locale).Scan(&id)
	return id, err
}

const accessCols = `a.id, a.name, a.email, a.company, a.phone, a.message, a.team_size, a.locale, a.status, a.admin_note,
	a.organization_id, COALESCE(u.email, ''), a.handled_at, a.created_at`

func scanAccess(row pgx.Row) (*AccessRequest, error) {
	var r AccessRequest
	if err := row.Scan(&r.ID, &r.Name, &r.Email, &r.Company, &r.Phone, &r.Message, &r.TeamSize, &r.Locale, &r.Status, &r.AdminNote,
		&r.OrgID, &r.HandledBy, &r.HandledAt, &r.CreatedAt); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Store) ListAccessRequests(ctx context.Context, status string) ([]AccessRequest, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+accessCols+` FROM access_requests a LEFT JOIN users u ON u.id = a.handled_by
		WHERE $1 = '' OR a.status = $1 ORDER BY a.created_at DESC LIMIT 500`, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AccessRequest{}
	for rows.Next() {
		r, err := scanAccess(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *r)
	}
	return out, rows.Err()
}

func (s *Store) GetAccessRequest(ctx context.Context, id uuid.UUID) (*AccessRequest, error) {
	return scanAccess(s.pool.QueryRow(ctx, `SELECT `+accessCols+` FROM access_requests a LEFT JOIN users u ON u.id = a.handled_by WHERE a.id = $1`, id))
}

func (s *Store) DecideAccessRequest(ctx context.Context, id uuid.UUID, status, note string, orgID *uuid.UUID, by uuid.UUID) error {
	ct, err := s.pool.Exec(ctx, `
		UPDATE access_requests SET status = $2, admin_note = $3, organization_id = $4, handled_by = $5, handled_at = now()
		WHERE id = $1 AND status = 'pending'`, id, status, note, orgID, by)
	if err == nil && ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

// --- contact messages ---

type ContactMessage struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Subject   string    `json:"subject"`
	Message   string    `json:"message"`
	Locale    string    `json:"locale"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Store) CreateContactMessage(ctx context.Context, m ContactMessage) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.pool.QueryRow(ctx, `INSERT INTO contact_messages (name, email, subject, message, locale) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		m.Name, normalizeEmail(m.Email), m.Subject, m.Message, m.Locale).Scan(&id)
	return id, err
}

func (s *Store) ListContactMessages(ctx context.Context, status string) ([]ContactMessage, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, name, email, subject, message, locale, status, created_at FROM contact_messages
		WHERE $1 = '' OR status = $1 ORDER BY created_at DESC LIMIT 500`, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ContactMessage{}
	for rows.Next() {
		var m ContactMessage
		if err := rows.Scan(&m.ID, &m.Name, &m.Email, &m.Subject, &m.Message, &m.Locale, &m.Status, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) SetContactMessageStatus(ctx context.Context, id uuid.UUID, status string) error {
	ct, err := s.pool.Exec(ctx, `UPDATE contact_messages SET status = $2 WHERE id = $1`, id, status)
	if err == nil && ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

// --- global stats ---

type GlobalStats struct {
	Users           int   `json:"users"`
	ActiveUsers30d  int   `json:"active_users_30d"`
	Organizations   int   `json:"organizations"`
	Cards           int   `json:"cards"`
	LiveCards       int   `json:"live_cards"`
	LegacyCards     int   `json:"legacy_cards"`
	Views30d        int64 `json:"views_30d"`
	Saves30d        int64 `json:"saves_30d"`
	Leads30d        int64 `json:"leads_30d"`
	PendingRequests int   `json:"pending_access_requests"`
	NewMessages     int   `json:"new_messages"`
	PendingInvites  int   `json:"pending_invitations"`
}

func (s *Store) GlobalStats(ctx context.Context) (GlobalStats, error) {
	var g GlobalStats
	err := s.pool.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM users),
		(SELECT count(*) FROM users WHERE last_login_at > now() - interval '30 days'),
		(SELECT count(*) FROM organizations),
		(SELECT count(*) FROM contact_cards WHERE deleted_at IS NULL),
		(SELECT count(*) FROM contact_cards WHERE deleted_at IS NULL AND disabled_at IS NULL),
		(SELECT count(*) FROM contact_cards WHERE source = 'legacy_import' AND deleted_at IS NULL),
		(SELECT count(*) FROM analytics_events WHERE event_type = 'card.view' AND created_at > now() - interval '30 days'),
		(SELECT count(*) FROM analytics_events WHERE event_type IN ('vcard.download', 'wallet.apple', 'wallet.google') AND created_at > now() - interval '30 days'),
		(SELECT count(*) FROM lead_submissions WHERE created_at > now() - interval '30 days'),
		(SELECT count(*) FROM access_requests WHERE status = 'pending'),
		(SELECT count(*) FROM contact_messages WHERE status = 'new'),
		(SELECT count(*) FROM invitations WHERE accepted_at IS NULL AND revoked_at IS NULL AND expires_at > now())`).
		Scan(&g.Users, &g.ActiveUsers30d, &g.Organizations, &g.Cards, &g.LiveCards, &g.LegacyCards,
			&g.Views30d, &g.Saves30d, &g.Leads30d, &g.PendingRequests, &g.NewMessages, &g.PendingInvites)
	return g, err
}

// UserExport gathers the personal data of a user (GDPR access right).
func (s *Store) UserExport(ctx context.Context, userID uuid.UUID) (map[string]interface{}, error) {
	u, err := s.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	orgs, err := s.ListUserOrganizations(ctx, userID)
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `SELECT `+cardSelectCols+cardFrom+`WHERE c.owner_user_id = $1 AND c.deleted_at IS NULL`, userID)
	if err != nil {
		return nil, err
	}
	cards, err := scanCards(rows)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"user": u, "organizations": orgs, "cards": cards, "exported_at": time.Now().UTC()}, nil
}
