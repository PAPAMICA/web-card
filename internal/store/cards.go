package store

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/PAPAMICA/web-card/internal/models"
)

func (s *Store) CreateCard(ctx context.Context, orgID uuid.UUID, publicID uuid.UUID, theme models.CardTheme, color1, color2 string, data json.RawMessage) (*models.ContactCard, error) {
	var c models.ContactCard
	err := s.pool.QueryRow(ctx, `
		INSERT INTO contact_cards (organization_id, public_id, theme, color1, color2, data)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, organization_id, public_id, slug, theme, color_mode, color1, color2, data,
			avatar_path, welcome_path, view_count, download_count, created_at, updated_at`,
		orgID, publicID, theme, color1, color2, data).
		Scan(&c.ID, &c.OrganizationID, &c.PublicID, &c.Slug, &c.Theme, &c.ColorMode, &c.Color1, &c.Color2, &c.Data,
			&c.AvatarPath, &c.WelcomePath, &c.ViewCount, &c.DownloadCount, &c.CreatedAt, &c.UpdatedAt)
	return &c, err
}

func (s *Store) GetCardByPublicID(ctx context.Context, publicID uuid.UUID) (*models.ContactCard, error) {
	var c models.ContactCard
	err := s.pool.QueryRow(ctx, `
		SELECT id, organization_id, public_id, slug, theme, color_mode, color1, color2, data,
			avatar_path, welcome_path, view_count, download_count, created_at, updated_at
		FROM contact_cards WHERE public_id = $1`, publicID).
		Scan(&c.ID, &c.OrganizationID, &c.PublicID, &c.Slug, &c.Theme, &c.ColorMode, &c.Color1, &c.Color2, &c.Data,
			&c.AvatarPath, &c.WelcomePath, &c.ViewCount, &c.DownloadCount, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Store) GetCardBySlug(ctx context.Context, slug string) (*models.ContactCard, error) {
	var c models.ContactCard
	err := s.pool.QueryRow(ctx, `
		SELECT id, organization_id, public_id, slug, theme, color_mode, color1, color2, data,
			avatar_path, welcome_path, view_count, download_count, created_at, updated_at
		FROM contact_cards WHERE slug = $1`, slug).
		Scan(&c.ID, &c.OrganizationID, &c.PublicID, &c.Slug, &c.Theme, &c.ColorMode, &c.Color1, &c.Color2, &c.Data,
			&c.AvatarPath, &c.WelcomePath, &c.ViewCount, &c.DownloadCount, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Store) ListOrgCards(ctx context.Context, orgID uuid.UUID) ([]models.ContactCard, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, organization_id, public_id, slug, theme, color_mode, color1, color2, data,
			avatar_path, welcome_path, view_count, download_count, created_at, updated_at
		FROM contact_cards WHERE organization_id = $1 ORDER BY updated_at DESC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCards(rows)
}

func (s *Store) ListAllCards(ctx context.Context) ([]models.ContactCard, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, organization_id, public_id, slug, theme, color_mode, color1, color2, data,
			avatar_path, welcome_path, view_count, download_count, created_at, updated_at
		FROM contact_cards ORDER BY updated_at DESC LIMIT 500`)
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
			&c.AvatarPath, &c.WelcomePath, &c.ViewCount, &c.DownloadCount, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) UpdateCard(ctx context.Context, cardID uuid.UUID, theme models.CardTheme, colorMode, color1, color2 string, data json.RawMessage, slug *string) error {
	ct, err := s.pool.Exec(ctx, `
		UPDATE contact_cards SET
			theme = $2, color_mode = $3, color1 = $4, color2 = $5, data = $6, slug = $7, updated_at = now()
		WHERE id = $1`, cardID, theme, colorMode, color1, color2, data, slug)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (s *Store) SetCardAssetPaths(ctx context.Context, cardID uuid.UUID, avatar, welcome *string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE contact_cards SET avatar_path = $2, welcome_path = $3, updated_at = now() WHERE id = $1`,
		cardID, avatar, welcome)
	return err
}

func (s *Store) IncCardView(ctx context.Context, publicID uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `UPDATE contact_cards SET view_count = view_count + 1 WHERE public_id = $1`, publicID)
	return err
}

func (s *Store) IncCardDownload(ctx context.Context, publicID uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `UPDATE contact_cards SET download_count = download_count + 1 WHERE public_id = $1`, publicID)
	return err
}

func (s *Store) UpsertCardByPublicID(ctx context.Context, orgID, publicID uuid.UUID, theme models.CardTheme, color1, color2 string, data json.RawMessage, avatarPath, welcomePath *string) (*models.ContactCard, error) {
	var c models.ContactCard
	err := s.pool.QueryRow(ctx, `
		INSERT INTO contact_cards (organization_id, public_id, theme, color1, color2, data, avatar_path, welcome_path)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (public_id) DO UPDATE SET
			organization_id = EXCLUDED.organization_id,
			theme = EXCLUDED.theme,
			color1 = EXCLUDED.color1,
			color2 = EXCLUDED.color2,
			data = EXCLUDED.data,
			avatar_path = COALESCE(EXCLUDED.avatar_path, contact_cards.avatar_path),
			welcome_path = COALESCE(EXCLUDED.welcome_path, contact_cards.welcome_path),
			updated_at = now()
		RETURNING id, organization_id, public_id, slug, theme, color_mode, color1, color2, data,
			avatar_path, welcome_path, view_count, download_count, created_at, updated_at`,
		orgID, publicID, theme, color1, color2, data, avatarPath, welcomePath).
		Scan(&c.ID, &c.OrganizationID, &c.PublicID, &c.Slug, &c.Theme, &c.ColorMode, &c.Color1, &c.Color2, &c.Data,
			&c.AvatarPath, &c.WelcomePath, &c.ViewCount, &c.DownloadCount, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Store) GetCard(ctx context.Context, cardID uuid.UUID) (*models.ContactCard, error) {
	var c models.ContactCard
	err := s.pool.QueryRow(ctx, `
		SELECT id, organization_id, public_id, slug, theme, color_mode, color1, color2, data,
			avatar_path, welcome_path, view_count, download_count, created_at, updated_at
		FROM contact_cards WHERE id = $1`, cardID).
		Scan(&c.ID, &c.OrganizationID, &c.PublicID, &c.Slug, &c.Theme, &c.ColorMode, &c.Color1, &c.Color2, &c.Data,
			&c.AvatarPath, &c.WelcomePath, &c.ViewCount, &c.DownloadCount, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

var ErrForbidden = errors.New("interdit")