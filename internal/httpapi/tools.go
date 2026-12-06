package httpapi

import (
	"encoding/json"
	"fmt"
	"html"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/PAPAMICA/web-card/internal/carddata"
	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/share"
	"github.com/PAPAMICA/web-card/internal/signature"
	"github.com/PAPAMICA/web-card/internal/store"
	"github.com/PAPAMICA/web-card/internal/vbackground"
	"github.com/PAPAMICA/web-card/internal/vcard"
	"github.com/PAPAMICA/web-card/internal/wallet/apple"
	googlewallet "github.com/PAPAMICA/web-card/internal/wallet/google"
)

// --- share / embed / NFC ---

func (s *Server) handleCardShare(w http.ResponseWriter, r *http.Request) {
	c, _, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	slug := ""
	if c.Slug != nil {
		slug = *c.Slug
	}
	links := share.Build(s.cfg.PublicBaseURL, c.PublicID, slug)
	embedURL := s.cardEmbedURL(c)
	pageURL := s.cardPublicURL(c)
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"links":         links,
		"url":           pageURL,
		"public_id_url": s.cardPermanentURL(c),
		"nfc_url":       pageURL + "?src=nfc",
		"qr_url":        pageURL + "?src=qr",
		"vcard_url":     s.cardVCardURL(c),
		"embed_url":     embedURL,
		"embed_iframe":  fmt.Sprintf(`<iframe src="%s" title="WebCard" width="400" height="720" style="border:0;border-radius:16px;max-width:100%%" loading="lazy"></iframe>`, html.EscapeString(embedURL)),
		"embed_link":    fmt.Sprintf(`<a href="%s" target="_blank" rel="noopener">%s</a>`, html.EscapeString(pageURL), html.EscapeString(carddata.DisplayName(carddata.Parse(c.Data)))),
	})
}

// --- analytics ---

func (s *Server) handleCardAnalytics(w http.ResponseWriter, r *http.Request) {
	c, _, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	sum, err := s.store.Analytics(r.Context(), store.AnalyticsScope{CardID: &c.ID}, days)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"summary": sum, "totals": map[string]int64{"views": c.ViewCount, "downloads": c.DownloadCount}})
}

func (s *Server) handleOrgAnalytics(w http.ResponseWriter, r *http.Request) {
	orgID, acc, ok := s.loadOrg(w, r, nil)
	if !ok {
		return
	}
	scope, err := s.contactScope(r, orgID, acc)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	sum, err := s.store.Analytics(r.Context(), store.AnalyticsScope{OrgID: &orgID, CardIDs: scope}, days)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"summary": sum})
}

// --- e-mail signature ---

func boolQ(r *http.Request, k string, def bool) bool {
	switch r.URL.Query().Get(k) {
	case "1", "true":
		return true
	case "0", "false":
		return false
	}
	return def
}

func (s *Server) signatureFor(r *http.Request, c *models.ContactCard) string {
	q := r.URL.Query()
	brand := s.brandOf(r, c.OrganizationID)
	d := carddata.Normalize(carddata.Parse(c.Data), s.readOriginal(c))
	a := s.assetsOf(c, d, brand)
	abs := func(u string) string {
		if u == "" || strings.HasPrefix(u, "http") {
			return u
		}
		return s.cfg.PublicBaseURL + u
	}
	color := q.Get("color")
	if color == "" {
		color = c.Color1
	}
	disclaimer := q.Get("disclaimer")
	if disclaimer == "" && brand != nil && !q.Has("disclaimer") {
		disclaimer = brand.LegalFooter
	}
	show := map[string]bool{}
	for _, f := range signature.Fields {
		if q.Has(f) {
			show[f] = boolQ(r, f, true)
		}
	}
	atoi := func(k string) int { n, _ := strconv.Atoi(q.Get(k)); return n }
	pub := s.cfg.PublicBaseURL + "/" + c.PublicID
	assets := signature.Assets{
		CardURL:     s.cardPublicURL(c) + "?src=email",
		PhotoURL:    abs(a.Avatar),
		LogoURL:     abs(a.Logo),
		LogoDarkURL: abs(a.LogoDark),
		BannerURL:   abs(a.Banner),
		QRURL:       pub + "/qr.png?size=240&v=" + strconv.FormatInt(c.UpdatedAt.Unix(), 10),
		VCardURL:    pub + "/vcard.vcf",
	}
	if s.cfg.AppleWalletEnabled() {
		assets.AppleURL = pub + "/wallet.pkpass"
	}
	if s.cfg.GoogleWalletEnabled() {
		assets.GoogleURL = pub + "/wallet/google"
	}
	return signature.Render(d, assets, signature.Options{
		Layout:       q.Get("layout"),
		Show:         show,
		PhotoShape:   q.Get("photo_shape"),
		PhotoSize:    atoi("photo_size"),
		LogoWidth:    atoi("logo_width"),
		Font:         q.Get("font"),
		NameSize:     atoi("name_size"),
		TextSize:     atoi("text_size"),
		Color:        color,
		TextColor:    q.Get("text"),
		LinkColor:    q.Get("link"),
		DividerColor: q.Get("divider_color"),
		SocialStyle:  q.Get("social_style"),
		SocialSize:   atoi("social_size"),
		Divider:      q.Get("divider"),
		CardLabel:    trimLen(q.Get("card_label"), 60),
		CTAText:      trimLen(q.Get("cta_text"), 60),
		CTAURL:       trimLen(q.Get("cta_url"), 500),
		Banner:       boolQ(r, "banner", false),
		Disclaimer:   trimLen(disclaimer, 800),
		Spacing:      q.Get("spacing"),
		Background:   q.Get("background"),
	})
}

