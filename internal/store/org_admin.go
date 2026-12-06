package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/PAPAMICA/web-card/internal/models"
)

var ErrInvitationEmailMismatch = errors.New("email invité différent du compte connecté")
var ErrInvitationRoleInvalid = errors.New("rôle invalide")

func (s *Store) ListOrganizations(ctx context.Context) ([]models.Organization, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, plan_id, created_at FROM organizations ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Organization
	for rows.Next() {
		var o models.Organization
		if err := rows.Scan(&o.ID, &o.Name, &o.PlanID, &o.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (s *Store) ListUsers(ctx context.Context) ([]models.User, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, email, display_name, is_super_admin, created_at FROM users ORDER BY email`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Email, &u.DisplayName, &u.IsSuperAdmin, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func ValidOrgRole(role models.OrgRole) bool {
	return role == models.RoleOwner || role == models.RoleEditor
}

func (s *Store) CreateInvitation(ctx context.Context, orgID uuid.UUID, email string, role models.OrgRole, tokenHash string, expires time.Time, createdBy uuid.UUID) error {
	if !ValidOrgRole(role) {
		return ErrInvitationRoleInvalid
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO invitations (organization_id, email, role, token_hash, expires_at, created_by)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		orgID, normalizeEmail(email), role, tokenHash, expires, createdBy)
	return err
}

func (s *Store) AcceptInvitation(ctx context.Context, tokenHash string, userID uuid.UUID) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var orgID uuid.UUID
	var role models.OrgRole
	var email string
	err = tx.QueryRow(ctx, `
		UPDATE invitations SET accepted_at = now()
		WHERE token_hash = $1 AND accepted_at IS NULL AND expires_at > now()
		RETURNING organization_id, role, email`, tokenHash).Scan(&orgID, &role, &email)
	if err != nil {
		return err
	}

	var userEmail string
	if err := tx.QueryRow(ctx, `SELECT email FROM users WHERE id = $1`, userID).Scan(&userEmail); err != nil {
		return err
	}
	if normalizeEmail(userEmail) != normalizeEmail(email) {
		return ErrInvitationEmailMismatch
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO organization_members (organization_id, user_id, role) VALUES ($1, $2, $3)
		ON CONFLICT (organization_id, user_id) DO UPDATE SET role = EXCLUDED.role`,
		orgID, userID, role)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) ListPendingInvitations(ctx context.Context, orgID uuid.UUID) ([]map[string]interface{}, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, email, role, expires_at, created_at FROM invitations
		WHERE organization_id = $1 AND accepted_at IS NULL ORDER BY created_at DESC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []map[string]interface{}
	for rows.Next() {
		var id uuid.UUID
		var email string
		var role models.OrgRole
		var exp, created time.Time
		if err := rows.Scan(&id, &email, &role, &exp, &created); err != nil {
			return nil, err
		}
		out = append(out, map[string]interface{}{
			"id": id.String(), "email": email, "role": role,
			"expires_at": exp, "created_at": created,
		})
	}
	return out, rows.Err()
}

func (s *Store) MoveOrgCards(ctx context.Context, fromOrg, toOrg uuid.UUID) (int64, error) {
	ct, err := s.pool.Exec(ctx, `
		UPDATE contact_cards SET organization_id = $2, updated_at = now()
		WHERE organization_id = $1`, fromOrg, toOrg)
	if err != nil {
		return 0, err
	}
	return ct.RowsAffected(), nil
}

func IsNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

func (s *Store) PurgeExpiredAuth(ctx context.Context) error {
	_, _ = s.pool.Exec(ctx, `DELETE FROM sessions WHERE expires_at < now()`)
	_, _ = s.pool.Exec(ctx, `DELETE FROM magic_link_tokens WHERE expires_at < now()`)
	return nil
}
