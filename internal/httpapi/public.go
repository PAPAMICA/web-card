package httpapi

import (
	"encoding/json"
	"fmt"
	"image/color"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/carddata"
	cmw "github.com/PAPAMICA/web-card/internal/middleware"
	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/signature"
	"github.com/PAPAMICA/web-card/internal/store"
	"github.com/PAPAMICA/web-card/internal/vbackground"
	"github.com/PAPAMICA/web-card/internal/vcard"
)

type cardHandler func(http.ResponseWriter, *http.Request, *models.ContactCard)

// withPublicID resolves /{publicID}. Anything that is not a valid public ID (site
// pages, static files, typos) falls through to the regular 404 handling.
func (s *Server) withPublicID(h cardHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "publicID")
		if _, reserved := store.ReservedPaths[strings.ToLower(id)]; (reserved && id != "template") || !store.RoutablePublicSegment(id) {
			s.handleNotFound(w, r)
			return
		}
		c, viaAlias, err := s.store.LookupPublicCard(r.Context(), id)
		if err != nil || c == nil || !c.Live() {
			if err != nil && !store.IsNoRows(err) {
				s.log.Error("public card lookup", "id", id, "err", err)
			}
			s.handleNotFound(w, r)
			return
		}
		// The card's own storage id (public_id) keeps answering directly, as before.
		if viaAlias || (!strings.EqualFold(id, c.PublicPathID()) && !strings.EqualFold(id, c.PublicID)) {
			s.redirectPublicPath(w, r, id, c.PublicPathID())
			return
		}
		h(w, r, c)
	}
}

func (s *Server) withSlug(h cardHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slug := strings.ToLower(chi.URLParam(r, "slug"))
		if store.ValidateSlug(slug) != nil || slug == "" {
			s.handleNotFound(w, r)
			return
		}
		c, viaAlias, err := s.store.LookupPublicCardBySlug(r.Context(), slug)
		if err != nil || c == nil || !c.Live() {
			s.handleNotFound(w, r)
			return
		}
		if viaAlias {
			s.redirectSlugPath(w, r, slug, c)
			return
		}
		h(w, r, c)
	}
}

func (s *Server) redirectPublicPath(w http.ResponseWriter, r *http.Request, fromID, toID string) {
	suffix := strings.TrimPrefix(r.URL.Path, "/"+fromID)
	if suffix == r.URL.Path {
		suffix = strings.TrimPrefix(r.URL.Path, "/"+strings.ToLower(fromID))
	}
	dest := "/" + toID + suffix
	if r.URL.RawQuery != "" {
		dest += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, dest, http.StatusMovedPermanently)
}

func (s *Server) redirectSlugPath(w http.ResponseWriter, r *http.Request, fromSlug string, c *models.ContactCard) {
	var base string
	if c.Slug != nil && *c.Slug != "" {
		base = "/card/" + *c.Slug
	} else {
		base = "/" + c.PublicPathID() + "/"
	}
	suffix := strings.TrimPrefix(r.URL.Path, "/card/"+fromSlug)
	dest := strings.TrimRight(base, "/") + suffix
	if r.URL.RawQuery != "" {
		dest += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, dest, http.StatusMovedPermanently)
}

// resolveRef accepts a public ID or a slug (public API).
func (s *Server) resolveRef(r *http.Request, ref string) (*models.ContactCard, bool) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return nil, false
	}
	var c *models.ContactCard
	var err error
	found := false
	if store.RoutablePublicSegment(ref) {
		c, _, err = s.store.LookupPublicCard(r.Context(), ref)
		found = err == nil && c != nil
	}
	// A slug is also a valid public segment: fall back to the slug lookup when the
	// public id lookup finds nothing (unchanged behaviour for /api/public/cards/{slug}).
	if !found && store.ValidateSlug(strings.ToLower(ref)) == nil {
		c, _, err = s.store.LookupPublicCardBySlug(r.Context(), strings.ToLower(ref))
		found = err == nil && c != nil
	}
	if !found || !c.Live() {
		return nil, false
	}
	return c, true
}

