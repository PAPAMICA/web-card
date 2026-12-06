package store

import (
	"fmt"

	"github.com/PAPAMICA/web-card/internal/identifier"
)

// ReservedPaths are first path segments owned by the application. They can never
// be used as card slugs and are never routed to a public card.
var ReservedPaths = identifier.Reserved

func ValidateSlug(slug string) error {
	if slug == "" {
		return nil
	}
	if err := identifier.ValidateSegment(slug); err != nil {
		switch err.Error() {
		case "longueur invalide":
			return fmt.Errorf("le lien personnalisé doit faire entre 3 et 48 caractères")
		case "identifiant réservé":
			return fmt.Errorf("ce lien personnalisé est réservé")
		case "identifiant invalide", "caractères invalides":
			return fmt.Errorf("lien personnalisé invalide")
		default:
			return fmt.Errorf("lettres minuscules, chiffres et tirets uniquement")
		}
	}
	return nil
}
