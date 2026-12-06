package store

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/PAPAMICA/web-card/internal/models"
)

var (
	ErrInvitationEmailMismatch = errors.New("email invité différent du compte connecté")
	ErrInvitationRoleInvalid   = errors.New("rôle invalide")
	ErrInvitationPending       = errors.New("une invitation est déjà en attente pour cet e-mail")
	ErrLastOwner               = errors.New("l'organisation doit garder au moins un propriétaire")
)

func ValidOrgRole(role models.OrgRole) bool { return models.ValidOrgRole(role) }

const orgCols = `o.id, o.name, o.disabled_at, o.created_at,
	(SELECT count(*) FROM contact_cards c WHERE c.organization_id = o.id AND c.deleted_at IS NULL),
	(SELECT count(*) FROM organization_members m WHERE m.organization_id = o.id)`

func scanOrg(row pgx.Row, withRole bool) (*models.Organization, error) {
	var o models.Organization
	dest := []interface{}{&o.ID, &o.Name, &o.DisabledAt, &o.CreatedAt, &o.CardCount, &o.Members}
	if withRole {
		dest = append(dest, &o.Role)
	}
	if err := row.Scan(dest...); err != nil {
		return nil, err
	}
	return &o, nil
}

func (s *Store) CreateOrganization(ctx context.Context, name string) (*models.Organization, error) {
	var id uuid.UUID
	if err := s.pool.QueryRow(ctx, `INSERT INTO organizations (name) VALUES ($1) RETURNING id`, strings.TrimSpace(name)).Scan(&id); err != nil {
		return nil, err
	}
	return s.GetOrganization(ctx, id)
}

func (s *Store) GetOrganization(ctx context.Context, id uuid.UUID) (*models.Organization, error) {
	return scanOrg(s.pool.QueryRow(ctx, `SELECT `+orgCols+` FROM organizations o WHERE o.id = $1`, id), false)
}

func (s *Store) GetOrganizationByName(ctx context.Context, name string) (*models.Organization, error) {
	return scanOrg(s.pool.QueryRow(ctx, `SELECT `+orgCols+` FROM organizations o WHERE o.name = $1 ORDER BY o.created_at LIMIT 1`, name), false)
}

func (s *Store) UpdateOrganization(ctx context.Context, id uuid.UUID, name string, disabled bool) error {
	ct, err := s.pool.Exec(ctx, `
		UPDATE organizations SET name = $2,
			disabled_at = CASE WHEN $3 THEN COALESCE(disabled_at, now()) ELSE NULL END,
			updated_at = now()
		WHERE id = $1`, id, strings.TrimSpace(name), disabled)
	if err == nil && ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

func (s *Store) ListOrganizations(ctx context.Context, q string) ([]models.Organization, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+orgCols+` FROM organizations o
		WHERE $1 = '' OR o.name ILIKE '%' || $1 || '%' ORDER BY o.name`, strings.TrimSpace(q))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Organization{}
	for rows.Next() {
		o, err := scanOrg(rows, false)
		if err != nil {
			return nil, err
		}
		out = append(out, *o)
	}
	return out, rows.Err()
}

func (s *Store) ListUserOrganizations(ctx context.Context, userID uuid.UUID) ([]models.Organization, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+orgCols+`, m.role
		FROM organizations o JOIN organization_members m ON m.organization_id = o.id
		WHERE m.user_id = $1 AND o.disabled_at IS NULL ORDER BY o.name`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Organization{}
	for rows.Next() {
		o, err := scanOrg(rows, true)
		if err != nil {
			return nil, err
		}
		out = append(out, *o)
	}
	return out, rows.Err()
}

// UserOrgRole returns the member role. Disabled organisations grant no role.
func (s *Store) UserOrgRole(ctx context.Context, orgID, userID uuid.UUID) (models.OrgRole, bool, error) {
	var role models.OrgRole
	err := s.pool.QueryRow(ctx, `
		SELECT m.role FROM organization_members m JOIN organizations o ON o.id = m.organization_id
		WHERE m.organization_id = $1 AND m.user_id = $2 AND o.disabled_at IS NULL`, orgID, userID).Scan(&role)
	if err != nil {
		if IsNoRows(err) {
			return "", false, nil
		}
		return "", false, err
	}
	return role, true, nil
}