var srcRe = regexp.MustCompile(`^[a-z0-9_-]{1,24}$`)

func (s *Server) track(r *http.Request, c *models.ContactCard, event string, meta map[string]interface{}) {
	if meta == nil {
		meta = map[string]interface{}{}
	}
	if src := strings.ToLower(r.URL.Query().Get("src")); srcRe.MatchString(src) {
		meta["src"] = src
	}
	if err := s.store.TrackEvent(r.Context(), c.OrganizationID, &c.ID, event, meta); err != nil {
		s.log.Error("analytics", "event", event, "err", err)
	}
}

// --- card page (SPA with server-side meta) ---

func (s *Server) handlePublicCardPage(w http.ResponseWriter, r *http.Request, c *models.ContactCard) {
	s.renderCardPage(w, r, c, false)
}

// renderCardPage serves the SPA for a card. Only the /embed variant may be framed
// by third-party sites; the canonical page refuses framing (clickjacking on the lead form).
func (s *Server) renderCardPage(w http.ResponseWriter, r *http.Request, c *models.ContactCard, embed bool) {
	d := carddata.Parse(c.Data)
	name := carddata.DisplayName(d)
	if name == "" {
		name = "WebCard"
	}
	desc := strings.Join(nonEmptyStr(carddata.Str(d, "job"), carddata.Str(d, "company")), " · ")
	if desc == "" {
		desc = trimLen(carddata.Str(d, "bio"), 160)
	}
	robots := "noindex, nofollow"
	if b, _ := d["seo_index"].(bool); b && !embed {
		robots = "index, follow"
	}
	if embed {
		cmw.ApplyEmbeddablePublicCardHeaders(w, s.cfg.FrameAncestorsEmbed)
	} else {
		w.Header().Set("Content-Security-Policy", cmw.PublicCardCSP("'none'"))
	}
	s.serveIndex(w, r, http.StatusOK, pageMeta{
		Lang:        langOf(r),
		Title:       name + " · WebCard",
		Description: desc,
		Canonical:   s.cardPublicURL(c),
		Image:       s.cfg.PublicBaseURL + "/" + c.PublicID + "/og.png",
		Robots:      robots,
		Type:        "profile",
	})
}

func nonEmptyStr(v ...string) []string {
	var out []string
	for _, x := range v {
		if strings.TrimSpace(x) != "" {
			out = append(out, strings.TrimSpace(x))
		}
	}
	return out
}

// --- public JSON API ---

type publicCard struct {
	PublicID   string            `json:"public_id"`
	Slug       string            `json:"slug,omitempty"`
	URL        string            `json:"url"`
	Theme      string            `json:"theme"`
	ColorMode  string            `json:"color_mode"`
	Color1     string            `json:"color1"`
	Color2     string            `json:"color2"`
	Accent     string            `json:"accent_color,omitempty"`
	FontFamily string            `json:"font_family"`
	Profile    string            `json:"profile"`
	VideoURL   string            `json:"video_url,omitempty"`
	Data       carddata.Data     `json:"data"`
	Assets     cardAssets        `json:"assets"`
	Wallet     map[string]bool   `json:"wallet"`
	LeadForm   *leadFormInfo     `json:"lead_form,omitempty"`
	Brand      map[string]string `json:"brand,omitempty"`
	Links      map[string]string `json:"links"`
}

type leadFormInfo struct {
	ConsentText    string `json:"consent_text"`
	ConsentVersion string `json:"consent_version"`
}

// Internal keys that never leave the server on public endpoints.
var privateDataKeys = []string{"form"}

