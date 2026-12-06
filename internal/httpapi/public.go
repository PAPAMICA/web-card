package httpapi

import (
	"encoding/json"
	"fmt"
	"html"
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
	"github.com/skip2/go-qrcode"

	"github.com/PAPAMICA/web-card/internal/carddata"
	cmw "github.com/PAPAMICA/web-card/internal/middleware"
	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/publicid"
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
		if _, reserved := store.ReservedPaths[strings.ToLower(id)]; (reserved && id != "template") || !publicid.Valid(id) {
			s.handleNotFound(w, r)
			return
		}
		c, err := s.store.GetCardByPublicID(r.Context(), id)
		if err != nil || !c.Live() {
			if err != nil && !store.IsNoRows(err) {
				s.log.Error("public card lookup", "id", id, "err", err)
			}
			s.handleNotFound(w, r)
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
		c, err := s.store.GetCardBySlug(r.Context(), slug)
		if err != nil || !c.Live() {
			s.handleNotFound(w, r)
			return
		}
		h(w, r, c)
	}
}

// resolveRef accepts a public ID or a slug (public API).
func (s *Server) resolveRef(r *http.Request, ref string) (*models.ContactCard, bool) {
	var c *models.ContactCard
	var err error
	if publicid.Valid(ref) {
		c, err = s.store.GetCardByPublicID(r.Context(), ref)
	} else if store.ValidateSlug(strings.ToLower(ref)) == nil && ref != "" {
		c, err = s.store.GetCardBySlug(r.Context(), strings.ToLower(ref))
	} else {
		return nil, false
	}
	if err != nil || !c.Live() {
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
	if b, _ := d["seo_index"].(bool); b {
		robots = "index, follow"
	}
	cmw.ApplyEmbeddablePublicCardHeaders(w, s.cfg.FrameAncestorsEmbed)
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
	a := s.assetsOf(c, d, brand)
	pc := publicCard{
		PublicID: c.PublicID, URL: s.cardPublicURL(c), Theme: c.Theme, ColorMode: c.ColorMode,
		Color1: c.Color1, Color2: c.Color2, FontFamily: c.FontFamily, Profile: string(c.Profile),
		Data: d, Assets: a, Wallet: map[string]bool{},
		Links: map[string]string{
			"vcard": "/" + c.PublicID + "/vcard.vcf",
			"qr":    "/" + c.PublicID + "/qr.png",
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
	data["public_id"] = c.PublicID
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
	return []byte(carddata.BuildVCard(d, carddata.VCardOptions{Photo: photo, Original: orig}))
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
	c1, c2 := c.Color1, c.Color2
	if !carddata.ValidHexColor(c1) {
		c1 = "#0288d1"
	}
	if !carddata.ValidHexColor(c2) {
		c2 = "#64b5f6"
	}
	welcomeBg, welcomeSize := "#ffffff", 100
	if m, ok := d["welcome_extra"].(map[string]interface{}); ok {
		if v, ok := m["background"].(string); ok && carddata.ValidHexColor(v) {
			welcomeBg = v
		}
		if z, ok := m["zoom"].(float64); ok && z > 0 && z <= 200 {
			welcomeSize = int(z * 2)
		}
	}
	a := s.assetsOf(c, d, nil)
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

func (s *Server) handlePublicQR(w http.ResponseWriter, r *http.Request, c *models.ContactCard) {
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	if size < 128 || size > 2048 {
		size = 512
	}
	fg := vbackground.ParseHex(r.URL.Query().Get("fg"), color.RGBA{0, 0, 0, 255})
	bg := vbackground.ParseHex(r.URL.Query().Get("bg"), color.RGBA{255, 255, 255, 255})
	q, err := qrcode.New(s.cardPublicURL(c)+"?src=qr", qrcode.Medium)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	q.ForegroundColor, q.BackgroundColor = fg, bg
	b, err := q.PNG(size)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	if r.URL.Query().Get("download") == "1" {
		w.Header().Set("Content-Disposition", `attachment; filename="qr-`+c.PublicID+`.png"`)
	}
	_, _ = w.Write(b)
}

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
	cmw.ApplyEmbeddablePublicCardHeaders(w, s.cfg.FrameAncestorsEmbed)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	src := "/" + c.PublicID + "/?src=embed"
	_, _ = fmt.Fprintf(w, `<!DOCTYPE html><html lang="fr"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="robots" content="noindex"><link rel="stylesheet" href="/embed.css"><title>WebCard</title></head><body class="embed-body"><iframe class="embed-frame" src="%s" title="WebCard"></iframe></body></html>`,
		html.EscapeString(src))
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
	h.Set("Cross-Origin-Resource-Policy", "same-site")
	h.Set("Cache-Control", "public, max-age=86400")
	if ct == "image/svg+xml" {
		h.Set("Content-Disposition", "attachment")
	}
	http.ServeContent(w, r, name, st.ModTime(), f)
}

func (s *Server) handlePublicAsset(w http.ResponseWriter, r *http.Request, c *models.ContactCard) {
	s.serveCardFile(w, r, c, chi.URLParam(r, "file"))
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
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeFile(w, r, full)
}
