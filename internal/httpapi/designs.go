package httpapi

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/carddata"
	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/store"
	"github.com/PAPAMICA/web-card/internal/upload"
)

type designView struct {
	*store.Design
	Logo     string `json:"logo,omitempty"`
	LogoDark string `json:"logo_dark,omitempty"`
	Banner   string `json:"banner,omitempty"`
}

func designAssetURL(d *store.Design, path *string) string {
	if path == nil || *path == "" {
		return ""
	}
	return "/api/designs/" + d.ID.String() + "/" + strings.TrimSuffix(filepath.Base(*path), filepath.Ext(*path)) + "?v=" + d.UpdatedAt.Format("20060102150405")
}

func viewDesign(d *store.Design) designView {
	v := designView{Design: d}
	if d.IncludeLogo {
		v.Logo = designAssetURL(d, d.LogoPath)
		v.LogoDark = designAssetURL(d, d.LogoDarkPath)
	}
	if d.IncludeBanner {
		v.Banner = designAssetURL(d, d.BannerPath)
	}
	return v
}

func (s *Server) handleListDesigns(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r.Context())
	list, err := s.store.ListDesigns(r.Context(), u.ID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	out := make([]designView, 0, len(list))
	for i := range list {
		out = append(out, viewDesign(&list[i]))
	}
	writeJSON(w, http.StatusOK, out)
}

// loadDesign returns the design of the current user; other users' designs are not found.
func (s *Server) loadDesign(w http.ResponseWriter, r *http.Request) (*store.Design, bool) {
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
	u := userFromCtx(r.Context())
	if d.OwnerUserID != u.ID && !u.IsSuperAdmin {
		notFound(w)
		return nil, false
	}
	return d, true
}

type designInput struct {
	Name          *string `json:"name"`
	FromCardID    string  `json:"from_card_id"`
	Theme         *string `json:"theme"`
	ColorMode     *string `json:"color_mode"`
	Color1        *string `json:"color1"`
	Color2        *string `json:"color2"`
	AccentColor   *string `json:"accent_color"`
	FontFamily    *string `json:"font_family"`
	IncludeLogo   *bool   `json:"include_logo"`
	IncludeBanner *bool   `json:"include_banner"`
}

func (in designInput) apply(d *store.Design) error {
	if in.Name != nil {
		d.Name = trimLen(strings.TrimSpace(*in.Name), 60)
	}
	if in.Theme != nil {
		if !carddata.ValidTheme(*in.Theme) {
			return validationError("thème inconnu")
		}
		d.Theme = *in.Theme
	}
	if in.ColorMode != nil {
		switch *in.ColorMode {
		case "light", "dark", "auto":
			d.ColorMode = *in.ColorMode
		default:
			return validationError("mode de couleur invalide")
		}
	}
	for _, f := range []struct {
		in  *string
		out *string
	}{{in.Color1, &d.Color1}, {in.Color2, &d.Color2}} {
		if f.in == nil {
			continue
		}
		if !carddata.ValidHexColor(*f.in) {
			return validationError("couleur invalide")
		}
		*f.out = strings.ToLower(*f.in)
	}
	if in.AccentColor != nil {
		if *in.AccentColor != "" && !carddata.ValidHexColor(*in.AccentColor) {
			return validationError("couleur d'accent invalide")
		}
		d.AccentColor = strings.ToLower(*in.AccentColor)
	}
	if in.FontFamily != nil {
		if !carddata.ValidFont(*in.FontFamily) {
			return validationError("police inconnue")
		}
		d.FontFamily = *in.FontFamily
	}
	if in.IncludeLogo != nil {
		d.IncludeLogo = *in.IncludeLogo
	}
	if in.IncludeBanner != nil {
		d.IncludeBanner = *in.IncludeBanner
	}
	if d.Name == "" {
		return validationError("nom requis")
	}
	return nil
}

func (s *Server) designDir(id uuid.UUID) string {
	return filepath.Join(s.cfg.UploadDir, "designs", id.String())
}

// copyImage re-encodes an existing upload into dir/kind.(png|jpg).
func (s *Server) copyImage(src, dir, kind string) (string, error) {
	f, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer f.Close()
	return upload.SaveSafeImage(f, dir, kind, imageKinds[kind], s.cfg.MaxUploadBytes)
}

