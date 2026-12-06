package httpapi

import (
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/PAPAMICA/web-card/internal/auth"
	cmw "github.com/PAPAMICA/web-card/internal/middleware"
	"github.com/PAPAMICA/web-card/internal/store"
)

// handleSiteConfig exposes the public, non-secret configuration used by the front.
func (s *Server) handleSiteConfig(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=300")
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"base_url": s.cfg.PublicBaseURL,
		"legal": map[string]string{
			"company": s.cfg.LegalCompany, "address": s.cfg.LegalAddress, "email": s.cfg.LegalEmail,
			"phone": s.cfg.LegalPhone, "registry": s.cfg.LegalRegistry, "director": s.cfg.LegalDirector, "host": s.cfg.LegalHost,
		},
		"wallet":           map[string]bool{"apple": s.cfg.AppleWalletEnabled(), "google": s.cfg.GoogleWalletEnabled()},
		"max_upload_bytes": s.cfg.MaxUploadBytes,
		"max_csv_rows":     s.cfg.MaxCSVImportRows,
		"consent_version":  consentVersion,
	})
}

type formField struct {
	value *string
	name  string
	max   int
	req   bool
}

func checkFields(fields []formField) error {
	for _, f := range fields {
		*f.value = strings.TrimSpace(*f.value)
		if f.req && *f.value == "" {
			return fmt.Errorf("champ requis : %s", f.name)
		}
		if utf8.RuneCountInString(*f.value) > f.max {
			return fmt.Errorf("champ trop long : %s", f.name)
		}
	}
	return nil
}

func (s *Server) formRateLimited(w http.ResponseWriter, r *http.Request, kind, email string) bool {
	ip := cmw.ClientIP(r)
	if !s.rateLimit(r, "form:"+kind+":ip:"+ip, s.cfg.RateLimitFormsPerHour, time.Hour) ||
		!s.rateLimit(r, "form:"+kind+":email:"+email, s.cfg.RateLimitFormsPerHour, time.Hour) {
		jsonError(w, http.StatusTooManyRequests, "rate_limited", "trop d'envois, réessayez plus tard")
		return true
	}
	return false
}

func (s *Server) handleContactForm(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name    string `json:"name"`
		Email   string `json:"email"`
		Subject string `json:"subject"`
		Message string `json:"message"`
		Lang    string `json:"lang"`
		Website string `json:"website"` // honeypot
		Consent bool   `json:"consent"`
	}
	if err := readJSON(r, &body); err != nil {
		badRequest(w, "requête invalide")
		return
	}
	if body.Website != "" {
		writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
		return
	}
	if err := checkFields([]formField{
		{&body.Name, "nom", 120, true}, {&body.Email, "e-mail", 254, true},
		{&body.Subject, "sujet", 200, false}, {&body.Message, "message", 5000, true},
	}); err != nil {
		badRequest(w, err.Error())
		return
	}
	body.Email = strings.ToLower(body.Email)
	if !validEmail(body.Email) {
		jsonError(w, http.StatusBadRequest, "invalid_email", "adresse e-mail invalide")
		return
	}
	if !body.Consent {
		jsonError(w, http.StatusBadRequest, "consent_required", "consentement requis")
		return
	}
	if s.formRateLimited(w, r, "contact", body.Email) {
		return
	}
	id, err := s.store.CreateContactMessage(r.Context(), store.ContactMessage{
		Name: body.Name, Email: body.Email, Subject: body.Subject, Message: body.Message, Locale: langCode(body.Lang),
	})
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if s.cfg.NotifyEmail != "" {
		s.sendMail(auth.Message{
			To:      s.cfg.NotifyEmail,
			Subject: "[WebCard] Message de " + body.Name,
			HTML:    s.emailLayout("fr", "Nouveau message de contact", fmt.Sprintf("De : %s <%s>\nSujet : %s\n\n%s", body.Name, body.Email, body.Subject, body.Message), "Ouvrir l'administration", s.cfg.PublicBaseURL+"/admin/messages", "Message envoyé depuis le formulaire de contact du site."),
			Text:    fmt.Sprintf("De : %s <%s>\nSujet : %s\n\n%s", body.Name, body.Email, body.Subject, body.Message),
			ReplyTo: body.Email,
		}, "contact_notification")
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "ok", "id": id.String()})
}

