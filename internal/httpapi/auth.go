package httpapi

import (
	_ "embed"
	"fmt"
	"html"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"

	"github.com/PAPAMICA/web-card/internal/auth"
	cmw "github.com/PAPAMICA/web-card/internal/middleware"
	"github.com/PAPAMICA/web-card/internal/store"
)

//go:embed authpage.css
var authPageCSS []byte

func (s *Server) handleAuthCSS(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write(authPageCSS)
}

// langOf picks the UI language: explicit ?lang=, the front-end cookie, then Accept-Language.
func langOf(r *http.Request) string {
	if l := r.URL.Query().Get("lang"); l == "en" || l == "fr" {
		return l
	}
	if c, err := r.Cookie("webcard_lang"); err == nil && (c.Value == "en" || c.Value == "fr") {
		return c.Value
	}
	al := strings.ToLower(r.Header.Get("Accept-Language"))
	if strings.HasPrefix(al, "en") {
		return "en"
	}
	return "fr"
}

func tr(lang, fr, en string) string {
	if lang == "en" {
		return en
	}
	return fr
}

func validEmail(e string) bool {
	if len(e) > 254 || strings.ContainsAny(e, " \r\n<>\"") {
		return false
	}
	a, err := mail.ParseAddress(e)
	return err == nil && a.Address == e && strings.Contains(e[strings.LastIndex(e, "@"):], ".")
}

// --- magic link ---

