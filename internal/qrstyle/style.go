// Package qrstyle renders styled QR codes (module shapes, separate colours for
// the data modules, the finder frames and the finder centres, gradients, logo)
// to PNG and SVG from the same geometry, so every export matches the preview.
package qrstyle

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/PAPAMICA/web-card/internal/palette"
)

// MinContrast is the minimum WCAG contrast between every dark part and the background.
const MinContrast = 3.0

type Style struct {
	Dots        string `json:"dots"`
	Corners     string `json:"corners"`
	CornerDots  string `json:"cornerDots"`
	Color       string `json:"color"`
	Color2      string `json:"color2"`
	Gradient    string `json:"gradient"`
	EyeFrame    string `json:"eyeFrame"`
	EyeCenter   string `json:"eyeCenter"`
	Background  string `json:"background"`
	Transparent bool   `json:"transparent"`
	Margin      int    `json:"margin"`
	Logo        string `json:"logo"`
}

var (
	dotTypes    = map[string]bool{"square": true, "rounded": true, "dots": true, "classy": true, "classy-rounded": true, "extra-rounded": true}
	cornerTypes = map[string]bool{"square": true, "extra-rounded": true, "dot": true}
	centerTypes = map[string]bool{"square": true, "dot": true}
	gradients   = map[string]bool{"none": true, "linear": true, "radial": true}
	logos       = map[string]bool{"none": true, "logo": true, "avatar": true, "custom": true}
)

// Default is the style used when a card has never been customised.
func Default(color string) Style {
	// Light card colours would make an unreadable code.
	if c, ok := palette.ParseHex(color); !ok || palette.Contrast(c, palette.White) < 4.5 {
		color = "#0f172a"
	} else {
		color = c.Hex()
	}
	return Style{Dots: "rounded", Corners: "extra-rounded", CornerDots: "dot", Color: color, Color2: color, Gradient: "none",
		EyeFrame: color, EyeCenter: color, Background: "#ffffff", Margin: 12, Logo: "none"}
}

// Parse reads a stored style; missing or invalid fields fall back to Default(color).
func Parse(raw json.RawMessage, color string) Style {
	st := Default(color)
	if len(raw) == 0 {
		return st
	}
	var in map[string]json.RawMessage
	if json.Unmarshal(raw, &in) != nil {
		return st
	}
	// Styles saved by earlier front-ends used a boolean gradient flag.
	if g, ok := in["gradient"]; ok && (string(g) == "true" || string(g) == "false") {
		delete(in, "gradient")
		if string(g) == "true" {
			st.Gradient = "linear"
		}
	}
	b, _ := json.Marshal(in)
	_ = json.Unmarshal(b, &st)
	// Unset secondary colours follow the module colour.
	for k, p := range map[string]*string{"color2": &st.Color2, "eyeFrame": &st.EyeFrame, "eyeCenter": &st.EyeCenter} {
		if _, ok := in[k]; !ok {
			*p = st.Color
		}
	}
	st.normalize(color)
	return st
}

func (st *Style) normalize(color string) {
	d := Default(color)
	if !dotTypes[st.Dots] {
		st.Dots = d.Dots
	}
	if !cornerTypes[st.Corners] {
		st.Corners = d.Corners
	}
	if !centerTypes[st.CornerDots] {
		st.CornerDots = d.CornerDots
	}
	if !gradients[st.Gradient] {
		st.Gradient = "none"
	}
	if !logos[st.Logo] {
		st.Logo = "none"
	}
	fix := func(v *string, def string) {
		if c, ok := palette.ParseHex(*v); ok {
			*v = c.Hex()
		} else {
			*v = def
		}
	}
	fix(&st.Color, d.Color)
	fix(&st.Color2, st.Color)
	fix(&st.EyeFrame, st.Color)
	fix(&st.EyeCenter, st.Color)
	fix(&st.Background, d.Background)
	if st.Margin < 0 {
		st.Margin = 0
	}
	if st.Margin > 40 {
		st.Margin = 40
	}
}

// Validate checks enum values and colours strictly (used before saving).
func (st Style) Validate() error {
	if !dotTypes[st.Dots] || !cornerTypes[st.Corners] || !centerTypes[st.CornerDots] || !gradients[st.Gradient] || !logos[st.Logo] {
		return errors.New("style de QR code invalide")
	}
	for _, c := range []string{st.Color, st.Color2, st.EyeFrame, st.EyeCenter, st.Background} {
		if _, ok := palette.ParseHex(c); !ok || !strings.HasPrefix(c, "#") {
			return errors.New("couleur de QR code invalide")
		}
	}
	if st.Margin < 0 || st.Margin > 40 {
		return errors.New("marge de QR code invalide")
	}
	if !st.Scannable() {
		return errors.New("contraste insuffisant : le QR code risque de ne pas être lisible")
	}
	return nil
}

func (st Style) background() palette.RGB {
	if st.Transparent {
		return palette.White
	}
	bg, _ := palette.ParseHex(st.Background)
	return bg
}

// Contrast is the lowest contrast between a dark part (modules, gradient end, eyes) and the background.
func (st Style) Contrast() float64 {
	bg := st.background()
	parts := []string{st.Color, st.EyeFrame, st.EyeCenter}
	if st.Gradient != "none" {
		parts = append(parts, st.Color2)
	}
	minC := 21.0
	for _, p := range parts {
		c, _ := palette.ParseHex(p)
		if v := palette.Contrast(c, bg); v < minC {
			minC = v
		}
	}
	return minC
}

// Scannable requires dark parts on a lighter background with enough contrast;
// many readers fail on inverted (light on dark) codes.
func (st Style) Scannable() bool {
	bg := st.background()
	parts := []string{st.Color, st.EyeFrame, st.EyeCenter}
	if st.Gradient != "none" {
		parts = append(parts, st.Color2)
	}
	for _, p := range parts {
		c, _ := palette.ParseHex(p)
		if c.Luminance() >= bg.Luminance() {
			return false
		}
	}
	return st.Contrast() >= MinContrast
}
