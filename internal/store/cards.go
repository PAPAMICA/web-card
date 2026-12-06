package store

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/PAPAMICA/web-card/internal/models"
)

const cardSelectCols = `id, organization_id, public_id, slug, theme, color_mode, color1, color2, data, wallet,
	avatar_path, welcome_path, view_count, download_count, created_at, updated_at,
	original_vcard_path, vcard_pristine,
	profile, owner_user_id, font_family, video_url`

func scanCard(row pgx.Row) (models.ContactCard, error) {
	var c models.ContactCard
	err := row.Scan(&c.ID, &c.OrganizationID, &c.PublicID, &c.Slug, &c.Theme, &c.ColorMode, &c.Color1, &c.Color2, &c.Data,
		&c.Wallet, &c.AvatarPath, &c.WelcomePath, &c.ViewCount, &c.DownloadCount, &c.CreatedAt, &c.UpdatedAt,
		&c.OriginalVcard, &c.VcardPristine,
		&c.Profile, &c.OwnerUserID, &c.FontFamily, &c.VideoURL)
	return c, err
}

var ErrSlugDuplicate = errors.New("slug déjà utilisé")

func (s *Store) CreateCard(ctx context.Context, orgID uuid.UUID, publicID string, theme models.CardTheme, color1, color2 string, data json.RawMessage, ownerID *uuid.UUID) (*models.ContactCard, error) {
	wallet, _ := json.Marshal(models.DefaultWalletPassStyle(color1, color2))
	row := s.pool.QueryRow(ctx, `
		INSERT INTO contact_cards (organization_id, public_id, theme, color1, color2, data, wallet, owner_user_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING `+cardSelectCols,
		orgID, publicID, theme, color1, color2, data, wallet, ownerID)
	c, err := scanCard(row)
	return &c, err
}

func (s *Store) GetCardByPublicID(ctx context.Context, publicID string) (*models.ContactCard, error) {
	row := s.pool.QueryRow(ctx, `SELECT `+cardSelectCols+` FROM contact_cards WHERE public_id = $1`, publicID)
	c, err := scanCard(row)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Store) GetCardBySlug(ctx context.Context, slug string) (*models.ContactCard, error) {
	row := s.pool.QueryRow(ctx, `SELECT `+cardSelectCols+` FROM contact_cards WHERE slug = $1`, slug)
	c, err := scanCard(row)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Store) ListOrgCards(ctx context.Context, orgID uuid.UUID) ([]models.ContactCard, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+cardSelectCols+` FROM contact_cards WHERE organization_id = $1 ORDER BY updated_at DESC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCards(rows)
}

func (s *Store) ListAllCards(ctx context.Context) ([]models.ContactCard, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+cardSelectCols+` FROM contact_cards ORDER BY updated_at DESC LIMIT 500`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCards(rows)
}

func scanCards(rows pgx.Rows) ([]models.ContactCard, error) {
	var out []models.ContactCard
	for rows.Next() {
		var c models.ContactCard
		if err := rows.Scan(&c.ID, &c.OrganizationID, &c.PublicID, &c.Slug, &c.Theme, &c.ColorMode, &c.Color1, &c.Color2, &c.Data,
			&c.Wallet, &c.AvatarPath, &c.WelcomePath, &c.ViewCount, &c.DownloadCount, &c.CreatedAt, &c.UpdatedAt,
			&c.OriginalVcard, &c.VcardPristine,
			&c.Profile, &c.OwnerUserID, &c.FontFamily, &c.VideoURL); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) UpdateCard(ctx context.Context, cardID uuid.UUID, theme models.CardTheme, colorMode, color1, color2 string, data, wallet json.RawMessage, slug *string, profile models.CardProfile, font string, video *string) error {
	if profile == "" {
		profile = models.ProfileProfessional
	}
	if font == "" {
		font = "system"
	}
	ct, err := s.pool.Exec(ctx, `
		UPDATE contact_cards SET
			theme = $2, color_mode = $3, color1 = $4, color2 = $5, data = $6, wallet = $7, slug = $8,
			profile = $9, font_family = $10, video_url = $11, vcard_pristine = false, updated_at = now()
		WHERE id = $1`, cardID, theme, colorMode, color1, color2, data, wallet, slug, profile, font, video)
	if err != nil {
		if isUniqueSlug(err) {
			return ErrSlugDuplicate
		}
		return err
	}
	if ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func isUniqueSlug(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "contact_cards_slug_key"
}

func (s *Store) SetCardAssetPaths(ctx context.Context, cardID uuid.UUID, avatar, welcome *string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE contact_cards SET avatar_path = $2, welcome_path = $3, vcard_pristine = false, updated_at = now() WHERE id = $1`,
		cardID, avatar, welcome)
	return err
}

func (s *Store) IncCardView(ctx context.Context, publicID string) error {
	_, err := s.pool.Exec(ctx, `UPDATE contact_cards SET view_count = view_count + 1 WHERE public_id = $1`, publicID)
	return err
}

func (s *Store) IncCardDownload(ctx context.Context, publicID string) error {
	_, err := s.pool.Exec(ctx, `UPDATE contact_cards SET download_count = download_count + 1 WHERE public_id = $1`, publicID)
	return err
}

func (s *Store) UpsertCardByPublicID(ctx context.Context, orgID uuid.UUID, publicID string, theme models.CardTheme, color1, color2 string, data json.RawMessage, avatarPath, welcomePath, vcardPath *string, vcardPristine bool) (*models.ContactCard, error) {
	wallet, _ := json.Marshal(models.DefaultWalletPassStyle(color1, color2))
	row := s.pool.QueryRow(ctx, `
		INSERT INTO contact_cards (organization_id, public_id, theme, color1, color2, data, wallet, avatar_path, welcome_path, original_vcard_path, vcard_pristine)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (public_id) DO UPDATE SET
			organization_id = EXCLUDED.organization_id,
			theme = EXCLUDED.theme,
			color1 = EXCLUDED.color1,
			color2 = EXCLUDED.color2,
			data = EXCLUDED.data,
			avatar_path = COALESCE(EXCLUDED.avatar_path, contact_cards.avatar_path),
			welcome_path = COALESCE(EXCLUDED.welcome_path, contact_cards.welcome_path),
			original_vcard_path = COALESCE(EXCLUDED.original_vcard_path, contact_cards.original_vcard_path),
			vcard_pristine = EXCLUDED.vcard_pristine,
			updated_at = now()
		RETURNING `+cardSelectCols,
		orgID, publicID, theme, color1, color2, data, wallet, avatarPath, welcomePath, vcardPath, vcardPristine)
	c, err := scanCard(row)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Store) GetCard(ctx context.Context, cardID uuid.UUID) (*models.ContactCard, error) {
	row := s.pool.QueryRow(ctx, `SELECT `+cardSelectCols+` FROM contact_cards WHERE id = $1`, cardID)
	c, err := scanCard(row)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

var ErrForbidden = errors.New("interdit")