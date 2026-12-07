package store

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/upload"
)

var ErrSlugDuplicate = errors.New("slug déjà utilisé")

const cardSelectCols = `c.id, c.organization_id, c.public_id, c.slug, c.label, c.source, c.theme, c.color_mode, c.color1, c.color2,
	c.data, c.wallet, c.avatar_path, c.welcome_path, c.logo_path, c.banner_path, c.view_count, c.download_count,
	c.created_at, c.updated_at, c.original_vcard_path, c.vcard_pristine, c.profile, c.owner_user_id, c.font_family,
	c.video_url, c.disabled_at, c.deleted_at, o.name, o.disabled_at, COALESCE(u.email, ''),
	c.accent_color, c.qr_style, c.design_id, COALESCE(dz.name, ''), c.logo_dark_path, c.vbg_options,
	c.legacy_converted_at, c.legacy_converted_to, c.legacy_from_id, COALESCE(c.public_url_id, ''), c.logo_mode,
	c.signature_options, c.sig_photo_path, c.sig_logo_path`

const cardFrom = ` FROM contact_cards c JOIN organizations o ON o.id = c.organization_id LEFT JOIN users u ON u.id = c.owner_user_id LEFT JOIN card_designs dz ON dz.id = c.design_id `

// Converted legacy rows stay in the DB for audit/revert but must not appear in user card lists.
const hideConvertedLegacySQL = ` AND NOT (c.source = 'legacy_import' AND c.legacy_converted_to IS NOT NULL) `

func scanCard(row pgx.Row) (*models.ContactCard, error) {
	var c models.ContactCard
	err := row.Scan(&c.ID, &c.OrganizationID, &c.PublicID, &c.Slug, &c.Label, &c.Source, &c.Theme, &c.ColorMode, &c.Color1, &c.Color2,
		&c.Data, &c.Wallet, &c.AvatarPath, &c.WelcomePath, &c.LogoPath, &c.BannerPath, &c.ViewCount, &c.DownloadCount,
		&c.CreatedAt, &c.UpdatedAt, &c.OriginalVcard, &c.VcardPristine, &c.Profile, &c.OwnerUserID, &c.FontFamily,
		&c.VideoURL, &c.DisabledAt, &c.DeletedAt, &c.OrganizationName, &c.OrgDisabledAt, &c.OwnerEmail,
		&c.AccentColor, &c.QRStyle, &c.DesignID, &c.DesignName, &c.LogoDarkPath, &c.VbgOptions,
		&c.LegacyConvertedAt, &c.LegacyConvertedTo, &c.LegacyFromID, &c.PublicURLID, &c.LogoMode,
		&c.SignatureOptions, &c.SigPhotoPath, &c.SigLogoPath)
	if c.LogoMode == "" {
		c.LogoMode = models.LogoModeOrg
	}
	if err != nil {
		return nil, err
	}
	c.HasOriginal = c.OriginalVcard != nil && *c.OriginalVcard != ""
	return &c, nil
}

