package httpapi

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/store"
)

type adminDesignView struct {
	designView
	OrganizationID string `json:"organization_id"`
	OrgName        string `json:"organization_name,omitempty"`
}

func viewAdminDesign(d *store.Design, orgName string) adminDesignView {
	v := adminDesignView{designView: viewDesign(d), OrgName: orgName}
	if d.OrganizationID != nil {
		v.OrganizationID = d.OrganizationID.String()
	}
	return v
}

func (s *Server) loadDesignAdmin(w http.ResponseWriter, r *http.Request) (*store.Design, bool) {
	id, ok := uuidParam(r, "designID")
	if !ok {
		notFound(w)
		return nil, false
	}
	d, err := s.store.GetDesign(r.Context(), id)
	if err != nil {
		s.storeError(w, r, err)
		return nil, false
	}
	return d, true
}

func (s *Server) handleAdminListDesigns(w http.ResponseWriter, r *http.Request) {
	var orgFilter *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("org_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			badRequest(w, "organisation inconnue")
			return
		}
		orgFilter = &id
	}
	list, err := s.store.AdminListDesigns(r.Context(), orgFilter, r.URL.Query().Get("q"))
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	out := make([]adminDesignView, 0, len(list))
	for i := range list {
		name := ""
		if list[i].OrganizationID != nil {
			if o, err := s.store.GetOrganization(r.Context(), *list[i].OrganizationID); err == nil {
				name = o.Name
			}
		}
		out = append(out, viewAdminDesign(&list[i], name))
	}
	writeJSON(w, http.StatusOK, out)
}

func uniqueDesignName(ctx context.Context, st *store.Store, orgID uuid.UUID, base string, exclude uuid.UUID) (string, error) {
	base = trimLen(strings.TrimSpace(base), 60)
	if base == "" {
		base = "Thème"
	}
	candidates := []string{base, base + " (copie)"}
	for i := 2; i < 50; i++ {
		candidates = append(candidates, base+" ("+strconv.Itoa(i)+")")
	}
	for _, name := range candidates {
		taken, err := st.DesignNameTakenInOrg(ctx, orgID, name, exclude)
		if err != nil {
			return "", err
		}
		if !taken {
			return name, nil
		}
	}
	return base + " (" + uuid.NewString()[:8] + ")", nil
}

func (s *Server) designOrgID(ctx context.Context, d *store.Design) (*uuid.UUID, error) {
	if d.OrganizationID != nil {
		return d.OrganizationID, nil
	}
	ids, err := s.store.LinkedCardIDs(ctx, d.ID)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		c, err := s.store.GetCard(ctx, id)
		if err != nil || c.DeletedAt != nil {
			continue
		}
		org := c.OrganizationID
		return &org, nil
	}
	return nil, nil
}

// cloneDesignDeep copies a design row and its asset files into targetOrg with a fresh ID.
func (s *Server) cloneDesignDeep(ctx context.Context, src *store.Design, targetOrg uuid.UUID, name string) (*store.Design, error) {
	name, err := uniqueDesignName(ctx, s.store, targetOrg, name, uuid.Nil)
	if err != nil {
		return nil, err
	}
	dup := *src
	dup.OrganizationID = &targetOrg
	dup.Name = name
	dup.LogoPath, dup.LogoDarkPath, dup.BannerPath = nil, nil, nil
	created, err := s.store.CreateDesign(ctx, dup)
	if err != nil {
		return nil, err
	}
	if s.copyDesignAssetFiles(src, created) {
		_ = s.store.UpdateDesign(ctx, *created)
		created, _ = s.store.GetDesign(ctx, created.ID)
	}
	return created, nil
}

func (s *Server) copyDesignAssetFiles(src, dst *store.Design) bool {
	changed := false
	dstDir := s.designDir(dst.ID)
	_ = os.MkdirAll(dstDir, 0o755)
	for _, it := range []struct {
		src  *string
		dst  **string
		kind string
	}{
		{src: src.LogoPath, dst: &dst.LogoPath, kind: "logo"},
		{src: src.LogoDarkPath, dst: &dst.LogoDarkPath, kind: "logo_dark"},
		{src: src.BannerPath, dst: &dst.BannerPath, kind: "banner"},
	} {
		if it.src == nil || *it.src == "" {
			continue
		}
		from := *it.src
		if _, err := os.Stat(from); err != nil {
			from = filepath.Join(s.designDir(src.ID), filepath.Base(from))
		}
		p, err := s.copyImage(from, dstDir, it.kind)
		if err != nil {
			s.log.Warn("copie d'asset design impossible", "design", dst.ID, "kind", it.kind, "err", err)
			continue
		}
		*it.dst = &p
		changed = true
	}
	return changed
}

func (s *Server) handleAdminCloneDesign(w http.ResponseWriter, r *http.Request) {
	src, ok := s.loadDesignAdmin(w, r)
	if !ok {
		return
	}
	var body struct {
		TargetOrgID string `json:"target_org_id"`
		Name        string `json:"name"`
	}
	if err := readJSON(r, &body); err != nil || strings.TrimSpace(body.TargetOrgID) == "" {
		badRequest(w, "organisation cible requise")
		return
	}
	targetOrg, err := uuid.Parse(body.TargetOrgID)
	if err != nil {
		badRequest(w, "organisation inconnue")
		return
	}
	if _, err := s.store.GetOrganization(r.Context(), targetOrg); err != nil {
		s.storeError(w, r, err)
		return
	}
	baseName := body.Name
	if baseName == "" {
		baseName = src.Name
	}
	created, err := s.cloneDesignDeep(r.Context(), src, targetOrg, baseName)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	s.audit(r, "admin.design_cloned", "design", created.ID.String(), &targetOrg, map[string]interface{}{
		"source": src.ID.String(), "name": created.Name,
	})
	writeJSON(w, http.StatusCreated, viewAdminDesign(created, ""))
}

