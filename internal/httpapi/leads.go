package httpapi

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/auth"
	"github.com/PAPAMICA/web-card/internal/carddata"
	"github.com/PAPAMICA/web-card/internal/crypto"
	cmw "github.com/PAPAMICA/web-card/internal/middleware"
	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/store"
	"github.com/PAPAMICA/web-card/internal/vcard"
	"github.com/PAPAMICA/web-card/internal/webhook"
)

// consentVersion identifies the wording below; bump it whenever the text changes
// (and the lead_submissions.consent_version default with a new migration).
const consentVersion = "2026-12-v1"

func consentText(lang, holder string) string {
	recipientFR := "à " + holder
	if holder == "" {
		recipientFR = "au titulaire de cette carte"
		holder = "the owner of this card"
	}
	return tr(lang,
		"J'accepte que les informations saisies soient transmises "+recipientFR+" afin d'être recontacté(e). Elles ne sont utilisées à aucune autre fin et je peux demander leur suppression à tout moment.",
		"I agree that the information entered is shared with "+holder+" so that I can be contacted. It is not used for any other purpose and I can ask for its deletion at any time.")
}

var leadFields = map[string]int{"name": 120, "email": 254, "phone": 40, "company": 120, "job": 120, "message": 2000}

func (s *Server) handlePublicLead(w http.ResponseWriter, r *http.Request) {
	c, ok := s.resolveRef(r, chi.URLParam(r, "ref"))
	if !ok {
		notFound(w)
		return
	}
	d := carddata.Parse(c.Data)
	if enabled, _ := d["leads_enabled"].(bool); !enabled {
		jsonError(w, http.StatusForbidden, "leads_disabled", "formulaire désactivé")
		return
	}
	ip := cmw.ClientIP(r)
	if !s.rateLimit(r, "lead:"+c.ID.String()+":"+ip, s.cfg.RateLimitLeadsPerHour, time.Hour) ||
		!s.rateLimit(r, "lead:ip:"+ip, s.cfg.RateLimitLeadsPerHour*3, time.Hour) {
		jsonError(w, http.StatusTooManyRequests, "rate_limited", "trop d'envois, réessayez plus tard")
		return
	}
	var body struct {
		Fields         map[string]string `json:"fields"`
		Consent        bool              `json:"consent"`
		ConsentVersion string            `json:"consent_version"`
		Lang           string            `json:"lang"`
		Website        string            `json:"website"` // honeypot
	}
	if err := readJSON(r, &body); err != nil || body.Fields == nil {
		badRequest(w, "requête invalide")
		return
	}
	if body.Website != "" {
		// Bots get a success answer and nothing is stored.
		writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
		return
	}
	if !body.Consent || body.ConsentVersion != consentVersion {
		jsonError(w, http.StatusBadRequest, "consent_required", "consentement requis")
		return
	}
	lang := "fr"
	if body.Lang == "en" {
		lang = "en"
	}
	payload := map[string]interface{}{}
	for k, v := range body.Fields {
		max, known := leadFields[k]
		v = strings.TrimSpace(v)
		if !known || v == "" {
			continue
		}
		if utf8.RuneCountInString(v) > max {
			badRequest(w, "champ trop long : "+k)
			return
		}
		payload[k] = v
	}
	email, _ := payload["email"].(string)
	phone, _ := payload["phone"].(string)
	if email == "" && phone == "" {
		jsonError(w, http.StatusBadRequest, "contact_required", "e-mail ou téléphone requis")
		return
	}
	if email != "" && !validEmail(strings.ToLower(email)) {
		jsonError(w, http.StatusBadRequest, "invalid_email", "adresse e-mail invalide")
		return
	}
	text := consentText(lang, carddata.DisplayName(d))
	id, err := s.store.CreateLead(r.Context(), c.OrganizationID, c.ID, payload, text, consentVersion, lang)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	s.track(r, c, "lead.created", nil)
	s.notifyLead(c, d, payload)
	s.dispatchWebhook(c.OrganizationID, "lead.created", map[string]interface{}{
		"lead_id": id.String(), "card_id": c.ID.String(), "card_public_id": c.PublicID, "fields": payload,
		"consent": map[string]string{"text": text, "version": consentVersion},
	})
	writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
}