func scanCards(rows pgx.Rows) ([]models.ContactCard, error) {
	defer rows.Close()
	out := []models.ContactCard{}
	for rows.Next() {
		c, err := scanCard(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

type NewCard struct {
	OrgID      uuid.UUID
	PublicID   string
	Label      string
	Source     string
	Theme      string
	Color1     string
	Color2     string
	FontFamily string
	Profile    models.CardProfile
	Data       json.RawMessage
	OwnerID    *uuid.UUID
}

func (s *Store) CreateCard(ctx context.Context, n NewCard) (*models.ContactCard, error) {
	if n.Source == "" {
		n.Source = models.SourceApp
	}
	if n.Theme == "" {
		n.Theme = "modern"
	}
	if n.FontFamily == "" {
		n.FontFamily = "system"
	}
	if n.Profile == "" {
		n.Profile = models.ProfileProfessional
	}
	wallet, _ := json.Marshal(models.DefaultWalletPassStyle(n.Color1, n.Color2))
	var id uuid.UUID
	err := s.pool.QueryRow(ctx, `
		INSERT INTO contact_cards (organization_id, public_id, label, source, theme, color1, color2, font_family, profile, data, wallet, owner_user_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) RETURNING id`,
		n.OrgID, n.PublicID, n.Label, n.Source, n.Theme, n.Color1, n.Color2, n.FontFamily, n.Profile, n.Data, wallet, n.OwnerID).Scan(&id)
	if err != nil {
		return nil, err
	}
	return s.GetCard(ctx, id)
}

func (s *Store) GetCard(ctx context.Context, cardID uuid.UUID) (*models.ContactCard, error) {
	return scanCard(s.pool.QueryRow(ctx, `SELECT `+cardSelectCols+cardFrom+`WHERE c.id = $1`, cardID))
}

func (s *Store) GetCardByPublicID(ctx context.Context, publicID string) (*models.ContactCard, error) {
	return scanCard(s.pool.QueryRow(ctx, `SELECT `+cardSelectCols+cardFrom+`WHERE c.public_id = $1`, publicID))
}

func (s *Store) GetCardBySlug(ctx context.Context, slug string) (*models.ContactCard, error) {
	return scanCard(s.pool.QueryRow(ctx, `SELECT `+cardSelectCols+cardFrom+`WHERE c.slug = $1`, strings.ToLower(slug)))
}

func (s *Store) ListOrgCards(ctx context.Context, orgID uuid.UUID) ([]models.ContactCard, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+cardSelectCols+cardFrom+`
		WHERE c.organization_id = $1 AND c.deleted_at IS NULL`+hideConvertedLegacySQL+`ORDER BY c.updated_at DESC`, orgID)
	if err != nil {
		return nil, err
	}
	return scanCards(rows)
}

// ListCardsForUser returns the cards the user may edit: every card of the
// organisations where they are owner/editor, and their own cards elsewhere.
func (s *Store) ListCardsForUser(ctx context.Context, userID uuid.UUID) ([]models.ContactCard, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+cardSelectCols+cardFrom+`
		JOIN organization_members m ON m.organization_id = c.organization_id AND m.user_id = $1
		WHERE c.deleted_at IS NULL AND o.disabled_at IS NULL
		  AND (m.role IN ('owner', 'editor') OR c.owner_user_id = $1)`+hideConvertedLegacySQL+`
		ORDER BY c.updated_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	return scanCards(rows)
}

type CardFilter struct {
	Query  string
	OrgID  *uuid.UUID
	Source string
	Status string // live | disabled | deleted | ""
}

func (s *Store) AdminListCards(ctx context.Context, f CardFilter) ([]models.ContactCard, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+cardSelectCols+cardFrom+`
		WHERE ($1 = '' OR c.public_id ILIKE '%' || $1 || '%' OR c.slug ILIKE '%' || $1 || '%' OR c.label ILIKE '%' || $1 || '%'
				OR c.data->>'firstname' ILIKE '%' || $1 || '%' OR c.data->>'lastname' ILIKE '%' || $1 || '%'
				OR c.data->>'company' ILIKE '%' || $1 || '%' OR c.data->>'email' ILIKE '%' || $1 || '%')
		  AND ($2::uuid IS NULL OR c.organization_id = $2)
		  AND ($3 = '' OR c.source = $3)
		  AND (CASE $4
				WHEN 'live' THEN c.deleted_at IS NULL AND c.disabled_at IS NULL
				WHEN 'disabled' THEN c.deleted_at IS NULL AND c.disabled_at IS NOT NULL
				WHEN 'deleted' THEN c.deleted_at IS NOT NULL
				ELSE c.deleted_at IS NULL END)
		ORDER BY c.updated_at DESC LIMIT 1000`, strings.TrimSpace(f.Query), f.OrgID, f.Source, f.Status)
	if err != nil {
		return nil, err
	}
	return scanCards(rows)
}

func (s *Store) ListLegacyCards(ctx context.Context) ([]models.ContactCard, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+cardSelectCols+cardFrom+`WHERE c.source = 'legacy_import' ORDER BY c.public_id`)
	if err != nil {
		return nil, err
	}
	return scanCards(rows)
}

type CardUpdate struct {
	Label      string
	Theme      string
	ColorMode  string
	Color1     string
	Color2     string
	Accent     string
	Data       json.RawMessage
	Wallet     json.RawMessage
	Slug       *string
	Profile    models.CardProfile
	FontFamily string
	VideoURL   *string
	DesignID   *uuid.UUID
	LogoMode   string
	// KeepPristine leaves vcard_pristine untouched (no vCard-relevant change).
	KeepPristine bool
}

func (s *Store) UpdateCard(ctx context.Context, cardID uuid.UUID, u CardUpdate) error {
	logoMode := u.LogoMode
	if logoMode == "" {
		logoMode = models.LogoModeOrg
	}
	ct, err := s.pool.Exec(ctx, `
		UPDATE contact_cards SET
			label = $2, theme = $3, color_mode = $4, color1 = $5, color2 = $6, data = $7, wallet = $8, slug = $9,
			profile = $10, font_family = $11, video_url = $12,
			vcard_pristine = CASE WHEN $13 THEN vcard_pristine ELSE false END,
			accent_color = $14, design_id = $15, logo_mode = $16,
			updated_at = now()
		WHERE id = $1`, cardID, u.Label, u.Theme, u.ColorMode, u.Color1, u.Color2, u.Data, u.Wallet, u.Slug,
		u.Profile, u.FontFamily, u.VideoURL, u.KeepPristine, u.Accent, u.DesignID, logoMode)
	if err != nil {
		if isUnique(err, "contact_cards_slug_key") {
			return ErrSlugDuplicate
		}
		return err
	}
	if ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

// SetCardAsset stores the file path of an uploaded image and the public URL in data.
func (s *Store) SetCardAsset(ctx context.Context, cardID uuid.UUID, kind string, path *string, publicURL string) error {
	col := map[string]string{"avatar": "avatar_path", "welcome": "welcome_path", "logo": "logo_path", "logo_dark": "logo_dark_path", "banner": "banner_path", "sig_photo": "sig_photo_path", "sig_logo": "sig_logo_path"}[kind]
	key := map[string]string{"avatar": "avatar", "welcome": "welcome_screen", "logo": "logo", "banner": "banner"}[kind]
	if col == "" {
		return errors.New("type d'image inconnu")
	}
	if key == "" {
		// Not mirrored in the card data, so the stored vCard data is untouched.
		_, err := s.pool.Exec(ctx, `UPDATE contact_cards SET `+col+` = $2, updated_at = now() WHERE id = $1`, cardID, path)
		return err
	}
	pristine := ""
	if kind == "avatar" {
		pristine = ", vcard_pristine = false"
	}
	_, err := s.pool.Exec(ctx, `UPDATE contact_cards SET `+col+` = $2, data = jsonb_set(data, $3, to_jsonb($4::text))`+pristine+`, updated_at = now() WHERE id = $1`,
		cardID, path, []string{key}, publicURL)
	return err
}

var cardAssetDataKeys = map[string]string{
	"avatar": "avatar", "welcome": "welcome_screen", "logo": "logo", "banner": "banner",
}

// DeleteCardAsset clears a stored image path, removes mirrored data keys and deletes the file when safe.
func (s *Store) DeleteCardAsset(ctx context.Context, card *models.ContactCard, kind, uploadDir string) error {
	col := map[string]string{"avatar": "avatar_path", "welcome": "welcome_path", "logo": "logo_path", "logo_dark": "logo_dark_path", "banner": "banner_path", "sig_photo": "sig_photo_path", "sig_logo": "sig_logo_path"}[kind]
	if col == "" {
		return errors.New("type d'image inconnu")
	}
	var oldPath *string
	switch kind {
	case "avatar":
		oldPath = card.AvatarPath
	case "welcome":
		oldPath = card.WelcomePath
	case "logo":
		oldPath = card.LogoPath
	case "logo_dark":
		oldPath = card.LogoDarkPath
	case "banner":
		oldPath = card.BannerPath
	case "sig_photo":
		oldPath = card.SigPhotoPath
	case "sig_logo":
		oldPath = card.SigLogoPath
	}
	key := cardAssetDataKeys[kind]
	pristine := ""
	if kind == "avatar" {
		pristine = ", vcard_pristine = false"
	}
	if key != "" {
		_, err := s.pool.Exec(ctx, `UPDATE contact_cards SET `+col+` = NULL, data = data - $2`+pristine+`, updated_at = now() WHERE id = $1`, card.ID, key)
		if err != nil {
			return err
		}
		_, _ = s.pool.Exec(ctx, `
			UPDATE contact_cards SET data = jsonb_set(
				data, '{legacy_import_extras}', COALESCE(data->'legacy_import_extras', '{}'::jsonb) - $2)
			WHERE id = $1 AND data ? 'legacy_import_extras'`, card.ID, key)
	} else {
		_, err := s.pool.Exec(ctx, `UPDATE contact_cards SET `+col+` = NULL, updated_at = now() WHERE id = $1`, card.ID)
		if err != nil {
			return err
		}
	}
	if oldPath != nil && *oldPath != "" {
		upload.RemoveStoredCardFile(uploadDir, *oldPath)
	}
	return nil
}

func (s *Store) SetCardDisabled(ctx context.Context, cardID uuid.UUID, disabled bool) error {
	ct, err := s.pool.Exec(ctx, `UPDATE contact_cards SET disabled_at = CASE WHEN $2 THEN COALESCE(disabled_at, now()) ELSE NULL END, updated_at = now() WHERE id = $1`, cardID, disabled)
	if err == nil && ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

// SoftDeleteCard hides the card; the row and its public id are kept so it can be restored.
func (s *Store) SoftDeleteCard(ctx context.Context, cardID uuid.UUID) error {
	ct, err := s.pool.Exec(ctx, `UPDATE contact_cards SET deleted_at = now(), slug = NULL, updated_at = now() WHERE id = $1 AND deleted_at IS NULL`, cardID)
	if err == nil && ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

func (s *Store) RestoreCard(ctx context.Context, cardID uuid.UUID) error {
	ct, err := s.pool.Exec(ctx, `UPDATE contact_cards SET deleted_at = NULL, updated_at = now() WHERE id = $1`, cardID)
	if err == nil && ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

func (s *Store) TransferCard(ctx context.Context, cardID, orgID uuid.UUID, ownerID *uuid.UUID) error {
	// A personal design belongs to the previous owner: the card keeps its look but is unlinked.
	ct, err := s.pool.Exec(ctx, `UPDATE contact_cards SET organization_id = $2, owner_user_id = $3,
		design_id = CASE WHEN owner_user_id IS NOT DISTINCT FROM $3 THEN design_id ELSE NULL END,
		updated_at = now() WHERE id = $1`, cardID, orgID, ownerID)
	if err == nil && ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

// SetCardQRStyle stores the validated QR code style (JSON) of a card.
func (s *Store) SetCardQRStyle(ctx context.Context, cardID uuid.UUID, style json.RawMessage) error {
	ct, err := s.pool.Exec(ctx, `UPDATE contact_cards SET qr_style = $2, updated_at = now() WHERE id = $1`, cardID, style)
	if err == nil && ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

func (s *Store) SetCardVbgOptions(ctx context.Context, cardID uuid.UUID, opts json.RawMessage) error {
	ct, err := s.pool.Exec(ctx, `UPDATE contact_cards SET vbg_options = $2, updated_at = now() WHERE id = $1`, cardID, opts)
	if err == nil && ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

func (s *Store) SetCardSignatureOptions(ctx context.Context, cardID uuid.UUID, opts json.RawMessage) error {
	ct, err := s.pool.Exec(ctx, `UPDATE contact_cards SET signature_options = $2, updated_at = now() WHERE id = $1`, cardID, opts)
	if err == nil && ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

func (s *Store) SetVCardPristine(ctx context.Context, cardID uuid.UUID, pristine bool) error {
	_, err := s.pool.Exec(ctx, `UPDATE contact_cards SET vcard_pristine = $2 WHERE id = $1 AND original_vcard_path IS NOT NULL`, cardID, pristine)
	return err
}

func (s *Store) IncCardView(ctx context.Context, cardID uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `UPDATE contact_cards SET view_count = view_count + 1 WHERE id = $1`, cardID)
	return err
}

func (s *Store) IncCardDownload(ctx context.Context, cardID uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `UPDATE contact_cards SET download_count = download_count + 1 WHERE id = $1`, cardID)
	return err
}

// UpsertCardByPublicID is used by `webcard import-legacy` and is idempotent on public_id.
// Re-importing never resets edits made in the user space once the vCard is no longer pristine.
func (s *Store) UpsertCardByPublicID(ctx context.Context, orgID uuid.UUID, publicID string, theme string, color1, color2 string, data json.RawMessage, avatarPath, welcomePath, vcardPath *string, vcardPristine bool) (*models.ContactCard, error) {
	wallet, _ := json.Marshal(models.DefaultWalletPassStyle(color1, color2))
	var id uuid.UUID
	err := s.pool.QueryRow(ctx, `
		INSERT INTO contact_cards (organization_id, public_id, theme, color1, color2, data, wallet, avatar_path, welcome_path, original_vcard_path, vcard_pristine, source)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, 'legacy_import')
		ON CONFLICT (public_id) DO UPDATE SET
			theme = CASE WHEN contact_cards.vcard_pristine THEN EXCLUDED.theme ELSE contact_cards.theme END,
			color1 = CASE WHEN contact_cards.vcard_pristine THEN EXCLUDED.color1 ELSE contact_cards.color1 END,
			color2 = CASE WHEN contact_cards.vcard_pristine THEN EXCLUDED.color2 ELSE contact_cards.color2 END,
			data = CASE WHEN contact_cards.vcard_pristine THEN EXCLUDED.data ELSE contact_cards.data END,
			avatar_path = COALESCE(contact_cards.avatar_path, EXCLUDED.avatar_path),
			welcome_path = COALESCE(contact_cards.welcome_path, EXCLUDED.welcome_path),
			original_vcard_path = COALESCE(EXCLUDED.original_vcard_path, contact_cards.original_vcard_path),
			source = 'legacy_import',
			updated_at = now()
		RETURNING id`,
		orgID, publicID, theme, color1, color2, data, wallet, avatarPath, welcomePath, vcardPath, vcardPristine).Scan(&id)
	if err != nil {
		return nil, err
	}
	return s.GetCard(ctx, id)
}

func (s *Store) DirectorySearch(ctx context.Context, orgID uuid.UUID, q string, limit int) ([]models.ContactCard, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	rows, err := s.pool.Query(ctx, `SELECT `+cardSelectCols+cardFrom+`
		WHERE c.organization_id = $1 AND c.deleted_at IS NULL AND c.disabled_at IS NULL AND (
			$2 = '' OR c.data->>'firstname' ILIKE '%' || $2 || '%' OR c.data->>'lastname' ILIKE '%' || $2 || '%' OR
			c.data->>'email' ILIKE '%' || $2 || '%' OR c.data->>'company' ILIKE '%' || $2 || '%' OR
			c.data->>'job' ILIKE '%' || $2 || '%' OR c.slug ILIKE '%' || $2 || '%')
		ORDER BY c.data->>'lastname', c.data->>'firstname' LIMIT $3`, orgID, strings.TrimSpace(q), limit)
	if err != nil {
		return nil, err
	}
	return scanCards(rows)
}

func (s *Store) UserOwnsCardInOrg(ctx context.Context, userID, orgID uuid.UUID) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM contact_cards WHERE organization_id = $1 AND owner_user_id = $2 AND deleted_at IS NULL)`, orgID, userID).Scan(&ok)
	return ok, err
}
