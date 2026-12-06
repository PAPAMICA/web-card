package httpapi

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

var stripScript = regexp.MustCompile(`(?is)<script[\s>].*?</script>`)

func (s *Server) handleSignaturePreview(w http.ResponseWriter, r *http.Request) {
	var body struct {
		HTML string `json:"html"`
	}
	if err := readJSON(r, &body); err != nil || body.HTML == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "html requis"})
		return
	}
	safe := sanitizeSignaturePreviewHTML(body.HTML)
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = fmt.Fprintf(w, `<!DOCTYPE html><html lang="fr"><head><meta charset="utf-8"></head><body>%s</body></html>`, safe)
}

func sanitizeSignaturePreviewHTML(html string) string {
	html = stripScript.ReplaceAllString(html, "")
	// retire javascript: dans les href basique
	html = strings.ReplaceAll(html, "javascript:", "")
	return html
}