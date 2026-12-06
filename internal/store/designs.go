package store

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Design is a personal look (theme, colours, font, logo/banner) shared by several cards.
type Design struct {
	ID             uuid.UUID  `json:"id"`
	OwnerUserID    uuid.UUID  `json:"owner_user_id"`
	OrganizationID *uuid.UUID `json:"organization_id,omitempty"`
	Name           string     `json:"name"`
	Theme          string     `json:"theme"`
	ColorMode      string     `json:"color_mode"`
	Color1         string     `json:"color1"`
	Color2         string     `json:"color2"`
	AccentColor    string     `json:"accent_color"`
	FontFamily     string     `json:"font_family"`
	IncludeLogo    bool       `json:"include_logo"`
	IncludeBanner  bool       `json:"include_banner"`
	LogoPath       *string    `json:"-"`
	LogoDarkPath   *string    `json:"-"`
	BannerPath     *string    `json:"-"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	CardCount      int        `json:"card_count"`
}

const designCols = `d.id, d.owner_user_id, d.organization_id, d.name, d.theme, d.color_mode, d.color1, d.color2, d.accent_color, d.font_family,
	d.include_logo, d.include_banner, d.logo_path, d.banner_path, d.logo_dark_path, d.created_at, d.updated_at,
	(SELECT count(*) FROM contact_cards c WHERE c.design_id = d.id AND c.deleted_at IS NULL)`

func scanDesign(row pgx.Row) (*Design, error) {
	var d Design
	err := row.Scan(&d.ID, &d.OwnerUserID, &d.OrganizationID, &d.Name, &d.Theme, &d.ColorMode, &d.Color1, &d.Color2, &d.AccentColor, &d.FontFamily,
		&d.IncludeLogo, &d.IncludeBanner, &d.LogoPath, &d.BannerPath, &d.LogoDarkPath, &d.CreatedAt, &d.UpdatedAt, &d.CardCount)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (s *Store) ListDesigns(ctx context.Context, ownerID uuid.UUID) ([]Design, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+designCols+` FROM card_designs d WHERE d.owner_user_id = $1 ORDER BY d.name, d.created_at`, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Design{}
	for rows.Next() {
		d, err := scanDesign(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *d)
	}
	return out, rows.Err()
}

func (s *Store) GetDesign(ctx context.Context, id uuid.UUID) (*Design, error) {
	return scanDesign(s.pool.QueryRow(ctx, `SELECT `+designCols+` FROM card_designs d WHERE d.id = $1`, id))
}

func (s *Store) CreateDesign(ctx context.Context, d Design) (*Design, error) {
	var id uuid.UUID
	err := s.pool.QueryRow(ctx, `INSERT INTO card_designs (owner_user_id, organization_id, name, theme, color_mode, color1, color2, accent_color, font_family, include_logo, include_banner, logo_path, banner_path, logo_dark_path)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14) RETURNING id`,
		d.OwnerUserID, d.OrganizationID, d.Name, d.Theme, d.ColorMode, d.Color1, d.Color2, d.AccentColor, d.FontFamily, d.IncludeLogo, d.IncludeBanner, d.LogoPath, d.BannerPath, d.LogoDarkPath).Scan(&id)
	if err != nil {
		return nil, err
	}
	return s.GetDesign(ctx, id)
}

func (s *Store) UpdateDesign(ctx context.Context, d Design) error {
	ct, err := s.pool.Exec(ctx, `UPDATE card_designs SET name = $2, theme = $3, color_mode = $4, color1 = $5, color2 = $6, accent_color = $7,
		font_family = $8, include_logo = $9, include_banner = $10, logo_path = $11, banner_path = $12, logo_dark_path = $13, updated_at = now() WHERE id = $1`,
		d.ID, d.Name, d.Theme, d.ColorMode, d.Color1, d.Color2, d.AccentColor, d.FontFamily, d.IncludeLogo, d.IncludeBanner, d.LogoPath, d.BannerPath, d.LogoDarkPath)
	if err == nil && ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

// DeleteDesign removes the design; linked cards keep their current look (FK sets design_id to NULL).
func (s *Store) DeleteDesign(ctx context.Context, id uuid.UUID) error {
	ct, err := s.pool.Exec(ctx, `DELETE FROM card_designs WHERE id = $1`, id)
	if err == nil && ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

// ApplyDesign links the card to the design and copies the design fields. Only
// presentation columns change, so vcard_pristine (byte-identical legacy vCards) is kept.
func (s *Store) ApplyDesign(ctx context.Context, cardID uuid.UUID, d *Design) error {
	ct, err := s.pool.Exec(ctx, `UPDATE contact_cards SET design_id = $2, theme = $3, color_mode = $4, color1 = $5, color2 = $6,
		accent_color = $7, font_family = $8, updated_at = now() WHERE id = $1 AND deleted_at IS NULL`,
		cardID, d.ID, d.Theme, d.ColorMode, d.Color1, d.Color2, d.AccentColor, d.FontFamily)
	if err == nil && ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

func (s *Store) LinkedCardIDs(ctx context.Context, designID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := s.pool.Query(ctx, `SELECT id FROM contact_cards WHERE design_id = $1 AND deleted_at IS NULL`, designID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (s *Store) UnlinkDesign(ctx context.Context, cardID uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `UPDATE contact_cards SET design_id = NULL, updated_at = now() WHERE id = $1`, cardID)
	return err
}

func (s *Store) AdminListDesigns(ctx context.Context, orgID *uuid.UUID, q string) ([]Design, error) {
	q = strings.TrimSpace(q)
	args := []interface{}{}
	where := make([]string, 0, 2)
	if orgID != nil {
		args = append(args, *orgID)
		where = append(where, "d.organization_id = $"+itoa(len(args)))
	}
	if q != "" {
		args = append(args, "%"+q+"%")
		where = append(where, "d.name ILIKE $"+itoa(len(args)))
	}
	sql := `SELECT ` + designCols + ` FROM card_designs d`
	if len(where) > 0 {
		sql += ` WHERE ` + strings.Join(where, " AND ")
	}
	sql += ` ORDER BY d.name, d.created_at`
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Design{}
	for rows.Next() {
		d, err := scanDesign(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *d)
	}
	return out, rows.Err()
}

func (s *Store) DesignNameTakenInOrg(ctx context.Context, orgID uuid.UUID, name string, exclude uuid.UUID) (bool, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM card_designs WHERE organization_id = $1 AND lower(name) = lower($2) AND id <> $3`,
		orgID, name, exclude).Scan(&n)
	return n > 0, err
}

func (s *Store) UpdateDesignOrg(ctx context.Context, id, orgID uuid.UUID, name string) error {
	ct, err := s.pool.Exec(ctx, `UPDATE card_designs SET organization_id = $2, name = $3, updated_at = now() WHERE id = $1`, id, orgID, name)
	if err == nil && ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

func (s *Store) CountLinkedCardsInOrg(ctx context.Context, designID, orgID uuid.UUID) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM contact_cards WHERE design_id = $1 AND organization_id = $2 AND deleted_at IS NULL`,
		designID, orgID).Scan(&n)
	return n, err
}

func (s *Store) RelinkDesignInOrg(ctx context.Context, fromDesignID, toDesignID, orgID uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `UPDATE contact_cards SET design_id = $3, updated_at = now()
		WHERE design_id = $1 AND organization_id = $2 AND deleted_at IS NULL`, fromDesignID, orgID, toDesignID)
	return err
}

func itoa(n int) string {
	return strconv.Itoa(n)
}