// handleCardSignature serves the signature as a standalone document. It is shown
// in a sandboxed iframe, so inline styles (required by mail clients) are allowed
// only on this response.
func (s *Server) handleCardSignature(w http.ResponseWriter, r *http.Request) {
	c, _, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	frag := s.signatureFor(r, c)
	if r.URL.Query().Get("format") == "fragment" {
		writeJSON(w, http.StatusOK, map[string]string{"html": frag})
		return
	}
	// No script can run (default-src 'none', no allow-scripts), so allow-same-origin
	// only lets the app measure the document to size the preview frame.
	w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self' https: http: data:; style-src 'unsafe-inline'; frame-ancestors 'self'; sandbox allow-same-origin allow-popups allow-popups-to-escape-sandbox")
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if r.URL.Query().Get("download") == "1" {
		w.Header().Set("Content-Disposition", `attachment; filename="signature.html"`)
	}
	_, _ = w.Write([]byte(signature.Document(frag, r.URL.Query().Get("dark") == "1")))
}

// --- virtual background ---

func (s *Server) handleVirtualBackground(w http.ResponseWriter, r *http.Request) {
	c, _, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	d := carddata.Parse(c.Data)
	opts := vbackground.Options{
		Style:    q.Get("style"),
		Color1:   c.Color1,
		Color2:   c.Color2,
		Name:     carddata.DisplayName(d),
		Job:      carddata.Str(d, "job"),
		Company:  carddata.Str(d, "company"),
		CardURL:  s.cardPublicURL(c) + "?src=vbg",
		WithQR:   boolQ(r, "qr", true),
		Position: q.Get("position"),
	}
	if q.Get("size") == "720" {
		opts.Width, opts.Height = 1280, 720
	}
	if boolQ(r, "logo", true) {
		brand := s.brandOf(r, c.OrganizationID)
		bg := map[string]string{"light": "#ffffff", "dark": "#0f172a"}[opts.Style]
		if bg == "" {
			bg = c.Color1
		}
		logoPath := s.logoFileOn(c, brand, bg)
		if logoPath != "" {
			if f, err := os.Open(logoPath); err == nil {
				if img, _, err := image.Decode(f); err == nil {
					opts.Logo = img
				}
				f.Close()
			}
		}
	}
	b, err := vbackground.GeneratePNG(opts)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "private, max-age=60")
	if q.Get("download") == "1" {
		w.Header().Set("Content-Disposition", `attachment; filename="fond-visio.png"`)
	}
	_, _ = w.Write(b)
}

// --- Wallet ---

func (s *Server) walletInput(c *models.ContactCard) (models.CardData, models.WalletPassStyle) {
	var legacy models.CardData
	d := carddata.Parse(c.Data)
	carddata.SyncFlat(d)
	b, _ := json.Marshal(d)
	_ = json.Unmarshal(b, &legacy)
	return legacy, models.ParseWalletPassStyle(c.Wallet, c.Color1, c.Color2)
}

func (s *Server) handlePublicApplePass(w http.ResponseWriter, r *http.Request, c *models.ContactCard) {
	if !s.cfg.AppleWalletEnabled() {
		s.handleNotFound(w, r)
		return
	}
	signer, err := apple.LoadSigner(s.cfg)
	if err != nil {
		s.log.Error("apple wallet signer", "err", err)
		http.Error(w, "Apple Wallet indisponible", http.StatusServiceUnavailable)
		return
	}
	data, style := s.walletInput(c)
	var logo []byte
	if c.AvatarPath != nil {
		logo, _ = vcard.LoadPhoto(*c.AvatarPath)
	}
	pass, err := signer.BuildPKPass(apple.BuildInput{Card: c, CardData: data, Style: style, WebCardURL: s.cardPublicURL(c), LogoPNG: logo})
	if err != nil {
		s.log.Error("apple wallet build", "card", c.PublicID, "err", err)
		http.Error(w, "Apple Wallet indisponible", http.StatusServiceUnavailable)
		return
	}
	s.track(r, c, "wallet.apple", nil)
	w.Header().Set("Content-Type", "application/vnd.apple.pkpass")
	w.Header().Set("Content-Disposition", `attachment; filename="webcard.pkpass"`)
	_, _ = w.Write(pass)
}

