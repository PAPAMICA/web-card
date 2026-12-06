package store

import (
	"fmt"
	"strings"
)

var reservedSlugs = map[string]struct{}{
	"app": {}, "assets": {}, "api": {}, "card": {}, "qr": {}, "signatures": {},
	"admin": {}, "auth": {}, "invite": {}, "healthz": {}, "legacy": {}, "embed": {},
	"contact": {}, "uploads": {}, "legacy-static": {}, "proxy.pac": {}, "sign.html": {},
}

func ValidateSlug(slug string) error {
	if slug == "" {
		return nil
	}
	if len(slug) < 3 || len(slug) > 48 {
		return fmt.Errorf("slug invalide")
	}
	if _, blocked := reservedSlugs[strings.ToLower(slug)]; blocked {
		return fmt.Errorf("slug réservé")
	}
	for _, c := range slug {
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-') {
			return fmt.Errorf("slug invalide")
		}
	}
	return nil
}