package httpapi

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/auth"
	"github.com/PAPAMICA/web-card/internal/carddata"
	"github.com/PAPAMICA/web-card/internal/crypto"
	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/store"
	"github.com/PAPAMICA/web-card/internal/upload"
	"github.com/PAPAMICA/web-card/internal/webhook"
)

func (s *Server) handleMyOrgs(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r.Context())
	orgs, err := s.store.ListUserOrganizations(r.Context(), u.ID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, orgs)
}

func (s *Server) handleGetOrg(w http.ResponseWriter, r *http.Request) {
	orgID, acc, ok := s.loadOrg(w, r, nil)
	if !ok {
		return
	}
	org, err := s.store.GetOrganization(r.Context(), orgID)
	if err != nil {
		s.storeError(w, r, err)
		return
	}
	org.Role = acc.Role
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"organization": org,
		"permissions":  map[string]bool{"manage_cards": acc.ManageCards(), "manage_org": acc.ManageOrg()},
		"brand":        s.brandOf(r, orgID),
	})
}

func (s *Server) handleRenameOrg(w http.ResponseWriter, r *http.Request) {
	orgID, _, ok := s.loadOrg(w, r, orgAccess.ManageOrg)
	if !ok {
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if err := readJSON(r, &body); err != nil || trimLen(body.Name, 120) == "" {
		badRequest(w, "nom requis")
		return
	}
	org, err := s.store.GetOrganization(r.Context(), orgID)
	if err != nil {
		s.storeError(w, r, err)
		return
	}
	if err := s.store.UpdateOrganization(r.Context(), orgID, trimLen(body.Name, 120), org.DisabledAt != nil); err != nil {
		s.internalError(w, r, err)
		return
	}
	s.audit(r, "org.renamed", "organization", orgID.String(), &orgID, map[string]interface{}{"name": body.Name})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// --- members ---

func (s *Server) handleListMembers(w http.ResponseWriter, r *http.Request) {
	orgID, acc, ok := s.loadOrg(w, r, nil)
	if !ok {
		return
	}
	members, err := s.store.ListOrgMembers(r.Context(), orgID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	out := map[string]interface{}{"members": members}
	if acc.ManageOrg() {
		inv, err := s.store.ListInvitations(r.Context(), &orgID)
		if err != nil {
			s.internalError(w, r, err)
			return
		}
		out["invitations"] = inv
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleSetMemberRole(w http.ResponseWriter, r *http.Request) {
	orgID, _, ok := s.loadOrg(w, r, orgAccess.ManageOrg)
	if !ok {
		return
	}
	userID, ok := uuidParam(r, "userID")
	if !ok {
		notFound(w)
		return
	}
	var body struct {
		Role models.OrgRole `json:"role"`
	}
	if err := readJSON(r, &body); err != nil || !models.ValidOrgRole(body.Role) {
		badRequest(w, "rôle invalide")
		return
	}
	if err := s.store.SetMemberRole(r.Context(), orgID, userID, body.Role); err != nil {
		if errors.Is(err, store.ErrLastOwner) {
			jsonError(w, http.StatusConflict, "last_owner", "l'organisation doit garder au moins un propriétaire")
			return
		}
		s.storeError(w, r, err)
		return
	}
	s.audit(r, "member.role_changed", "user", userID.String(), &orgID, map[string]interface{}{"role": body.Role})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleRemoveMember(w http.ResponseWriter, r *http.Request) {
	orgID, acc, ok := s.loadOrg(w, r, nil)
	if !ok {
		return
	}
	userID, ok := uuidParam(r, "userID")
	if !ok {
		notFound(w)
		return
	}
	u := userFromCtx(r.Context())
	// Owners remove anyone; every member may leave.
	if !acc.ManageOrg() && userID != u.ID {
		forbidden(w)
		return
	}
	if err := s.store.RemoveMember(r.Context(), orgID, userID); err != nil {
		if errors.Is(err, store.ErrLastOwner) {
			jsonError(w, http.StatusConflict, "last_owner", "l'organisation doit garder au moins un propriétaire")
			return
		}
		s.storeError(w, r, err)
		return
	}
	s.audit(r, "member.removed", "user", userID.String(), &orgID, nil)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// --- invitations ---

func (s *Server) inviteAndMail(r *http.Request, orgID uuid.UUID, email string, role models.OrgRole, lang string, cardIDs ...uuid.UUID) (uuid.UUID, error) {
	u := userFromCtx(r.Context())
	token, err := auth.RandomToken(32)
	if err != nil {
		return uuid.Nil, err
	}
	if lang != "en" {
		lang = "fr"
	}
	id, err := s.store.CreateInvitation(r.Context(), orgID, email, role, auth.HashToken(token), time.Now().Add(s.cfg.InvitationTTL), u.ID)
	if err != nil {
		return uuid.Nil, err
	}
	if err := s.store.SetInvitationDetails(r.Context(), id, lang, cardIDs); err != nil {
		return uuid.Nil, err
	}
	inv, err := s.store.GetInvitation(r.Context(), id)
	if err != nil {
		return uuid.Nil, err
	}
	s.mailInvitation(r, inv, token)
	return id, nil
}

// mailInvitation sends the invitation in the language chosen when it was created.
func (s *Server) mailInvitation(r *http.Request, inv *store.Invitation, token string) {
	lang := inv.Locale
	if lang != "en" {
		lang = "fr"
	}
	inviter := ""
	if u := userFromCtx(r.Context()); u != nil {
		inviter = u.DisplayName
		if inviter == "" {
			inviter = u.Email
		}
		if u.IsSuperAdmin {
			inviter = ""
		}
	}
	link := s.cfg.PublicBaseURL + "/invite?token=" + token + "&lang=" + lang
	m := s.invitationMail(lang, inviter, inv.OrgName, inv.Role, inv.Cards, link, inv.ExpiresAt)
	if !s.mailer.Configured() {
		s.log.Warn("SMTP non configuré : lien d'invitation affiché dans les logs", "to", inv.Email, "link", link)
	}
	subject := tr(lang, "Invitation à rejoindre "+inv.OrgName+" sur WebCard", "Invitation to join "+inv.OrgName+" on WebCard")
	s.sendMail(auth.Message{To: inv.Email, Subject: subject, HTML: m.HTML(), Text: m.Text()}, "invitation")
}

func (s *Server) invitationError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, store.ErrInvitationPending):
		jsonError(w, http.StatusConflict, "invitation_pending", "une invitation est déjà en attente pour cette adresse")
	case errors.Is(err, store.ErrInvitationRoleInvalid):
		badRequest(w, "rôle invalide")
	default:
		s.storeError(w, r, err)
	}
}

func (s *Server) handleCreateInvitation(w http.ResponseWriter, r *http.Request) {
	orgID, _, ok := s.loadOrg(w, r, orgAccess.ManageOrg)
	if !ok {
		return
	}
	var body struct {
		Email string         `json:"email"`
		Role  models.OrgRole `json:"role"`
		Lang  string         `json:"lang"`
	}
	if err := readJSON(r, &body); err != nil {
		badRequest(w, "requête invalide")
		return
	}
	email := strings.ToLower(strings.TrimSpace(body.Email))
	if !validEmail(email) {
		jsonError(w, http.StatusBadRequest, "invalid_email", "adresse e-mail invalide")
		return
	}
	if body.Role == "" {
		body.Role = models.RoleMember
	}
	if !s.rateLimit(r, "invite:"+orgID.String(), 100, time.Hour) {
		jsonError(w, http.StatusTooManyRequests, "rate_limited", "trop d'invitations envoyées, réessayez plus tard")
		return
	}
	id, err := s.inviteAndMail(r, orgID, email, body.Role, body.Lang)
	if err != nil {
		s.invitationError(w, r, err)
		return
	}
	s.audit(r, "invitation.created", "invitation", id.String(), &orgID, map[string]interface{}{"email": email, "role": body.Role})
	writeJSON(w, http.StatusCreated, map[string]string{"id": id.String()})
}

func (s *Server) invitationInOrg(w http.ResponseWriter, r *http.Request, orgID uuid.UUID) (*store.Invitation, bool) {
	id, ok := uuidParam(r, "invitationID")
	if !ok {
		notFound(w)
		return nil, false
	}
	inv, err := s.store.GetInvitation(r.Context(), id)
	if err != nil || inv.OrganizationID != orgID {
		notFound(w)
		return nil, false
	}
	return inv, true
}

func (s *Server) handleResendInvitation(w http.ResponseWriter, r *http.Request) {
	orgID, _, ok := s.loadOrg(w, r, orgAccess.ManageOrg)
	if !ok {
		return
	}
	inv, ok := s.invitationInOrg(w, r, orgID)
	if !ok {
		return
	}
	s.resendInvitation(w, r, inv)
}

func (s *Server) resendInvitation(w http.ResponseWriter, r *http.Request, inv *store.Invitation) {
	token, err := auth.RandomToken(32)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	fresh, err := s.store.RefreshInvitation(r.Context(), inv.ID, auth.HashToken(token), time.Now().Add(s.cfg.InvitationTTL))
	if err != nil {
		s.storeError(w, r, err)
		return
	}
	s.mailInvitation(r, fresh, token)
	s.audit(r, "invitation.resent", "invitation", inv.ID.String(), &inv.OrganizationID, map[string]interface{}{"email": inv.Email})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleRevokeInvitation(w http.ResponseWriter, r *http.Request) {
	orgID, _, ok := s.loadOrg(w, r, orgAccess.ManageOrg)
	if !ok {
		return
	}
	inv, ok := s.invitationInOrg(w, r, orgID)
	if !ok {
		return
	}
	if err := s.store.RevokeInvitation(r.Context(), inv.ID); err != nil {
		s.storeError(w, r, err)
		return
	}
	s.audit(r, "invitation.revoked", "invitation", inv.ID.String(), &orgID, map[string]interface{}{"email": inv.Email})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// --- brand template ---

func (s *Server) brandLogoPath(orgID string) string {
	dir := filepath.Join(s.cfg.UploadDir, "brand", orgID)
	for _, ext := range []string{".png", ".jpg"} {
		p := filepath.Join(dir, "logo"+ext)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func (s *Server) handleSetBrand(w http.ResponseWriter, r *http.Request) {
	orgID, _, ok := s.loadOrg(w, r, orgAccess.ManageOrg)
	if !ok {
		return
	}
	var b models.OrgBrand
	if err := readJSON(r, &b); err != nil {
		badRequest(w, "requête invalide")
		return
	}
	if b.Theme != "" && !carddata.ValidTheme(b.Theme) {
		badRequest(w, "thème inconnu")
		return
	}
	if (b.Color1 != "" && !carddata.ValidHexColor(b.Color1)) || (b.Color2 != "" && !carddata.ValidHexColor(b.Color2)) {
		badRequest(w, "couleur invalide")
		return
	}
	if b.FontFamily != "" && !carddata.ValidFont(b.FontFamily) {
		badRequest(w, "police inconnue")
		return
	}
	if b.Website != "" {
		u, err := carddata.SafeURL(b.Website)
		if err != nil {
			badRequest(w, "site web invalide")
			return
		}
		b.Website = u
	}
	b.Company = trimLen(b.Company, 120)
	b.LegalFooter = trimLen(b.LegalFooter, 600)
	current := s.brandOf(r, orgID)
	b.LogoURL, b.LogoDarkURL = "", ""
	if current != nil {
		b.LogoURL, b.LogoDarkURL = current.LogoURL, current.LogoDarkURL
	}
	b.CardTheme, b.SignatureHTML = "", ""
	if err := s.store.SetOrgBrand(r.Context(), orgID, b); err != nil {
		s.internalError(w, r, err)
		return
	}
	s.audit(r, "brand.updated", "organization", orgID.String(), &orgID, nil)
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) handleUploadBrandLogo(w http.ResponseWriter, r *http.Request) {
	orgID, _, ok := s.loadOrg(w, r, orgAccess.ManageOrg)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, s.cfg.MaxUploadBytes+(64<<10))
	f, _, err := r.FormFile("file")
	if err != nil {
		jsonError(w, http.StatusBadRequest, "upload_invalid", "fichier manquant ou trop volumineux")
		return
	}
	defer f.Close()
	dark := r.URL.Query().Get("variant") == "dark"
	name := "logo"
	if dark {
		name = "logo_dark"
	}
	p, err := upload.SaveSafeImage(f, filepath.Join(s.cfg.UploadDir, "brand", orgID.String()), name, 800, s.cfg.MaxUploadBytes)
	if err != nil {
		jsonError(w, http.StatusBadRequest, "upload_invalid", err.Error())
		return
	}
	b := models.OrgBrand{}
	if cur := s.brandOf(r, orgID); cur != nil {
		b = *cur
	}
	u := fmt.Sprintf("/brand/%s/%s?v=%d", orgID, filepath.Base(p), time.Now().Unix())
	if dark {
		b.LogoDarkURL = u
	} else {
		b.LogoURL = u
	}
	if err := s.store.SetOrgBrand(r.Context(), orgID, b); err != nil {
		s.internalError(w, r, err)
		return
	}
	s.audit(r, "brand.logo_uploaded", "organization", orgID.String(), &orgID, nil)
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) handleDeleteBrandLogo(w http.ResponseWriter, r *http.Request) {
	orgID, _, ok := s.loadOrg(w, r, orgAccess.ManageOrg)
	if !ok {
		return
	}
	b := models.OrgBrand{}
	if cur := s.brandOf(r, orgID); cur != nil {
		b = *cur
	}
	if r.URL.Query().Get("variant") == "dark" {
		b.LogoDarkURL = ""
	} else {
		b.LogoURL = ""
	}
	if err := s.store.SetOrgBrand(r.Context(), orgID, b); err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

// handleApplyBrand pushes the template to every card of the organisation.
// Imported legacy cards only receive the visual settings unless requested, so their
// vCard stays identical.
func (s *Server) handleApplyBrand(w http.ResponseWriter, r *http.Request) {
	orgID, _, ok := s.loadOrg(w, r, orgAccess.ManageOrg)
	if !ok {
		return
	}
	var body struct {
		IncludeLegacy bool `json:"include_legacy"`
	}
	_ = readJSON(r, &body)
	brand := s.brandOf(r, orgID)
	if brand == nil {
		badRequest(w, "aucun modèle défini")
		return
	}
	cards, err := s.store.ListOrgCards(r.Context(), orgID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	n := 0
	for i := range cards {
		c := &cards[i]
		in := cardInput{}
		theme, c1, c2, font := c.Theme, c.Color1, c.Color2, c.FontFamily
		d := carddata.Parse(c.Data)
		applyBrandDefaults(brand, d, &theme, &c1, &c2, &font, true)
		in.Theme, in.Color1, in.Color2, in.FontFamily = &theme, &c1, &c2, &font
		if !c.IsLegacy() || body.IncludeLegacy {
			in.Data = carddata.Data{"company": carddata.Str(d, "company"), "website": carddata.Str(d, "website")}
		}
		if err := s.applyCardUpdate(r, c, in); err != nil {
			s.log.Error("apply brand", "card", c.PublicID, "err", err)
			continue
		}
		n++
	}
	s.audit(r, "brand.applied", "organization", orgID.String(), &orgID, map[string]interface{}{"cards": n})
	writeJSON(w, http.StatusOK, map[string]int{"updated": n})
}

// --- webhook ---

func (s *Server) handleGetWebhook(w http.ResponseWriter, r *http.Request) {
	orgID, _, ok := s.loadOrg(w, r, orgAccess.ManageOrg)
	if !ok {
		return
	}
	u, _, err := s.store.GetOrgWebhook(r.Context(), orgID)
	if err != nil && !store.IsNoRows(err) {
		s.internalError(w, r, err)
		return
	}
	deliveries, err := s.store.ListWebhookDeliveries(r.Context(), orgID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"url": u, "configured": u != "", "deliveries": deliveries})
}

func (s *Server) handleSetWebhook(w http.ResponseWriter, r *http.Request) {
	orgID, _, ok := s.loadOrg(w, r, orgAccess.ManageOrg)
	if !ok {
		return
	}
	var body struct {
		URL string `json:"url"`
	}
	if err := readJSON(r, &body); err != nil {
		badRequest(w, "requête invalide")
		return
	}
	if _, err := webhook.ValidateWebhookURL(body.URL); err != nil {
		jsonError(w, http.StatusBadRequest, "webhook_url", err.Error())
		return
	}
	secret, err := auth.RandomToken(24)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	enc, err := crypto.Encrypt(secret, s.cfg.SessionSecret)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if err := s.store.UpsertOrgWebhook(r.Context(), orgID, strings.TrimSpace(body.URL), enc); err != nil {
		s.internalError(w, r, err)
		return
	}
	s.audit(r, "webhook.updated", "organization", orgID.String(), &orgID, map[string]interface{}{"url": body.URL})
	// The secret is only shown once.
	writeJSON(w, http.StatusOK, map[string]string{"url": body.URL, "secret": secret})
}

func (s *Server) handleDeleteWebhook(w http.ResponseWriter, r *http.Request) {
	orgID, _, ok := s.loadOrg(w, r, orgAccess.ManageOrg)
	if !ok {
		return
	}
	if err := s.store.DeleteOrgWebhook(r.Context(), orgID); err != nil {
		s.internalError(w, r, err)
		return
	}
	s.audit(r, "webhook.deleted", "organization", orgID.String(), &orgID, nil)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleTestWebhook(w http.ResponseWriter, r *http.Request) {
	orgID, _, ok := s.loadOrg(w, r, orgAccess.ManageOrg)
	if !ok {
		return
	}
	if !s.rateLimit(r, "webhook-test:"+orgID.String(), 10, time.Hour) {
		jsonError(w, http.StatusTooManyRequests, "rate_limited", "trop de tests, réessayez plus tard")
		return
	}
	u, enc, err := s.store.GetOrgWebhook(r.Context(), orgID)
	if err != nil || u == "" {
		badRequest(w, "aucun webhook configuré")
		return
	}
	secret, err := crypto.Decrypt(enc, s.cfg.SessionSecret)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	res := webhook.Post(u, secret, "webhook.test", map[string]interface{}{"organization_id": orgID.String(), "message": "WebCard test"})
	d := deliveryRecord("webhook.test", res)
	_ = s.store.LogWebhookDelivery(r.Context(), orgID, d)
	writeJSON(w, http.StatusOK, d)
}

// --- CSV import ---

func (s *Server) handleImportCSV(w http.ResponseWriter, r *http.Request) {
	orgID, _, ok := s.loadOrg(w, r, orgAccess.ManageCards)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
	f, _, err := r.FormFile("file")
	if err != nil {
		badRequest(w, "fichier CSV requis")
		return
	}
	defer f.Close()
	rows, err := parseCardCSV(f, s.cfg.MaxCSVImportRows)
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	brand := s.brandOf(r, orgID)
	created, errs := 0, []string{}
	for i, row := range rows {
		data, err := carddata.Sanitize(carddata.Default(), row)
		if err != nil {
			errs = append(errs, fmt.Sprintf("ligne %d : %v", i+2, err))
			continue
		}
		theme, c1, c2, font := "modern", "#1d4ed8", "#0ea5e9", "system"
		if brand != nil {
			applyBrandDefaults(brand, data, &theme, &c1, &c2, &font, true)
		}
		raw, _ := json.Marshal(data)
		if _, err := s.store.CreateCard(r.Context(), store.NewCard{
			OrgID: orgID, PublicID: uuid.NewString(), Source: models.SourceCSVImport, Theme: theme,
			Color1: c1, Color2: c2, FontFamily: font, Data: raw,
		}); err != nil {
			errs = append(errs, fmt.Sprintf("ligne %d : %v", i+2, err))
			continue
		}
		created++
	}
	s.audit(r, "cards.imported", "organization", orgID.String(), &orgID, map[string]interface{}{"created": created, "errors": len(errs)})
	writeJSON(w, http.StatusOK, map[string]interface{}{"created": created, "errors": errs})
}

var csvColumns = map[string]string{
	"firstname": "firstname", "prénom": "firstname", "prenom": "firstname", "first name": "firstname",
	"lastname": "lastname", "nom": "lastname", "last name": "lastname",
	"email": "email", "e-mail": "email", "mail": "email",
	"phone": "phone", "téléphone": "phone", "telephone": "phone", "tel": "phone",
	"mobile": "mobile", "portable": "mobile",
	"job": "job", "poste": "job", "fonction": "job", "title": "job",
	"company": "company", "société": "company", "societe": "company", "entreprise": "company",
	"department": "department", "service": "department",
	"website": "website", "site": "website",
}

func parseCardCSV(rd io.Reader, maxRows int) ([]carddata.Data, error) {
	b, err := io.ReadAll(rd)
	if err != nil {
		return nil, fmt.Errorf("lecture impossible")
	}
	text := strings.TrimPrefix(string(b), "\xEF\xBB\xBF")
	first := text
	if i := strings.IndexAny(first, "\r\n"); i >= 0 {
		first = first[:i]
	}
	cr := csv.NewReader(strings.NewReader(text))
	if strings.Count(first, ";") > strings.Count(first, ",") {
		cr.Comma = ';'
	}
	cr.FieldsPerRecord = -1
	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("CSV vide ou invalide")
	}
	idx := map[string]int{}
	for i, h := range header {
		if k, ok := csvColumns[strings.ToLower(strings.TrimSpace(h))]; ok {
			idx[k] = i
		}
	}
	if len(idx) == 0 {
		return nil, fmt.Errorf("aucune colonne reconnue (firstname, lastname, email, phone, mobile, job, company…)")
	}
	var out []carddata.Data
	for {
		row, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("CSV invalide : %v", err)
		}
		if len(out) >= maxRows {
			return nil, fmt.Errorf("maximum %d lignes par import", maxRows)
		}
		get := func(k string) string {
			if i, ok := idx[k]; ok && i < len(row) {
				return strings.TrimSpace(row[i])
			}
			return ""
		}
		d := carddata.Data{}
		for _, k := range []string{"firstname", "lastname", "job", "company", "department", "website"} {
			if v := get(k); v != "" {
				d[k] = v
			}
		}
		var phones []interface{}
		if v := get("mobile"); v != "" {
			phones = append(phones, map[string]interface{}{"type": "mobile", "value": v})
		}
		if v := get("phone"); v != "" {
			phones = append(phones, map[string]interface{}{"type": "work", "value": v})
		}
		if phones != nil {
			d["phones"] = phones
		}
		if v := get("email"); v != "" {
			d["emails"] = []interface{}{map[string]interface{}{"type": "work", "value": v}}
		}
		if len(d) == 0 {
			continue
		}
		out = append(out, d)
	}
	return out, nil
}

// --- directory ---

func (s *Server) handleDirectory(w http.ResponseWriter, r *http.Request) {
	orgID, _, ok := s.loadOrg(w, r, nil)
	if !ok {
		return
	}
	cards, err := s.store.DirectorySearch(r.Context(), orgID, r.URL.Query().Get("q"), 200)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	type entry struct {
		PublicID string `json:"public_id"`
		Name     string `json:"name"`
		Job      string `json:"job"`
		Company  string `json:"company"`
		Email    string `json:"email"`
		URL      string `json:"url"`
		Avatar   string `json:"avatar"`
	}
	out := []entry{}
	for i := range cards {
		c := &cards[i]
		d := carddata.Parse(c.Data)
		out = append(out, entry{
			PublicID: c.PublicID, Name: carddata.DisplayName(d), Job: carddata.Str(d, "job"), Company: carddata.Str(d, "company"),
			Email: carddata.Str(d, "email"), URL: s.cardPublicURL(c), Avatar: s.assetsOf(c, d, nil).Avatar,
		})
	}
	writeJSON(w, http.StatusOK, out)
}
