// Package httpapi exposes the WebCard HTTP surface: showcase site, user space
// API, admin API, public cards and the legacy static files.
package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/auth"
	"github.com/PAPAMICA/web-card/internal/config"
	cmw "github.com/PAPAMICA/web-card/internal/middleware"
	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/share"
	"github.com/PAPAMICA/web-card/internal/store"
)

type Server struct {
	cfg        config.Config
	store      *store.Store
	mailer     *auth.Mailer
	web        fs.FS
	legacy     fs.FS
	log        *slog.Logger
	webhookSem chan struct{}
	secure     bool
	index      *indexPage
}

func New(cfg config.Config, st *store.Store, web fs.FS) *Server {
	s := &Server{
		cfg:   cfg,
		store: st,
		mailer: &auth.Mailer{
			Host: cfg.SMTPHost, Port: cfg.SMTPPort, User: cfg.SMTPUser, Password: cfg.SMTPPass,
			From: cfg.SMTPFrom, FromName: cfg.SMTPFromName, TLS: cfg.SMTPTLS,
		},
		web:        web,
		log:        slog.New(slog.NewTextHandler(os.Stderr, nil)),
		webhookSem: make(chan struct{}, 32),
		secure:     strings.HasPrefix(cfg.PublicBaseURL, "https://"),
	}
	if fi, err := os.Stat(cfg.LegacyStaticRoot); err == nil && fi.IsDir() {
		s.legacy = os.DirFS(cfg.LegacyStaticRoot)
	}
	s.index = loadIndex(web)
	return s
}

