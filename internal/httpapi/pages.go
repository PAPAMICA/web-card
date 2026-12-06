package httpapi

import (
	"bytes"
	"encoding/xml"
	"html"
	"io/fs"
	"net/http"
	"strings"
	"sync"

	"github.com/PAPAMICA/web-card/internal/carddata"
	"github.com/PAPAMICA/web-card/internal/store"
	"github.com/PAPAMICA/web-card/internal/vbackground"
)

// sitePaths are the showcase pages; English versions live under /en.
var sitePaths = []string{"/", "/features", "/themes", "/faq", "/contact", "/request-access", "/legal/notice", "/legal/terms", "/legal/privacy"}

type seoText struct{ frTitle, frDesc, enTitle, enDesc string }

var siteSEO = map[string]seoText{
	"/": {"WebCard · Cartes de visite numériques par Genevois Informatique",
		"WebCard est la carte de visite numérique offerte par Genevois Informatique à ses clients : QR code, NFC, signatures e-mail, Wallet et équipes.",
		"WebCard · Digital business cards by Genevois Informatique",
		"WebCard is the digital business card offered by Genevois Informatique to its clients: QR codes, NFC, e-mail signatures, Wallet and teams."},
	"/features": {"Fonctionnalités · WebCard", "Éditeur en direct, QR codes personnalisés, signatures e-mail, Apple et Google Wallet, NFC, contacts et statistiques.",
		"Features · WebCard", "Live editor, custom QR codes, e-mail signatures, Apple and Google Wallet, NFC, leads and analytics."},
	"/themes": {"Thèmes · WebCard", "Découvrez les thèmes de cartes WebCard et personnalisez couleurs et typographies.",
		"Themes · WebCard", "Browse the WebCard themes and customise colours and fonts."},
	"/faq": {"Questions fréquentes · WebCard", "Tout savoir sur WebCard : accès, confidentialité, NFC, Wallet, équipes.",
		"FAQ · WebCard", "Everything about WebCard: access, privacy, NFC, Wallet, teams."},
	"/contact": {"Contact · WebCard", "Contactez l'équipe Genevois Informatique au sujet de WebCard.",
		"Contact · WebCard", "Get in touch with the Genevois Informatique team about WebCard."},
	"/request-access": {"Demander un accès · WebCard", "WebCard est offert aux clients de Genevois Informatique, sur invitation. Demandez votre accès.",
		"Request access · WebCard", "WebCard is offered to Genevois Informatique clients, by invitation. Request your access."},
	"/legal/notice":  {"Mentions légales · WebCard", "Mentions légales du service WebCard.", "Legal notice · WebCard", "Legal notice of the WebCard service."},
	"/legal/terms":   {"Conditions d'utilisation · WebCard", "Conditions générales d'utilisation du service WebCard.", "Terms of use · WebCard", "Terms of use of the WebCard service."},
	"/legal/privacy": {"Confidentialité · WebCard", "Politique de confidentialité et RGPD du service WebCard.", "Privacy policy · WebCard", "Privacy policy and GDPR information of the WebCard service."},
}

type indexPage struct {
	mu   sync.RWMutex
	html []byte
}

const fallbackIndex = `<!DOCTYPE html><html lang="fr"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>WebCard</title><!--webcard:head--></head><body><div id="root"></div></body></html>`

func loadIndex(web fs.FS) *indexPage {
	p := &indexPage{html: []byte(fallbackIndex)}
	if web != nil {
		if b, err := fs.ReadFile(web, "index.html"); err == nil {
			p.html = b
		}
	}
	return p
}

type pageMeta struct {
	Lang        string
	Title       string
	Description string
	Canonical   string
	Image       string
	Robots      string
	Type        string
	Alternates  map[string]string
}

func (m pageMeta) head() string {
	e := html.EscapeString
	var b strings.Builder
	if m.Description != "" {
		b.WriteString(`<meta name="description" content="` + e(m.Description) + `">`)
	}
	if m.Robots != "" {
		b.WriteString(`<meta name="robots" content="` + e(m.Robots) + `">`)
	}
	if m.Canonical != "" {
		b.WriteString(`<link rel="canonical" href="` + e(m.Canonical) + `">`)
	}
	for lang, href := range m.Alternates {
		b.WriteString(`<link rel="alternate" hreflang="` + e(lang) + `" href="` + e(href) + `">`)
	}
	t := m.Type
	if t == "" {
		t = "website"
	}
	b.WriteString(`<meta property="og:type" content="` + e(t) + `">`)
	b.WriteString(`<meta property="og:title" content="` + e(m.Title) + `">`)
	if m.Description != "" {
		b.WriteString(`<meta property="og:description" content="` + e(m.Description) + `">`)
	}
	if m.Canonical != "" {
		b.WriteString(`<meta property="og:url" content="` + e(m.Canonical) + `">`)
	}
	if m.Image != "" {
		b.WriteString(`<meta property="og:image" content="` + e(m.Image) + `"><meta property="og:image:width" content="1200"><meta property="og:image:height" content="630">`)
		b.WriteString(`<meta name="twitter:card" content="summary_large_image"><meta name="twitter:image" content="` + e(m.Image) + `">`)
	}
	b.WriteString(`<meta property="og:site_name" content="WebCard">`)
	if m.Lang == "en" {
		b.WriteString(`<meta property="og:locale" content="en_GB">`)
	} else {
		b.WriteString(`<meta property="og:locale" content="fr_FR">`)
	}
	return b.String()
}

