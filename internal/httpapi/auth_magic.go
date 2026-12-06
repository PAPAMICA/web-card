package httpapi

import (
	"fmt"
	"html"
	"net/http"
	"strings"
	"time"

	"github.com/PAPAMICA/web-card/internal/auth"
	cmw "github.com/PAPAMICA/web-card/internal/middleware"
)

func (s *Server) handleMagicLinkLanding(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Redirect(w, r, "/app/login?error=token", http.StatusFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = fmt.Fprintf(w, `<!DOCTYPE html><html lang="fr"><head><meta charset="utf-8"><title>Connexion WebCard</title></head><body>
<h1>Confirmer la connexion</h1>
<p>Cliquez pour terminer la connexion (protection anti-préchargement).</p>
<form method="post" action="/auth/verify"><input type="hidden" name="token" value="%s">
<button type="submit">Se connecter</button></form></body></html>`, html.EscapeString(token))
}

func (s *Server) handleMagicLinkConsume(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/app/login?error=token", http.StatusFound)
		return
	}
	token := r.FormValue("token")
	if token == "" {
		http.Redirect(w, r, "/app/login?error=token", http.StatusFound)
		return
	}
	email, err := s.store.ConsumeMagicLink(r.Context(), auth.HashToken(token))
	if err != nil {
		http.Redirect(w, r, "/app/login?error=expired", http.StatusFound)
		return
	}
	u, err := s.store.GetUserByEmail(r.Context(), email)
	if err != nil {
		http.Redirect(w, r, "/app/login?error=user", http.StatusFound)
		return
	}
	if err := s.setSession(w, u.ID); err != nil {
		http.Redirect(w, r, "/app/login?error=session", http.StatusFound)
		return
	}
	http.Redirect(w, r, "/app", http.StatusFound)
}

func (s *Server) rateLimitMagicLink(r *http.Request, email string) bool {
	norm := strings.ToLower(strings.TrimSpace(email))
	ip := cmw.ClientIP(r)
	ok1, err := s.store.RateLimitInc(r.Context(), "auth:email:"+norm, s.cfg.RateLimitAuthPerMin, time.Minute)
	if err != nil || !ok1 {
		return false
	}
	ok2, err := s.store.RateLimitInc(r.Context(), "auth:ip:"+ip, s.cfg.RateLimitAuthPerMin*2, time.Minute)
	return err == nil && ok2
}