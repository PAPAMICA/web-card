package httpapi

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/mail"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/crypto"
	cmw "github.com/PAPAMICA/web-card/internal/middleware"
	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/publicid"
	"github.com/PAPAMICA/web-card/internal/share"
	"github.com/PAPAMICA/web-card/internal/vbackground"
	"github.com/PAPAMICA/web-card/internal/webhook"
)

const (
	leadConsentVersion = "2025-12-06-v1"
	leadConsentText    = "J'accepte que mes coordonnées soient transmises au titulaire de la carte (version " + leadConsentVersion + ")."
	maxCSVImportRows     = 200
	maxLeadPayloadKeys   = 20
	maxLeadValueBytes    = 2 << 10
	maxLeadTotalBytes    = 16 << 10
)

func (s *Server) patchPhase2Handlers(api chi.Router, r chi.Router) {
	api.With(s.requireAuth).Get("/cards/{cardID}/share", s.handleCardShare)
	api.With(s.requireAuth).Get("/cards/{cardID}/analytics", s.handleCardAnalytics)
	api.With(s.requireAuth).Get("/cards/{cardID}/virtual-background.png", s.handleVirtualBackground)

	api.With(s.requireAuth).Get("/orgs/{orgID}/analytics", s.handleOrgAnalytics)
	api.With(s.requireAuth).Get("/orgs/{orgID}/contacts", s.handleOrgContacts)
	api.With(s.requireAuth).Patch("/orgs/{orgID}/contacts/{contactID}", s.handleUpdateOrgContact)
	api.With(s.requireAuth).Get("/orgs/{orgID}/contacts/export.csv", s.handleExportContactsCSV)
	api.With(s.requireAuth).Get("/orgs/{orgID}/directory", s.handleDirectory)
	api.With(s.requireAuth).Get("/orgs/{orgID}/brand", s.handleGetOrgBrand)
	api.With(s.requireAuth).Put("/orgs/{orgID}/brand", s.handleSetOrgBrand)
	api.With(s.requireAuth).Get("/orgs/{orgID}/webhook", s.handleGetOrgWebhook)
	api.With(s.requireAuth).Put("/orgs/{orgID}/webhook", s.handleSetOrgWebhook)
	api.With(s.requireAuth).Post("/orgs/{orgID}/cards/import", s.handleBulkImportCSV)
	api.With(s.requireAuth).Get("/orgs/{orgID}/banners", s.handleListBanners)
	api.With(s.requireAuth).Post("/orgs/{orgID}/banners", s.handleCreateBanner)

	api.Post("/public/cards/{publicID}/leads", s.handlePublicLead)
}

func (s *Server) cardPublicURL(card *models.ContactCard) string {
	base := strings.TrimRight(s.cfg.PublicBaseURL, "/")
	if card.Slug != nil && *card.Slug != "" {
		return base + "/card/" + *card.Slug
	}
	return base + "/" + card.PublicID + "/"
}

func (s *Server) trackEvent(r *http.Request, card *models.ContactCard, eventType string, meta map[string]interface{}) {
	if meta == nil {
		meta = map[string]interface{}{}
	}
	cid := card.ID
	_ = s.store.TrackEvent(r.Context(), card.OrganizationID, &cid, eventType, meta)
}

func (s *Server) orgAccess(r *http.Request, orgID uuid.UUID) (*models.User, models.OrgRole, bool) {
	u := userFromCtx(r.Context())
	if u.IsSuperAdmin {
		return u, models.RoleOwner, true
	}
	role, ok, err := s.store.UserOrgRole(r.Context(), orgID, u.ID)
	if err != nil || !ok {
		return u, "", false
	}
	return u, role, true
}

