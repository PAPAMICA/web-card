package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/auth"
	"github.com/PAPAMICA/web-card/internal/config"
	cmw "github.com/PAPAMICA/web-card/internal/middleware"
	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/publicid"
	"github.com/PAPAMICA/web-card/internal/store"
	"github.com/PAPAMICA/web-card/internal/upload"
	"github.com/PAPAMICA/web-card/internal/vcard"
)

type Server struct {
	cfg       config.Config
	store     *store.Store
	mailer    auth.Mailer
	staticFS  fs.FS
	secureOK  bool
}

func New(cfg config.Config, st *store.Store, staticFS fs.FS) *Server {
	return &Server{
		cfg:      cfg,
		store:    st,
		mailer: auth.Mailer{
			Host: cfg.SMTPHost, Port: cfg.SMTPPort, User: cfg.SMTPUser,
			Password: cfg.SMTPPass, From: cfg.SMTPFrom, FromName: cfg.SMTPFromName,
		},
		staticFS: staticFS,
		secureOK: strings.HasPrefix(cfg.PublicBaseURL, "https://"),
	}
}

func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Recoverer, cmw.StrictCSP)
	if len(s.cfg.TrustedProxies) > 0 {
		r.Use(cmw.TrustedProxyRealIP(s.cfg.TrustedProxies))
	}

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Get("/proxy.pac", s.serveProxyPAC)
	r.Get("/sign.html", s.serveSignHTML)
	r.Handle("/legacy-static/*", http.StripPrefix("/legacy-static/", http.FileServer(http.Dir(s.cfg.LegacyStaticRoot))))

	r.Get("/auth/verify", s.handleMagicLinkLanding)
	r.Post("/auth/verify", s.handleMagicLinkConsume)
	r.Get("/invite", s.handleInviteAccept)

	r.Route("/api", func(api chi.Router) {
		api.Use(cmw.LimitBody(s.cfg.APIMaxBodyBytes))
		api.Post("/auth/magic-link", s.handleMagicLinkRequest)
		api.Post("/auth/logout", s.handleLogout)
		api.With(s.requireAuth).Get("/me", s.handleMe)

		api.With(s.requireAuth).Get("/orgs", s.handleListOrgs)
		api.With(s.requireAuth).Get("/orgs/{orgID}/cards", s.handleListCards)
		api.With(s.requireAuth).Get("/orgs/{orgID}/quota", s.handleOrgQuota)
		api.With(s.requireAuth).Post("/orgs/{orgID}/cards", s.handleCreateCard)
		api.With(s.requireAuth).Get("/cards/{cardID}", s.handleGetCard)
		api.With(s.requireAuth).Put("/cards/{cardID}", s.handleUpdateCard)
		api.With(s.requireAuth).Post("/cards/{cardID}/upload", s.handleUpload)

		api.With(s.requireAuth, s.requireSuperAdmin).Get("/admin/orgs", s.handleAdminOrgs)
		api.With(s.requireAuth, s.requireSuperAdmin).Post("/admin/orgs", s.handleAdminCreateOrg)
		api.With(s.requireAuth, s.requireSuperAdmin).Patch("/admin/orgs/{orgID}/plan", s.handleAdminSetPlan)
		api.With(s.requireAuth, s.requireSuperAdmin).Get("/admin/plans", s.handleAdminPlans)
		api.With(s.requireAuth, s.requireSuperAdmin).Get("/admin/users", s.handleAdminUsers)
		api.With(s.requireAuth, s.requireSuperAdmin).Post("/admin/invitations", s.handleAdminInvite)
		api.With(s.requireAuth, s.requireSuperAdmin).Get("/admin/cards", s.handleAdminCards)
		s.patchWalletHandlers(api)
	})

	// Legacy demo at /legacy/
	if s.cfg.ServeLegacyStatic {
		legacy := http.Dir(s.cfg.LegacyRoot)
		r.Handle("/legacy/*", http.StripPrefix("/legacy/", http.FileServer(legacy)))
	}

	pub := "/{publicID}"
	r.Get(pub+"/vcard.vcf", s.handlePublicVCard)
	r.Get(pub+"/card.css", s.handlePublicCardCSS)
	r.Get(pub+"/json_data.js", s.handlePublicJSONData)
	r.Get(pub+"/wallet.pkpass", s.handlePublicApplePass)
	r.Get(pub+"/wallet/google", s.handlePublicGoogleWallet)
	r.Get(pub+"/assets/*", s.handlePublicAssets)
	r.Get(pub, s.handlePublicCardRedirect)
	r.Get(pub+"/*", s.handlePublicCardRedirect)

	if s.staticFS != nil {
		fileServer := http.FileServer(http.FS(s.staticFS))
		r.Get("/*", func(w http.ResponseWriter, r *http.Request) {
			p := r.URL.Path
			if _, err := fs.Stat(s.staticFS, strings.TrimPrefix(p, "/")); err == nil {
				fileServer.ServeHTTP(w, r)
				return
			}
			if !isSPARoute(p) {
				http.NotFound(w, r)
				return
			}
			if f, err := s.staticFS.Open("index.html"); err == nil {
				defer f.Close()
				st, _ := f.Stat()
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				http.ServeContent(w, r, "index.html", st.ModTime(), f.(io.ReadSeeker))
				return
			}
			http.NotFound(w, r)
		})
	}

	return r
}

