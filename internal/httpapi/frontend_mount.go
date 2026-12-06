package httpapi

import (
	"io"
	"io/fs"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/PAPAMICA/web-card/internal/publicid"
	"github.com/PAPAMICA/web-card/internal/store"
)

func (s *Server) mountFrontendStatic(r chi.Router) {
	if s.staticFS == nil {
		return
	}
	fileServer := http.FileServer(http.FS(s.staticFS))
	r.Handle("/assets/*", fileServer)
	for _, f := range []string{"favicon.svg", "embed.css", "icons.svg"} {
		name := f
		r.Get("/"+name, func(w http.ResponseWriter, req *http.Request) {
			stat, err := fs.Stat(s.staticFS, name)
			if err != nil {
				http.NotFound(w, req)
				return
			}
			open, err := s.staticFS.Open(name)
			if err != nil {
				http.NotFound(w, req)
				return
			}
			defer open.Close()
			w.Header().Set("Content-Type", contentTypeFor(name))
			http.ServeContent(w, req, name, stat.ModTime(), open.(io.ReadSeeker))
		})
	}
}

func (s *Server) mountFrontendSPAFallback(r chi.Router) {
	if s.staticFS == nil {
		return
	}
	fileServer := http.FileServer(http.FS(s.staticFS))
	r.Get("/*", s.serveStaticOrSPA(fileServer))
}

func contentTypeFor(name string) string {
	if strings.HasSuffix(name, ".css") {
		return "text/css; charset=utf-8"
	}
	if strings.HasSuffix(name, ".svg") {
		return "image/svg+xml"
	}
	return "application/octet-stream"
}

func (s *Server) serveStaticOrSPA(fileServer http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if strings.HasPrefix(p, "/api/") {
			http.NotFound(w, r)
			return
		}
		trim := strings.TrimPrefix(p, "/")
		if trim != "" {
			if _, err := fs.Stat(s.staticFS, trim); err == nil {
				fileServer.ServeHTTP(w, r)
				return
			}
		}
		if isSPARoute(p) {
			s.serveIndexHTML(w, r)
			return
		}
		http.NotFound(w, r)
	}
}

func (s *Server) publicIDGate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "publicID")
		if id == "" || !publicid.Valid(id) {
			if s.staticFS != nil {
				fileServer := http.FileServer(http.FS(s.staticFS))
				s.serveStaticOrSPA(fileServer)(w, r)
			} else if isSPARoute(r.URL.Path) {
				s.serveIndexHTML(w, r)
			} else {
				http.NotFound(w, r)
			}
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) slugGate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slug := chi.URLParam(r, "slug")
		if slug == "" || store.ValidateSlug(slug) != nil {
			if s.staticFS != nil {
				fileServer := http.FileServer(http.FS(s.staticFS))
				s.serveStaticOrSPA(fileServer)(w, r)
			} else if isSPARoute(r.URL.Path) {
				s.serveIndexHTML(w, r)
			} else {
				http.NotFound(w, r)
			}
			return
		}
		next.ServeHTTP(w, r)
	})
}