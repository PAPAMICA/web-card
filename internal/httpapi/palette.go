package httpapi

import (
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	_ "golang.org/x/image/webp"

	"github.com/PAPAMICA/web-card/internal/logos"
	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/palette"
)

// usesBrandLogo reports whether the card shows the organisation logo instead of its own.
func usesBrandLogo(c *models.ContactCard, brand *models.OrgBrand) bool {
	if brand == nil || brand.LogoURL == "" {
		return false
	}
	if brand.LockLogo {
		return true
	}
	if c.LogoPath != nil && *c.LogoPath != "" {
		return false
	}
	if c.LogoMode == models.LogoModeNone {
		return false
	}
	return true
}

func cardHasOwnLogo(c *models.ContactCard) bool {
	return c.LogoPath != nil && *c.LogoPath != ""
}

// logoFiles returns the regular and dark-background logo files of the card:
// its own uploads or, failing that, the organisation brand logos. The dark
// variant always comes from the same source as the regular one.
func (s *Server) logoFiles(c *models.ContactCard, brand *models.OrgBrand) (light, dark string) {
	if usesBrandLogo(c, brand) {
		dir := filepath.Join(s.cfg.UploadDir, "brand", c.OrganizationID.String())
		light = filepath.Join(dir, filepath.Base(strings.SplitN(brand.LogoURL, "?", 2)[0]))
		if brand.LogoDarkURL != "" {
			dark = filepath.Join(dir, filepath.Base(strings.SplitN(brand.LogoDarkURL, "?", 2)[0]))
		}
		return light, dark
	}
	if c.LogoPath != nil {
		light = *c.LogoPath
	}
	if c.LogoDarkPath != nil {
		dark = *c.LogoDarkPath
	}
	return light, dark
}

// logoFile returns the regular logo used by the card.
func (s *Server) logoFile(c *models.ContactCard, brand *models.OrgBrand) string {
	light, _ := s.logoFiles(c, brand)
	return light
}

// logoFileOn returns the logo suited to the background colour bg.
func (s *Server) logoFileOn(c *models.ContactCard, brand *models.OrgBrand, bg string) string {
	light, dark := s.logoFiles(c, brand)
	return logos.Pick(light, dark, bg)
}

type paletteResponse struct {
	Source string `json:"source"`
	palette.Suggestion
}

func (s *Server) handleCardPalette(w http.ResponseWriter, r *http.Request) {
	c, _, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	src := r.URL.Query().Get("source")
	var file string
	switch src {
	case "avatar":
		if c.AvatarPath != nil {
			file = *c.AvatarPath
		}
	case "banner":
		if c.BannerPath != nil {
			file = *c.BannerPath
		}
	default:
		src = "logo"
		file = s.logoFile(c, s.brandOf(r, c.OrganizationID))
	}
	if file == "" {
		writeJSON(w, http.StatusOK, paletteResponse{Source: src, Suggestion: palette.Suggestion{Colors: []string{}}})
		return
	}
	f, err := os.Open(file)
	if err != nil {
		writeJSON(w, http.StatusOK, paletteResponse{Source: src, Suggestion: palette.Suggestion{Colors: []string{}}})
		return
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		jsonError(w, http.StatusUnprocessableEntity, "invalid", "image illisible")
		return
	}
	writeJSON(w, http.StatusOK, paletteResponse{Source: src, Suggestion: palette.Suggest(palette.Extract(img, 6))})
}