// handleAdminMoveDesign moves a design to another org. Cards in the source org that
// still reference it are re-linked to a deep copy left in the source org so their
// public URLs and linked behaviour stay intact (no cross-org design references).
func (s *Server) handleAdminMoveDesign(w http.ResponseWriter, r *http.Request) {
	src, ok := s.loadDesignAdmin(w, r)
	if !ok {
		return
	}
	var body struct {
		TargetOrgID string `json:"target_org_id"`
	}
	if err := readJSON(r, &body); err != nil || strings.TrimSpace(body.TargetOrgID) == "" {
		badRequest(w, "organisation cible requise")
		return
	}
	targetOrg, err := uuid.Parse(body.TargetOrgID)
	if err != nil {
		badRequest(w, "organisation inconnue")
		return
	}
	if _, err := s.store.GetOrganization(r.Context(), targetOrg); err != nil {
		s.storeError(w, r, err)
		return
	}
	sourceOrg, err := s.designOrgID(r.Context(), src)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if sourceOrg != nil && *sourceOrg == targetOrg {
		badRequest(w, "le thème est déjà dans cette organisation")
		return
	}
	ctx := r.Context()
	var leftover *uuid.UUID
	if sourceOrg != nil {
		n, err := s.store.CountLinkedCardsInOrg(ctx, src.ID, *sourceOrg)
		if err != nil {
			s.internalError(w, r, err)
			return
		}
		if n > 0 {
			clone, err := s.cloneDesignDeep(ctx, src, *sourceOrg, src.Name)
			if err != nil {
				s.internalError(w, r, err)
				return
			}
			if err := s.store.RelinkDesignInOrg(ctx, src.ID, clone.ID, *sourceOrg); err != nil {
				s.internalError(w, r, err)
				return
			}
			leftover = &clone.ID
		}
	}
	name, err := uniqueDesignName(ctx, s.store, targetOrg, src.Name, src.ID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	src.OrganizationID = &targetOrg
	src.Name = name
	if err := s.store.UpdateDesignOrg(ctx, src.ID, targetOrg, name); err != nil {
		s.internalError(w, r, err)
		return
	}
	updated, _ := s.store.GetDesign(ctx, src.ID)
	meta := map[string]interface{}{"target_org": targetOrg.String(), "name": name}
	if leftover != nil {
		meta["source_org_copy"] = leftover.String()
	}
	if sourceOrg != nil {
		meta["source_org"] = sourceOrg.String()
	}
	s.audit(r, "admin.design_moved", "design", src.ID.String(), &targetOrg, meta)
	writeJSON(w, http.StatusOK, viewAdminDesign(updated, ""))
}

func (s *Server) handleAdminApplyDesign(w http.ResponseWriter, r *http.Request) {
	d, ok := s.loadDesignAdmin(w, r)
	if !ok {
		return
	}
	var body struct {
		CardIDs []string `json:"card_ids"`
	}
	if err := readJSON(r, &body); err != nil || len(body.CardIDs) == 0 || len(body.CardIDs) > 500 {
		badRequest(w, "sélectionnez au moins une carte")
		return
	}
	cards := make([]*models.ContactCard, 0, len(body.CardIDs))
	for _, raw := range body.CardIDs {
		id, err := uuid.Parse(raw)
		if err != nil {
			badRequest(w, "carte inconnue")
			return
		}
		c, err := s.store.GetCard(r.Context(), id)
		if err != nil || c.DeletedAt != nil || c.IsLegacy() {
			notFound(w)
			return
		}
		cards = append(cards, c)
	}
	applied := 0
	clonedPerOrg := make(map[uuid.UUID]uuid.UUID)
	ctx := r.Context()
	for _, c := range cards {
		designForCard := d
		if d.OrganizationID == nil || *d.OrganizationID != c.OrganizationID {
			if id, ok := clonedPerOrg[c.OrganizationID]; ok {
				if cd, err := s.store.GetDesign(ctx, id); err == nil {
					designForCard = cd
				}
			} else {
				clone, err := s.cloneDesignDeep(ctx, d, c.OrganizationID, d.Name)
				if err != nil {
					s.internalError(w, r, err)
					return
				}
				clonedPerOrg[c.OrganizationID] = clone.ID
				designForCard = clone
			}
		}
		if err := s.applyDesignToCtx(ctx, designForCard, c); err != nil {
			s.internalError(w, r, err)
			return
		}
		s.audit(r, "admin.design_applied", "card", c.ID.String(), &c.OrganizationID, map[string]interface{}{
			"design": designForCard.ID.String(), "source_design": d.ID.String(),
		})
		applied++
	}
	updated, _ := s.store.GetDesign(ctx, d.ID)
	writeJSON(w, http.StatusOK, map[string]interface{}{"design": viewAdminDesign(updated, ""), "applied": applied})
}
