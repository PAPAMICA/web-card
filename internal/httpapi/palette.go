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

	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/palette"
)

// logoFile returns the logo used by the card: its own upload or, failing that, the organisation brand logo.
func (s *Server) logoFile(c *models.ContactCard, brand *models.OrgBrand) string {
	if brand != nil && brand.LogoURL != "" && (brand.LockLogo || c.LogoPath == nil || *c.LogoPath == "") {
		name := filepath.Base(strings.SplitN(brand.LogoURL, "?", 2)[0])
		return filepath.Join(s.cfg.UploadDir, "brand", c.OrganizationID.String(), name)
	}
	if c.LogoPath != nil {
		return *c.LogoPath
	}
	return ""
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
