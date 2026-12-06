package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/identifier"
	"github.com/PAPAMICA/web-card/internal/store"
)

func (s *Server) handleCheckCardIdentifier(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r.Context())
	if u == nil {
		jsonError(w, http.StatusUnauthorized, "unauthenticated", "non authentifié")
		return
	}
	kind := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("kind")))
	value := identifier.Normalize(r.URL.Query().Get("value"))
	var exclude uuid.UUID
	if ex := strings.TrimSpace(r.URL.Query().Get("exclude_card_id")); ex != "" {
		id, err := uuid.Parse(ex)
		if err != nil {
			badRequest(w, "carte invalide")
			return
		}
		exclude = id
	}
	resp := map[string]interface{}{"available": false, "reason": ""}
	switch kind {
	case "public_id", "slug":
	default:
		badRequest(w, "type invalide")
		return
	}
	if kind == "slug" && value == "" {
		writeJSON(w, http.StatusOK, map[string]interface{}{"available": true})
		return
	}
	var verr error
	if kind == "slug" {
		verr = store.ValidateSlug(value)
	} else {
		verr = identifier.ValidateSegment(value)
	}
	if verr != nil {
		resp["reason"] = "invalid"
		writeJSON(w, http.StatusOK, resp)
		return
	}
	taken, err := s.store.IdentifierTaken(r.Context(), value, exclude)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if taken {
		resp["reason"] = "taken"
		writeJSON(w, http.StatusOK, resp)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"available": true})
}

type cardIdentifiersInput struct {
	PublicPathID *string `json:"public_path_id"`
	Slug         *string `json:"slug"`
}

func (s *Server) handlePatchCardIdentifiers(w http.ResponseWriter, r *http.Request) {
	c, acc, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	if c.IsLegacy() {
		jsonError(w, http.StatusConflict, "legacy_immutable", "les cartes legacy gardent leur identifiant d'origine")
		return
	}
	var in cardIdentifiersInput
	if err := readJSON(r, &in); err != nil {
		badRequest(w, "requête invalide")
		return
	}
	if in.PublicPathID == nil && in.Slug == nil {
		badRequest(w, "aucune modification")
		return
	}
	oldPath := c.PublicPathID()
	oldSlug := ""
	if c.Slug != nil {
		oldSlug = *c.Slug
	}
	err := s.store.ChangeCardIdentifiers(r.Context(), store.ChangeCardIdentifiers{
		CardID: c.ID, PublicPathID: in.PublicPathID, Slug: in.Slug, UploadDir: s.cfg.UploadDir,
	})
	if err != nil {
		if errors.Is(err, store.ErrIdentifierTaken) {
			jsonError(w, http.StatusConflict, "identifier_taken", "cet identifiant est déjà utilisé")
			return
		}
		if errors.Is(err, store.ErrSlugDuplicate) {
			jsonError(w, http.StatusConflict, "slug_taken", "ce lien personnalisé est déjà utilisé")
			return
		}
		if err.Error() == "identifiant identique" {
			jsonError(w, http.StatusBadRequest, "identifier_same", "identifiant inchangé")
			return
		}
		if verr := mapIdentifierValidation(err); verr != "" {
			badRequest(w, verr)
			return
		}
		s.internalError(w, r, err)
		return
	}
	updated, err := s.store.GetCard(r.Context(), c.ID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	meta := map[string]interface{}{"card_id": c.ID.String()}
	if in.PublicPathID != nil {
		meta["from_public_path_id"] = oldPath
		meta["to_public_path_id"] = updated.PublicPathID()
	}
	if in.Slug != nil {
		meta["from_slug"] = oldSlug
		ns := ""
		if updated.Slug != nil {
			ns = *updated.Slug
		}
		meta["to_slug"] = ns
	}
	action := "card.identifiers_changed"
	if acc.SuperAdmin {
		action = "admin.card_id_changed"
	}
	s.audit(r, action, "card", c.ID.String(), &c.OrganizationID, meta)
	writeJSON(w, http.StatusOK, s.viewCard(r, updated, acc))
}

func mapIdentifierValidation(err error) string {
	switch err.Error() {
	case "longueur invalide":
		return "longueur invalide"
	case "identifiant réservé":
		return "identifiant réservé"
	case "identifiant invalide", "caractères invalides", "identifiant vide":
		return "identifiant invalide"
	}
	if msg := err.Error(); strings.Contains(msg, "lien personnalisé") {
		return msg
	}
	return ""
}
