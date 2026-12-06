package store

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/identifier"
	"github.com/PAPAMICA/web-card/internal/publicid"
)

var ErrIdentifierTaken = errors.New("identifiant déjà utilisé")

const aliasKindPublicID = "public_id"
const aliasKindSlug = "slug"

func (s *Store) AddIdentifierAlias(ctx context.Context, cardID uuid.UUID, kind, value string) error {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return nil
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO card_identifier_aliases (card_id, kind, value)
		VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
		cardID, kind, value)
	return err
}

func (s *Store) GetCardIDByAlias(ctx context.Context, kind, value string) (uuid.UUID, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	var id uuid.UUID
	err := s.pool.QueryRow(ctx, `
		SELECT card_id FROM card_identifier_aliases WHERE lower(value) = $1 AND kind = $2 LIMIT 1`,
		value, kind).Scan(&id)
	return id, err
}

// IdentifierTaken reports whether value is used as a public path id, slug, or alias.
func (s *Store) IdentifierTaken(ctx context.Context, value string, excludeCardID uuid.UUID) (bool, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return false, nil
	}
	var taken bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM contact_cards c WHERE c.id <> $2 AND (
				lower(c.public_id) = $1 OR lower(COALESCE(c.public_url_id, '')) = $1 OR lower(COALESCE(c.slug, '')) = $1
			)
		) OR EXISTS (
			SELECT 1 FROM card_identifier_aliases a
			WHERE lower(a.value) = $1 AND a.card_id <> $2
		)`, value, excludeCardID).Scan(&taken)
	return taken, err
}

// RoutablePublicSegment is true for historical ids (uuid, legacy) or custom segments.
func RoutablePublicSegment(seg string) bool {
	seg = strings.TrimSpace(seg)
	if seg == "" {
		return false
	}
	if _, reserved := identifier.Reserved[strings.ToLower(seg)]; reserved && seg != "template" {
		return false
	}
	if publicid.Valid(seg) {
		return true
	}
	return identifier.ValidateSegment(seg) == nil
}
