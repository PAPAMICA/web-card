// Package vbackground renders PNG images server-side: virtual backgrounds for
// video calls and Open Graph preview images. Fonts are embedded (Go fonts), so no
// external resource is needed.
package vbackground

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strconv"
	"strings"
	"sync"

	"github.com/skip2/go-qrcode"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// Styles are the server-rendered designs (the editor draws the full set).
var Styles = []string{"studio", "brand"}

// legacyStyles maps the retired style ids of this endpoint.
var legacyStyles = map[string]string{"light": "studio", "dark": "studio", "gradient": "brand"}

// NormalizeStyle returns the current style for any requested id.
func NormalizeStyle(s string) string {
	if m, ok := legacyStyles[s]; ok {
		return m
	}
	if s == "brand" || s == "studio" {
		return s
	}
	return "brand"
}

type Options struct {
	Style    string
	Width    int
	Height   int
	Color1   string
	Color2   string
	Name     string
	Job      string
	Company  string
	CardURL  string
	WithQR   bool
	Logo     image.Image
	Position string // "left" (default) or "right": side where the text block sits
	Dark     bool   // dark tone of the studio style
}

var (
	fontOnce          sync.Once
	regular, boldFont *opentype.Font
)

func loadFonts() {
	fontOnce.Do(func() {
		regular, _ = opentype.Parse(goregular.TTF)
		boldFont, _ = opentype.Parse(gobold.TTF)
	})
}

func face(f *opentype.Font, size float64) font.Face {
	fc, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil
	}
	return fc
}

func ParseHex(s string, def color.RGBA) color.RGBA {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) != 6 {
		return def
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return def
	}
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
}

func lerp(a, b color.RGBA, t float64) color.RGBA {
	m := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
	return color.RGBA{m(a.R, b.R), m(a.G, b.G), m(a.B, b.B), 255}
}

func luminance(c color.RGBA) float64 {
	return 0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)
}

func fillGradient(img *image.RGBA, a, b color.RGBA) {
	bd := img.Bounds()
	w, h := float64(bd.Dx()), float64(bd.Dy())
	for y := 0; y < bd.Dy(); y++ {
		for x := 0; x < bd.Dx(); x++ {
			t := (float64(x)/w*0.65 + float64(y)/h*0.35)
			img.SetRGBA(x, y, lerp(a, b, t))
		}
	}
}

func drawText(dst *image.RGBA, f font.Face, x, y int, c color.Color, s string, maxW int) int {
	if f == nil || s == "" {
		return 0
	}
	d := &font.Drawer{Dst: dst, Src: image.NewUniform(c), Face: f}
	for d.MeasureString(s).Ceil() > maxW && len([]rune(s)) > 1 {
		r := []rune(s)
		s = string(r[:len(r)-2]) + "…"
	}
	w := d.MeasureString(s).Ceil()
	d.Dot = fixed.P(x, y)
	d.DrawString(s)
	return w
}

func textWidth(f font.Face, s string) int {
	if f == nil {
		return 0
	}
	return (&font.Drawer{Face: f}).MeasureString(s).Ceil()
}

func roundedRect(dst *image.RGBA, r image.Rectangle, radius int, c color.RGBA) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			dx, dy := 0, 0
			if x < r.Min.X+radius {
				dx = r.Min.X + radius - x
			} else if x >= r.Max.X-radius {
				dx = x - (r.Max.X - radius - 1)
			}
			if y < r.Min.Y+radius {
				dy = r.Min.Y + radius - y
			} else if y >= r.Max.Y-radius {
				dy = y - (r.Max.Y - radius - 1)
			}
			if dx*dx+dy*dy <= radius*radius {
				blend(dst, x, y, c)
			}
		}
	}
}

func blend(dst *image.RGBA, x, y int, c color.RGBA) {
	if !(image.Point{x, y}.In(dst.Bounds())) {
		return
	}
	if c.A == 255 {
		dst.SetRGBA(x, y, c)
		return
	}
	o := dst.RGBAAt(x, y)
	a := float64(c.A) / 255
	m := func(s, d uint8) uint8 { return uint8(float64(s)*a + float64(d)*(1-a)) }
	dst.SetRGBA(x, y, color.RGBA{m(c.R, o.R), m(c.G, o.G), m(c.B, o.B), 255})
}

func scaleTo(img image.Image, maxW, maxH int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w == 0 || h == 0 {
		return img
	}
	ratio := float64(maxW) / float64(w)
	if r2 := float64(maxH) / float64(h); r2 < ratio {
		ratio = r2
	}
	nw, nh := int(float64(w)*ratio), int(float64(h)*ratio)
	if nw < 1 || nh < 1 {
		return img
	}
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, xdraw.Over, nil)
	return dst
}