func (s *Server) serveIndex(w http.ResponseWriter, r *http.Request, status int, m pageMeta) {
	s.index.mu.RLock()
	page := s.index.html
	s.index.mu.RUnlock()
	if m.Lang != "en" {
		m.Lang = "fr"
	}
	out := bytes.Replace(page, []byte("<!--webcard:head-->"), []byte(m.head()), 1)
	if m.Title != "" {
		out = replaceTitle(out, m.Title)
	}
	out = bytes.Replace(out, []byte(`<html lang="fr">`), []byte(`<html lang="`+m.Lang+`">`), 1)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(status)
	if r.Method != http.MethodHead {
		_, _ = w.Write(out)
	}
}

func replaceTitle(page []byte, title string) []byte {
	start := bytes.Index(page, []byte("<title>"))
	end := bytes.Index(page, []byte("</title>"))
	if start < 0 || end < start {
		return page
	}
	var b bytes.Buffer
	b.Write(page[:start])
	b.WriteString("<title>" + html.EscapeString(title) + "</title>")
	b.Write(page[end+len("</title>"):])
	return b.Bytes()
}

func (s *Server) handleSitePage(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimSuffix(r.URL.Path, "/")
	lang := "fr"
	if p == "/en" || strings.HasPrefix(p, "/en/") {
		lang = "en"
		p = strings.TrimPrefix(p, "/en")
	}
	if p == "" {
		p = "/"
	}
	seo, ok := siteSEO[p]
	if !ok {
		s.handleNotFound(w, r)
		return
	}
	base := s.cfg.PublicBaseURL
	frURL, enURL := base+p, base+"/en"+p
	if p == "/" {
		frURL, enURL = base+"/", base+"/en"
	}
	m := pageMeta{Lang: lang, Image: base + "/og.png", Robots: "index, follow",
		Alternates: map[string]string{"fr": frURL, "en": enURL, "x-default": frURL}}
	if lang == "en" {
		m.Title, m.Description, m.Canonical = seo.enTitle, seo.enDesc, enURL
	} else {
		m.Title, m.Description, m.Canonical = seo.frTitle, seo.frDesc, frURL
	}
	s.serveIndex(w, r, http.StatusOK, m)
}

func (s *Server) handleAppShell(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	s.serveIndex(w, r, http.StatusOK, pageMeta{Lang: langOf(r), Title: "WebCard", Robots: "noindex, nofollow"})
}

func (s *Server) handleNotFound(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		notFound(w)
		return
	}
	accept := r.Header.Get("Accept")
	if r.Method != http.MethodGet && r.Method != http.MethodHead || (accept != "" && !strings.Contains(accept, "text/html") && !strings.Contains(accept, "*/*")) {
		http.NotFound(w, r)
		return
	}
	// Asset-like paths get a plain 404 instead of the HTML application.
	if last := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]; strings.Contains(last, ".") && !strings.HasSuffix(last, ".html") {
		http.NotFound(w, r)
		return
	}
	s.serveIndex(w, r, http.StatusNotFound, pageMeta{Lang: langOf(r), Title: "Page introuvable · WebCard", Robots: "noindex"})
}

func (s *Server) handleRobots(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("User-agent: *\nDisallow: /app\nDisallow: /admin\nDisallow: /api/\nDisallow: /auth/\nDisallow: /invite\nAllow: /\n\nSitemap: " + s.cfg.PublicBaseURL + "/sitemap.xml\n"))
}

type sitemapURL struct {
	Loc        string `xml:"loc"`
	ChangeFreq string `xml:"changefreq,omitempty"`
	Priority   string `xml:"priority,omitempty"`
}

func (s *Server) handleSitemap(w http.ResponseWriter, r *http.Request) {
	base := s.cfg.PublicBaseURL
	var urls []sitemapURL
	for _, p := range sitePaths {
		fr, en := base+p, base+"/en"+p
		if p == "/" {
			en = base + "/en"
		}
		prio := "0.6"
		if p == "/" {
			prio = "1.0"
		}
		urls = append(urls, sitemapURL{Loc: fr, ChangeFreq: "monthly", Priority: prio}, sitemapURL{Loc: en, ChangeFreq: "monthly", Priority: prio})
	}
	if cards, err := s.store.AdminListCards(r.Context(), store.CardFilter{Status: "live"}); err == nil {
		for i := range cards {
			if v, _ := carddata.Parse(cards[i].Data)["seo_index"].(bool); v && cards[i].Live() {
				urls = append(urls, sitemapURL{Loc: s.cardPublicURL(&cards[i]), ChangeFreq: "weekly", Priority: "0.5"})
			}
		}
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	_, _ = w.Write([]byte(xml.Header))
	_ = xml.NewEncoder(w).Encode(struct {
		XMLName xml.Name     `xml:"urlset"`
		NS      string       `xml:"xmlns,attr"`
		URLs    []sitemapURL `xml:"url"`
	}{NS: "http://www.sitemaps.org/schemas/sitemap/0.9", URLs: urls})
}

var (
	ogOnce sync.Once
	ogPNG  []byte
)

func (s *Server) handleSiteOGImage(w http.ResponseWriter, r *http.Request) {
	ogOnce.Do(func() {
		ogPNG, _ = vbackground.OGImage("WebCard", "Cartes de visite numériques · Digital business cards", s.cfg.LegalCompany, "#1d4ed8", "#0f172a")
	})
	if ogPNG == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(ogPNG)
}