func (s *Server) handleMagicLinkRequest(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
	}
	if err := readJSON(r, &body); err != nil || body.Email == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "email requis"})
		return
	}
	body.Email = strings.ToLower(strings.TrimSpace(body.Email))
	if !s.rateLimitMagicLink(r, body.Email) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "trop de tentatives"})
		return
	}
	u, err := s.store.GetUserByEmail(r.Context(), body.Email)
	if err != nil {
		// don't reveal — still ok response
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	token, err := auth.RandomToken(32)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erreur interne"})
		return
	}
	exp := time.Now().Add(s.cfg.MagicLinkTTL)
	if err := s.store.CreateMagicLink(r.Context(), u.Email, auth.HashToken(token), exp); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erreur interne"})
		return
	}
	link := fmt.Sprintf("%s/auth/verify?token=%s", s.cfg.PublicBaseURL, token)
	bodyHTML := fmt.Sprintf(`<p>Bonjour,</p><p><a href="%s">Connectez-vous à WebCard</a> (lien valide 15 minutes, usage unique).</p>`, link)
	if s.mailer.Configured() {
		_ = s.mailer.Send(u.Email, "Connexion WebCard", bodyHTML)
	} else {
		fmt.Fprintf(os.Stderr, "MAGIC LINK pour %s: %s\n", u.Email, link)
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleInviteAccept(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Redirect(w, r, "/app/login?error=invite", http.StatusFound)
		return
	}
	u, err := s.currentUser(r)
	if err != nil {
		http.Redirect(w, r, "/app/login?next=/invite%3Ftoken%3D"+token, http.StatusFound)
		return
	}
	if err := s.store.AcceptInvitation(r.Context(), auth.HashToken(token), u.ID); err != nil {
		http.Redirect(w, r, "/app/login?error=invite", http.StatusFound)
		return
	}
	http.Redirect(w, r, "/app", http.StatusFound)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	s.clearSession(w, r)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r.Context())
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) handleListOrgs(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r.Context())
	orgs, err := s.store.ListUserOrganizations(r.Context(), u.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erreur"})
		return
	}
	writeJSON(w, http.StatusOK, orgs)
}

func (s *Server) handleListCards(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r.Context())
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "org invalide"})
		return
	}
	if _, ok, err := s.store.UserOrgRole(r.Context(), orgID, u.ID); err != nil || !ok {
		if !u.IsSuperAdmin {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "interdit"})
			return
		}
	}
	cards, err := s.store.ListOrgCards(r.Context(), orgID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erreur"})
		return
	}
	writeJSON(w, http.StatusOK, cards)
}