func (s *Server) handlePublicGoogleWallet(w http.ResponseWriter, r *http.Request, c *models.ContactCard) {
	if !s.cfg.GoogleWalletEnabled() {
		s.handleNotFound(w, r)
		return
	}
	data, style := s.walletInput(c)
	logoURL := ""
	if a := s.assetsOf(c, carddata.Parse(c.Data), nil); a.Avatar != "" {
		logoURL = s.cfg.PublicBaseURL + a.Avatar
	}
	u, err := googlewallet.SaveURL(s.cfg, googlewallet.ObjectInput{
		IssuerID: s.cfg.GoogleWalletIssuerID, Card: c, CardData: data, Style: style, WebCardURL: s.cardPublicURL(c), LogoURL: logoURL,
	})
	if err != nil {
		s.log.Error("google wallet", "card", c.PublicID, "err", err)
		http.Error(w, "Google Wallet indisponible", http.StatusServiceUnavailable)
		return
	}
	s.track(r, c, "wallet.google", nil)
	http.Redirect(w, r, u, http.StatusFound)
}

// --- saved virtual background design ---

var vbgTemplates = map[string]bool{"minimal": true, "gradient": true, "blur": true, "block": true, "geometric": true,
	"corporate": true, "mono": true, "watermark": true, "lowerthird": true, "qrcorner": true}

// legacyVbgTemplates maps retired style ids saved before the canvas redesign.
var legacyVbgTemplates = map[string]string{"dark": "mono", "light": "minimal", "brand": "block"}

// validVbgOptions checks the options drawn by the client renderer. Unknown keys
// are dropped, so the stored JSON stays small and predictable.
func validVbgOptions(in map[string]interface{}) (map[string]interface{}, error) {
	enums := map[string][]string{
		"template": nil, "tone": {"light", "dark"}, "side": {"left", "right"},
		"font":    {"inter", "poppins", "roboto", "source-serif", "playfair", "jetbrains"},
		"logoPos": {"tl", "tr", "bl", "br", "none"}, "preset": {"fhd", "hd", "uhd", "teams", "zoom", "meet"},
		"format": {"png", "jpg"},
	}
	if _, hasTpl := in["template"]; !hasTpl {
		if st, ok := in["style"].(string); ok && st != "" {
			in["template"] = st
		}
	}
	out := map[string]interface{}{}
	for k, v := range in {
		switch k {
		case "template":
			s, _ := v.(string)
			if m, ok := legacyVbgTemplates[s]; ok {
				s = m
			}
			if vbgTemplates[s] {
				out[k] = s
			} else {
				return nil, validationError("modèle de fond inconnu")
			}
		case "tone", "side", "font", "logoPos", "preset", "format":
			s, _ := v.(string)
			ok := false
			for _, e := range enums[k] {
				ok = ok || e == s
			}
			if !ok {
				return nil, validationError("option de fond invalide : " + k)
			}
			out[k] = s
		case "color1", "color2", "accent":
			s, _ := v.(string)
			if !carddata.ValidHexColor(s) {
				return nil, validationError("couleur de fond invalide")
			}
			out[k] = strings.ToLower(s)
		case "gradient", "showName", "showJob", "showCompany", "showContact", "qr", "mirror":
			b, ok := v.(bool)
			if !ok {
				return nil, validationError("option de fond invalide : " + k)
			}
			out[k] = b
		case "logoSize":
			n, ok := v.(float64)
			if !ok || n < 40 || n > 400 {
				return nil, validationError("taille de logo invalide")
			}
			out[k] = int(n)
		}
	}
	if _, ok := out["template"]; !ok {
		return nil, validationError("modèle de fond requis")
	}
	return out, nil
}

func (s *Server) handleSetVbgOptions(w http.ResponseWriter, r *http.Request) {
	c, acc, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	var in map[string]interface{}
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	if err := readJSON(r, &in); err != nil {
		badRequest(w, "requête invalide")
		return
	}
	opts, err := validVbgOptions(in)
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	raw, _ := json.Marshal(opts)
	if err := s.store.SetCardVbgOptions(r.Context(), c.ID, raw); err != nil {
		s.storeError(w, r, err)
		return
	}
	s.audit(r, "card.vbg_saved", "card", c.ID.String(), &c.OrganizationID, map[string]interface{}{"template": opts["template"]})
	updated, _ := s.store.GetCard(r.Context(), c.ID)
	writeJSON(w, http.StatusOK, s.viewCard(r, updated, acc))
}
