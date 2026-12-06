package store

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/PAPAMICA/web-card/internal/carddata"
	"github.com/PAPAMICA/web-card/internal/legacyconvert"
	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/upload"
)

var (
	ErrLegacyNotConvertible = errors.New("cette carte historique n'est pas convertible")
	ErrLegacyNotConverted   = errors.New("cette carte historique n'est pas convertie")
)

// ResolvePublicCard returns the card served at a public URL id (legacy id).
// When a legacy row is converted, the v2 successor is returned instead.
func (s *Store) resolvePublicServingCard(ctx context.Context, c *models.ContactCard) (*models.ContactCard, error) {
	if c.Source == models.SourceLegacyImport && c.LegacyConvertedTo != nil {
		return s.GetCard(ctx, *c.LegacyConvertedTo)
	}
	return c, nil
}

// ResolvePublicCard returns the card served at a public URL id (legacy id).
// When a legacy row is converted, the v2 successor is returned instead.
func (s *Store) ResolvePublicCard(ctx context.Context, publicID string) (*models.ContactCard, error) {
	c, err := s.GetCardByPublicID(ctx, publicID)
	if err != nil {
		return nil, err
	}
	return s.resolvePublicServingCard(ctx, c)
}

// ResolvePublicCardBySlug is like ResolvePublicCard for /card/{slug} routes.
func (s *Store) ResolvePublicCardBySlug(ctx context.Context, slug string) (*models.ContactCard, error) {
	c, err := s.GetCardBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	return s.resolvePublicServingCard(ctx, c)
}

type LegacyAssign struct {
	OrganizationID uuid.UUID
	OwnerUserID    *uuid.UUID
}

func (s *Store) LegacyAssignCard(ctx context.Context, legacyID uuid.UUID, a LegacyAssign) error {
	c, err := s.GetCard(ctx, legacyID)
	if err != nil {
		return err
	}
	if c.Source != models.SourceLegacyImport {
		return ErrLegacyNotConvertible
	}
	if _, err := s.GetOrganization(ctx, a.OrganizationID); err != nil {
		return err
	}
	if a.OwnerUserID != nil {
		if _, member, err := s.UserOrgRole(ctx, a.OrganizationID, *a.OwnerUserID); err != nil || !member {
			return errors.New("le titulaire doit être membre de l'organisation")
		}
	}
	return s.TransferCard(ctx, legacyID, a.OrganizationID, a.OwnerUserID)
}

type LegacyConvertInput struct {
	LegacyCardID   uuid.UUID
	UploadDir      string
	OrganizationID *uuid.UUID
	OwnerUserID    *uuid.UUID
}

func (s *Store) LegacyConvertPreview(ctx context.Context, legacyID uuid.UUID) (legacyconvert.Preview, error) {
	c, err := s.GetCard(ctx, legacyID)
	if err != nil {
		return legacyconvert.Preview{}, err
	}
	if c.Source != models.SourceLegacyImport {
		return legacyconvert.Preview{}, ErrLegacyNotConvertible
	}
	if c.LegacyConvertedTo != nil {
		return legacyconvert.Preview{}, errors.New("carte déjà convertie")
	}
	orig := readFileBytes(c.OriginalVcard)
	_, pv, err := legacyconvert.BuildV2Data(c, orig, c.PublicID)
	return pv, err
}