func (s *Server) handleCreateCard(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r.Context())
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "org invalide"})
		return
	}
	if role, ok, _ := s.store.UserOrgRole(r.Context(), orgID, u.ID); !u.IsSuperAdmin && (!ok || role == "") {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "interdit"})
		return
	}
	def := models.DefaultCardData()
	raw, _ := json.Marshal(def)
	quota, err := s.store.OrgQuota(r.Context(), orgID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "quota"})
		return
	}
	if !quota.CanCreate {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "quota de fiches atteint pour le plan " + quota.Plan.Name})
		return
	}
	card, err := s.store.CreateCard(r.Context(), orgID, uuid.New().String(), models.ThemeLegacy, "#0288d1", "#64b5f6", raw)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "création échouée"})
		return
	}
	writeJSON(w, http.StatusCreated, card)
}

func (s *Server) handleUpdateCard(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r.Context())
	cardID, err := uuid.Parse(chi.URLParam(r, "cardID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "fiche invalide"})
		return
	}
	card, err := s.store.GetCard(r.Context(), cardID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "introuvable"})
		return
	}
	if !s.canEditCard(r, u, card) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "interdit"})
		return
	}
	var raw map[string]json.RawMessage
	if err := readJSON(r, &raw); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "json invalide"})
		return
	}
	var body struct {
		Theme     models.CardTheme `json:"theme"`
		ColorMode string           `json:"color_mode"`
		Color1    string           `json:"color1"`
		Color2    string           `json:"color2"`
		Data      json.RawMessage  `json:"data"`
		Wallet    json.RawMessage  `json:"wallet"`
		Slug      *string          `json:"slug"`
	}
	b, _ := json.Marshal(raw)
	_ = json.Unmarshal(b, &body)
	if body.Theme == "" {
		body.Theme = card.Theme
	}
	if !models.ValidCardTheme(body.Theme) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "thème invalide"})
		return
	}
	if body.ColorMode == "" {
		body.ColorMode = card.ColorMode
	}
	if body.Color1 == "" {
		body.Color1 = card.Color1
	}
	if body.Color2 == "" {
		body.Color2 = card.Color2
	}
	if len(body.Data) == 0 {
		body.Data = card.Data
	}
	if len(body.Wallet) == 0 {
		body.Wallet = card.Wallet
	}
	if _, ok := raw["slug"]; !ok {
		body.Slug = card.Slug
	}
	if body.Slug != nil && *body.Slug != "" {
		if err := store.ValidateSlug(*body.Slug); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
	}
	if err := s.store.UpdateCard(r.Context(), cardID, body.Theme, body.ColorMode, body.Color1, body.Color2, body.Data, body.Wallet, body.Slug); err != nil {
		if errors.Is(err, store.ErrSlugDuplicate) {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "slug déjà utilisé"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "mise à jour échouée"})
		return
	}
	updated, _ := s.store.GetCard(r.Context(), cardID)
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r.Context())
	cardID, err := uuid.Parse(chi.URLParam(r, "cardID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "fiche invalide"})
		return
	}
	card, err := s.store.GetCard(r.Context(), cardID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "introuvable"})
		return
	}
	if !s.canEditCard(r, u, card) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "interdit"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, upload.MaxBytes+4096)
	if err := r.ParseMultipartForm(upload.MaxBytes + 4096); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "multipart invalide"})
		return
	}
	kind := r.FormValue("kind")
	if kind != "avatar" && kind != "welcome" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "kind avatar|welcome"})
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "fichier requis"})
		return
	}
	defer file.Close()
	dir := filepath.Join(s.cfg.UploadDir, "cards", card.PublicID)
	dest, err := upload.SaveSafeImage(file, dir, kind, 1200)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	var av, wel *string
	if kind == "avatar" {
		av = &dest
	} else {
		wel = &dest
	}
	_ = s.store.SetCardAssetPaths(r.Context(), cardID, av, wel)
	writeJSON(w, http.StatusOK, map[string]string{"url": upload.PublicURL(card.PublicID, filepath.Base(dest))})
}

func (s *Server) canEditCard(r *http.Request, u *models.User, card *models.ContactCard) bool {
	if u.IsSuperAdmin {
		return true
	}
	role, ok, err := s.store.UserOrgRole(r.Context(), card.OrganizationID, u.ID)
	return err == nil && ok && (role == models.RoleOwner || role == models.RoleEditor)
}