func (s *Server) handleCardShare(w http.ResponseWriter, r *http.Request) {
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
	slug := ""
	if card.Slug != nil {
		slug = *card.Slug
	}
	links := share.Build(s.cfg.PublicBaseURL, card.PublicID, slug)
	widget := fmt.Sprintf(`<iframe src="%s/embed" title="WebCard" width="400" height="640" frameborder="0" loading="lazy"></iframe>`,
		strings.TrimSuffix(links.Web, "/"))
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"links": links, "widget_iframe": widget,
		"public_id": card.PublicID, "slug": slug,
	})
}

func (s *Server) handleCardAnalytics(w http.ResponseWriter, r *http.Request) {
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
	since := time.Now().Add(-30 * 24 * time.Hour)
	if d := r.URL.Query().Get("days"); d != "" {
		if n, err := strconv.Atoi(d); err == nil && n > 0 {
			since = time.Now().Add(-time.Duration(n) * 24 * time.Hour)
		}
	}
	sum, err := s.store.CardAnalytics(r.Context(), cardID, since)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "analytics"})
		return
	}
	writeJSON(w, http.StatusOK, sum)
}

func (s *Server) handleOrgAnalytics(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "org invalide"})
		return
	}
	if _, _, ok := s.orgAccess(r, orgID); !ok {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "interdit"})
		return
	}
	since := time.Now().Add(-30 * 24 * time.Hour)
	sum, err := s.store.OrgAnalytics(r.Context(), orgID, since)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "analytics"})
		return
	}
	writeJSON(w, http.StatusOK, sum)
}

func (s *Server) handlePublicLead(w http.ResponseWriter, r *http.Request) {
	publicID := chi.URLParam(r, "publicID")
	if !publicid.Valid(publicID) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "fiche invalide"})
		return
	}
	card, err := s.store.GetCardByPublicID(r.Context(), publicID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "introuvable"})
		return
	}
	ip := cmw.ClientIP(r)
	ok, _ := s.store.RateLimitInc(r.Context(), "lead:"+card.ID.String()+":"+ip, 10, time.Hour)
	if !ok {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "trop de soumissions"})
		return
	}
	var body struct {
		Payload       map[string]interface{} `json:"payload"`
		ConsentText   string                 `json:"consent_text"`
		ConsentAccept bool                   `json:"consent_accept"`
		WebsiteURL    string                 `json:"website_url"`
	}
	if err := readJSON(r, &body); err != nil || body.Payload == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "json invalide"})
		return
	}
	if body.WebsiteURL != "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "rejeté"})
		return
	}
	if len(body.Payload) > maxLeadPayloadKeys {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "payload trop volumineux"})
		return
	}
	if err := validateLeadPayload(body.Payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if !body.ConsentAccept || body.ConsentText != leadConsentText {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "consentement requis"})
		return
	}
	id, err := s.store.CreateLead(r.Context(), card.OrganizationID, card.ID, body.Payload, body.ConsentText)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "enregistrement échoué"})
		return
	}
	s.trackEvent(r, card, "lead.created", map[string]interface{}{"lead_id": id.String()})
	if hookURL, encSecret, err := s.store.GetOrgWebhook(r.Context(), card.OrganizationID); err == nil && hookURL != "" {
		secret, _ := crypto.Decrypt(encSecret, s.cfg.SessionSecret)
		select {
		case s.webhookSem <- struct{}{}:
			go func() {
				defer func() { <-s.webhookSem }()
				_ = webhook.Post(hookURL, secret, "lead.created", map[string]interface{}{
					"lead_id": id.String(), "card_id": card.ID.String(), "payload": body.Payload,
				})
			}()
		default:
		}
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id.String()})
}

