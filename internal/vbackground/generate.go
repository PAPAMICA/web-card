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

var Styles = []string{"gradient", "dark", "light", "brand"}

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

// GeneratePNG renders a virtual background (default 1920x1080).
func GeneratePNG(o Options) ([]byte, error) {
	loadFonts()
	if o.Width <= 0 || o.Height <= 0 || o.Width > 3840 || o.Height > 2160 {
		o.Width, o.Height = 1920, 1080
	}
	W, H := o.Width, o.Height
	c1 := ParseHex(o.Color1, color.RGBA{2, 136, 209, 255})
	c2 := ParseHex(o.Color2, color.RGBA{30, 58, 138, 255})
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	var fg, sub color.RGBA
	switch o.Style {
	case "dark":
		fillGradient(img, color.RGBA{17, 24, 39, 255}, color.RGBA{3, 7, 18, 255})
		fg, sub = color.RGBA{255, 255, 255, 255}, lerp(c1, color.RGBA{255, 255, 255, 255}, 0.35)
	case "light":
		fillGradient(img, color.RGBA{248, 250, 252, 255}, color.RGBA{226, 232, 240, 255})
		fg, sub = color.RGBA{15, 23, 42, 255}, c1
	case "brand":
		draw.Draw(img, img.Bounds(), image.NewUniform(c1), image.Point{}, draw.Src)
		fg = color.RGBA{255, 255, 255, 255}
		if luminance(c1) > 170 {
			fg = color.RGBA{15, 23, 42, 255}
		}
		sub = fg
	default:
		fillGradient(img, c1, c2)
		fg = color.RGBA{255, 255, 255, 255}
		if luminance(lerp(c1, c2, 0.5)) > 170 {
			fg = color.RGBA{15, 23, 42, 255}
		}
		sub = fg
	}
	if o.Style != "light" {
		roundedRect(img, image.Rect(W*62/100, -H/3, W+W/4, H*45/100), H/3, color.RGBA{255, 255, 255, 18})
		roundedRect(img, image.Rect(-W/6, H*70/100, W/4, H+H/3), H/4, color.RGBA{255, 255, 255, 12})
	} else {
		roundedRect(img, image.Rect(W*62/100, -H/3, W+W/4, H*45/100), H/3, color.RGBA{c1.R, c1.G, c1.B, 30})
	}

	scale := float64(H) / 1080
	margin := int(80 * scale)
	nameFace := face(boldFont, 64*scale)
	jobFace := face(regular, 36*scale)
	compFace := face(boldFont, 30*scale)
	maxText := W * 45 / 100
	right := o.Position == "right"
	x := margin
	align := func(f font.Face, s string) int {
		if !right {
			return margin
		}
		w := textWidth(f, s)
		if w > maxText {
			w = maxText
		}
		return W - margin - w
	}
	y := margin + int(64*scale)
	if o.Logo != nil {
		logo := scaleTo(o.Logo, int(260*scale), int(110*scale))
		lb := logo.Bounds()
		if right {
			x = W - margin - lb.Dx()
		}
		draw.Draw(img, image.Rect(x, margin, x+lb.Dx(), margin+lb.Dy()), logo, lb.Min, draw.Over)
		y = margin + lb.Dy() + int(80*scale)
	}
	drawText(img, nameFace, align(nameFace, o.Name), y, fg, o.Name, maxText)
	if o.Job != "" {
		y += int(54 * scale)
		drawText(img, jobFace, align(jobFace, o.Job), y, sub, o.Job, maxText)
	}
	if o.Company != "" {
		y += int(48 * scale)
		drawText(img, compFace, align(compFace, o.Company), y, sub, o.Company, maxText)
	}
	if o.WithQR && o.CardURL != "" {
		size := int(200 * scale)
		q, err := qrcode.New(o.CardURL, qrcode.Medium)
		if err == nil {
			q.DisableBorder = true
			qimg := q.Image(size)
			pad := int(16 * scale)
			qx := W - margin - size
			if right {
				qx = margin
			}
			qy := H - margin - size
			roundedRect(img, image.Rect(qx-pad, qy-pad, qx+size+pad, qy+size+pad), int(18*scale), color.RGBA{255, 255, 255, 255})
			draw.Draw(img, image.Rect(qx, qy, qx+size, qy+size), qimg, image.Point{}, draw.Over)
		}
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