func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(cmw.TrustedProxyRealIP(s.cfg.TrustedProxies))
	r.Use(middleware.Recoverer)
	r.Use(cmw.SecurityHeaders(s.secure))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok"))
	})
	r.Get("/robots.txt", s.handleRobots)
	r.Get("/sitemap.xml", s.handleSitemap)
	r.Get("/og.png", s.handleSiteOGImage)

	// Legacy static files kept at their historical URLs.
	r.Get("/proxy.pac", s.serveProxyPAC)
	r.Get("/sign.html", s.serveSignHTML)
	r.Get("/legacy-static/*", s.serveLegacyStatic)
	if s.cfg.ServeLegacyStatic {
		if fi, err := os.Stat(s.cfg.LegacyRoot); err == nil && fi.IsDir() {
			r.Get("/legacy/*", cmw.NoListFileServer("/legacy/", os.DirFS(s.cfg.LegacyRoot), "public, max-age=300"))
		}
	}

	// Authentication pages (server-rendered, the POST step defeats link prefetchers).
	r.Get("/auth/verify", s.handleMagicLinkLanding)
	r.With(cmw.SameOrigin(s.cfg.PublicHost())).Post("/auth/verify", s.handleMagicLinkConsume)
	r.Get("/invite", s.handleInviteLanding)
	r.With(cmw.SameOrigin(s.cfg.PublicHost())).Post("/invite", s.handleInviteConsume)
	r.Get("/auth/page.css", s.handleAuthCSS)

	// Front-end build output and brand assets.
	if s.web != nil {
		r.Get("/assets/*", cmw.NoListFileServer("/", s.web, "public, max-age=31536000, immutable"))
		r.Get("/classic/*", cmw.NoListFileServer("/", s.web, "public, max-age=86400"))
		r.Get("/fonts/*", cmw.NoListFileServer("/", s.web, "public, max-age=31536000, immutable"))
		r.Get("/site/*", cmw.NoListFileServer("/", s.web, "public, max-age=86400"))
		for _, f := range []string{"favicon.svg", "embed.css", "icons.svg", "apple-touch-icon.png", "manifest.webmanifest"} {
			name := f
			r.Get("/"+name, func(w http.ResponseWriter, req *http.Request) {
				if !cmw.ServeFSFile(w, req, s.web, name, "public, max-age=86400") {
					http.NotFound(w, req)
				}
			})
		}
	}
	r.Get("/brand/{orgID}/{file}", s.handleBrandAsset)
	r.Get("/sig-icons/{file}", s.handleSignatureIcon)

	r.Route("/api", func(api chi.Router) {
		api.Use(cmw.LimitBody(s.cfg.APIMaxBodyBytes))
		api.Use(cmw.SameOrigin(s.cfg.PublicHost()))
		api.Use(noStore)
		s.mountAPI(api)
		api.NotFound(func(w http.ResponseWriter, _ *http.Request) { notFound(w) })
	})

	// Showcase site, user space and admin space (single-page application).
	for _, p := range sitePaths {
		r.Get(p, s.handleSitePage)
		if p != "/" {
			r.Get("/en"+p, s.handleSitePage)
		}
	}
	r.Get("/en", s.handleSitePage)
	r.Get("/en/", s.handleSitePage)
	for _, p := range []string{"/login", "/en/login", "/app", "/app/*", "/admin", "/admin/*"} {
		r.Get(p, s.handleAppShell)
	}

	// Custom slugs.
	r.Get("/card/{slug}", s.withSlug(s.handlePublicCardPage))
	r.Get("/card/{slug}/", s.withSlug(s.handlePublicCardPage))
	r.Get("/card/{slug}/json_data.js", s.withSlug(s.handlePublicJSONData))
	r.Get("/card/{slug}/vcard.vcf", s.withSlug(s.handlePublicVCard))
	r.Get("/card/{slug}/embed", s.withSlug(s.handlePublicEmbed))
	r.Get("/card/{slug}/qr.png", s.withSlug(s.handlePublicQR))
	r.Get("/card/{slug}/qr.svg", s.withSlug(s.handlePublicQRSVG))
	r.Get("/card/{slug}/signature", s.withSlug(s.handlePublicSignaturePage))
	for _, name := range []string{"avatar.png", "logo.png", "logo-dark.png", "banner.png", "sig-photo.png", "sig-logo.png"} {
		file := name
		r.Get("/card/{slug}/"+file, s.withSlug(func(w http.ResponseWriter, r *http.Request, c *models.ContactCard) {
			s.handlePublicSigRaster(w, r, c)
		}))
	}

	// Public cards by public ID (UUID, the two legacy 37-char IDs, "template").
	// chi always prefers the static routes above, and withPublicID rejects
	// anything that is not a valid public ID.
	p := "/{publicID}"
	r.Get(p, s.withPublicID(s.handlePublicCardPage))
	r.Get(p+"/", s.withPublicID(s.handlePublicCardPage))
	r.Get(p+"/index.html", s.withPublicID(s.handlePublicCardPage))
	r.Get(p+"/vcard.vcf", s.withPublicID(s.handlePublicVCard))
	r.Get(p+"/json_data.js", s.withPublicID(s.handlePublicJSONData))
	r.Get(p+"/card.css", s.withPublicID(s.handlePublicCardCSS))
	r.Get(p+"/wallet.pkpass", s.withPublicID(s.handlePublicApplePass))
	r.Get(p+"/wallet/google", s.withPublicID(s.handlePublicGoogleWallet))
	r.Get(p+"/qr.png", s.withPublicID(s.handlePublicQR))
	r.Get(p+"/qr.svg", s.withPublicID(s.handlePublicQRSVG))
	r.Get(p+"/og.png", s.withPublicID(s.handlePublicOGImage))
	r.Get(p+"/embed", s.withPublicID(s.handlePublicEmbed))
	r.Get(p+"/signature", s.withPublicID(s.handlePublicSignaturePage))
	r.Get(p+"/assets/{file}", s.withPublicID(s.handlePublicAsset))
	for _, name := range []string{"avatar.png", "logo.png", "logo-dark.png", "banner.png", "sig-photo.png", "sig-logo.png"} {
		file := name
		r.Get(p+"/"+file, s.withPublicID(func(w http.ResponseWriter, r *http.Request, c *models.ContactCard) {
			s.handlePublicSigRaster(w, r, c)
		}))
	}
	r.Get(p+"/img/*", s.withPublicID(s.handleLegacyImage))

	r.NotFound(s.handleNotFound)
	return r
}

