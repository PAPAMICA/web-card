package identifier

import (
	"fmt"
	"strings"
)

// Reserved segments (application routes and static names). Shared with card slugs.
var Reserved = map[string]struct{}{
	"app": {}, "admin": {}, "assets": {}, "api": {}, "card": {}, "auth": {}, "invite": {}, "healthz": {},
	"legacy": {}, "legacy-static": {}, "embed": {}, "uploads": {}, "brand": {}, "classic": {}, "fonts": {},
	"proxy.pac": {}, "sign.html": {}, "robots.txt": {}, "sitemap.xml": {}, "favicon.svg": {}, "og.png": {},
	"en": {}, "fr": {}, "features": {}, "themes": {}, "faq": {}, "contact": {}, "request-access": {},
	"legal": {}, "privacy": {}, "terms": {}, "login": {}, "logout": {}, "qr": {}, "signatures": {},
	"static": {}, "template": {}, "www": {}, "mail": {}, "help": {}, "support": {}, "status": {},
	"sig-icons": {},
}

// ValidateSegment checks a custom public path id or slug (lowercase a-z, 0-9, dash).
func ValidateSegment(seg string) error {
	seg = strings.ToLower(strings.TrimSpace(seg))
	if seg == "" {
		return fmt.Errorf("identifiant vide")
	}
	if len(seg) < 3 || len(seg) > 48 {
		return fmt.Errorf("longueur invalide")
	}
	if _, blocked := Reserved[strings.ToLower(seg)]; blocked {
		return fmt.Errorf("identifiant réservé")
	}
	if strings.HasPrefix(seg, "-") || strings.HasSuffix(seg, "-") {
		return fmt.Errorf("identifiant invalide")
	}
	for _, c := range seg {
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-') {
			return fmt.Errorf("caractères invalides")
		}
	}
	return nil
}

func Normalize(seg string) string {
	return strings.ToLower(strings.TrimSpace(seg))
}
