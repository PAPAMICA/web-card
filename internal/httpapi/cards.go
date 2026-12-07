package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/carddata"
	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/store"
	"github.com/PAPAMICA/web-card/internal/upload"
)

type cardAssets struct {
	Avatar  string `json:"avatar"`
	Welcome string `json:"welcome"`
	Logo    string `json:"logo"`
	// LogoDark is the optional logo for dark backgrounds (empty: use Logo).
	LogoDark string `json:"logo_dark,omitempty"`
	Banner   string `json:"banner"`
	SigPhoto string `json:"sig_photo,omitempty"`
	SigLogo  string `json:"sig_logo,omitempty"`
}

type cardView struct {
	*models.ContactCard
	PublicPathID string                 `json:"public_path_id"`
	Data         carddata.Data          `json:"data"`
	Wallet       models.WalletPassStyle `json:"wallet"`
	URL          string                 `json:"url"`
	Assets       cardAssets             `json:"assets"`
	HasOwnLogo   bool                   `json:"has_own_logo"`
	CanDelete    bool                   `json:"can_delete"`
	Brand        *models.OrgBrand       `json:"brand,omitempty"`
}

func fileURL(pathID, path string, ts time.Time) string {
	return fmt.Sprintf("/%s/assets/%s?v=%d", pathID, url.PathEscape(filepath.Base(path)), ts.Unix())
}

func (s *Server) assetsOf(c *models.ContactCard, brand *models.OrgBrand) cardAssets {
	pathID := c.PublicPathID()
	var a cardAssets
	if c.AvatarPath != nil && *c.AvatarPath != "" {
		a.Avatar = fileURL(pathID, *c.AvatarPath, c.UpdatedAt)
	}
	if c.WelcomePath != nil && *c.WelcomePath != "" {
		a.Welcome = fileURL(pathID, *c.WelcomePath, c.UpdatedAt)
	}
	if c.LogoPath != nil && *c.LogoPath != "" {
		a.Logo = fileURL(pathID, *c.LogoPath, c.UpdatedAt)
	}
	if c.LogoDarkPath != nil && *c.LogoDarkPath != "" && a.Logo != "" {
		a.LogoDark = fileURL(pathID, *c.LogoDarkPath, c.UpdatedAt)
	}
	if usesBrandLogo(c, brand) {
		a.Logo, a.LogoDark = brand.LogoURL, brand.LogoDarkURL
	}
	if c.BannerPath != nil && *c.BannerPath != "" {
		a.Banner = fileURL(pathID, *c.BannerPath, c.UpdatedAt)
	}
	if c.SigPhotoPath != nil && *c.SigPhotoPath != "" {
		a.SigPhoto = fmt.Sprintf("/%s/sig-photo.png?v=%d", pathID, c.UpdatedAt.Unix())
	}
	if c.SigLogoPath != nil && *c.SigLogoPath != "" {
		a.SigLogo = fmt.Sprintf("/%s/sig-logo.png?v=%d", pathID, c.UpdatedAt.Unix())
	}
	return a
}

func (s *Server) readOriginal(c *models.ContactCard) []byte {
	if c.OriginalVcard == nil || *c.OriginalVcard == "" {
		return nil
	}
	b, err := os.ReadFile(*c.OriginalVcard)
	if err != nil {
		s.log.Warn("vCard d'origine illisible", "card", c.PublicID, "err", err)
		return nil
	}
	return b
}

func (s *Server) brandOf(r *http.Request, orgID uuid.UUID) *models.OrgBrand {
	b, err := s.store.GetOrgBrand(r.Context(), orgID)
	if err != nil {
		return nil
	}
	return &b
}

func (s *Server) viewCard(r *http.Request, c *models.ContactCard, acc orgAccess) cardView {
	brand := s.brandOf(r, c.OrganizationID)
	d := carddata.Normalize(carddata.Parse(c.Data), s.readOriginal(c))
	return cardView{
		ContactCard:  c,
		PublicPathID: c.PublicPathID(),
		Data:         d,
		Wallet:       models.ParseWalletPassStyle(c.Wallet, c.Color1, c.Color2),
		URL:          s.cardPublicURL(c),
		Assets:       s.assetsOf(c, brand),
		HasOwnLogo:   cardHasOwnLogo(c),
		CanDelete:    acc.SuperAdmin || (!c.IsLegacy() && canEditCard(userFromCtx(r.Context()), acc, c)),
		Brand:        brand,
	}
}

// --- list / create ---

