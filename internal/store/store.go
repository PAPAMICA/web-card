package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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

var ErrForbidden = errors.New("interdit")

func IsNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

func isUnique(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && (constraint == "" || pgErr.ConstraintName == constraint)
}

func normalizeEmail(e string) string {
	return strings.ToLower(strings.TrimSpace(e))
}

const userCols = `id, email, display_name, is_super_admin, locale, notify_lead_emails, disabled_at, last_login_at, created_at`

func scanUser(row pgx.Row) (*models.User, error) {
	var u models.User
	if err := row.Scan(&u.ID, &u.Email, &u.DisplayName, &u.IsSuperAdmin, &u.Locale, &u.NotifyLeadEmails, &u.DisabledAt, &u.LastLoginAt, &u.CreatedAt); err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Store) BootstrapSuperAdmin(ctx context.Context, email string) error {
	email = normalizeEmail(email)
	if email == "" {
		return nil
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO users (email, is_super_admin, display_name)
		VALUES ($1, true, 'Administrateur')
		ON CONFLICT (email) DO UPDATE SET is_super_admin = true, disabled_at = NULL`, email)
	return err
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE lower(email) = $1`, normalizeEmail(email)))
}

func (s *Store) GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE id = $1`, id))
}

func (s *Store) CreateUser(ctx context.Context, email, displayName string) (*models.User, error) {
	return scanUser(s.pool.QueryRow(ctx, `
		INSERT INTO users (email, display_name) VALUES ($1, $2)
		RETURNING `+userCols, normalizeEmail(email), strings.TrimSpace(displayName)))
}

// EnsureUser returns the user with this e-mail, creating it when missing.
func (s *Store) EnsureUser(ctx context.Context, email, displayName string) (*models.User, bool, error) {
	u, err := s.GetUserByEmail(ctx, email)
	if err == nil {
		return u, false, nil
	}
	if !IsNoRows(err) {
		return nil, false, err
	}
	u, err = s.CreateUser(ctx, email, displayName)
	return u, err == nil, err
}

func (s *Store) UpdateUserProfile(ctx context.Context, id uuid.UUID, displayName, locale string, notifyLeadEmails bool) error {
	_, err := s.pool.Exec(ctx, `UPDATE users SET display_name = $2, locale = $3, notify_lead_emails = $4, updated_at = now() WHERE id = $1`, id, displayName, locale, notifyLeadEmails)
	return err
}

func (s *Store) AdminUpdateUser(ctx context.Context, id uuid.UUID, displayName string, superAdmin, disabled bool) error {
	ct, err := s.pool.Exec(ctx, `
		UPDATE users SET display_name = $2, is_super_admin = $3,
			disabled_at = CASE WHEN $4 THEN COALESCE(disabled_at, now()) ELSE NULL END,
			updated_at = now()
		WHERE id = $1`, id, displayName, superAdmin, disabled)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	if disabled {
		_, err = s.pool.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, id)
	}
	return err
}

func (s *Store) TouchLogin(ctx context.Context, id uuid.UUID) {
	_, _ = s.pool.Exec(ctx, `UPDATE users SET last_login_at = now() WHERE id = $1`, id)
}

type UserRow struct {
	models.User
	OrgCount  int `json:"org_count"`
	CardCount int `json:"card_count"`
}

func (s *Store) ListUsers(ctx context.Context, q string) ([]UserRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT u.id, u.email, u.display_name, u.is_super_admin, u.locale, u.notify_lead_emails, u.disabled_at, u.last_login_at, u.created_at,
			(SELECT count(*) FROM organization_members m WHERE m.user_id = u.id),
			(SELECT count(*) FROM contact_cards c WHERE c.owner_user_id = u.id AND c.deleted_at IS NULL)
		FROM users u
		WHERE $1 = '' OR u.email ILIKE '%' || $1 || '%' OR u.display_name ILIKE '%' || $1 || '%'
		ORDER BY u.email LIMIT 500`, strings.TrimSpace(q))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []UserRow{}
	for rows.Next() {
		var r UserRow
		if err := rows.Scan(&r.ID, &r.Email, &r.DisplayName, &r.IsSuperAdmin, &r.Locale, &r.NotifyLeadEmails, &r.DisabledAt, &r.LastLoginAt, &r.CreatedAt, &r.OrgCount, &r.CardCount); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// --- magic links & sessions ---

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

func (s *Store) CreateSession(ctx context.Context, userID uuid.UUID, tokenHash string, expires time.Time, userAgent, ip string) error {
	if len(userAgent) > 300 {
		userAgent = userAgent[:300]
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO sessions (user_id, token_hash, expires_at, user_agent, ip) VALUES ($1, $2, $3, $4, $5)`,
		userID, tokenHash, expires, userAgent, ip)
	return err
}

func (s *Store) GetSessionUser(ctx context.Context, tokenHash string) (*models.User, error) {
	return scanUser(s.pool.QueryRow(ctx, `
		SELECT u.id, u.email, u.display_name, u.is_super_admin, u.locale, u.notify_lead_emails, u.disabled_at, u.last_login_at, u.created_at
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now() AND u.disabled_at IS NULL`, tokenHash))
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	return err
}

func (s *Store) DeleteUserSessions(ctx context.Context, userID uuid.UUID, exceptHash string) (int64, error) {
	ct, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1 AND token_hash <> $2`, userID, exceptHash)
	return ct.RowsAffected(), err
}

type SessionInfo struct {
	ID        uuid.UUID `json:"id"`
	UserAgent string    `json:"user_agent"`
	IP        string    `json:"ip"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	Current   bool      `json:"current"`
}

func (s *Store) ListUserSessions(ctx context.Context, userID uuid.UUID, currentHash string) ([]SessionInfo, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, user_agent, ip, created_at, expires_at, token_hash = $2
		FROM sessions WHERE user_id = $1 AND expires_at > now() ORDER BY created_at DESC`, userID, currentHash)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SessionInfo{}
	for rows.Next() {
		var si SessionInfo
		if err := rows.Scan(&si.ID, &si.UserAgent, &si.IP, &si.CreatedAt, &si.ExpiresAt, &si.Current); err != nil {
			return nil, err
		}
		out = append(out, si)
	}
	return out, rows.Err()
}

func (s *Store) RateLimitInc(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	now := time.Now()
	var count int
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
		RETURNING count`,
		key, now, now.Add(-window)).Scan(&count)
	if err != nil {
		return false, err
	}
	return count <= limit, nil
}

func (s *Store) PurgeExpired(ctx context.Context) error {
	var errs []error
	for _, q := range []string{
		`DELETE FROM sessions WHERE expires_at < now()`,
		`DELETE FROM magic_link_tokens WHERE expires_at < now() - interval '1 day'`,
		`DELETE FROM rate_limit_buckets WHERE window_start < now() - interval '1 day'`,
		`DELETE FROM webhook_deliveries WHERE created_at < now() - interval '90 days'`,
	} {
		if _, err := s.pool.Exec(ctx, q); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (s *Store) DeleteSessionByID(ctx context.Context, userID, sessionID uuid.UUID) error {
	ct, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE id = $2 AND user_id = $1`, userID, sessionID)
	if err == nil && ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}
