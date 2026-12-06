package store

import "fmt"

func ValidateSlug(slug string) error {
	if slug == "" {
		return nil
	}
	if len(slug) < 3 || len(slug) > 48 {
		return fmt.Errorf("slug invalide")
	}
	for _, c := range slug {
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-') {
			return fmt.Errorf("slug invalide")
		}
	}
	return nil
}