func (s *Server) publicCardJSON(r *http.Request, c *models.ContactCard) publicCard {
	brand := s.brandOf(r, c.OrganizationID)
	d := carddata.Normalize(carddata.Parse(c.Data), s.readOriginal(c))
	for _, k := range privateDataKeys {
		delete(d, k)
	}
	a := s.assetsOf(c, brand)
	pathID := c.PublicPathID()
	pc := publicCard{
		PublicID: pathID, URL: s.cardPublicURL(c), Theme: c.Theme, ColorMode: c.ColorMode,
		Color1: c.Color1, Color2: c.Color2, Accent: c.AccentColor, FontFamily: c.FontFamily, Profile: string(c.Profile),
		Data: d, Assets: a, Wallet: map[string]bool{},
		Links: map[string]string{
			"vcard": "/" + pathID + "/vcard.vcf",
			"qr":    "/" + pathID + "/qr.png?v=" + strconv.FormatInt(c.UpdatedAt.Unix(), 10),
		},
	}
	if c.Slug != nil {
		pc.Slug = *c.Slug
	}
	if c.VideoURL != nil {
		pc.VideoURL = *c.VideoURL
	}
	if v, ok := d["show_wallet"].(bool); !ok || v {
		pc.Wallet["apple"] = s.cfg.AppleWalletEnabled()
		pc.Wallet["google"] = s.cfg.GoogleWalletEnabled()
	}
	if v, _ := d["leads_enabled"].(bool); v {
		lang := langOf(r)
		pc.LeadForm = &leadFormInfo{ConsentText: consentText(lang, carddata.DisplayName(d)), ConsentVersion: consentVersion}
	}
	if brand != nil && (brand.LegalFooter != "" || brand.Company != "") {
		pc.Brand = map[string]string{"legal_footer": brand.LegalFooter, "company": brand.Company}
	}
	return pc
}

func (s *Server) handlePublicCardAPI(w http.ResponseWriter, r *http.Request) {
	c, ok := s.resolveRef(r, chi.URLParam(r, "ref"))
	if !ok {
		notFound(w)
		return
	}
	if r.URL.Query().Get("track") != "0" {
		_ = s.store.IncCardView(r.Context(), c.ID)
		s.track(r, c, "card.view", nil)
	}
	writeJSON(w, http.StatusOK, s.publicCardJSON(r, c))
}

var allowedClientEvents = map[string]bool{"link.click": true, "share": true, "contact.click": true, "qr.open": true}

func (s *Server) handlePublicCardEvent(w http.ResponseWriter, r *http.Request) {
	c, ok := s.resolveRef(r, chi.URLParam(r, "ref"))
	if !ok {
		notFound(w)
		return
	}
	var body struct {
		Type   string `json:"type"`
		Target string `json:"target"`
	}
	if err := readJSON(r, &body); err != nil || !allowedClientEvents[body.Type] {
		badRequest(w, "évènement invalide")
		return
	}
	if !s.rateLimit(r, "event:"+cmw.ClientIP(r), 120, time.Minute) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	s.track(r, c, body.Type, map[string]interface{}{"target": trimLen(body.Target, 120)})
	w.WriteHeader(http.StatusNoContent)
}

// handlePublicJSONData keeps the historical /{id}/json_data.js contract.
func (s *Server) handlePublicJSONData(w http.ResponseWriter, r *http.Request, c *models.ContactCard) {
	pc := s.publicCardJSON(r, c)
	data := pc.Data
	data["color1"] = c.Color1
	data["color2"] = c.Color2
	data["theme"] = c.Theme
	data["url"] = pc.URL
	data["public_id"] = c.PublicPathID()
	if pc.Assets.Avatar != "" {
		data["avatar"] = pc.Assets.Avatar
	}
	if pc.Assets.Welcome != "" {
		data["welcome_screen"] = pc.Assets.Welcome
	}
	b, _ := json.Marshal(data)
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = fmt.Fprintf(w, "json_data = %s;", b)
}

// --- vCard ---