func (s *Server) handleCreateDesign(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r.Context())
	var in designInput
	if err := readJSON(r, &in); err != nil {
		badRequest(w, "requête invalide")
		return
	}
	d := store.Design{OwnerUserID: u.ID, Theme: "modern", ColorMode: "light", Color1: "#1d4ed8", Color2: "#0ea5e9", FontFamily: "system"}
	var src *models.ContactCard
	if in.FromCardID != "" {
		id, err := uuid.Parse(in.FromCardID)
		if err != nil {
			badRequest(w, "carte inconnue")
			return
		}
		c, ok := s.editableCard(r, id)
		if !ok {
			notFound(w)
			return
		}
		src = c
		d.Theme, d.ColorMode, d.Color1, d.Color2, d.AccentColor, d.FontFamily = c.Theme, c.ColorMode, c.Color1, c.Color2, c.AccentColor, c.FontFamily
		d.IncludeLogo = c.LogoPath != nil && *c.LogoPath != ""

		d.IncludeBanner = c.BannerPath != nil && *c.BannerPath != ""
	}
	if err := in.apply(&d); err != nil {
		badRequest(w, err.Error())
		return
	}
	if src != nil {
		orgID := src.OrganizationID
		d.OrganizationID = &orgID
	}
	created, err := s.store.CreateDesign(r.Context(), d)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if src != nil {
		if s.snapshotDesignImages(created, src) {
			_ = s.store.UpdateDesign(r.Context(), *created)
			created, _ = s.store.GetDesign(r.Context(), created.ID)
		}
	}
	s.audit(r, "design.created", "design", created.ID.String(), nil, map[string]interface{}{"name": created.Name})
	writeJSON(w, http.StatusCreated, viewDesign(created))
}

// snapshotDesignImages copies the card's logo and banner into the design folder.
func (s *Server) snapshotDesignImages(d *store.Design, c *models.ContactCard) bool {
	changed := false
	for _, it := range []struct {
		src  *string
		dst  **string
		kind string
	}{{c.LogoPath, &d.LogoPath, "logo"}, {c.LogoDarkPath, &d.LogoDarkPath, "logo_dark"}, {c.BannerPath, &d.BannerPath, "banner"}} {
		if it.src == nil || *it.src == "" {
			if it.kind == "logo_dark" && c.LogoPath != nil && *c.LogoPath != "" {
				*it.dst = nil
				changed = true
			}
			continue
		}
		p, err := s.copyImage(*it.src, s.designDir(d.ID), it.kind)
		if err != nil {
			s.log.Warn("copie d'image du design impossible", "design", d.ID, "err", err)
			continue
		}
		*it.dst = &p
		changed = true
	}
	return changed
}

// editableCard loads a card the current user may edit (same rules as loadCard).
func (s *Server) editableCard(r *http.Request, id uuid.UUID) (*models.ContactCard, bool) {
	c, err := s.store.GetCard(r.Context(), id)
	if err != nil || c.DeletedAt != nil {
		return nil, false
	}
	acc, err := s.orgAccessFor(r, c.OrganizationID)
	if err != nil || !canEditCard(userFromCtx(r.Context()), acc, c) {
		return nil, false
	}
	return c, true
}

func (s *Server) handleUpdateDesign(w http.ResponseWriter, r *http.Request) {
	d, ok := s.loadDesign(w, r)
	if !ok {
		return
	}
	var in designInput
	if err := readJSON(r, &in); err != nil {
		badRequest(w, "requête invalide")
		return
	}
	if err := in.apply(d); err != nil {
		badRequest(w, err.Error())
		return
	}
	if in.FromCardID != "" {
		if id, err := uuid.Parse(in.FromCardID); err == nil {
			if c, ok := s.editableCard(r, id); ok {
				s.snapshotDesignImages(d, c)
			}
		}
	}
	if err := s.store.UpdateDesign(r.Context(), *d); err != nil {
		s.storeError(w, r, err)
		return
	}
	updated, _ := s.store.GetDesign(r.Context(), d.ID)
	n := s.propagateDesign(r, updated)
	s.audit(r, "design.updated", "design", d.ID.String(), nil, map[string]interface{}{"cards": n})
	writeJSON(w, http.StatusOK, viewDesign(updated))
}

