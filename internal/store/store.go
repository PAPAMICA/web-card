package store

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PAPAMICA/web-card/internal/models"
)

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Pool() *pgxpool.Pool {
	return s.pool
}

func (s *Store) BootstrapSuperAdmin(ctx context.Context, email string) error {
	email = normalizeEmail(email)
	if email == "" {
		return nil
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO users (email, is_super_admin, display_name)
		VALUES ($1, true, 'Administrateur')
		ON CONFLICT (email) DO UPDATE SET is_super_admin = true`, email)
	return err
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	email = normalizeEmail(email)
	var u models.User
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, display_name, is_super_admin, created_at
		FROM users WHERE lower(email) = $1`, email).
		Scan(&u.ID, &u.Email, &u.DisplayName, &u.IsSuperAdmin, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Store) GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	var u models.User
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, display_name, is_super_admin, created_at
		FROM users WHERE id = $1`, id).
		Scan(&u.ID, &u.Email, &u.DisplayName, &u.IsSuperAdmin, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Store) CreateUser(ctx context.Context, email, displayName string) (*models.User, error) {
	email = normalizeEmail(email)
	var u models.User
	err := s.pool.QueryRow(ctx, `
		INSERT INTO users (email, display_name) VALUES ($1, $2)
		RETURNING id, email, display_name, is_super_admin, created_at`,
		email, displayName).
		Scan(&u.ID, &u.Email, &u.DisplayName, &u.IsSuperAdmin, &u.CreatedAt)
	return &u, err
}

func (s *Store) CreateOrganization(ctx context.Context, name string) (*models.Organization, error) {
	var o models.Organization
	err := s.pool.QueryRow(ctx, `
		INSERT INTO organizations (name) VALUES ($1)
		RETURNING id, name, plan_id, created_at`, name).
		Scan(&o.ID, &o.Name, &o.PlanID, &o.CreatedAt)
	return &o, err
}

func (s *Store) AddOrgMember(ctx context.Context, orgID, userID uuid.UUID, role models.OrgRole) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO organization_members (organization_id, user_id, role)
		VALUES ($1, $2, $3)
		ON CONFLICT DO NOTHING`, orgID, userID, role)
	return err
}

func (s *Store) UserOrgRole(ctx context.Context, orgID, userID uuid.UUID) (models.OrgRole, bool, error) {
	var role models.OrgRole
	err := s.pool.QueryRow(ctx, `
		SELECT role FROM organization_members
		WHERE organization_id = $1 AND user_id = $2`, orgID, userID).Scan(&role)
	if err != nil {
		return "", false, err
	}
	return role, true, nil
}

func (s *Store) ListUserOrganizations(ctx context.Context, userID uuid.UUID) ([]models.Organization, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT o.id, o.name, o.plan_id, o.created_at
		FROM organizations o
		JOIN organization_members m ON m.organization_id = o.id
		WHERE m.user_id = $1
		ORDER BY o.name`, userID)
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

func (s *Store) GetOrganizationByName(ctx context.Context, name string) (*models.Organization, error) {
	var o models.Organization
	err := s.pool.QueryRow(ctx, `
		SELECT id, name, plan_id, created_at FROM organizations WHERE name = $1`, name).
		Scan(&o.ID, &o.Name, &o.PlanID, &o.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func (s *Store) CreateMagicLink(ctx context.Context, email, tokenHash string, expires time.Time) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO magic_link_tokens (email, token_hash, expires_at)
		VALUES ($1, $2, $3)`, normalizeEmail(email), tokenHash, expires)
	return err
}

func (s *Store) ConsumeMagicLink(ctx context.Context, tokenHash string) (string, error) {
	var email string
	err := s.pool.QueryRow(ctx, `
		UPDATE magic_link_tokens
		SET used_at = now()
		WHERE token_hash = $1 AND used_at IS NULL AND expires_at > now()
		RETURNING email`, tokenHash).Scan(&email)
	return email, err
}

func (s *Store) CreateSession(ctx context.Context, userID uuid.UUID, tokenHash string, expires time.Time) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO sessions (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`,
		userID, tokenHash, expires)
	return err
}

func (s *Store) GetSessionUserID(ctx context.Context, tokenHash string) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.pool.QueryRow(ctx, `
		SELECT user_id FROM sessions
		WHERE token_hash = $1 AND expires_at > now()`, tokenHash).Scan(&id)
	return id, err
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	return err
}

func (s *Store) RateLimitInc(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	now := time.Now()
	var count int
	var windowStart time.Time
	err := s.pool.QueryRow(ctx, `
		INSERT INTO rate_limit_buckets (key, count, window_start)
		VALUES ($1, 1, $2)
		ON CONFLICT (key) DO UPDATE SET
			count = CASE
				WHEN rate_limit_buckets.window_start < $3 THEN 1
				ELSE rate_limit_buckets.count + 1
			END,
			window_start = CASE
				WHEN rate_limit_buckets.window_start < $3 THEN $2
				ELSE rate_limit_buckets.window_start
			END
		RETURNING count, window_start`,
		key, now, now.Add(-window)).Scan(&count, &windowStart)
	if err != nil {
		return false, err
	}
	return count <= limit, nil
}

func normalizeEmail(e string) string {
	return strings.ToLower(strings.TrimSpace(e))
}