func (s *Server) handleMyCards(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r.Context())
	cards, err := s.store.ListCardsForUser(r.Context(), u.ID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	out := make([]cardView, 0, len(cards))
	for i := range cards {
		acc, _ := s.orgAccessFor(r, cards[i].OrganizationID)
		out = append(out, s.viewCard(r, &cards[i], acc))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleOrgCards(w http.ResponseWriter, r *http.Request) {
	orgID, acc, ok := s.loadOrg(w, r, nil)
	if !ok {
		return
	}
	cards, err := s.store.ListOrgCards(r.Context(), orgID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	u := userFromCtx(r.Context())
	out := []cardView{}
	for i := range cards {
		if canEditCard(u, acc, &cards[i]) {
			out = append(out, s.viewCard(r, &cards[i], acc))
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCreateCard(w http.ResponseWriter, r *http.Request) {
	orgID, acc, ok := s.loadOrg(w, r, nil)
	if !ok {
		return
	}
	u := userFromCtx(r.Context())
	var body struct {
		Label   string        `json:"label"`
		Theme   string        `json:"theme"`
		OwnerID *uuid.UUID    `json:"owner_user_id"`
		Data    carddata.Data `json:"data"`
	}
	if err := readJSON(r, &body); err != nil {
		badRequest(w, "requête invalide")
		return
	}
	owner := &u.ID
	if body.OwnerID != nil && acc.ManageCards() {
		if _, isMember, err := s.store.UserOrgRole(r.Context(), orgID, *body.OwnerID); err != nil || !isMember {
			badRequest(w, "le titulaire doit être membre de l'organisation")
			return
		}
		owner = body.OwnerID
	}
	in := body.Data
	if in == nil {
		in = carddata.Data{}
	}
	if _, ok := in["emails"]; !ok && owner == &u.ID {
		in["emails"] = []interface{}{map[string]interface{}{"type": "work", "value": u.Email}}
	}
	data, err := carddata.Sanitize(carddata.Default(), in)
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	theme, c1, c2, font := "modern", "#1d4ed8", "#0ea5e9", "system"
	if carddata.ValidTheme(body.Theme) {
		theme = body.Theme
	}
	brand := s.brandOf(r, orgID)
	if brand != nil {
		applyBrandDefaults(brand, data, &theme, &c1, &c2, &font, true)
	}
	raw, _ := json.Marshal(data)
	c, err := s.store.CreateCard(r.Context(), store.NewCard{
		OrgID: orgID, PublicID: uuid.NewString(), Label: trimLen(body.Label, 80), Theme: theme,
		Color1: c1, Color2: c2, FontFamily: font, Data: raw, OwnerID: owner,
	})
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	s.audit(r, "card.created", "card", c.ID.String(), &orgID, map[string]interface{}{"public_id": c.PublicID})
	writeJSON(w, http.StatusCreated, s.viewCard(r, c, acc))
}

// applyBrandDefaults copies the organisation template into a card. When force is
// false only locked fields are applied.
func applyBrandDefaults(b *models.OrgBrand, data carddata.Data, theme, c1, c2, font *string, force bool) {
	if b.Theme != "" && carddata.ValidTheme(b.Theme) && (force || b.LockTheme) {
		*theme = b.Theme
	}
	if carddata.ValidHexColor(b.Color1) && carddata.ValidHexColor(b.Color2) && (force || b.LockColors) {
		*c1, *c2 = b.Color1, b.Color2
	}
	if b.FontFamily != "" && carddata.ValidFont(b.FontFamily) && (force || b.LockFont) {
		*font = b.FontFamily
	}
	if b.Company != "" && (b.LockCompany || (force && carddata.Str(data, "company") == "")) {
		data["company"] = b.Company
	}
	if b.Website != "" && force && carddata.Str(data, "website") == "" {
		data["website"] = b.Website
	}
}

func trimLen(s string, n int) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// --- read / update ---

func (s *Server) handleGetCard(w http.ResponseWriter, r *http.Request) {
	c, acc, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, s.viewCard(r, c, acc))
}

var youtubeURL = regexp.MustCompile(`^https://(www\.)?(youtube\.com/(watch\?v=|embed/|shorts/)|youtu\.be/|youtube-nocookie\.com/embed/)[A-Za-z0-9_-]{6,20}([?&][A-Za-z0-9_=&-]*)?$`)

type cardInput struct {
	Label      *string                 `json:"label"`
	Theme      *string                 `json:"theme"`
	ColorMode  *string                 `json:"color_mode"`
	Color1     *string                 `json:"color1"`
	Color2     *string                 `json:"color2"`
	FontFamily *string                 `json:"font_family"`
	Accent     *string                 `json:"accent_color"`
	Slug       *string                 `json:"slug"`
	Profile    *string                 `json:"profile"`
	VideoURL   *string                 `json:"video_url"`
	Data       carddata.Data           `json:"data"`
	Wallet     *models.WalletPassStyle `json:"wallet"`
	LogoMode   *string                 `json:"logo_mode"`
}

func (s *Server) handleUpdateCard(w http.ResponseWriter, r *http.Request) {
	c, acc, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	var in cardInput
	if err := readJSON(r, &in); err != nil {
		badRequest(w, "requête invalide")
		return
	}
	if err := s.applyCardUpdate(r, c, in); err != nil {
		if err == store.ErrSlugDuplicate {
			jsonError(w, http.StatusConflict, "slug_taken", "ce lien personnalisé est déjà utilisé")
			return
		}
		if ve, ok := err.(validationError); ok {
			badRequest(w, string(ve))
			return
		}
		s.internalError(w, r, err)
		return
	}
	updated, err := s.store.GetCard(r.Context(), c.ID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	s.audit(r, "card.updated", "card", c.ID.String(), &c.OrganizationID, map[string]interface{}{"public_id": c.PublicID})
	writeJSON(w, http.StatusOK, s.viewCard(r, updated, acc))
}

type validationError string

func (e validationError) Error() string { return string(e) }

func (s *Server) applyCardUpdate(r *http.Request, c *models.ContactCard, in cardInput) error {
	logoMode := c.LogoMode
	if logoMode == "" {
		logoMode = models.LogoModeOrg
	}
	upd := store.CardUpdate{
		Label: c.Label, Theme: c.Theme, ColorMode: c.ColorMode, Color1: c.Color1, Color2: c.Color2,
		Data: c.Data, Wallet: c.Wallet, Slug: c.Slug, Profile: c.Profile, FontFamily: c.FontFamily, VideoURL: c.VideoURL,
		Accent: c.AccentColor, DesignID: c.DesignID, LogoMode: logoMode,
	}
	if in.Label != nil {
		upd.Label = trimLen(*in.Label, 80)
	}
	if in.Theme != nil {
		if !carddata.ValidTheme(*in.Theme) {
			return validationError("thème inconnu")
		}
		upd.Theme = *in.Theme
	}
	if in.ColorMode != nil {
		switch *in.ColorMode {
		case "light", "dark", "auto":
			upd.ColorMode = *in.ColorMode
		default:
			return validationError("mode de couleur invalide")
		}
	}
	if in.Color1 != nil {
		if !carddata.ValidHexColor(*in.Color1) {
			return validationError("couleur principale invalide")
		}
		upd.Color1 = strings.ToLower(*in.Color1)
	}
	if in.Color2 != nil {
		if !carddata.ValidHexColor(*in.Color2) {
			return validationError("couleur secondaire invalide")
		}
		upd.Color2 = strings.ToLower(*in.Color2)
	}
	if in.FontFamily != nil {
		if !carddata.ValidFont(*in.FontFamily) {
			return validationError("police inconnue")
		}
		upd.FontFamily = *in.FontFamily
	}
	if in.Accent != nil {
		if *in.Accent != "" && !carddata.ValidHexColor(*in.Accent) {
			return validationError("couleur d'accent invalide")
		}
		upd.Accent = strings.ToLower(*in.Accent)
	}
	// Changing the look of a card linked to a shared design makes it independent.
	if upd.Theme != c.Theme || upd.ColorMode != c.ColorMode || upd.Color1 != c.Color1 || upd.Color2 != c.Color2 ||
		upd.Accent != c.AccentColor || upd.FontFamily != c.FontFamily {
		upd.DesignID = nil
	}
	if in.Profile != nil {
		switch models.CardProfile(*in.Profile) {
		case models.ProfilePersonal, models.ProfileProfessional:
			upd.Profile = models.CardProfile(*in.Profile)
		default:
			return validationError("profil invalide")
		}
	}
	if in.Slug != nil {
		slug := strings.ToLower(strings.TrimSpace(*in.Slug))
		if err := store.ValidateSlug(slug); err != nil {
			return validationError(err.Error())
		}
		if slug == "" {
			upd.Slug = nil
		} else {
			upd.Slug = &slug
		}
	}
	if in.VideoURL != nil {
		v := strings.TrimSpace(*in.VideoURL)
		if v == "" {
			upd.VideoURL = nil
		} else if !youtubeURL.MatchString(v) {
			return validationError("seules les vidéos YouTube sont acceptées")
		} else {
			upd.VideoURL = &v
		}
	}
	if in.LogoMode != nil {
		switch *in.LogoMode {
		case models.LogoModeOrg, models.LogoModeNone:
			upd.LogoMode = *in.LogoMode
		default:
			return validationError("mode logo invalide")
		}
	}
	if in.Wallet != nil {
		ws := *in.Wallet
		switch ws.Theme {
		case models.WalletThemeClassic, models.WalletThemeModern, models.WalletThemeMinimal, models.WalletThemeDark:
		default:
			return validationError("thème Wallet invalide")
		}
		def := models.DefaultWalletPassStyle(upd.Color1, upd.Color2)
		var err error
		if ws.BackgroundColor, err = models.ParseWalletColorInput(ws.BackgroundColor, def.BackgroundColor); err != nil {
			return validationError("couleur Wallet (fond) invalide")
		}
		if ws.ForegroundColor, err = models.ParseWalletColorInput(ws.ForegroundColor, def.ForegroundColor); err != nil {
			return validationError("couleur Wallet (texte) invalide")
		}
		if ws.LabelColor, err = models.ParseWalletColorInput(ws.LabelColor, def.LabelColor); err != nil {
			return validationError("couleur Wallet (libellés) invalide")
		}
		upd.Wallet, _ = json.Marshal(ws)
	}

	stored := carddata.Parse(c.Data)
	next := stored
	if in.Data != nil {
		var err error
		next, err = carddata.Sanitize(stored, in.Data)
		if err != nil {
			return validationError(err.Error())
		}
		pruneCardAssetData(c, next)
	}
	brand := s.brandOf(r, c.OrganizationID)
	if brand != nil {
		b := *brand
		if c.IsLegacy() {
			// Never rewrite the contact fields of imported cards behind the user's back.
			b.LockCompany = false
		}
		applyBrandDefaults(&b, next, &upd.Theme, &upd.Color1, &upd.Color2, &upd.FontFamily, false)
		if b.LockLogo && upd.LogoMode == models.LogoModeNone {
			return validationError("logo organisation verrouillé")
		}
	}
	// vcard_pristine survives edits that do not change the generated vCard
	// (theme, colours, layout options…), so imported cards keep serving their
	// original file byte for byte until a contact field really changes.
	orig := s.readOriginal(c)
	now := time.Unix(0, 0)
	before := carddata.BuildVCard(carddata.Normalize(stored, orig), carddata.VCardOptions{Original: orig, Now: now})
	after := carddata.BuildVCard(carddata.Normalize(next, orig), carddata.VCardOptions{Original: orig, Now: now})
	upd.KeepPristine = before == after
	upd.Data, _ = json.Marshal(next)
	newSlug := ""
	if upd.Slug != nil {
		newSlug = *upd.Slug
	}
	oldSlug := ""
	if c.Slug != nil {
		oldSlug = *c.Slug
	}
	if oldSlug != newSlug {
		if err := s.store.RecordSlugAliasOnUpdate(r.Context(), c.ID, oldSlug, newSlug); err != nil {
			return err
		}
	}
	return s.store.UpdateCard(r.Context(), c.ID, upd)
}

// pruneCardAssetData drops JSON asset URLs that no longer have a stored file path.
func pruneCardAssetData(c *models.ContactCard, d carddata.Data) {
	if c.AvatarPath == nil || *c.AvatarPath == "" {
		delete(d, "avatar")
	}
	if c.WelcomePath == nil || *c.WelcomePath == "" {
		delete(d, "welcome_screen")
	}
	if c.LogoPath == nil || *c.LogoPath == "" {
		delete(d, "logo")
	}
	if c.BannerPath == nil || *c.BannerPath == "" {
		delete(d, "banner")
	}
}

// --- lifecycle ---

func (s *Server) handleDeleteCard(w http.ResponseWriter, r *http.Request) {
	c, acc, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	if !s.viewCard(r, c, acc).CanDelete {
		jsonError(w, http.StatusForbidden, "legacy_protected", "cette carte ne peut être supprimée que par un administrateur")
		return
	}
	if err := s.store.SoftDeleteCard(r.Context(), c.ID); err != nil {
		s.storeError(w, r, err)
		return
	}
	s.audit(r, "card.deleted", "card", c.ID.String(), &c.OrganizationID, map[string]interface{}{"public_id": c.PublicID})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleSetCardPublished(w http.ResponseWriter, r *http.Request) {
	c, _, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	var body struct {
		Published bool `json:"published"`
	}
	if err := readJSON(r, &body); err != nil {
		badRequest(w, "requête invalide")
		return
	}
	if err := s.store.SetCardDisabled(r.Context(), c.ID, !body.Published); err != nil {
		s.storeError(w, r, err)
		return
	}
	s.audit(r, map[bool]string{true: "card.published", false: "card.unpublished"}[body.Published], "card", c.ID.String(), &c.OrganizationID, nil)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleDuplicateCard(w http.ResponseWriter, r *http.Request) {
	c, acc, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	u := userFromCtx(r.Context())
	d := carddata.Normalize(carddata.Parse(c.Data), s.readOriginal(c))
	for _, k := range []string{"avatar", "welcome_screen", "logo", "banner"} {
		delete(d, k)
	}
	raw, _ := json.Marshal(d)
	owner := c.OwnerUserID
	if !acc.ManageCards() || owner == nil {
		owner = &u.ID
	}
	label := c.Label
	if label == "" {
		label = carddata.DisplayName(d)
	}
	nc, err := s.store.CreateCard(r.Context(), store.NewCard{
		OrgID: c.OrganizationID, PublicID: uuid.NewString(), Label: trimLen(label+" (copie)", 80), Theme: c.Theme,
		Color1: c.Color1, Color2: c.Color2, FontFamily: c.FontFamily, Profile: c.Profile, Data: raw, OwnerID: owner,
	})
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	s.audit(r, "card.duplicated", "card", nc.ID.String(), &c.OrganizationID, map[string]interface{}{"from": c.PublicID})
	writeJSON(w, http.StatusCreated, s.viewCard(r, nc, acc))
}

// --- images ---

var imageKinds = map[string]int{"avatar": 800, "welcome": 1200, "logo": 800, "logo_dark": 800, "banner": 1600, "sig_photo": 800, "sig_logo": 800}

func (s *Server) handleUploadCardImage(w http.ResponseWriter, r *http.Request) {
	c, acc, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	kind := chi.URLParam(r, "kind")
	maxDim, known := imageKinds[kind]
	if !known {
		notFound(w)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, s.cfg.MaxUploadBytes+(64<<10))
	f, _, err := r.FormFile("file")
	if err != nil {
		jsonError(w, http.StatusBadRequest, "upload_invalid", "fichier manquant ou trop volumineux")
		return
	}
	defer f.Close()
	dir := filepath.Join(s.cfg.UploadDir, "cards", c.PublicID)
	var path string
	if kind == "avatar" {
		path, err = upload.SaveSafeAvatarImage(f, dir, kind, maxDim, s.cfg.MaxUploadBytes)
	} else {
		path, err = upload.SaveSafeImage(f, dir, kind, maxDim, s.cfg.MaxUploadBytes)
	}
	if err != nil {
		jsonError(w, http.StatusBadRequest, "upload_invalid", err.Error())
		return
	}
	pub := upload.PublicURL(c.PublicPathID(), filepath.Base(path))
	if err := s.store.SetCardAsset(r.Context(), c.ID, kind, &path, pub); err != nil {
		s.internalError(w, r, err)
		return
	}
	updated, _ := s.store.GetCard(r.Context(), c.ID)
	s.audit(r, "card.image_uploaded", "card", c.ID.String(), &c.OrganizationID, map[string]interface{}{"kind": kind})
	writeJSON(w, http.StatusOK, s.viewCard(r, updated, acc))
}

func (s *Server) handleDeleteCardImage(w http.ResponseWriter, r *http.Request) {
	c, acc, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	kind := chi.URLParam(r, "kind")
	if _, known := imageKinds[kind]; !known {
		notFound(w)
		return
	}
	if err := s.store.DeleteCardAsset(r.Context(), c, kind, s.cfg.UploadDir); err != nil {
		s.internalError(w, r, err)
		return
	}
	updated, _ := s.store.GetCard(r.Context(), c.ID)
	s.audit(r, "card.image_deleted", "card", c.ID.String(), &c.OrganizationID, map[string]interface{}{"kind": kind})
	writeJSON(w, http.StatusOK, s.viewCard(r, updated, acc))
}

// handleCardVCard downloads the vCard from the user space (works for unpublished cards).
func (s *Server) handleCardVCard(w http.ResponseWriter, r *http.Request) {
	c, _, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	s.writeVCard(w, c)
}