// GeneratePNG renders a virtual background (default 1920x1080) with the same
// composition as the editor templates: text and QR in the lower third of one
// side, logo above them, the centre left clear for the speaker.
func GeneratePNG(o Options) ([]byte, error) {
	loadFonts()
	if o.Width <= 0 || o.Height <= 0 || o.Width > 3840 || o.Height > 2160 {
		o.Width, o.Height = 1920, 1080
	}
	o.Style = NormalizeStyle(o.Style)
	W, H := o.Width, o.Height
	c1 := ParseHex(o.Color1, color.RGBA{29, 78, 216, 255})
	c2 := ParseHex(o.Color2, color.RGBA{15, 23, 42, 255})
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	white := color.RGBA{255, 255, 255, 255}
	ink := color.RGBA{17, 24, 39, 255}
	var fg, sub, accent color.RGBA
	switch {
	case o.Style == "brand":
		fillGradient(img, c1, c2)
		fg = white
		if luminance(lerp(c1, c2, 0.5)) > 170 {
			fg = ink
		}
		sub, accent = fg, fg
	case o.Dark:
		fillGradient(img, color.RGBA{24, 27, 33, 255}, color.RGBA{14, 16, 20, 255})
		fg, sub, accent = white, color.RGBA{176, 184, 196, 255}, lerp(c1, white, 0.35)
	default:
		fillGradient(img, color.RGBA{246, 246, 244, 255}, color.RGBA{232, 234, 238, 255})
		fg, sub, accent = ink, color.RGBA{82, 90, 104, 255}, c1
	}

	scale := float64(H) / 1080
	px := func(v float64) int { return int(v * scale) }
	margin := px(96)
	maxText := W * 30 / 100
	right := o.Position == "right"
	nameFace := face(boldFont, 56*scale)
	jobFace := face(regular, 30*scale)
	compFace := face(boldFont, 28*scale)

	qrSize := 0
	var qimg image.Image
	if o.WithQR && o.CardURL != "" {
		if q, err := qrcode.New(o.CardURL, qrcode.Medium); err == nil {
			q.DisableBorder = true
			qrSize = px(168)
			qimg = q.Image(qrSize)
		}
	}
	lines := []struct {
		f    font.Face
		s    string
		c    color.RGBA
		step int
	}{{nameFace, o.Name, fg, 0}, {jobFace, o.Job, sub, px(50)}, {compFace, o.Company, accent, px(44)}}
	blockH := px(56)
	for _, l := range lines[1:] {
		if l.s != "" {
			blockH += l.step
		}
	}
	bottom := H - margin
	textX := margin
	if qimg != nil && !right {
		textX = margin + qrSize + px(56)
	}
	edge := func(f font.Face, s string) int {
		if !right {
			return textX
		}
		w := min(textWidth(f, s), maxText)
		r := W - margin
		if qimg != nil {
			r -= qrSize + px(56)
		}
		return r - w
	}
	y := bottom - blockH + px(44)
	for i, l := range lines {
		if l.s == "" {
			continue
		}
		if i > 0 {
			y += l.step
		}
		drawText(img, l.f, edge(l.f, l.s), y, l.c, l.s, maxText)
	}
	ruleX := textX
	if right {
		ruleX = edge(nameFace, o.Name)
	}
	roundedRect(img, image.Rect(ruleX, bottom-blockH-px(28), ruleX+px(56), bottom-blockH-px(24)), 0, accent)
	if qimg != nil {
		pad := px(14)
		qx := margin
		if right {
			qx = W - margin - qrSize
		}
		qy := bottom - qrSize
		roundedRect(img, image.Rect(qx-pad, qy-pad, qx+qrSize+pad, qy+qrSize+pad), px(16), white)
		draw.Draw(img, image.Rect(qx, qy, qx+qrSize, qy+qrSize), qimg, image.Point{}, draw.Over)
	}
	if o.Logo != nil {
		logo := scaleTo(o.Logo, px(240), px(96))
		lb := logo.Bounds()
		x := margin
		if right {
			x = W - margin - lb.Dx()
		}
		draw.Draw(img, image.Rect(x, margin, x+lb.Dx(), margin+lb.Dy()), logo, lb.Min, draw.Over)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// OGImage renders a 1200x630 Open Graph image.
func OGImage(title, subtitle, footer, color1, color2 string) ([]byte, error) {
	loadFonts()
	W, H := 1200, 630
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	c1 := ParseHex(color1, color.RGBA{29, 78, 216, 255})
	c2 := ParseHex(color2, color.RGBA{15, 23, 42, 255})
	fillGradient(img, c1, c2)
	roundedRect(img, image.Rect(760, -260, 1500, 380), 300, color.RGBA{255, 255, 255, 22})
	white := color.RGBA{255, 255, 255, 255}
	drawText(img, face(boldFont, 68), 80, 280, white, title, 1040)
	drawText(img, face(regular, 34), 80, 345, color.RGBA{226, 232, 240, 255}, subtitle, 1040)
	drawText(img, face(boldFont, 26), 80, 560, white, footer, 1040)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func DefaultURL(base, cardID string) string {
	return fmt.Sprintf("%s/api/cards/%s/virtual-background.png", strings.TrimRight(base, "/"), cardID)
}
