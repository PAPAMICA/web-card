package store

import (
	"fmt"
	"strings"
)

// ReservedPaths are first path segments owned by the application. They can never
// be used as card slugs and are never routed to a public card.
var ReservedPaths = map[string]struct{}{
	"app": {}, "admin": {}, "assets": {}, "api": {}, "card": {}, "auth": {}, "invite": {}, "healthz": {},
	"legacy": {}, "legacy-static": {}, "embed": {}, "uploads": {}, "brand": {}, "classic": {}, "fonts": {},
	"proxy.pac": {}, "sign.html": {}, "robots.txt": {}, "sitemap.xml": {}, "favicon.svg": {}, "og.png": {},
	"en": {}, "fr": {}, "features": {}, "themes": {}, "faq": {}, "contact": {}, "request-access": {},
	"legal": {}, "privacy": {}, "terms": {}, "login": {}, "logout": {}, "qr": {}, "signatures": {},
	"static": {}, "template": {}, "www": {}, "mail": {}, "help": {}, "support": {}, "status": {},
}

func ValidateSlug(slug string) error {
	if slug == "" {
		return nil
	}
	if len(slug) < 3 || len(slug) > 48 {
		return fmt.Errorf("le lien personnalisé doit faire entre 3 et 48 caractères")
	}
	if _, blocked := ReservedPaths[strings.ToLower(slug)]; blocked {
		return fmt.Errorf("ce lien personnalisé est réservé")
	}
	if strings.HasPrefix(slug, "-") || strings.HasSuffix(slug, "-") {
		return fmt.Errorf("lien personnalisé invalide")
	}
	for _, c := range slug {
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-') {
			return fmt.Errorf("lettres minuscules, chiffres et tirets uniquement")
		}
	}
	return nil
}
