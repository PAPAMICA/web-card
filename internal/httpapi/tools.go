package httpapi

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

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

// imageSize reads the natural size of an uploaded image (0×0 when unknown).
func imageSize(path string) (int, int) {
	if path == "" {
		return 0, 0
	}
	f, err := os.Open(path)
	if err != nil {
		return 0, 0
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return 0, 0
	}
	return cfg.Width, cfg.Height
}

// signatureOptions reads the editor configuration: a base64url JSON document in
// `cfg`, or the individual query parameters used before the redesign.
func signatureOptions(q url.Values) (signature.Options, error) {
	var o signature.Options
	if raw := q.Get("cfg"); raw != "" {
		if len(raw) > 16<<10 {
			return o, validationError("configuration de signature trop longue")
		}
		b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(raw, "="))
		if err != nil {
			return o, validationError("configuration de signature invalide")
		}
		if err := json.Unmarshal(b, &o); err != nil {
			return o, validationError("configuration de signature invalide")
		}
		return o, nil
	}
	atoi := func(k string) int { n, _ := strconv.Atoi(q.Get(k)); return n }
	o = signature.Options{
		Layout: q.Get("layout"), PhotoShape: q.Get("photo_shape"), PhotoSize: atoi("photo_size"), LogoWidth: atoi("logo_width"),
		Font: q.Get("font"), NameSize: atoi("name_size"), TextSize: atoi("text_size"), Accent: q.Get("color"), Text: q.Get("text"),
		DividerColor: q.Get("divider_color"), Divider: q.Get("divider"), Spacing: q.Get("spacing"), SocialSize: atoi("social_size"),
		CardLabel: q.Get("card_label"), CTAText: q.Get("cta_text"), CTAURL: q.Get("cta_url"), Banner: q.Get("banner") == "1" || q.Get("banner") == "true",
		Background: q.Get("background"),
		IconStyle:  map[string]string{"color": "filled", "mono": "filled", "outline": "outline", "text": "none"}[q.Get("social_style")],
		Show:       map[string]bool{},
	}
	if q.Has("disclaimer") {
		v := q.Get("disclaimer")
		o.Disclaimer = &v
	}
	legacy := map[string]string{"job": "job", "company": "company", "email": "emails", "website": "websites", "address": "address",
		"socials": "socials", "qr": "qr", "card": "card", "vcard": "vcard", "wallet": "wallet"}
	for k, v := range legacy {
		if q.Has(k) {
			o.Show[v] = q.Get(k) == "1" || q.Get(k) == "true"
		}
	}
	if q.Get("photo") == "0" {
		o.PhotoPos = "none"
	}
	if q.Get("logo") == "0" {
		o.LogoPos = "none"
	}
	if q.Get("phone") == "0" && q.Get("mobile") == "0" {
		o.Show["phones"] = false
	}
	return o, nil
}

func storedSignatureOpts(c *models.ContactCard) (signature.Options, error) {
	raw := c.SignatureOptions
	if len(raw) == 0 || string(raw) == "null" {
		return signature.Options{}, nil
	}
	return signature.NormalizeStored(raw)
}

func (s *Server) resolveSignatureOptions(r *http.Request, c *models.ContactCard) (signature.Options, error) {
	if r.URL.Query().Get("cfg") != "" {
		return signatureOptions(r.URL.Query())
	}
	if len(c.SignatureOptions) > 2 && string(c.SignatureOptions) != "{}" {
		o, err := storedSignatureOpts(c)
		if err != nil {
			return o, validationError("options de signature enregistrées invalides")
		}
		return o, nil
	}
	return signatureOptions(r.URL.Query())
}

func (s *Server) signatureFor(r *http.Request, c *models.ContactCard) (string, error) {
	o, err := s.resolveSignatureOptions(r, c)
	if err != nil {
		return "", err
	}
	brand := s.brandOf(r, c.OrganizationID)
	d := carddata.Normalize(carddata.Parse(c.Data), s.readOriginal(c))
	if o.Accent == "" {
		o.Accent = c.Color1
	}
	if o.Disclaimer == nil && brand != nil && brand.LegalFooter != "" {
		v := brand.LegalFooter
		o.Disclaimer = &v
	}
	// Priority: organisation lock_logo > card/signature logo > none > organisation.
	// A locked organisation logo can never be bypassed through logo_source.
	if brand != nil && brand.LockLogo && brand.LogoURL != "" {
		o.LogoSource = ""
	}
	assets := s.signatureAssets(c, d, brand)
	if o.LogoSource == "card" {
		assets = s.signatureAssetsCardLogo(c, assets)
	}
	switch r.URL.Query().Get("format") {
	case "mobile":
		o.ExportFormat = "mobile"
	}
	return signature.Render(d, assets, o), nil
}

