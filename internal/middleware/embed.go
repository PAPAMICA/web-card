package middleware

import (
	"fmt"
	"net/http"
)

func publicCardPolicy(frameAncestors string) string {
	if frameAncestors == "" {
		frameAncestors = "*"
	}
	return fmt.Sprintf(
		"default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data: blob:; font-src 'self'; connect-src 'self'; frame-src 'self' blob: https://www.youtube.com https://www.youtube-nocookie.com; frame-ancestors %s; base-uri 'self'; form-action 'self'",
		frameAncestors,
	)
}

func ApplyEmbeddablePublicCardHeaders(w http.ResponseWriter, frameAncestors string) {
	w.Header().Set("Content-Security-Policy", publicCardPolicy(frameAncestors))
	w.Header().Del("X-Frame-Options")
}