func (s *Server) handleMagicLinkRequest(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
		Lang  string `json:"lang"`
		Next  string `json:"next"`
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
	ip := cmw.ClientIP(r)
	if !s.rateLimit(r, "auth:email:"+email, s.cfg.RateLimitAuthPerMin, time.Minute) ||
		!s.rateLimit(r, "auth:ip:"+ip, s.cfg.RateLimitAuthPerMin*3, time.Minute) {
		jsonError(w, http.StatusTooManyRequests, "rate_limited", "trop de tentatives, réessayez dans une minute")
		return
	}
	lang := body.Lang
	if lang != "en" {
		lang = "fr"
	}
	// The answer is identical whether the account exists or not.
	u, err := s.store.GetUserByEmail(r.Context(), email)
	if err != nil || u.DisabledAt != nil {
		if err != nil && !store.IsNoRows(err) {
			s.log.Error("magic link lookup", "err", err)
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	token, err := auth.RandomToken(32)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if err := s.store.CreateMagicLink(r.Context(), u.Email, auth.HashToken(token), time.Now().Add(s.cfg.MagicLinkTTL)); err != nil {
		s.internalError(w, r, err)
		return
	}
	link := s.cfg.PublicBaseURL + "/auth/verify?token=" + url.QueryEscape(token) + "&lang=" + lang
	if next := safeNext(body.Next); next != "" {
		link += "&next=" + url.QueryEscape(next)
	}
	minutes := int(s.cfg.MagicLinkTTL.Minutes())
	subject := tr(lang, "Votre lien de connexion WebCard", "Your WebCard sign-in link")
	intro := tr(lang,
		fmt.Sprintf("Cliquez sur le bouton ci-dessous pour vous connecter à WebCard. Ce lien est valable %d minutes et ne peut servir qu'une fois.", minutes),
		fmt.Sprintf("Click the button below to sign in to WebCard. This link is valid for %d minutes and can only be used once.", minutes))
	if !s.mailer.Configured() {
		s.log.Warn("SMTP non configuré : lien de connexion affiché dans les logs", "to", u.Email, "link", link)
	}
	s.sendMail(auth.Message{
		To:      u.Email,
		Subject: subject,
		HTML:    s.emailLayout(lang, subject, intro, tr(lang, "Se connecter", "Sign in"), link, tr(lang, "Si vous n'êtes pas à l'origine de cette demande, ignorez ce message.", "If you did not request this, you can ignore this e-mail.")),
		Text:    intro + "\n\n" + link,
	}, "magic_link")
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// safeNext only allows local paths into the user or admin space.
func safeNext(next string) string {
	if next == "" || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.ContainsAny(next, "\\\r\n") {
		return ""
	}
	if strings.HasPrefix(next, "/app") || strings.HasPrefix(next, "/admin") {
		return next
	}
	return ""
}

func (s *Server) handleMagicLinkLanding(w http.ResponseWriter, r *http.Request) {
	lang := langOf(r)
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Redirect(w, r, "/login?error=token", http.StatusSeeOther)
		return
	}
	s.renderAuthPage(w, lang, authPage{
		Title:  tr(lang, "Confirmer la connexion", "Confirm sign-in"),
		Text:   tr(lang, "Pour votre sécurité, confirmez la connexion à votre espace WebCard.", "For your security, please confirm signing in to your WebCard space."),
		Action: "/auth/verify",
		Fields: map[string]string{"token": token, "next": safeNext(r.URL.Query().Get("next")), "lang": lang},
		Button: tr(lang, "Me connecter", "Sign me in"),
	})
}

func (s *Server) handleMagicLinkConsume(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/login?error=token", http.StatusSeeOther)
		return
	}
	if !s.rateLimit(r, "auth:verify:"+cmw.ClientIP(r), 30, time.Minute) {
		http.Redirect(w, r, "/login?error=rate", http.StatusSeeOther)
		return
	}
	token := r.PostFormValue("token")
	if token == "" {
		http.Redirect(w, r, "/login?error=token", http.StatusSeeOther)
		return
	}
	email, err := s.store.ConsumeMagicLink(r.Context(), auth.HashToken(token))
	if err != nil {
		http.Redirect(w, r, "/login?error=expired", http.StatusSeeOther)
		return
	}
	u, err := s.store.GetUserByEmail(r.Context(), email)
	if err != nil || u.DisabledAt != nil {
		http.Redirect(w, r, "/login?error=user", http.StatusSeeOther)
		return
	}
	if err := s.setSession(w, r, u); err != nil {
		s.log.Error("session", "err", err)
		http.Redirect(w, r, "/login?error=session", http.StatusSeeOther)
		return
	}
	next := safeNext(r.PostFormValue("next"))
	if next == "" {
		next = "/app"
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}

// --- invitations ---

func (s *Server) handleInviteLanding(w http.ResponseWriter, r *http.Request) {
	lang := langOf(r)
	token := r.URL.Query().Get("token")
	email, orgName, err := s.store.PeekInvitation(r.Context(), auth.HashToken(token))
	if token == "" || err != nil {
		s.renderAuthPage(w, lang, authPage{
			Title:  tr(lang, "Invitation invalide", "Invalid invitation"),
			Text:   tr(lang, "Cette invitation a expiré, a été révoquée ou a déjà été utilisée. Demandez une nouvelle invitation à votre administrateur.", "This invitation has expired, was revoked or was already used. Ask your administrator for a new one."),
			Link:   "/login",
			Button: tr(lang, "Aller à la connexion", "Go to sign-in"),
		})
		return
	}
	s.renderAuthPage(w, lang, authPage{
		Title:  tr(lang, "Rejoindre ", "Join ") + orgName,
		Text:   tr(lang, "Vous avez été invité(e) à rejoindre l'espace WebCard « "+orgName+" » avec l'adresse "+email+".", "You have been invited to join the WebCard space “"+orgName+"” as "+email+"."),
		Action: "/invite",
		Fields: map[string]string{"token": token, "lang": lang},
		Button: tr(lang, "Accepter l'invitation", "Accept invitation"),
	})
}

func (s *Server) handleInviteConsume(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/login?error=invite", http.StatusSeeOther)
		return
	}
	if !s.rateLimit(r, "auth:invite:"+cmw.ClientIP(r), 30, time.Minute) {
		http.Redirect(w, r, "/login?error=rate", http.StatusSeeOther)
		return
	}
	u, orgID, cards, err := s.store.AcceptInvitationCards(r.Context(), auth.HashToken(r.PostFormValue("token")))
	if err != nil {
		http.Redirect(w, r, "/login?error=invite", http.StatusSeeOther)
		return
	}
	if err := s.setSession(w, r, u); err != nil {
		s.log.Error("session", "err", err)
		http.Redirect(w, r, "/login?error=session", http.StatusSeeOther)
		return
	}
	ctx := r.WithContext(withUserCtx(r.Context(), u))
	s.audit(ctx, "invitation.accepted", "organization", orgID.String(), &orgID, nil)
	for _, id := range cards {
		s.audit(ctx, "card.assigned", "card", id.String(), &orgID, map[string]interface{}{"owner": u.ID.String(), "via": "invitation"})
	}
	http.Redirect(w, r, "/app?welcome=1", http.StatusSeeOther)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	s.clearSession(w, r)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// --- server-rendered auth page ---

type authPage struct {
	Title  string
	Text   string
	Action string
	Fields map[string]string
	Button string
	Link   string
}

func (s *Server) renderAuthPage(w http.ResponseWriter, lang string, p authPage) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	var b strings.Builder
	fmt.Fprintf(&b, `<!DOCTYPE html><html lang="%s"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="robots" content="noindex"><title>%s · WebCard</title><link rel="icon" href="/favicon.svg"><link rel="stylesheet" href="/auth/page.css"></head><body><main class="box"><a class="brand" href="/">WebCard</a><h1>%s</h1><p>%s</p>`,
		lang, html.EscapeString(p.Title), html.EscapeString(p.Title), html.EscapeString(p.Text))
	if p.Action != "" {
		fmt.Fprintf(&b, `<form method="post" action="%s">`, html.EscapeString(p.Action))
		for k, v := range p.Fields {
			fmt.Fprintf(&b, `<input type="hidden" name="%s" value="%s">`, html.EscapeString(k), html.EscapeString(v))
		}
		fmt.Fprintf(&b, `<button type="submit">%s</button></form>`, html.EscapeString(p.Button))
	} else if p.Link != "" {
		fmt.Fprintf(&b, `<a class="button" href="%s">%s</a>`, html.EscapeString(p.Link), html.EscapeString(p.Button))
	}
	fmt.Fprintf(&b, `<p class="foot">%s</p></main></body></html>`, html.EscapeString(tr(lang, "Service proposé par ", "A service provided by ")+s.cfg.LegalCompany))
	_, _ = w.Write([]byte(b.String()))
}

// emailLayout renders a short branded transactional e-mail (magic links, notifications).
func (s *Server) emailLayout(lang, title, intro, button, link, footer string) string {
	company := s.cfg.LegalCompany
	if company == "" {
		company = "Genevois Informatique"
	}
	return brandedMail{Lang: lang, Company: company, Address: s.cfg.LegalAddress, Title: title, Preheader: intro,
		Paras: paragraphs(intro), Button: button, Link: link, Footer: footer}.HTML()
}

func paragraphs(s string) []string {
	var out []string
	for _, p := range strings.Split(s, "\n") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
