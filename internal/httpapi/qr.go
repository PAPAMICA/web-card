package httpapi

import (
	"encoding/base64"
	"encoding/json"
	"image"
	"net/http"
	"os"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/qrstyle"
)

func (s *Server) qrData(c *models.ContactCard) string { return s.cardPublicURL(c) + "?src=qr" }

// qrLogoFile returns the image placed at the centre of the code, if the style asks for one.
func (s *Server) qrLogoFile(r *http.Request, c *models.ContactCard, st qrstyle.Style) string {
	switch st.Logo {
	case "logo":
		bg := st.Background
		if st.Transparent {
			bg = "#ffffff"
		}
		return s.logoFileOn(c, s.brandOf(r, c.OrganizationID), bg)
	case "avatar":
		if c.AvatarPath != nil {
			return *c.AvatarPath
		}
	}
	return ""
}

func decodeImageFile(path string) image.Image {
	if path == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil
	}
	return img
}

func dataURI(path string) string {
	b, err := os.ReadFile(path)
	if err != nil || len(b) == 0 {
		return ""
	}
	return "data:" + http.DetectContentType(b) + ";base64," + base64.StdEncoding.EncodeToString(b)
}

func (s *Server) writeQR(w http.ResponseWriter, r *http.Request, c *models.ContactCard, st qrstyle.Style, format string, cache string) {
	w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
	logo := s.qrLogoFile(r, c, st)
	name := "qr-" + c.PublicID
	if c.Slug != nil && *c.Slug != "" {
		name = "qr-" + *c.Slug
	}
	if format == "svg" {
		b, err := qrstyle.SVG(s.qrData(c), st, dataURI(logo))
		if err != nil {
			s.internalError(w, r, err)
			return
		}
		w.Header().Set("Content-Type", "image/svg+xml")
		// The SVG only embeds a data: logo; scripts are impossible either way.
		w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src data:; style-src 'unsafe-inline'; sandbox")
		w.Header().Set("Cache-Control", cache)
		if r.URL.Query().Get("download") == "1" {
			w.Header().Set("Content-Disposition", `attachment; filename="`+name+`.svg"`)
		}
		_, _ = w.Write(b)
		return
	}
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	if size < 128 || size > 2048 {
		size = 512
	}
	b, err := qrstyle.PNG(s.qrData(c), st, size, decodeImageFile(logo))
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", cache)
	if r.URL.Query().Get("download") == "1" {
		w.Header().Set("Content-Disposition", `attachment; filename="`+name+`.png"`)
	}
	_, _ = w.Write(b)
}

// publicStyle is the saved style of the card; the historical fg/bg query
// parameters still override the colours when they keep the code readable.
func (s *Server) publicStyle(r *http.Request, c *models.ContactCard) qrstyle.Style {
	st := qrstyle.Parse(c.QRStyle, c.Color1)
	q := r.URL.Query()
	if q.Get("fg") != "" || q.Get("bg") != "" {
		o := st
		if fg := q.Get("fg"); fg != "" {
			o.Color, o.Color2, o.EyeFrame, o.EyeCenter, o.Gradient = "#"+trimHash(fg), "#"+trimHash(fg), "#"+trimHash(fg), "#"+trimHash(fg), "none"
		}
		if bg := q.Get("bg"); bg != "" {
			o.Background, o.Transparent = "#"+trimHash(bg), false
		}
		if o.Validate() == nil {
			st = o
		}
	}
	return st
}

func trimHash(s string) string {
	for len(s) > 0 && s[0] == '#' {
		s = s[1:]
	}
	return s
}

func (s *Server) handlePublicQR(w http.ResponseWriter, r *http.Request, c *models.ContactCard) {
	s.writeQR(w, r, c, s.publicStyle(r, c), "png", "public, max-age=600")
}

func (s *Server) handlePublicQRSVG(w http.ResponseWriter, r *http.Request, c *models.ContactCard) {
	s.writeQR(w, r, c, s.publicStyle(r, c), "svg", "public, max-age=600")
}

// handleCardQR renders the designer preview and exports. ?style= carries an
// unsaved style; without it the saved style is used.
func (s *Server) handleCardQR(w http.ResponseWriter, r *http.Request) {
	c, _, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	format := chi.URLParam(r, "format")
	if format != "png" && format != "svg" {
		notFound(w)
		return
	}
	st := qrstyle.Parse(c.QRStyle, c.Color1)
	if raw := r.URL.Query().Get("style"); raw != "" {
		var in qrstyle.Style
		if json.Unmarshal([]byte(raw), &in) != nil || in.Validate() != nil {
			jsonError(w, http.StatusBadRequest, "qr_unreadable", "style de QR code invalide ou illisible")
			return
		}
		st = in
	}
	s.writeQR(w, r, c, st, format, "private, no-store")
}

func (s *Server) handleSetQRStyle(w http.ResponseWriter, r *http.Request) {
	c, _, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	var st qrstyle.Style
	if err := readJSON(r, &st); err != nil {
		badRequest(w, "requête invalide")
		return
	}
	if err := st.Validate(); err != nil {
		jsonError(w, http.StatusBadRequest, "qr_unreadable", err.Error())
		return
	}
	raw, _ := json.Marshal(st)
	if err := s.store.SetCardQRStyle(r.Context(), c.ID, raw); err != nil {
		s.storeError(w, r, err)
		return
	}
	s.audit(r, "card.qr_style", "card", c.ID.String(), &c.OrganizationID, nil)
	writeJSON(w, http.StatusOK, st)
}