func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// --- JSON helpers ---

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// jsonError returns {"error": message, "code": code}; the front translates codes.
func jsonError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]string{"error": msg, "code": code})
}

func readJSON(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

// readJSONObject decodes JSON into v. An empty body (io.EOF) is treated as {}.
func readJSONObject(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	err := json.NewDecoder(r.Body).Decode(v)
	if err != nil && errors.Is(err, io.EOF) {
		return nil
	}
	return err
}

func (s *Server) internalError(w http.ResponseWriter, r *http.Request, err error) {
	s.log.Error("request failed", "path", r.URL.Path, "request_id", middleware.GetReqID(r.Context()), "err", err)
	jsonError(w, http.StatusInternalServerError, "internal", "erreur interne")
}

func badRequest(w http.ResponseWriter, msg string) {
	jsonError(w, http.StatusBadRequest, "invalid", msg)
}

func forbidden(w http.ResponseWriter) {
	jsonError(w, http.StatusForbidden, "forbidden", "accès refusé")
}

func notFound(w http.ResponseWriter) {
	jsonError(w, http.StatusNotFound, "not_found", "introuvable")
}

func (s *Server) storeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case store.IsNoRows(err):
		notFound(w)
	case errors.Is(err, store.ErrForbidden):
		forbidden(w)
	default:
		s.internalError(w, r, err)
	}
}

func uuidParam(r *http.Request, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, name))
	return id, err == nil
}

// --- mail ---

// sendMail delivers asynchronously and always logs the outcome.
func (s *Server) sendMail(msg auth.Message, kind string) {
	if !s.mailer.Configured() {
		s.log.Warn("SMTP non configuré, e-mail non envoyé", "kind", kind, "to", msg.To)
		return
	}
	go func() {
		if err := s.mailer.Send(msg); err != nil {
			s.log.Error("échec d'envoi SMTP", "kind", kind, "to", msg.To, "err", err)
			return
		}
		s.log.Info("e-mail envoyé", "kind", kind, "to", msg.To)
	}()
}

// --- audit ---

func (s *Server) audit(r *http.Request, action, targetType, targetID string, orgID *uuid.UUID, meta map[string]interface{}) {
	e := store.AuditEntry{Action: action, TargetType: targetType, TargetID: targetID, OrgID: orgID, Meta: meta, IP: cmw.ClientIP(r)}
	if u := userFromCtx(r.Context()); u != nil {
		e.ActorID = &u.ID
		e.ActorEmail = u.Email
	}
	if err := s.store.Audit(r.Context(), e); err != nil {
		s.log.Error("audit log", "action", action, "err", err)
	}
}

func (s *Server) rateLimit(r *http.Request, key string, max int, window time.Duration) bool {
	if max <= 0 {
		return true
	}
	ok, err := s.store.RateLimitInc(r.Context(), key, max, window)
	if err != nil {
		s.log.Error("rate limit", "key", key, "err", err)
		return false
	}
	return ok
}

func (s *Server) cardPublicURL(c *models.ContactCard) string {
	slug := ""
	if c.Slug != nil {
		slug = *c.Slug
	}
	return share.CardURL(s.cfg.PublicBaseURL, c.PublicPathID(), slug)
}

func (s *Server) cardEmbedURL(c *models.ContactCard) string {
	slug := ""
	if c.Slug != nil {
		slug = *c.Slug
	}
	return share.EmbedURL(s.cfg.PublicBaseURL, c.PublicPathID(), slug)
}

func (s *Server) cardVCardURL(c *models.ContactCard) string {
	slug := ""
	if c.Slug != nil {
		slug = *c.Slug
	}
	return share.VCardURL(s.cfg.PublicBaseURL, c.PublicPathID(), slug)
}

func (s *Server) cardPermanentURL(c *models.ContactCard) string {
	return share.PermanentURL(s.cfg.PublicBaseURL, c.PublicID)
}