func (s *Store) LegacyConvert(ctx context.Context, in LegacyConvertInput) (*models.ContactCard, legacyconvert.Preview, error) {
	legacy, err := s.GetCard(ctx, in.LegacyCardID)
	if err != nil {
		return nil, legacyconvert.Preview{}, err
	}
	if legacy.Source != models.SourceLegacyImport {
		return nil, legacyconvert.Preview{}, ErrLegacyNotConvertible
	}
	if legacy.LegacyConvertedTo != nil {
		return nil, legacyconvert.Preview{}, errors.New("carte déjà convertie")
	}
	orgID := legacy.OrganizationID
	if in.OrganizationID != nil {
		orgID = *in.OrganizationID
		if _, err := s.GetOrganization(ctx, orgID); err != nil {
			return nil, legacyconvert.Preview{}, err
		}
	}
	ownerID := legacy.OwnerUserID
	if in.OwnerUserID != nil {
		ownerID = in.OwnerUserID
		if _, member, err := s.UserOrgRole(ctx, orgID, *in.OwnerUserID); err != nil || !member {
			return nil, legacyconvert.Preview{}, errors.New("le titulaire doit être membre de l'organisation")
		}
	}
	orig := readFileBytes(legacy.OriginalVcard)
	data, pv, err := legacyconvert.BuildV2Data(legacy, orig, legacy.PublicID)
	if err != nil {
		return nil, pv, err
	}

	newPublicID := uuid.NewString()
	destDir := filepath.Join(in.UploadDir, "cards", newPublicID)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return nil, pv, err
	}

	avatarPath, avatarURL := copyAsset(in.UploadDir, legacy, destDir, legacy.AvatarPath, "avatar", legacy.PublicID, newPublicID)
	welcomePath, welcomeURL := copyAsset(in.UploadDir, legacy, destDir, legacy.WelcomePath, "welcome", legacy.PublicID, newPublicID)
	logoPath, logoURL := copyAsset(in.UploadDir, legacy, destDir, legacy.LogoPath, "logo", legacy.PublicID, newPublicID)
	logoDarkPath, logoDarkURL := copyAsset(in.UploadDir, legacy, destDir, legacy.LogoDarkPath, "logo_dark", legacy.PublicID, newPublicID)
	bannerPath, bannerURL := copyAsset(in.UploadDir, legacy, destDir, legacy.BannerPath, "banner", legacy.PublicID, newPublicID)

	d := carddata.Parse(data)
	if avatarURL != "" {
		d["avatar"] = avatarURL
	}
	if welcomeURL != "" {
		d["welcome_screen"] = welcomeURL
	}
	if logoURL != "" {
		d["logo"] = logoURL
	}
	if bannerURL != "" {
		d["banner"] = bannerURL
	}
	data, _ = json.Marshal(d)

	label := legacy.Label
	if label == "" {
		label = legacy.PublicID
	}
	wallet := legacy.Wallet
	if len(wallet) == 0 {
		wallet, _ = json.Marshal(models.DefaultWalletPassStyle(legacy.Color1, legacy.Color2))
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, pv, err
	}
	defer tx.Rollback(ctx)

	var v2ID uuid.UUID
	now := time.Now()
	err = tx.QueryRow(ctx, `
		INSERT INTO contact_cards (
			organization_id, public_id, public_url_id, label, source, theme, color_mode, color1, color2, accent_color,
			font_family, profile, data, wallet, avatar_path, welcome_path, logo_path, logo_dark_path, banner_path,
			owner_user_id, vbg_options, qr_style, legacy_from_id, disabled_at
		) VALUES (
			$1, $2, $3, $4, 'app', $5, $6, $7, $8, $9,
			$10, $11, $12, $13, $14, $15, $16, $17, $18,
			$19, $20, $21, $22, $23
		) RETURNING id`,
		orgID, newPublicID, legacy.PublicID, label, pv.Theme, legacy.ColorMode, legacy.Color1, legacy.Color2, legacy.AccentColor,
		legacy.FontFamily, legacy.Profile, data, wallet, avatarPath, welcomePath, logoPath, logoDarkPath, bannerPath,
		ownerID, legacy.VbgOptions, legacy.QRStyle, legacy.ID, legacy.DisabledAt,
	).Scan(&v2ID)
	if err != nil {
		return nil, pv, err
	}

	ct, err := tx.Exec(ctx, `
		UPDATE contact_cards SET legacy_converted_at = $2, legacy_converted_to = $3, updated_at = now()
		WHERE id = $1 AND source = 'legacy_import' AND legacy_converted_to IS NULL`,
		legacy.ID, now, v2ID)
	if err != nil {
		return nil, pv, err
	}
	if ct.RowsAffected() == 0 {
		return nil, pv, errors.New("conversion en conflit")
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, pv, err
	}
	_ = logoDarkURL
	v2, err := s.GetCard(ctx, v2ID)
	return v2, pv, err
}

func (s *Store) LegacyRevert(ctx context.Context, legacyID uuid.UUID) error {
	legacy, err := s.GetCard(ctx, legacyID)
	if err != nil {
		return err
	}
	if legacy.Source != models.SourceLegacyImport || legacy.LegacyConvertedTo == nil {
		return ErrLegacyNotConverted
	}
	v2ID := *legacy.LegacyConvertedTo
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `UPDATE contact_cards SET deleted_at = now(), slug = NULL, public_url_id = NULL, updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL`, v2ID); err != nil {
		return err
	}
	ct, err := tx.Exec(ctx, `UPDATE contact_cards SET legacy_converted_at = NULL, legacy_converted_to = NULL, updated_at = now()
		WHERE id = $1`, legacyID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return tx.Commit(ctx)
}

func readFileBytes(path *string) []byte {
	if path == nil || *path == "" {
		return nil
	}
	b, err := os.ReadFile(*path)
	if err != nil {
		return nil
	}
	return b
}

func copyAsset(uploadDir string, legacy *models.ContactCard, destDir string, srcPath *string, base, legacyPublicID, newPublicID string) (*string, string) {
	if srcPath == nil || *srcPath == "" {
		return nil, ""
	}
	ext := filepath.Ext(*srcPath)
	dest := filepath.Join(destDir, base+ext)
	if err := copyFile(*srcPath, dest); err != nil {
		return nil, ""
	}
	urlID := legacy.PublicID
	if urlID == "" {
		urlID = legacyPublicID
	}
	pub := upload.PublicURL(urlID, filepath.Base(dest))
	return &dest, pub
}

func copyFile(src, dest string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
