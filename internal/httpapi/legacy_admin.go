package httpapi

import (
	"net/http"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/carddata"
	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/store"
)

type legacyAdminRow struct {
	legacyStatus
	OrganizationID   uuid.UUID  `json:"organization_id"`
	OwnerUserID      *uuid.UUID `json:"owner_user_id,omitempty"`
	OwnerEmail       string     `json:"owner_email,omitempty"`
	Converted        bool       `json:"converted"`
	ConvertedAt      string     `json:"converted_at,omitempty"`
	ConvertedCardID  *uuid.UUID `json:"converted_card_id,omitempty"`
	ConvertedCardURL string     `json:"converted_card_url,omitempty"`
}

func (s *Server) handleAdminLegacyStatus(w http.ResponseWriter, r *http.Request) {
	cards, err := s.store.ListLegacyCards(r.Context())
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	out := make([]legacyAdminRow, 0, len(cards))
	for i := range cards {
		c := &cards[i]
		orig := s.readOriginal(c)
		d := carddata.Normalize(carddata.Parse(c.Data), orig)
		row := legacyAdminRow{
			legacyStatus: legacyStatus{
				ID: c.ID, PublicID: c.PublicID, Name: carddata.DisplayName(d), Organization: c.OrganizationName,
				URL: s.cardPublicURL(c), Live: publicLive(c), HasOriginal: c.HasOriginal, OriginalReadable: len(orig) > 0,
				Pristine: c.VcardPristine,
				Phones:   len(carddata.Phones(d)), Emails: len(carddata.Emails(d)), Addresses: len(carddata.Addresses(d)),
				HasNote: carddata.Str(d, "note") != "",
			},
			OrganizationID: c.OrganizationID, OwnerUserID: c.OwnerUserID, OwnerEmail: c.OwnerEmail,
			Converted: c.LegacyConvertedTo != nil,
		}
		if c.AvatarPath != nil && *c.AvatarPath != "" {
			row.AvatarOK = fileExists(*c.AvatarPath)
		}
		if c.WelcomePath != nil && *c.WelcomePath != "" {
			row.WelcomeOK = fileExists(*c.WelcomePath)
		}
		if c.LegacyConvertedAt != nil {
			row.ConvertedAt = c.LegacyConvertedAt.UTC().Format(time.RFC3339)
		}
		if c.LegacyConvertedTo != nil {
			row.ConvertedCardID = c.LegacyConvertedTo
			if v2, err := s.store.GetCard(r.Context(), *c.LegacyConvertedTo); err == nil {
				row.ConvertedCardURL = s.cardPublicURL(v2)
			}
		}
		out = append(out, row)
	}
	static := map[string]bool{}
	for _, f := range []string{"proxy.pac", "sign.html"} {
		static[f] = fileExists(filepath.Join(s.cfg.LegacyStaticRoot, f))
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"cards": out, "static_files": static})
}

// publicLive reports whether the historical URL still serves a card (legacy or converted v2).
func publicLive(c *models.ContactCard) bool {
	if !c.Live() {
		return false
	}
	return true
}

func (s *Server) loadLegacyAdminCard(w http.ResponseWriter, r *http.Request) (*models.ContactCard, bool) {
	id, ok := uuidParam(r, "cardID")
	if !ok {
		notFound(w)
		return nil, false
	}
	c, err := s.store.GetCard(r.Context(), id)
	if err != nil || c.Source != models.SourceLegacyImport {
		notFound(w)
		return nil, false
	}
	return c, true
}

func (s *Server) handleAdminLegacyAssign(w http.ResponseWriter, r *http.Request) {
	c, ok := s.loadLegacyAdminCard(w, r)
	if !ok {
		return
	}
	var body struct {
		OrganizationID uuid.UUID  `json:"organization_id"`
		OwnerUserID    *uuid.UUID `json:"owner_user_id"`
	}
	if err := readJSON(r, &body); err != nil || body.OrganizationID == uuid.Nil {
		badRequest(w, "organisation requise")
		return
	}
	if err := s.store.LegacyAssignCard(r.Context(), c.ID, store.LegacyAssign{OrganizationID: body.OrganizationID, OwnerUserID: body.OwnerUserID}); err != nil {
		s.storeError(w, r, err)
		return
	}
	s.audit(r, "admin.legacy_assigned", "card", c.ID.String(), &body.OrganizationID, map[string]interface{}{"public_id": c.PublicID})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleAdminLegacyConvertPreview(w http.ResponseWriter, r *http.Request) {
	c, ok := s.loadLegacyAdminCard(w, r)
	if !ok {
		return
	}
	pv, err := s.store.LegacyConvertPreview(r.Context(), c.ID)
	if err != nil {
		s.storeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, pv.ForJSON())
}

func (s *Server) handleAdminLegacyConvert(w http.ResponseWriter, r *http.Request) {
	c, ok := s.loadLegacyAdminCard(w, r)
	if !ok {
		return
	}
	var body struct {
		OrganizationID *uuid.UUID `json:"organization_id"`
		OwnerUserID    *uuid.UUID `json:"owner_user_id"`
	}
	if err := readJSONObject(r, &body); err != nil {
		badRequest(w, "requête invalide")
		return
	}
	v2, pv, err := s.store.LegacyConvert(r.Context(), store.LegacyConvertInput{
		LegacyCardID: c.ID, UploadDir: s.cfg.UploadDir, OrganizationID: body.OrganizationID, OwnerUserID: body.OwnerUserID,
	})
	if err != nil {
		s.storeError(w, r, err)
		return
	}
	s.audit(r, "admin.legacy_converted", "card", c.ID.String(), &v2.OrganizationID, map[string]interface{}{
		"public_id": c.PublicID, "v2_id": v2.ID.String(), "v2_public_id": v2.PublicID,
	})
	writeJSON(w, http.StatusOK, map[string]interface{}{"status": "ok", "card": v2, "preview": pv.ForJSON()})
}

func (s *Server) handleAdminLegacyRevert(w http.ResponseWriter, r *http.Request) {
	c, ok := s.loadLegacyAdminCard(w, r)
	if !ok {
		return
	}
	if err := s.store.LegacyRevert(r.Context(), c.ID); err != nil {
		s.storeError(w, r, err)
		return
	}
	s.audit(r, "admin.legacy_reverted", "card", c.ID.String(), &c.OrganizationID, map[string]interface{}{"public_id": c.PublicID})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
