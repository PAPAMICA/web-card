package middleware

import (
	"net/http"
	"strings"
)

const baseDirectives = "default-src 'self'; " +
	"script-src 'self'; " +
	"style-src 'self'; " +
	"img-src 'self' data: blob:; " +
	"font-src 'self'; " +
	"connect-src 'self'; " +
	"media-src 'self'; " +
	"object-src 'none'; " +
	"manifest-src 'self'; " +
	"worker-src 'self'; " +
	"base-uri 'self'; " +
	"form-action 'self'"

// AppCSP is the default policy: no inline styles or scripts, no third-party origins.
const AppCSP = baseDirectives + "; frame-src 'self'; frame-ancestors 'none'"

// SecurityHeaders sets the strict CSP and hardening headers on every response.
// Handlers that need a different policy (embed, public cards, signature preview)
// overwrite Content-Security-Policy themselves.
func SecurityHeaders(hsts bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("Content-Security-Policy", AppCSP)
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("X-Frame-Options", "DENY")
			h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
			h.Set("Cross-Origin-Opener-Policy", "same-origin")
			h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
			if hsts {
				h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
			}
			next.ServeHTTP(w, r)
		})
	}
}

// PublicCardCSP allows the card to be framed by third-party sites (embed widget)
// and YouTube nocookie profile videos.
func PublicCardCSP(frameAncestors string) string {
	if strings.TrimSpace(frameAncestors) == "" {
		frameAncestors = "*"
	}
	return baseDirectives + "; frame-src 'self' https://www.youtube-nocookie.com; frame-ancestors " + frameAncestors
}

func ApplyEmbeddablePublicCardHeaders(w http.ResponseWriter, frameAncestors string) {
	w.Header().Set("Content-Security-Policy", PublicCardCSP(frameAncestors))
	w.Header().Del("X-Frame-Options")
}
