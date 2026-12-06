package httpapi

import (
	"net/http"
	"os"
	"path/filepath"
)

func (s *Server) serveProxyPAC(w http.ResponseWriter, r *http.Request) {
	path := filepath.Join(s.cfg.LegacyStaticRoot, "proxy.pac")
	b, err := os.ReadFile(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/x-ns-proxy-autoconfig")
	_, _ = w.Write(b)
}

func (s *Server) serveSignHTML(w http.ResponseWriter, r *http.Request) {
	path := filepath.Join(s.cfg.LegacyStaticRoot, "sign.html")
	b, err := os.ReadFile(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' https://send.genevois-informatique.com; style-src 'self' 'unsafe-inline'; script-src 'self'")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(b)
}