package httpapi

import (
	"net/http"
	"strings"

	cmw "github.com/PAPAMICA/web-card/internal/middleware"
)

// The historical static files (deploy/legacy-static) keep their exact URLs.

func (s *Server) serveProxyPAC(w http.ResponseWriter, r *http.Request) {
	if s.legacy == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/x-ns-proxy-autoconfig")
	if !cmw.ServeFSFile(w, r, s.legacy, "proxy.pac", "no-cache") {
		http.NotFound(w, r)
	}
}

func (s *Server) serveSignHTML(w http.ResponseWriter, r *http.Request) {
	if s.legacy == nil {
		http.NotFound(w, r)
		return
	}
	// sign.html is a hand-written e-mail signature page that relies on inline
	// styles and images hosted on send.genevois-informatique.com.
	w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: https://send.genevois-informatique.com; style-src 'self' 'unsafe-inline'; script-src 'self'; frame-ancestors 'none'; object-src 'none'; base-uri 'self'")
	if !cmw.ServeFSFile(w, r, s.legacy, "sign.html", "no-cache") {
		http.NotFound(w, r)
	}
}

func (s *Server) serveLegacyStatic(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/legacy-static/")
	if s.legacy == nil || strings.EqualFold(name, "README.md") || !cmw.ServeFSFile(w, r, s.legacy, name, "public, max-age=300") {
		http.NotFound(w, r)
	}
}
