package store

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/PAPAMICA/web-card/internal/identifier"
	"github.com/PAPAMICA/web-card/internal/models"
)

type ChangeCardIdentifiers struct {
	CardID          uuid.UUID
	PublicPathID    *string // new /{id}/ segment; omit to leave unchanged
	Slug            *string // new slug; empty clears; omit to leave unchanged
	UploadDir       string
	RecordSlugAlias bool // when slug changes via CardUpdate
	OldSlug         *string
	NewSlug         *string
}

func (s *Store) ChangeCardIdentifiers(ctx context.Context, in ChangeCardIdentifiers) error {
	c, err := s.GetCard(ctx, in.CardID)
	if err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if in.PublicPathID != nil {
		newPath := identifier.Normalize(*in.PublicPathID)
		if err := identifier.ValidateSegment(newPath); err != nil {
			return err
		}
		oldPath := c.PublicPathID()
		if strings.EqualFold(oldPath, newPath) {
			return errors.New("identifiant identique")
		}
		taken, err := s.identifierTakenTx(ctx, tx, newPath, c.ID)
		if err != nil {
			return err
		}
		if taken {
			return ErrIdentifierTaken
		}
		if err := s.addAliasTx(ctx, tx, c.ID, aliasKindPublicID, oldPath); err != nil {
			return err
		}
		if c.PublicURLID != "" {
			if _, err := tx.Exec(ctx, `UPDATE contact_cards SET public_url_id = $2, updated_at = now() WHERE id = $1`, c.ID, newPath); err != nil {
				return err
			}
		} else {
			oldStorage := c.PublicID
			if _, err := tx.Exec(ctx, `UPDATE contact_cards SET public_id = $2, updated_at = now() WHERE id = $1`, c.ID, newPath); err != nil {
				if isUnique(err, "contact_cards_public_id_key") {
					return ErrIdentifierTaken
				}
				return err
			}
			if in.UploadDir != "" && oldStorage != newPath {
				oldDir := filepath.Join(in.UploadDir, "cards", oldStorage)
				newDir := filepath.Join(in.UploadDir, "cards", newPath)
				if st, err := os.Stat(oldDir); err == nil && st.IsDir() {
					_ = os.Rename(oldDir, newDir)
				}
				if err := s.rewriteDataPathsTx(ctx, tx, c.ID, oldPath, newPath); err != nil {
					return err
				}
			}
		}
	}

	if in.Slug != nil {
		slug := identifier.Normalize(*in.Slug)
		if slug != "" {
			if err := ValidateSlug(slug); err != nil {
				return err
			}
		}
		oldSlug := ""
		if c.Slug != nil {
			oldSlug = *c.Slug
		}
		newSlugPtr := (*string)(nil)
		if slug != "" {
			newSlugPtr = &slug
		}
		if oldSlug != slug {
			taken, err := s.identifierTakenTx(ctx, tx, slug, c.ID)
			if err != nil {
				return err
			}
			if slug != "" && taken {
				return ErrSlugDuplicate
			}
			if oldSlug != "" {
				if err := s.addAliasTx(ctx, tx, c.ID, aliasKindSlug, oldSlug); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(ctx, `UPDATE contact_cards SET slug = $2, updated_at = now() WHERE id = $1`, c.ID, newSlugPtr); err != nil {
				if isUnique(err, "contact_cards_slug_key") {
					return ErrSlugDuplicate
				}
				return err
			}
		}
	}

	return tx.Commit(ctx)
}

func (s *Store) RecordSlugAliasOnUpdate(ctx context.Context, cardID uuid.UUID, oldSlug, newSlug string) error {
	oldSlug = strings.ToLower(strings.TrimSpace(oldSlug))
	newSlug = strings.ToLower(strings.TrimSpace(newSlug))
	if oldSlug == "" || oldSlug == newSlug {
		return nil
	}
	return s.AddIdentifierAlias(ctx, cardID, aliasKindSlug, oldSlug)
}

func (s *Store) identifierTakenTx(ctx context.Context, tx pgx.Tx, value string, excludeCardID uuid.UUID) (bool, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return false, nil
	}
	var taken bool
	err := tx.QueryRow(ctx, `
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

func (s *Store) addAliasTx(ctx context.Context, tx pgx.Tx, cardID uuid.UUID, kind, value string) error {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return nil
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO card_identifier_aliases (card_id, kind, value) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
		cardID, kind, value)
	return err
}

func (s *Store) rewriteDataPathsTx(ctx context.Context, tx pgx.Tx, cardID uuid.UUID, oldPath, newPath string) error {
	var raw []byte
	if err := tx.QueryRow(ctx, `SELECT data FROM contact_cards WHERE id = $1`, cardID).Scan(&raw); err != nil {
		return err
	}
	if len(raw) == 0 {
		return nil
	}
	s_old := "/" + oldPath + "/"
	s_new := "/" + newPath + "/"
	updated := strings.ReplaceAll(string(raw), s_old, s_new)
	if updated == string(raw) {
		return nil
	}
	_, err := tx.Exec(ctx, `UPDATE contact_cards SET data = $2::jsonb WHERE id = $1`, cardID, json.RawMessage(updated))
	return err
}

// LookupPublicCard resolves a public path id, including historical aliases.
func (s *Store) LookupPublicCard(ctx context.Context, publicID string) (*models.ContactCard, bool, error) {
	c, err := s.GetCardByPublicID(ctx, publicID)
	if err == nil {
		served, err := s.resolvePublicServingCard(ctx, c)
		return served, false, err
	}
	if !IsNoRows(err) {
		return nil, false, err
	}
	// Converted legacy cards keep their original id in public_url_id, and a renamed
	// converted card is served at its new public_url_id.
	if c, err := s.GetCardByPublicURLID(ctx, publicID); err == nil {
		served, err := s.resolvePublicServingCard(ctx, c)
		return served, false, err
	} else if !IsNoRows(err) {
		return nil, false, err
	}
	cardID, err := s.GetCardIDByAlias(ctx, aliasKindPublicID, publicID)
	if err != nil {
		return nil, false, err
	}
	c, err = s.GetCard(ctx, cardID)
	if err != nil {
		return nil, false, err
	}
	served, err := s.resolvePublicServingCard(ctx, c)
	return served, true, err
}

// LookupPublicCardBySlug resolves /card/{slug}, including slug aliases.
func (s *Store) LookupPublicCardBySlug(ctx context.Context, slug string) (*models.ContactCard, bool, error) {
	c, err := s.GetCardBySlug(ctx, slug)
	if err == nil {
		served, err := s.resolvePublicServingCard(ctx, c)
		return served, false, err
	}
	if !IsNoRows(err) {
		return nil, false, err
	}
	cardID, err := s.GetCardIDByAlias(ctx, aliasKindSlug, slug)
	if err != nil {
		return nil, false, err
	}
	c, err = s.GetCard(ctx, cardID)
	if err != nil {
		return nil, false, err
	}
	served, err := s.resolvePublicServingCard(ctx, c)
	return served, true, err
}

// GetCardByPublicURLID resolves a card by its custom public URL id (converted legacy
// cards and renamed converted cards). Exact match, same as GetCardByPublicID.
func (s *Store) GetCardByPublicURLID(ctx context.Context, urlID string) (*models.ContactCard, error) {
	return scanCard(s.pool.QueryRow(ctx, `SELECT `+cardSelectCols+cardFrom+`WHERE c.public_url_id = $1`, urlID))
}