func (s *Server) vcardBytes(c *models.ContactCard) []byte {
	orig := s.readOriginal(c)
	if c.VcardPristine && len(orig) > 0 {
		return orig
	}
	var photo []byte
	if c.AvatarPath != nil && *c.AvatarPath != "" {
		photo, _ = vcard.LoadPhoto(*c.AvatarPath)
	}
	d := carddata.Normalize(carddata.Parse(c.Data), orig)
	opt := carddata.VCardOptions{Photo: photo, Original: orig}
	if c.Source != models.SourceLegacyImport {
		opt.CardURL = s.cardPublicURL(c)
	}
	return []byte(carddata.BuildVCard(d, opt))
}

var unsafeFilename = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

func (s *Server) writeVCard(w http.ResponseWriter, c *models.ContactCard) {
	body := s.vcardBytes(c)
	name := "vcard"
	if c.Source != models.SourceLegacyImport {
		if n := strings.Trim(unsafeFilename.ReplaceAllString(carddata.DisplayName(carddata.Parse(c.Data)), "-"), "-."); n != "" {
			name = trimLen(n, 60)
		}
	}
	w.Header().Set("Content-Type", "text/vcard; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`.vcf"`)
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(body)
}

func (s *Server) handlePublicVCard(w http.ResponseWriter, r *http.Request, c *models.ContactCard) {
	_ = s.store.IncCardDownload(r.Context(), c.ID)
	s.track(r, c, "vcard.download", nil)
	s.writeVCard(w, c)
}

// --- CSS variables for the Classic renderer (external stylesheet: CSP-friendly) ---

func (s *Server) handlePublicCardCSS(w http.ResponseWriter, r *http.Request, c *models.ContactCard) {
	d := carddata.Parse(c.Data)
	carddata.NormalizeStyleExtras(d)
	c1, c2 := c.Color1, c.Color2
	if !carddata.ValidHexColor(c1) {
		c1 = "#0288d1"
	}
	if !carddata.ValidHexColor(c2) {
		c2 = "#64b5f6"
	}
	welcomeBg, welcomeSize := "#ffffff", 100
	if m, ok := d["welcome_extra"].(map[string]interface{}); ok {
		if v, ok := m["background"].(string); ok {
			welcomeBg = models.NormalizeWalletColor(v, "#ffffff")
		}
		if z, ok := m["zoom"].(float64); ok && z > 0 && z <= 200 {
			welcomeSize = int(z * 2)
		}
	}
	a := s.assetsOf(c, nil)
	fab := "#ffffff"
	if isColorLight(c2) {
		fab = "#111111"
	}
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	fmt.Fprintf(w, ".wc-classic-scope{--wc-color1:%s;--wc-color2:%s;--wc-welcome-bg:%s;--wc-welcome-size:%dpx;--wc-avatar:url(\"%s\");--wc-fab-text:%s}\n",
		c1, c2, welcomeBg, welcomeSize, cssEscape(a.Avatar), fab)
}

func cssEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", "", "\r", "", "<", "").Replace(s)
}

func isColorLight(hex string) bool {
	c := vbackground.ParseHex(hex, color.RGBA{})
	return 0.299*float64(c.R)+0.587*float64(c.G)+0.114*float64(c.B) > 160
}

// --- QR & OG images ---

func (s *Server) handlePublicOGImage(w http.ResponseWriter, r *http.Request, c *models.ContactCard) {
	d := carddata.Parse(c.Data)
	name := carddata.DisplayName(d)
	if name == "" {
		name = "WebCard"
	}
	sub := strings.Join(nonEmptyStr(carddata.Str(d, "job"), carddata.Str(d, "company")), " · ")
	b, err := vbackground.OGImage(name, sub, s.cfg.PublicHost(), c.Color1, c.Color2)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write(b)
}

// --- embed widget ---

func (s *Server) handlePublicEmbed(w http.ResponseWriter, r *http.Request, c *models.ContactCard) {
	s.renderCardPage(w, r, c, true)
}

// --- uploaded assets ---

var imageExt = map[string]string{
	".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png", ".gif": "image/gif", ".webp": "image/webp", ".svg": "image/svg+xml",
}

func (s *Server) serveCardFile(w http.ResponseWriter, r *http.Request, c *models.ContactCard, name string) {
	name = path.Base("/" + name)
	if name == "/" || name == "." || strings.HasPrefix(name, ".") {
		s.handleNotFound(w, r)
		return
	}
	ct, ok := imageExt[strings.ToLower(filepath.Ext(name))]
	if !ok || strings.HasPrefix(name, "original") {
		s.handleNotFound(w, r)
		return
	}
	full := filepath.Join(s.cfg.UploadDir, "cards", c.PublicID, name)
	f, err := os.Open(full)
	if err != nil {
		s.handleNotFound(w, r)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		s.handleNotFound(w, r)
		return
	}
	h := w.Header()
	h.Set("Content-Type", ct)
	// Files are images; the sandbox neutralises anything else (e.g. legacy SVG).
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	// Card images are embedded by e-mail signatures, webmails and the sandboxed
	// signature preview (opaque origin), so they must be loadable cross-origin.
	h.Set("Cross-Origin-Resource-Policy", "cross-origin")
	h.Set("Cache-Control", "public, max-age=86400")
	if ct == "image/svg+xml" {
		h.Set("Content-Disposition", "attachment")
	}
	http.ServeContent(w, r, name, st.ModTime(), f)
}

func (s *Server) handlePublicAsset(w http.ResponseWriter, r *http.Request, c *models.ContactCard) {
	s.serveCardFile(w, r, c, chi.URLParam(r, "file"))
}

func (s *Server) handlePublicSignaturePage(w http.ResponseWriter, r *http.Request, c *models.ContactCard) {
	frag, err := s.signatureFor(r, c)
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	// Overwrite the default DENY policy so the app shell can embed this page for manual copy.
	w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src https: http:; style-src 'unsafe-inline'; frame-ancestors 'self'; base-uri 'none'; form-action 'none'")
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = w.Write([]byte(signature.CopyPage(frag, signatureCopyHint(langOf(r)))))
}

func signatureCopyHint(lang string) string {
	if lang == "en" {
		return "Long-press the signature below, choose Select All, then Copy. In Mail, paste into your signature."
	}
	return "Appuyez longuement sur la signature ci-dessous, touchez Sélectionner tout, puis Copier. Dans Mail, collez dans votre signature."
}

// handlePublicSigRaster serves stable /{id}/avatar.png, /logo.png, /logo-dark.png and /banner.png
// URLs referenced by exported e-mail signatures (cache-busted with ?v=).
func (s *Server) handlePublicSigRaster(w http.ResponseWriter, r *http.Request, c *models.ContactCard) {
	switch path.Base(r.URL.Path) {
	case "avatar.png":
		if c.AvatarPath != nil && *c.AvatarPath != "" {
			s.serveCardFile(w, r, c, filepath.Base(*c.AvatarPath))
		} else {
			s.handleNotFound(w, r)
		}
	case "logo.png":
		brand := s.brandOf(r, c.OrganizationID)
		if usesBrandLogo(c, brand) && brand.LogoURL != "" {
			s.serveBrandFileFromURL(w, r, brand.LogoURL)
			return
		}
		if c.LogoPath != nil && *c.LogoPath != "" {
			s.serveCardFile(w, r, c, filepath.Base(*c.LogoPath))
		} else {
			s.handleNotFound(w, r)
		}
	case "logo-dark.png":
		brand := s.brandOf(r, c.OrganizationID)
		if usesBrandLogo(c, brand) && brand.LogoDarkURL != "" {
			s.serveBrandFileFromURL(w, r, brand.LogoDarkURL)
			return
		}
		if c.LogoDarkPath != nil && *c.LogoDarkPath != "" {
			s.serveCardFile(w, r, c, filepath.Base(*c.LogoDarkPath))
		} else {
			s.handleNotFound(w, r)
		}
	case "banner.png":
		if c.BannerPath != nil && *c.BannerPath != "" {
			s.serveCardFile(w, r, c, filepath.Base(*c.BannerPath))
		} else {
			s.handleNotFound(w, r)
		}
	case "sig-photo.png":
		if c.SigPhotoPath != nil && *c.SigPhotoPath != "" {
			s.serveCardFile(w, r, c, filepath.Base(*c.SigPhotoPath))
		} else {
			s.handleNotFound(w, r)
		}
	case "sig-logo.png":
		if c.SigLogoPath != nil && *c.SigLogoPath != "" {
			s.serveCardFile(w, r, c, filepath.Base(*c.SigLogoPath))
		} else {
			s.handleNotFound(w, r)
		}
	default:
		s.handleNotFound(w, r)
	}
}

func parseBrandAssetURL(brandURL string) (orgID, file string, ok bool) {
	brandURL = strings.TrimSpace(brandURL)
	if brandURL == "" || strings.Contains(brandURL, "..") {
		return "", "", false
	}
	parts := strings.Split(strings.Trim(strings.SplitN(brandURL, "?", 2)[0], "/"), "/")
	if len(parts) != 3 || parts[0] != "brand" {
		return "", "", false
	}
	orgID, file = parts[1], parts[2]
	if orgID == "" || file == "" || orgID != path.Base(orgID) || file != path.Base(file) {
		return "", "", false
	}
	if strings.ContainsAny(orgID, `/\`) || strings.ContainsAny(file, `/\`) {
		return "", "", false
	}
	if _, err := uuid.Parse(orgID); err != nil {
		return "", "", false
	}
	return orgID, file, true
}

func (s *Server) serveBrandFileFromURL(w http.ResponseWriter, r *http.Request, brandURL string) {
	orgID, file, ok := parseBrandAssetURL(brandURL)
	if !ok {
		s.handleNotFound(w, r)
		return
	}
	full := filepath.Join(s.cfg.UploadDir, "brand", orgID, file)
	st, err := os.Stat(full)
	if err != nil || !st.Mode().IsRegular() {
		s.handleNotFound(w, r)
		return
	}
	ct, ok := imageExt[strings.ToLower(filepath.Ext(file))]
	if !ok || ct == "image/svg+xml" {
		s.handleNotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeFile(w, r, full)
}

// handleLegacyImage maps historical /{id}/img/... URLs to the imported files.
func (s *Server) handleLegacyImage(w http.ResponseWriter, r *http.Request, c *models.ContactCard) {
	rest := strings.ToLower(chi.URLParam(r, "*"))
	var p *string
	switch {
	case strings.Contains(rest, "welcome") || strings.Contains(rest, "banner") || strings.Contains(rest, "background"):
		p = c.WelcomePath
	default:
		p = c.AvatarPath
	}
	if p == nil || *p == "" {
		s.handleNotFound(w, r)
		return
	}
	s.serveCardFile(w, r, c, filepath.Base(*p))
}

// --- brand assets ---

func (s *Server) handleBrandAsset(w http.ResponseWriter, r *http.Request) {
	orgID, ok := uuidParam(r, "orgID")
	file := path.Base("/" + chi.URLParam(r, "file"))
	ct, okExt := imageExt[strings.ToLower(filepath.Ext(file))]
	if !ok || !okExt || ct == "image/svg+xml" || strings.HasPrefix(file, ".") {
		http.NotFound(w, r)
		return
	}
	full := filepath.Join(s.cfg.UploadDir, "brand", orgID.String(), file)
	st, err := os.Stat(full)
	if err != nil || !st.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeFile(w, r, full)
}