func (s *Server) handleAccessRequest(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Company  string `json:"company"`
		Phone    string `json:"phone"`
		TeamSize string `json:"team_size"`
		Message  string `json:"message"`
		Lang     string `json:"lang"`
		Website  string `json:"website"`
		Consent  bool   `json:"consent"`
	}
	if err := readJSON(r, &body); err != nil {
		badRequest(w, "requête invalide")
		return
	}
	if body.Website != "" {
		writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
		return
	}
	if err := checkFields([]formField{
		{&body.Name, "nom", 120, true}, {&body.Email, "e-mail", 254, true}, {&body.Company, "société", 160, true},
		{&body.Phone, "téléphone", 40, false}, {&body.TeamSize, "taille", 40, false}, {&body.Message, "message", 3000, false},
	}); err != nil {
		badRequest(w, err.Error())
		return
	}
	body.Email = strings.ToLower(body.Email)
	if !validEmail(body.Email) {
		jsonError(w, http.StatusBadRequest, "invalid_email", "adresse e-mail invalide")
		return
	}
	if !body.Consent {
		jsonError(w, http.StatusBadRequest, "consent_required", "consentement requis")
		return
	}
	if s.formRateLimited(w, r, "access", body.Email) {
		return
	}
	id, err := s.store.CreateAccessRequest(r.Context(), store.AccessRequest{
		Name: body.Name, Email: body.Email, Company: body.Company, Phone: body.Phone,
		TeamSize: body.TeamSize, Message: body.Message, Locale: langCode(body.Lang),
	})
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if s.cfg.NotifyEmail != "" {
		text := fmt.Sprintf("%s <%s>\nSociété : %s\nTéléphone : %s\nTaille : %s\n\n%s", body.Name, body.Email, body.Company, body.Phone, body.TeamSize, body.Message)
		s.sendMail(auth.Message{
			To:      s.cfg.NotifyEmail,
			Subject: "[WebCard] Demande d'accès : " + body.Company,
			HTML:    s.emailLayout("fr", "Nouvelle demande d'accès", text, "Traiter la demande", s.cfg.PublicBaseURL+"/admin/requests", "Demande envoyée depuis le site WebCard."),
			Text:    text,
			ReplyTo: body.Email,
		}, "access_request_notification")
	}
	lang := langCode(body.Lang)
	s.sendMail(auth.Message{
		To:      body.Email,
		Subject: tr(lang, "Votre demande d'accès à WebCard", "Your WebCard access request"),
		HTML: s.emailLayout(lang, tr(lang, "Demande bien reçue", "Request received"),
			tr(lang, "Merci ! Votre demande d'accès à WebCard a bien été reçue. L'équipe de "+s.cfg.LegalCompany+" revient vers vous rapidement avec une invitation.",
				"Thank you! Your WebCard access request has been received. The "+s.cfg.LegalCompany+" team will get back to you shortly with an invitation."),
			tr(lang, "Découvrir WebCard", "Discover WebCard"), s.cfg.PublicBaseURL+map[string]string{"fr": "/", "en": "/en"}[lang],
			tr(lang, "Vous recevez ce message suite à votre demande sur notre site.", "You receive this e-mail because you filled in the form on our website.")),
	}, "access_request_ack")
	writeJSON(w, http.StatusCreated, map[string]string{"status": "ok", "id": id.String()})
}

func langCode(l string) string {
	if l == "en" {
		return "en"
	}
	return "fr"
}