func (s *Server) notifyLead(c *models.ContactCard, d carddata.Data, payload map[string]interface{}) {
	if c.OwnerEmail == "" {
		return
	}
	go func() {
		ctx, cancel := contextTimeout(15 * time.Second)
		defer cancel()
		lang := "fr"
		notify := true
		if c.OwnerUserID != nil {
			owner, err := s.store.GetUserByID(ctx, *c.OwnerUserID)
			if err != nil {
				s.log.Warn("notification contact : propriétaire introuvable", "card", c.ID, "err", err)
			} else {
				if owner.Locale == "en" {
					lang = "en"
				}
				notify = owner.NotifyLeadEmails
			}
		}
		if !notify {
			return
		}
		name := carddata.DisplayName(d)
		m := s.leadNotificationMail(lang, name, payload, time.Now())
		replyTo, _ := payload["email"].(string)
		s.sendMail(auth.Message{
			To:      c.OwnerEmail,
			Subject: tr(lang, "Nouveau contact reçu via votre carte "+name, "New contact received via your card "+name),
			HTML:    m.HTML(),
			Text:    m.Text(),
			ReplyTo: replyTo,
		}, "lead_notification")
	}()
}

func (s *Server) dispatchWebhook(orgID uuid.UUID, event string, payload map[string]interface{}) {
	go func() {
		ctx, cancel := contextTimeout(30 * time.Second)
		defer cancel()
		hookURL, encSecret, err := s.store.GetOrgWebhook(ctx, orgID)
		if err != nil || hookURL == "" {
			return
		}
		secret, err := crypto.Decrypt(encSecret, s.cfg.SessionSecret)
		if err != nil {
			s.log.Error("webhook secret", "org", orgID, "err", err)
			return
		}
		select {
		case s.webhookSem <- struct{}{}:
			defer func() { <-s.webhookSem }()
		default:
			s.log.Warn("webhook ignoré (file pleine)", "org", orgID)
			return
		}
		res := webhook.Post(hookURL, secret, event, payload)
		d := deliveryRecord(event, res)
		if err := s.store.LogWebhookDelivery(ctx, orgID, d); err != nil {
			s.log.Error("webhook log", "err", err)
		}
		if res.Err != nil {
			s.log.Warn("webhook en échec", "org", orgID, "event", event, "err", res.Err)
		}
	}()
}

// --- contacts (leads) in the user space ---

// contactScope returns the card restriction for members (their own cards only).
func (s *Server) contactScope(r *http.Request, orgID uuid.UUID, acc orgAccess) ([]uuid.UUID, error) {
	if acc.ManageCards() {
		return nil, nil
	}
	cards, err := s.store.ListOrgCards(r.Context(), orgID)
	if err != nil {
		return nil, err
	}
	u := userFromCtx(r.Context())
	ids := []uuid.UUID{uuid.Nil}
	for _, c := range cards {
		if c.OwnerUserID != nil && *c.OwnerUserID == u.ID {
			ids = append(ids, c.ID)
		}
	}
	return ids, nil
}

func (s *Server) listContacts(w http.ResponseWriter, r *http.Request) (uuid.UUID, []contactRow, bool) {
	orgID, acc, ok := s.loadOrg(w, r, nil)
	if !ok {
		return orgID, nil, false
	}
	scope, err := s.contactScope(r, orgID, acc)
	if err != nil {
		s.internalError(w, r, err)
		return orgID, nil, false
	}
	var cardID *uuid.UUID
	if v := r.URL.Query().Get("card"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			cardID = &id
		}
	}
	list, err := s.store.ListContacts(r.Context(), orgID, cardID, scope, r.URL.Query().Get("q"))
	if err != nil {
		s.internalError(w, r, err)
		return orgID, nil, false
	}
	return orgID, list, true
}