func (s *Store) AddOrgMember(ctx context.Context, orgID, userID uuid.UUID, role models.OrgRole) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO organization_members (organization_id, user_id, role)
		VALUES ($1, $2, $3)
		ON CONFLICT (organization_id, user_id) DO UPDATE SET role = EXCLUDED.role`, orgID, userID, role)
	return err
}

func (s *Store) ListOrgMembers(ctx context.Context, orgID uuid.UUID) ([]models.OrgMember, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT u.id, u.email, u.display_name, m.role, m.created_at, u.last_login_at
		FROM organization_members m JOIN users u ON u.id = m.user_id
		WHERE m.organization_id = $1 ORDER BY m.role, u.email`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.OrgMember{}
	for rows.Next() {
		var m models.OrgMember
		if err := rows.Scan(&m.UserID, &m.Email, &m.DisplayName, &m.Role, &m.JoinedAt, &m.LastLoginAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) countOwners(ctx context.Context, tx pgx.Tx, orgID uuid.UUID) (int, error) {
	var n int
	err := tx.QueryRow(ctx, `SELECT count(*) FROM organization_members WHERE organization_id = $1 AND role = 'owner'`, orgID).Scan(&n)
	return n, err
}

func (s *Store) SetMemberRole(ctx context.Context, orgID, userID uuid.UUID, role models.OrgRole) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var cur models.OrgRole
	if err := tx.QueryRow(ctx, `SELECT role FROM organization_members WHERE organization_id = $1 AND user_id = $2 FOR UPDATE`, orgID, userID).Scan(&cur); err != nil {
		return err
	}
	if cur == models.RoleOwner && role != models.RoleOwner {
		if n, err := s.countOwners(ctx, tx, orgID); err != nil || n <= 1 {
			if err != nil {
				return err
			}
			return ErrLastOwner
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE organization_members SET role = $3 WHERE organization_id = $1 AND user_id = $2`, orgID, userID, role); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) RemoveMember(ctx context.Context, orgID, userID uuid.UUID) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var cur models.OrgRole
	if err := tx.QueryRow(ctx, `SELECT role FROM organization_members WHERE organization_id = $1 AND user_id = $2 FOR UPDATE`, orgID, userID).Scan(&cur); err != nil {
		return err
	}
	if cur == models.RoleOwner {
		if n, err := s.countOwners(ctx, tx, orgID); err != nil || n <= 1 {
			if err != nil {
				return err
			}
			return ErrLastOwner
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM organization_members WHERE organization_id = $1 AND user_id = $2`, orgID, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// --- invitations ---

type Invitation struct {
	ID             uuid.UUID      `json:"id"`
	OrganizationID uuid.UUID      `json:"organization_id"`
	OrgName        string         `json:"organization_name"`
	Email          string         `json:"email"`
	Role           models.OrgRole `json:"role"`
	ExpiresAt      time.Time      `json:"expires_at"`
	AcceptedAt     *time.Time     `json:"accepted_at,omitempty"`
	RevokedAt      *time.Time     `json:"revoked_at,omitempty"`
	CreatedBy      string         `json:"created_by"`
	CreatedAt      time.Time      `json:"created_at"`
	Status         string         `json:"status"`
	Locale         string         `json:"locale"`
	Cards          []InvitedCard  `json:"cards"`
}

// InvitedCard is a card handed over to the invited user when the invitation is accepted.
type InvitedCard struct {
	ID       uuid.UUID `json:"id"`
	PublicID string    `json:"public_id"`
	Label    string    `json:"label"`
}

func (s *Store) CreateInvitation(ctx context.Context, orgID uuid.UUID, email string, role models.OrgRole, tokenHash string, expires time.Time, createdBy uuid.UUID) (uuid.UUID, error) {
	if !ValidOrgRole(role) {
		return uuid.Nil, ErrInvitationRoleInvalid
	}
	email = normalizeEmail(email)
	// An expired pending invitation must not block a new one.
	_, _ = s.pool.Exec(ctx, `UPDATE invitations SET revoked_at = now()
		WHERE organization_id = $1 AND lower(email) = $2 AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at < now()`, orgID, email)
	var id uuid.UUID
	err := s.pool.QueryRow(ctx, `
		INSERT INTO invitations (organization_id, email, role, token_hash, expires_at, created_by)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		orgID, email, role, tokenHash, expires, createdBy).Scan(&id)
	if isUnique(err, "") {
		return uuid.Nil, ErrInvitationPending
	}
	return id, err
}

// RefreshInvitation replaces the token of a pending invitation (resend).
func (s *Store) RefreshInvitation(ctx context.Context, id uuid.UUID, tokenHash string, expires time.Time) (*Invitation, error) {
	ct, err := s.pool.Exec(ctx, `UPDATE invitations SET token_hash = $2, expires_at = $3
		WHERE id = $1 AND accepted_at IS NULL AND revoked_at IS NULL`, id, tokenHash, expires)
	if err != nil {
		return nil, err
	}
	if ct.RowsAffected() == 0 {
		return nil, pgx.ErrNoRows
	}
	return s.GetInvitation(ctx, id)
}

func (s *Store) RevokeInvitation(ctx context.Context, id uuid.UUID) error {
	ct, err := s.pool.Exec(ctx, `UPDATE invitations SET revoked_at = now() WHERE id = $1 AND accepted_at IS NULL AND revoked_at IS NULL`, id)
	if err == nil && ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

const invitationCols = `i.id, i.organization_id, o.name, i.email, i.role, i.expires_at, i.accepted_at, i.revoked_at,
	COALESCE(u.email, ''), i.created_at, i.locale,
	COALESCE((SELECT json_agg(json_build_object('id', c.id, 'public_id', c.public_id,
		'label', COALESCE(NULLIF(c.label, ''), NULLIF(trim(concat_ws(' ', c.data->>'firstname', c.data->>'lastname')), ''), c.public_id)) ORDER BY c.public_id)
		FROM invitation_cards ic JOIN contact_cards c ON c.id = ic.card_id WHERE ic.invitation_id = i.id), '[]')`

func scanInvitation(row pgx.Row) (*Invitation, error) {
	var i Invitation
	var cards []byte
	if err := row.Scan(&i.ID, &i.OrganizationID, &i.OrgName, &i.Email, &i.Role, &i.ExpiresAt, &i.AcceptedAt, &i.RevokedAt, &i.CreatedBy, &i.CreatedAt, &i.Locale, &cards); err != nil {
		return nil, err
	}
	i.Cards = []InvitedCard{}
	_ = json.Unmarshal(cards, &i.Cards)
	switch {
	case i.AcceptedAt != nil:
		i.Status = "accepted"
	case i.RevokedAt != nil:
		i.Status = "revoked"
	case i.ExpiresAt.Before(time.Now()):
		i.Status = "expired"
	default:
		i.Status = "pending"
	}
	return &i, nil
}

func (s *Store) GetInvitation(ctx context.Context, id uuid.UUID) (*Invitation, error) {
	return scanInvitation(s.pool.QueryRow(ctx, `SELECT `+invitationCols+`
		FROM invitations i JOIN organizations o ON o.id = i.organization_id LEFT JOIN users u ON u.id = i.created_by
		WHERE i.id = $1`, id))
}

// ListInvitations lists invitations of one organisation, or all when orgID is nil.
func (s *Store) ListInvitations(ctx context.Context, orgID *uuid.UUID) ([]Invitation, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+invitationCols+`
		FROM invitations i JOIN organizations o ON o.id = i.organization_id LEFT JOIN users u ON u.id = i.created_by
		WHERE $1::uuid IS NULL OR i.organization_id = $1
		ORDER BY i.created_at DESC LIMIT 500`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Invitation{}
	for rows.Next() {
		i, err := scanInvitation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *i)
	}
	return out, rows.Err()
}

// SetInvitationDetails records the e-mail language and the cards pre-assigned to the invitee.
func (s *Store) SetInvitationDetails(ctx context.Context, id uuid.UUID, locale string, cardIDs []uuid.UUID) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `UPDATE invitations SET locale = $2 WHERE id = $1`, id, locale); err != nil {
		return err
	}
	for _, c := range cardIDs {
		if _, err := tx.Exec(ctx, `INSERT INTO invitation_cards (invitation_id, card_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, id, c); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// AcceptInvitation consumes the token, ensures the invited user exists and adds the
// membership. The token proves ownership of the e-mail address, like a magic link.
func (s *Store) AcceptInvitation(ctx context.Context, tokenHash string) (*models.User, uuid.UUID, error) {
	u, orgID, _, err := s.AcceptInvitationCards(ctx, tokenHash)
	return u, orgID, err
}

// AcceptInvitationCards is AcceptInvitation that also hands over the pre-assigned
// cards (moved into the invitation organisation, owned by the new member) and
// returns their ids.
func (s *Store) AcceptInvitationCards(ctx context.Context, tokenHash string) (*models.User, uuid.UUID, []uuid.UUID, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, uuid.Nil, nil, err
	}
	defer tx.Rollback(ctx)
	var invID, orgID uuid.UUID
	var role models.OrgRole
	var email string
	err = tx.QueryRow(ctx, `
		SELECT i.id, i.organization_id, i.role, i.email FROM invitations i
		JOIN organizations o ON o.id = i.organization_id
		WHERE i.token_hash = $1 AND i.accepted_at IS NULL AND i.revoked_at IS NULL
		  AND i.expires_at > now() AND o.disabled_at IS NULL
		FOR UPDATE OF i`, tokenHash).Scan(&invID, &orgID, &role, &email)
	if err != nil {
		return nil, uuid.Nil, nil, err
	}
	var userID uuid.UUID
	err = tx.QueryRow(ctx, `
		INSERT INTO users (email, display_name) VALUES ($1, '')
		ON CONFLICT (email) DO UPDATE SET email = EXCLUDED.email
		RETURNING id`, normalizeEmail(email)).Scan(&userID)
	if err != nil {
		return nil, uuid.Nil, nil, err
	}
	var disabled *time.Time
	if err := tx.QueryRow(ctx, `SELECT disabled_at FROM users WHERE id = $1`, userID).Scan(&disabled); err != nil {
		return nil, uuid.Nil, nil, err
	}
	if disabled != nil {
		return nil, uuid.Nil, nil, ErrForbidden
	}
	// Never downgrade an existing owner through an invitation.
	if _, err := tx.Exec(ctx, `
		INSERT INTO organization_members (organization_id, user_id, role) VALUES ($1, $2, $3)
		ON CONFLICT (organization_id, user_id) DO UPDATE SET role =
			CASE WHEN organization_members.role = 'owner' THEN organization_members.role ELSE EXCLUDED.role END`,
		orgID, userID, role); err != nil {
		return nil, uuid.Nil, nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE invitations SET accepted_at = now(), accepted_by = $2 WHERE id = $1`, invID, userID); err != nil {
		return nil, uuid.Nil, nil, err
	}
	rows, err := tx.Query(ctx, `UPDATE contact_cards SET organization_id = $2, owner_user_id = $3,
			design_id = CASE WHEN owner_user_id IS NOT DISTINCT FROM $3 THEN design_id ELSE NULL END, updated_at = now()
		WHERE id IN (SELECT card_id FROM invitation_cards WHERE invitation_id = $1) AND deleted_at IS NULL RETURNING id`, invID, orgID, userID)
	if err != nil {
		return nil, uuid.Nil, nil, err
	}
	var cards []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, uuid.Nil, nil, err
		}
		cards = append(cards, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, uuid.Nil, nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, uuid.Nil, nil, err
	}
	u, err := s.GetUserByID(ctx, userID)
	return u, orgID, cards, err
}

// --- brand ---

func (s *Store) SetOrgBrand(ctx context.Context, orgID uuid.UUID, brand models.OrgBrand) error {
	b, _ := json.Marshal(brand)
	_, err := s.pool.Exec(ctx, `UPDATE organizations SET brand = $2, updated_at = now() WHERE id = $1`, orgID, b)
	return err
}

func (s *Store) GetOrgBrand(ctx context.Context, orgID uuid.UUID) (models.OrgBrand, error) {
	var raw []byte
	if err := s.pool.QueryRow(ctx, `SELECT brand FROM organizations WHERE id = $1`, orgID).Scan(&raw); err != nil {
		return models.OrgBrand{}, err
	}
	var b models.OrgBrand
	_ = json.Unmarshal(raw, &b)
	if b.Theme == "" && b.CardTheme != "" {
		b.Theme = b.CardTheme
	}
	return b, nil
}

// PeekInvitation reads a pending invitation without consuming it.
func (s *Store) PeekInvitation(ctx context.Context, tokenHash string) (email, orgName string, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT i.email, o.name FROM invitations i JOIN organizations o ON o.id = i.organization_id
		WHERE i.token_hash = $1 AND i.accepted_at IS NULL AND i.revoked_at IS NULL AND i.expires_at > now() AND o.disabled_at IS NULL`,
		tokenHash).Scan(&email, &orgName)
	return
}