// propagateDesign re-applies the design to every linked card the user can still edit.
func (s *Server) propagateDesign(r *http.Request, d *store.Design) int {
	ids, err := s.store.LinkedCardIDs(r.Context(), d.ID)
	if err != nil {
		return 0
	}
	n := 0
	for _, id := range ids {
		c, ok := s.editableCard(r, id)
		if !ok {
			continue
		}
		if s.applyDesignTo(r, d, c) == nil {
			n++
		}
	}
	return n
}

func (s *Server) applyDesignTo(r *http.Request, d *store.Design, c *models.ContactCard) error {
	return s.applyDesignToCtx(r.Context(), d, c)
}

func (s *Server) applyDesignToCtx(ctx context.Context, d *store.Design, c *models.ContactCard) error {
	if err := s.store.ApplyDesign(ctx, c.ID, d); err != nil {
		return err
	}
	dir := filepath.Join(s.cfg.UploadDir, "cards", c.PublicID)
	for _, it := range []struct {
		on   bool
		src  *string
		kind string
	}{{d.IncludeLogo, d.LogoPath, "logo"}, {d.IncludeLogo, d.LogoDarkPath, "logo_dark"}, {d.IncludeBanner, d.BannerPath, "banner"}} {
		if !it.on {
			continue
		}
		if it.src == nil || *it.src == "" {
			if it.kind == "logo_dark" && d.LogoPath != nil && *d.LogoPath != "" && c.LogoDarkPath != nil {
				if err := s.store.SetCardAsset(ctx, c.ID, it.kind, nil, ""); err != nil {
					return err
				}
			}
			continue
		}
		p, err := s.copyImage(*it.src, dir, it.kind)
		if err != nil {
			s.log.Warn("copie d'image du design impossible", "card", c.PublicID, "err", err)
			continue
		}
		if err := s.store.SetCardAsset(ctx, c.ID, it.kind, &p, upload.PublicURL(c.PublicID, filepath.Base(p))); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) handleApplyDesign(w http.ResponseWriter, r *http.Request) {
	d, ok := s.loadDesign(w, r)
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
		c, ok := s.editableCard(r, id)
		if !ok {
			notFound(w)
			return
		}
		cards = append(cards, c)
	}
	for _, c := range cards {
		if err := s.applyDesignTo(r, d, c); err != nil {
			s.internalError(w, r, err)
			return
		}
		s.audit(r, "design.applied", "card", c.ID.String(), &c.OrganizationID, map[string]interface{}{"design": d.ID.String()})
	}
	updated, _ := s.store.GetDesign(r.Context(), d.ID)
	writeJSON(w, http.StatusOK, map[string]interface{}{"design": viewDesign(updated), "applied": len(cards)})
}

func (s *Server) handleDeleteDesign(w http.ResponseWriter, r *http.Request) {
	d, ok := s.loadDesign(w, r)
	if !ok {
		return
	}
	if err := s.store.DeleteDesign(r.Context(), d.ID); err != nil {
		s.storeError(w, r, err)
		return
	}
	_ = os.RemoveAll(s.designDir(d.ID))
	s.audit(r, "design.deleted", "design", d.ID.String(), nil, map[string]interface{}{"name": d.Name})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleDesignAsset(w http.ResponseWriter, r *http.Request) {
	id, ok := uuidParam(r, "designID")
	if !ok {
		notFound(w)
		return
	}
	d, err := s.store.GetDesign(r.Context(), id)
	if err != nil {
		s.storeError(w, r, err)
		return
	}
	u := userFromCtx(r.Context())
	if d.OwnerUserID != u.ID && !u.IsSuperAdmin {
		notFound(w)
		return
	}
	var p *string
	switch chi.URLParam(r, "kind") {
	case "logo":
		p = d.LogoPath
	case "logo_dark":
		p = d.LogoDarkPath
	case "banner":
		p = d.BannerPath
	}
	if p == nil || *p == "" {
		notFound(w)
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=3600")
	http.ServeFile(w, r, *p)
}

func (s *Server) handleUnlinkDesign(w http.ResponseWriter, r *http.Request) {
	c, acc, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	if err := s.store.UnlinkDesign(r.Context(), c.ID); err != nil {
		s.internalError(w, r, err)
		return
	}
	s.audit(r, "design.unlinked", "card", c.ID.String(), &c.OrganizationID, nil)
	updated, _ := s.store.GetCard(r.Context(), c.ID)
	writeJSON(w, http.StatusOK, s.viewCard(r, updated, acc))
}