func (s *Server) handleOrgContacts(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "org invalide"})
		return
	}
	if _, _, ok := s.orgAccess(r, orgID); !ok {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "interdit"})
		return
	}
	list, err := s.store.ListOrgContacts(r.Context(), orgID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "contacts"})
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleUpdateOrgContact(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "org invalide"})
		return
	}
	if _, _, ok := s.orgAccess(r, orgID); !ok {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "interdit"})
		return
	}
	contactID, err := uuid.Parse(chi.URLParam(r, "contactID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "contact invalide"})
		return
	}
	var body struct {
		Notes string   `json:"notes"`
		Tags  []string `json:"tags"`
	}
	if err := readJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "json invalide"})
		return
	}
	if err := s.store.UpdateOrgContact(r.Context(), orgID, contactID, body.Notes, body.Tags); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "introuvable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleExportContactsCSV(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "org invalide"})
		return
	}
	if _, _, ok := s.orgAccess(r, orgID); !ok {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "interdit"})
		return
	}
	list, err := s.store.ListOrgContacts(r.Context(), orgID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "export"})
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="contacts.csv"`)
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"id", "firstname", "lastname", "email", "phone", "notes", "tags"})
	for _, row := range list {
		data, _ := row["data"].(map[string]interface{})
		get := func(k string) string {
			if data == nil {
				return ""
			}
			if v, ok := data[k]; ok {
				return fmt.Sprint(v)
			}
			return ""
		}
		tags, _ := row["tags"].([]string)
		_ = cw.Write([]string{
			csvSafe(fmt.Sprint(row["id"])), csvSafe(get("firstname")), csvSafe(get("lastname")),
			csvSafe(get("email")), csvSafe(get("phone")), csvSafe(fmt.Sprint(row["notes"])),
			csvSafe(strings.Join(tags, "|")),
		})
	}
	cw.Flush()
}

func (s *Server) handleDirectory(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "org invalide"})
		return
	}
	if _, _, ok := s.orgAccess(r, orgID); !ok {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "interdit"})
		return
	}
	cards, err := s.store.DirectorySearch(r.Context(), orgID, r.URL.Query().Get("q"), 50)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "recherche"})
		return
	}
	writeJSON(w, http.StatusOK, cards)
}

func (s *Server) handleGetOrgBrand(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "org invalide"})
		return
	}
	if _, _, ok := s.orgAccess(r, orgID); !ok {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "interdit"})
		return
	}
	b, err := s.store.GetOrgBrand(r.Context(), orgID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "marque"})
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) handleSetOrgBrand(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "org invalide"})
		return
	}
	_, role, ok := s.orgAccess(r, orgID)
	if !ok || (role != models.RoleOwner && role != models.RoleEditor) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "interdit"})
		return
	}
	var b models.OrgBrand
	if err := readJSON(r, &b); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "json invalide"})
		return
	}
	if b.LogoURL != "" {
		if err := validateHTTPSURL(b.LogoURL); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
	}
	if err := s.store.SetOrgBrand(r.Context(), orgID, b); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "marque"})
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) handleGetOrgWebhook(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "org invalide"})
		return
	}
	_, role, ok := s.orgAccess(r, orgID)
	if !ok || role != models.RoleOwner {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "interdit"})
		return
	}
	url, encSecret, err := s.store.GetOrgWebhook(r.Context(), orgID)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]string{"url": "", "secret": ""})
		return
	}
	configured := encSecret != ""
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"url":               url,
		"secret_configured": configured,
		"secret":            "",
	})
}

func (s *Server) handleSetOrgWebhook(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "org invalide"})
		return
	}
	_, role, ok := s.orgAccess(r, orgID)
	if !ok || role != models.RoleOwner {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "interdit"})
		return
	}
	var body struct {
		URL    string `json:"url"`
		Secret string `json:"secret"`
	}
	if err := readJSON(r, &body); err != nil || body.URL == "" || body.Secret == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "url et secret requis"})
		return
	}
	if _, err := webhook.ValidateWebhookURL(body.URL); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "URL webhook invalide"})
		return
	}
	encSecret, err := crypto.Encrypt(body.Secret, s.cfg.SessionSecret)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "chiffrement"})
		return
	}
	if err := s.store.UpsertOrgWebhook(r.Context(), orgID, body.URL, encSecret); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "webhook"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleBulkImportCSV(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "org invalide"})
		return
	}
	_, role, ok := s.orgAccess(r, orgID)
	if !ok || (role != models.RoleOwner && role != models.RoleEditor) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "interdit"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8<<20)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "multipart"})
		return
	}
	quota, err := s.store.OrgQuota(r.Context(), orgID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "quota"})
		return
	}
	f, _, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "fichier requis"})
		return
	}
	defer f.Close()
	cr := csv.NewReader(f)
	cr.FieldsPerRecord = -1
	header, err := cr.Read()
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "csv vide"})
		return
	}
	idx := map[string]int{}
	for i, h := range header {
		idx[strings.ToLower(strings.TrimSpace(h))] = i
	}
	col := func(row []string, name string) string {
		i, ok := idx[name]
		if !ok || i >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[i])
	}
	var rows []map[string]string
	for {
		row, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			break
		}
		rows = append(rows, map[string]string{
			"firstname": col(row, "firstname"), "lastname": col(row, "lastname"),
			"email": col(row, "email"), "job": col(row, "job"), "company": col(row, "company"),
			"phone": col(row, "phone"),
		})
	}
	if len(rows) > maxCSVImportRows {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("maximum %d lignes", maxCSVImportRows)})
		return
	}
	if int(quota.CardCount)+len(rows) > quota.Plan.MaxCards {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "quota de fiches dépassé"})
		return
	}
	n, err := s.store.BulkCreateCards(r.Context(), orgID, rows)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "import partiel", "created": n})
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"created": n})
}

func (s *Server) handleListBanners(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "org invalide"})
		return
	}
	if _, _, ok := s.orgAccess(r, orgID); !ok {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "interdit"})
		return
	}
	list, err := s.store.ListBannerCampaigns(r.Context(), orgID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "bannières"})
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleCreateBanner(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "org invalide"})
		return
	}
	_, role, ok := s.orgAccess(r, orgID)
	if !ok || (role != models.RoleOwner && role != models.RoleEditor) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "interdit"})
		return
	}
	var body struct {
		Name       string     `json:"name"`
		LinkURL    string     `json:"link_url"`
		StartsAt   *time.Time `json:"starts_at"`
		EndsAt     *time.Time `json:"ends_at"`
		ImagePath  string     `json:"image_path"`
	}
	if err := readJSON(r, &body); err != nil || body.Name == "" || body.LinkURL == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "champs requis"})
		return
	}
	if err := validateHTTPSURL(body.LinkURL); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if body.ImagePath != "" {
		if err := validateBannerImagePath(body.ImagePath); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
	}
	id, err := s.store.CreateBannerCampaign(r.Context(), orgID, body.Name, body.LinkURL, body.ImagePath, body.StartsAt, body.EndsAt)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "création"})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id.String()})
}

func (s *Server) handleVirtualBackground(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r.Context())
	cardID, err := uuid.Parse(chi.URLParam(r, "cardID"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	card, err := s.store.GetCard(r.Context(), cardID)
	if err != nil || !s.canEditCard(r, u, card) {
		http.NotFound(w, r)
		return
	}
	theme := r.URL.Query().Get("theme")
	if theme == "" {
		theme = "brand"
	}
	withQR := r.URL.Query().Get("qr") != "0"
	var data models.CardData
	_ = json.Unmarshal(card.Data, &data)
	png, err := vbackground.GeneratePNG(vbackground.Options{
		Theme: theme, CardURL: s.cardPublicURL(card),
		Name: data.Firstname + " " + data.Lastname, Job: data.Job,
		WithQR: withQR, Color1: card.Color1,
	})
	if err != nil {
		http.Error(w, "génération", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	_, _ = w.Write(png)
}

func (s *Server) handlePublicJSONBySlug(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	card, err := s.store.GetCardBySlug(r.Context(), slug)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	s.writePublicJSON(w, r, card)
}

func (s *Server) writePublicJSON(w http.ResponseWriter, r *http.Request, card *models.ContactCard) {
	_ = s.store.IncCardView(r.Context(), card.PublicID)
	s.trackEvent(r, card, "card.view", nil)
	var data map[string]interface{}
	_ = json.Unmarshal(card.Data, &data)
	data["color1"] = card.Color1
	data["color2"] = card.Color2
	data["theme"] = card.Theme
	data["color_mode"] = card.ColorMode
	data["url"] = s.cardPublicURL(card)
	data["public_id"] = card.PublicID
	data["font_family"] = card.FontFamily
	if card.VideoURL != nil {
		data["video_url"] = *card.VideoURL
	}
	if brand, err := s.store.GetOrgBrand(r.Context(), card.OrganizationID); err == nil {
		data["org_brand"] = brand
	}
	if banner, err := s.store.ActiveBanner(r.Context(), card.OrganizationID); err == nil && banner != nil {
		data["signature_banner"] = banner
	}
	enrichPublicAssets(card, data)
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	_, _ = fmt.Fprintf(w, "json_data = %s;", mustJSON(data))
}

func (s *Server) handlePublicEmbedHTML(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	card, err := s.store.GetCardBySlug(r.Context(), slug)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	s.serveEmbed(w, card.PublicID)
}

func (s *Server) handlePublicEmbedHTMLByUUID(w http.ResponseWriter, r *http.Request) {
	card, ok := s.resolvePublicCard(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	s.serveEmbed(w, card.PublicID)
}

func (s *Server) serveEmbed(w http.ResponseWriter, publicID string) {
	fa := s.cfg.FrameAncestorsEmbed
	if fa == "" {
		fa = "*"
	}
	w.Header().Set("Content-Security-Policy", fmt.Sprintf("default-src 'self'; frame-src 'self'; frame-ancestors %s; style-src 'self'", fa))
	w.Header().Del("X-Frame-Options")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = fmt.Fprintf(w, `<!DOCTYPE html><html lang="fr"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><link rel="stylesheet" href="/embed.css"><title>WebCard</title></head><body class="embed-body"><iframe class="embed-frame" src="%s/%s/" title="WebCard"></iframe></body></html>`,
		strings.TrimRight(s.cfg.PublicBaseURL, "/"), publicID)
}

func csvSafe(s string) string {
	if s == "" {
		return s
	}
	if len(s) > 0 {
		switch s[0] {
		case '=', '+', '-', '@', '\t', '\r':
			return "'" + strings.ReplaceAll(s, "'", "''")
		}
	}
	return s
}

func validateLeadPayload(payload map[string]interface{}) error {
	em, ok := payload["email"].(string)
	if !ok || strings.TrimSpace(em) == "" {
		return fmt.Errorf("email requis")
	}
	if _, err := mail.ParseAddress(strings.TrimSpace(em)); err != nil {
		return fmt.Errorf("email invalide")
	}
	total := 0
	for _, v := range payload {
		switch v.(type) {
		case string, float64, bool, nil:
		default:
			return fmt.Errorf("valeur non scalaire")
		}
		s := fmt.Sprint(v)
		n := len(s)
		if n > maxLeadValueBytes {
			return fmt.Errorf("valeur lead trop longue")
		}
		total += n
	}
	if total > maxLeadTotalBytes {
		return fmt.Errorf("payload lead trop volumineux")
	}
	return nil
}

func validateBannerImagePath(raw string) error {
	p := strings.TrimSpace(raw)
	if p == "" {
		return nil
	}
	if strings.HasPrefix(p, "https://") {
		return validateHTTPSURL(p)
	}
	if strings.HasPrefix(p, "/") && !strings.HasPrefix(p, "//") {
		return nil
	}
	return fmt.Errorf("image_path invalide")
}

func validateHTTPSURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return fmt.Errorf("URL https requise")
	}
	return nil
}