func (s *Server) handleListContacts(w http.ResponseWriter, r *http.Request) {
	orgID, list, ok := s.listContacts(w, r)
	if !ok {
		return
	}
	u := userFromCtx(r.Context())
	if err := s.store.MarkContactsSeen(r.Context(), orgID, u.ID); err != nil && !store.IsNoRows(err) {
		s.log.Warn("contacts vus", "org", orgID, "user", u.ID, "err", err)
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleContactSummary(w http.ResponseWriter, r *http.Request) {
	orgID, acc, ok := s.loadOrg(w, r, nil)
	if !ok {
		return
	}
	scope, err := s.contactScope(r, orgID, acc)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	u := userFromCtx(r.Context())
	sum, err := s.store.ContactSummary(r.Context(), orgID, u.ID, scope)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, sum)
}

func (s *Server) contactAllowed(w http.ResponseWriter, r *http.Request) (uuid.UUID, uuid.UUID, bool) {
	orgID, acc, ok := s.loadOrg(w, r, nil)
	if !ok {
		return orgID, uuid.Nil, false
	}
	contactID, ok := uuidParam(r, "contactID")
	if !ok {
		notFound(w)
		return orgID, contactID, false
	}
	cardID, err := s.store.GetContactCard(r.Context(), orgID, contactID)
	if err != nil {
		s.storeError(w, r, err)
		return orgID, contactID, false
	}
	if !acc.ManageCards() {
		scope, err := s.contactScope(r, orgID, acc)
		if err != nil {
			s.internalError(w, r, err)
			return orgID, contactID, false
		}
		allowed := false
		for _, id := range scope {
			if cardID != nil && id == *cardID {
				allowed = true
			}
		}
		if !allowed {
			notFound(w)
			return orgID, contactID, false
		}
	}
	return orgID, contactID, true
}

func (s *Server) handleUpdateContact(w http.ResponseWriter, r *http.Request) {
	orgID, contactID, ok := s.contactAllowed(w, r)
	if !ok {
		return
	}
	var body struct {
		Notes string   `json:"notes"`
		Tags  []string `json:"tags"`
	}
	if err := readJSON(r, &body); err != nil {
		badRequest(w, "requête invalide")
		return
	}
	if utf8.RuneCountInString(body.Notes) > 4000 || len(body.Tags) > 20 {
		badRequest(w, "notes ou étiquettes trop longues")
		return
	}
	var tags []string
	for _, t := range body.Tags {
		if t = trimLen(t, 40); t != "" {
			tags = append(tags, t)
		}
	}
	if err := s.store.UpdateContact(r.Context(), orgID, contactID, body.Notes, tags); err != nil {
		s.storeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleDeleteContact(w http.ResponseWriter, r *http.Request) {
	orgID, contactID, ok := s.contactAllowed(w, r)
	if !ok {
		return
	}
	if err := s.store.DeleteContact(r.Context(), orgID, contactID); err != nil {
		s.storeError(w, r, err)
		return
	}
	s.audit(r, "contact.deleted", "contact", contactID.String(), &orgID, nil)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// csvSafe neutralises spreadsheet formulas (CSV injection).
func csvSafe(v string) string {
	if v == "" {
		return v
	}
	switch v[0] {
	case '=', '+', '-', '@', '\t', '\r', '|', '%':
		return "'" + v
	}
	return v
}

func (s *Server) handleExportContactsCSV(w http.ResponseWriter, r *http.Request) {
	orgID, list, ok := s.listContacts(w, r)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="contacts-%s.csv"`, time.Now().Format("2006-01-02")))
	_, _ = w.Write([]byte("\xEF\xBB\xBF"))
	cw := csv.NewWriter(w)
	cw.Comma = ';'
	_ = cw.Write([]string{"date", "card", "name", "email", "phone", "company", "job", "message", "notes", "tags", "consent"})
	for _, c := range list {
		get := func(k string) string { v, _ := c.Data[k].(string); return v }
		_ = cw.Write([]string{
			c.CreatedAt.Format(time.RFC3339), csvSafe(c.CardName), csvSafe(get("name")), csvSafe(get("email")), csvSafe(get("phone")),
			csvSafe(get("company")), csvSafe(get("job")), csvSafe(get("message")), csvSafe(c.Notes), csvSafe(strings.Join(c.Tags, ", ")),
			csvSafe(c.ConsentText),
		})
	}
	cw.Flush()
	s.audit(r, "contacts.exported", "organization", orgID.String(), &orgID, map[string]interface{}{"count": len(list), "format": "csv"})
}

func (s *Server) handleExportContactsVCF(w http.ResponseWriter, r *http.Request) {
	orgID, list, ok := s.listContacts(w, r)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "text/vcard; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="contacts-%s.vcf"`, time.Now().Format("2006-01-02")))
	var b strings.Builder
	for _, c := range list {
		get := func(k string) string { v, _ := c.Data[k].(string); return v }
		name := get("name")
		if name == "" {
			name = get("email")
		}
		b.WriteString("BEGIN:VCARD\r\nVERSION:3.0\r\n")
		b.WriteString(vcard.Fold("FN:"+vcard.Escape(name)) + "\r\n")
		b.WriteString(vcard.Fold("N:"+vcard.Escape(name)+";;;;") + "\r\n")
		if v := get("email"); v != "" {
			b.WriteString(vcard.Fold("EMAIL;TYPE=INTERNET:"+vcard.Escape(v)) + "\r\n")
		}
		if v := get("phone"); v != "" {
			b.WriteString(vcard.Fold("TEL;TYPE=VOICE:"+vcard.Escape(v)) + "\r\n")
		}
		if v := get("company"); v != "" {
			b.WriteString(vcard.Fold("ORG:"+vcard.Escape(v)) + "\r\n")
		}
		if v := get("job"); v != "" {
			b.WriteString(vcard.Fold("TITLE:"+vcard.Escape(v)) + "\r\n")
		}
		note := strings.TrimSpace(strings.Join(nonEmptyStr(get("message"), c.Notes), "\n\n"))
		if note != "" {
			b.WriteString(vcard.Fold("NOTE:"+vcard.Escape(note)) + "\r\n")
		}
		b.WriteString("END:VCARD\r\n")
	}
	_, _ = w.Write([]byte(b.String()))
	s.audit(r, "contacts.exported", "organization", orgID.String(), &orgID, map[string]interface{}{"count": len(list), "format": "vcf"})
}