func (s *Server) handleAdminOrgs(w http.ResponseWriter, r *http.Request) {
	orgs, err := s.store.ListOrganizations(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erreur"})
		return
	}
	writeJSON(w, http.StatusOK, orgs)
}

func (s *Server) handleAdminCreateOrg(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name  string `json:"name"`
		Email string `json:"owner_email"`
	}
	if err := readJSON(r, &body); err != nil || body.Name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "nom requis"})
		return
	}
	org, err := s.store.CreateOrganization(r.Context(), body.Name)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "création échouée"})
		return
	}
	if body.Email != "" {
		owner, err := s.store.GetUserByEmail(r.Context(), body.Email)
		if err != nil {
			owner, err = s.store.CreateUser(r.Context(), body.Email, body.Email)
		}
		if err == nil {
			_ = s.store.AddOrgMember(r.Context(), org.ID, owner.ID, models.RoleOwner)
		}
	}
	writeJSON(w, http.StatusCreated, org)
}

func (s *Server) handleAdminUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.store.ListUsers(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erreur"})
		return
	}
	writeJSON(w, http.StatusOK, users)
}

func (s *Server) handleAdminInvite(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r.Context())
	var body struct {
		OrgID string          `json:"organization_id"`
		Email string          `json:"email"`
		Role  models.OrgRole  `json:"role"`
	}
	if err := readJSON(r, &body); err != nil || body.Email == "" || body.OrgID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "champs requis"})
		return
	}
	orgID, err := uuid.Parse(body.OrgID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "org invalide"})
		return
	}
	if body.Role == "" {
		body.Role = models.RoleEditor
	}
	if !store.ValidOrgRole(body.Role) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "rôle invalide"})
		return
	}
	if _, err := s.store.GetUserByEmail(r.Context(), body.Email); err != nil {
		if _, err2 := s.store.CreateUser(r.Context(), body.Email, body.Email); err2 != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "création utilisateur"})
			return
		}
	}
	token, _ := auth.RandomToken(24)
	exp := time.Now().Add(7 * 24 * time.Hour)
	if err := s.store.CreateInvitation(r.Context(), orgID, body.Email, body.Role, auth.HashToken(token), exp, u.ID); err != nil {
		if errors.Is(err, store.ErrInvitationRoleInvalid) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "rôle invalide"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "invitation échouée"})
		return
	}
	link := fmt.Sprintf("%s/invite?token=%s", s.cfg.PublicBaseURL, token)
	if s.mailer.Configured() {
		_ = s.mailer.Send(body.Email, "Invitation WebCard", fmt.Sprintf(`<p>Vous êtes invité : <a href="%s">Accepter</a></p>`, link))
	} else {
		fmt.Fprintf(os.Stderr, "INVITATION %s: %s\n", body.Email, link)
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleAdminCards(w http.ResponseWriter, r *http.Request) {
	cards, err := s.store.ListAllCards(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erreur"})
		return
	}
	writeJSON(w, http.StatusOK, cards)
}

func (s *Server) resolvePublicCard(r *http.Request) (*models.ContactCard, bool) {
	idStr := chi.URLParam(r, "publicID")
	if idStr == "" || !publicid.Valid(idStr) {
		return nil, false
	}
	c, err := s.store.GetCardByPublicID(r.Context(), idStr)
	if err == nil {
		return c, true
	}
	c, err = s.store.GetCardBySlug(r.Context(), idStr)
	if err == nil {
		return c, true
	}
	return nil, false
}

func (s *Server) handlePublicVCard(w http.ResponseWriter, r *http.Request) {
	card, ok := s.resolvePublicCard(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	_ = s.store.IncCardDownload(r.Context(), card.PublicID)
	if card.VcardPristine && card.OriginalVcard != nil && *card.OriginalVcard != "" {
		if b, err := os.ReadFile(*card.OriginalVcard); err == nil {
			w.Header().Set("Content-Type", "text/vcard; charset=utf-8")
			w.Header().Set("Content-Disposition", `attachment; filename="vcard.vcf"`)
			w.Header().Set("X-Content-Type-Options", "nosniff")
			_, _ = w.Write(b)
			return
		}
	}
	var photo []byte
	if card.AvatarPath != nil {
		photo, _ = vcard.LoadPhoto(*card.AvatarPath)
	}
	body := vcard.BuildV3(card, photo)
	w.Header().Set("Content-Type", "text/vcard; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="vcard.vcf"`)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write([]byte(body))
}

func (s *Server) handlePublicJSONData(w http.ResponseWriter, r *http.Request) {
	card, ok := s.resolvePublicCard(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	var data map[string]interface{}
	_ = json.Unmarshal(card.Data, &data)
	data["color1"] = card.Color1
	data["color2"] = card.Color2
	data["theme"] = card.Theme
	data["color_mode"] = card.ColorMode
	data["url"] = fmt.Sprintf("%s/%s/", s.cfg.PublicBaseURL, card.PublicID)
	enrichPublicAssets(card, data)
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	_, _ = fmt.Fprintf(w, "json_data = %s;", mustJSON(data))
}

func (s *Server) handlePublicAssets(w http.ResponseWriter, r *http.Request) {
	card, ok := s.resolvePublicCard(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	suffix := strings.TrimPrefix(r.URL.Path, "/"+card.PublicID+"/assets/")
	suffix = filepath.Clean(suffix)
	if suffix == ".." || strings.HasPrefix(suffix, ".."+string(filepath.Separator)) {
		http.NotFound(w, r)
		return
	}
	path := filepath.Join(s.cfg.UploadDir, "cards", card.PublicID, suffix)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", "attachment")
	http.ServeFile(w, r, path)
}

func (s *Server) handlePublicCardRedirect(w http.ResponseWriter, r *http.Request) {
	card, ok := s.resolvePublicCard(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	_ = s.store.IncCardView(r.Context(), card.PublicID)
	s.serveIndexHTML(w, r)
}

func (s *Server) serveIndexHTML(w http.ResponseWriter, r *http.Request) {
	if s.staticFS == nil {
		http.NotFound(w, r)
		return
	}
	f, err := s.staticFS.Open("index.html")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, _ := f.Stat()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.ServeContent(w, r, "index.html", st.ModTime(), f.(io.ReadSeeker))
}

func mustJSON(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func enrichPublicAssets(card *models.ContactCard, data map[string]interface{}) {
	var d models.CardData
	b, _ := json.Marshal(data)
	_ = json.Unmarshal(b, &d)
	if avatar := ResolvePublicAssetURL(card, d.Avatar, "avatar"); avatar != "" {
		data["avatar"] = avatar
	}
	if welcome := ResolvePublicAssetURL(card, d.WelcomeScreen, "welcome"); welcome != "" {
		data["welcome_screen"] = welcome
	}
}

func (s *Server) handleOrgQuota(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r.Context())
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "org invalide"})
		return
	}
	if _, ok, _ := s.store.UserOrgRole(r.Context(), orgID, u.ID); !u.IsSuperAdmin && !ok {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "interdit"})
		return
	}
	q, err := s.store.OrgQuota(r.Context(), orgID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erreur"})
		return
	}
	writeJSON(w, http.StatusOK, q)
}

func (s *Server) handleGetCard(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r.Context())
	cardID, err := uuid.Parse(chi.URLParam(r, "cardID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "fiche invalide"})
		return
	}
	card, err := s.store.GetCard(r.Context(), cardID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "introuvable"})
		return
	}
	if !s.canEditCard(r, u, card) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "interdit"})
		return
	}
	writeJSON(w, http.StatusOK, card)
}

func (s *Server) handleAdminPlans(w http.ResponseWriter, r *http.Request) {
	plans, err := s.store.ListPlans(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erreur"})
		return
	}
	writeJSON(w, http.StatusOK, plans)
}

func (s *Server) handleAdminSetPlan(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "org invalide"})
		return
	}
	var body struct {
		PlanID string `json:"plan_id"`
	}
	if err := readJSON(r, &body); err != nil || body.PlanID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "plan_id requis"})
		return
	}
	if err := s.store.SetOrgPlan(r.Context(), orgID, body.PlanID); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	q, _ := s.store.OrgQuota(r.Context(), orgID)
	writeJSON(w, http.StatusOK, q)
}