func (s *Server) signatureAssetsCardLogo(c *models.ContactCard, in signature.Assets) signature.Assets {
	brand := (*models.OrgBrand)(nil)
	if c.LogoMode != models.LogoModeNone {
		// Re-resolve file paths as on the card without organisation brand URLs.
		d := carddata.Data{}
		out := s.signatureAssets(c, d, brand)
		in.Logo, in.LogoDark = out.Logo, out.LogoDark
	}
	return in
}

// handleCardSignature serves the signature as a standalone document. It is shown
// in a sandboxed iframe, so inline styles (required by mail clients) are allowed
// only on this response.
func (s *Server) handleCardSignature(w http.ResponseWriter, r *http.Request) {
	c, _, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	frag, err := s.signatureFor(r, c)
	if err != nil {
		badRequest(w, err.Error())
		return
	}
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

// handleSignatureIcon serves the PNG icons referenced by exported signatures.
// They are public, immutable and embeddable from any mail client.
func (s *Server) handleSignatureIcon(w http.ResponseWriter, r *http.Request) {
	style, name, hex, ok := signature.ParseIconFile(chi.URLParam(r, "file"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	b, err := signature.IconPNG(style, name, hex)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
	_, _ = w.Write(b)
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
		Dark:     q.Get("style") == "dark" || q.Get("tone") == "dark",
	}
	if q.Get("size") == "720" {
		opts.Width, opts.Height = 1280, 720
	}
	if boolQ(r, "logo", true) {
		brand := s.brandOf(r, c.OrganizationID)
		bg := c.Color1
		if vbackground.NormalizeStyle(opts.Style) == "studio" {
			bg = map[bool]string{true: "#181b21", false: "#f6f6f4"}[opts.Dark]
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
	if a := s.assetsOf(c, nil); a.Avatar != "" {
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

func (s *Server) handleSetSignatureOptions(w http.ResponseWriter, r *http.Request) {
	c, acc, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	var in signature.Options
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	if err := readJSON(r, &in); err != nil {
		badRequest(w, "requête invalide")
		return
	}
	raw, err := signature.MarshalStored(in)
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	if err := s.store.SetCardSignatureOptions(r.Context(), c.ID, raw); err != nil {
		s.storeError(w, r, err)
		return
	}
	s.audit(r, "card.signature_saved", "card", c.ID.String(), &c.OrganizationID, nil)
	updated, _ := s.store.GetCard(r.Context(), c.ID)
	writeJSON(w, http.StatusOK, s.viewCard(r, updated, acc))
}

// --- saved virtual background design ---

var vbgTemplates = map[string]bool{"studio": true, "brand": true, "panel": true, "nameplate": true, "horizon": true, "frame": true}

// legacyVbgTemplates maps retired template ids to the closest current design,
// so saved backgrounds keep working.
var legacyVbgTemplates = map[string]string{
	"minimal": "studio", "mono": "studio", "blur": "studio", "watermark": "studio", "light": "studio", "dark": "studio",
	"gradient": "brand", "brand": "panel", "block": "panel", "lowerthird": "nameplate", "corporate": "horizon",
	"geometric": "frame", "qrcorner": "frame",
}

// validVbgOptions checks the options drawn by the client renderer. Unknown keys
// are dropped, so the stored JSON stays small and predictable.
func validVbgOptions(in map[string]interface{}) (map[string]interface{}, error) {
	enums := map[string][]string{
		"template": nil, "tone": {"light", "dark"}, "side": {"left", "right"},
		"font":    {"inter", "poppins", "roboto", "source-serif", "playfair", "jetbrains"},
		"logoPos": {"tl", "tr", "bl", "br", "none"}, "preset": {"fhd", "hd", "uhd", "teams", "zoom", "meet"},
		"format": {"png", "jpg"}, "plate": {"photo", "logo", "none"}, "qrPos": {"text", "corner"},
	}
	if _, hasTpl := in["template"]; !hasTpl {
		if st, ok := in["style"].(string); ok && st != "" {
			in["template"] = st
		}
	}
	out := map[string]interface{}{}
	if s, _ := in["template"].(string); s == "dark" {
		if _, ok := in["tone"]; !ok {
			out["tone"] = "dark"
		}
	}
	if sc, ok := in["showContact"].(bool); ok {
		for _, k := range []string{"showPhone", "showEmail", "showWebsite"} {
			if _, set := in[k]; !set {
				out[k] = sc
			}
		}
	}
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
		case "tone", "side", "font", "logoPos", "preset", "format", "plate", "qrPos":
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
		case "gradient", "showName", "showJob", "showCompany", "showPhone", "showEmail", "showWebsite", "qr", "qrLabel", "mirror", "swap_photo_logo":
			b, ok := v.(bool)
			if !ok {
				return nil, validationError("option de fond invalide : " + k)
			}
			out[k] = b
		case "tagline":
			str, ok := v.(string)
			if !ok || utf8.RuneCountInString(str) > 60 {
				return nil, validationError("accroche trop longue")
			}
			out[k] = strings.TrimSpace(str)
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
