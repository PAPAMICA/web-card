package qrstyle

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/vector"

	"github.com/PAPAMICA/web-card/internal/palette"
)

// --- geometry ---

type shape struct {
	kind    string // rect | circle | ring-rect | ring-circle
	x, y, w float64
	r       [4]float64 // corner radii (fraction of w): top-left, top-right, bottom-right, bottom-left
	part    int        // 0 data, 1 eye frame, 2 eye centre
}

func uniform(r float64) [4]float64 { return [4]float64{r, r, r, r} }

// pen abstracts the PNG rasterizer and the SVG path builder so both draw the same geometry.
type pen interface {
	move(x, y float64)
	line(x, y float64)
	cube(x1, y1, x2, y2, x, y float64)
	close()
}

type rasterPen struct {
	z *vector.Rasterizer
	u float64
}

func (p *rasterPen) move(x, y float64) { p.z.MoveTo(float32(x*p.u), float32(y*p.u)) }
func (p *rasterPen) line(x, y float64) { p.z.LineTo(float32(x*p.u), float32(y*p.u)) }
func (p *rasterPen) cube(x1, y1, x2, y2, x, y float64) {
	p.z.CubeTo(float32(x1*p.u), float32(y1*p.u), float32(x2*p.u), float32(y2*p.u), float32(x*p.u), float32(y*p.u))
}
func (p *rasterPen) close() { p.z.ClosePath() }

type svgPen struct{ b *strings.Builder }

func (p *svgPen) move(x, y float64) { fmt.Fprintf(p.b, "M%s %s", f(x), f(y)) }
func (p *svgPen) line(x, y float64) { fmt.Fprintf(p.b, "L%s %s", f(x), f(y)) }
func (p *svgPen) cube(x1, y1, x2, y2, x, y float64) {
	fmt.Fprintf(p.b, "C%s %s %s %s %s %s", f(x1), f(y1), f(x2), f(y2), f(x), f(y))
}
func (p *svgPen) close() { p.b.WriteString("Z") }

const kappa = 0.5523

// roundRect traces a rectangle with per-corner radii (absolute units), clockwise
// or counter-clockwise (rev) so that a reversed inner outline cuts a hole.
func roundRect(p pen, x, y, w, h float64, r [4]float64, rev bool) {
	tl, tr, br, bl := r[0], r[1], r[2], r[3]
	if !rev {
		p.move(x+tl, y)
		p.line(x+w-tr, y)
		if tr > 0 {
			p.cube(x+w-tr+tr*kappa, y, x+w, y+tr-tr*kappa, x+w, y+tr)
		}
		p.line(x+w, y+h-br)
		if br > 0 {
			p.cube(x+w, y+h-br+br*kappa, x+w-br+br*kappa, y+h, x+w-br, y+h)
		}
		p.line(x+bl, y+h)
		if bl > 0 {
			p.cube(x+bl-bl*kappa, y+h, x, y+h-bl+bl*kappa, x, y+h-bl)
		}
		p.line(x, y+tl)
		if tl > 0 {
			p.cube(x, y+tl-tl*kappa, x+tl-tl*kappa, y, x+tl, y)
		}
		p.close()
		return
	}
	p.move(x+tl, y)
	if tl > 0 {
		p.cube(x+tl-tl*kappa, y, x, y+tl-tl*kappa, x, y+tl)
	}
	p.line(x, y+h-bl)
	if bl > 0 {
		p.cube(x, y+h-bl+bl*kappa, x+bl-bl*kappa, y+h, x+bl, y+h)
	}
	p.line(x+w-br, y+h)
	if br > 0 {
		p.cube(x+w-br+br*kappa, y+h, x+w, y+h-br+br*kappa, x+w, y+h-br)
	}
	p.line(x+w, y+tr)
	if tr > 0 {
		p.cube(x+w, y+tr-tr*kappa, x+w-tr+tr*kappa, y, x+w-tr, y)
	}
	p.close()
}

func scale(r [4]float64, k float64) [4]float64 {
	return [4]float64{r[0] * k, r[1] * k, r[2] * k, r[3] * k}
}

func (sh shape) path(p pen) {
	x, y, w := sh.x, sh.y, sh.w
	switch sh.kind {
	case "rect":
		roundRect(p, x, y, w, w, scale(sh.r, w), false)
	case "circle":
		roundRect(p, x, y, w, w, uniform(w/2), false)
	case "ring-rect":
		r := scale(sh.r, w)
		roundRect(p, x, y, w, w, r, false)
		in := [4]float64{}
		for i := range r {
			in[i] = math.Max(0, r[i]-1)
		}
		roundRect(p, x+1, y+1, w-2, w-2, in, true)
	case "ring-circle":
		roundRect(p, x, y, w, w, uniform(w/2), false)
		roundRect(p, x+1, y+1, w-2, w-2, uniform((w-2)/2), true)
	}
}

type layout struct {
	n, margin int
	shapes    []shape
	hole      [4]float64 // logo area in modules (x, y, w, h); w = 0 when none
}

func inFinder(x, y, n int) bool {
	return (x < 7 && y < 7) || (x >= n-7 && y < 7) || (x < 7 && y >= n-7)
}

func build(data string, s Style, logo bool) (*layout, error) {
	level := qrcode.Medium
	if logo {
		level = qrcode.High
	}
	q, err := qrcode.New(data, level)
	if err != nil {
		return nil, err
	}
	q.DisableBorder = true
	bm := q.Bitmap()
	n := len(bm)
	l := &layout{n: n, margin: s.quietZone()}
	var hx0, hx1 float64
	if logo {
		side := math.Round(float64(n) * 0.26)
		hx0 = math.Floor((float64(n) - side) / 2)
		hx1 = hx0 + side
		l.hole = [4]float64{hx0, hx0, side, side}
	}
	m := float64(l.margin)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if !bm[y][x] || inFinder(x, y, n) {
				continue
			}
			if logo && float64(x) >= hx0-0.5 && float64(x) < hx1+0.5 && float64(y) >= hx0-0.5 && float64(y) < hx1+0.5 {
				continue
			}
			sh := shape{x: m + float64(x), y: m + float64(y), w: 1, kind: "rect"}
			// Only corners without neighbours are rounded, so adjacent modules stay
			// joined and scanners see solid runs (same approach as qr-code-styling).
			on := func(dx, dy int) bool {
				xx, yy := x+dx, y+dy
				return xx >= 0 && yy >= 0 && xx < n && yy < n && bm[yy][xx] && !inFinder(xx, yy, n)
			}
			up, right, down, left := on(0, -1), on(1, 0), on(0, 1), on(-1, 0)
			free := [4]bool{!up && !left, !up && !right, !down && !right, !down && !left}
			radius := map[string]float64{"rounded": 0.5, "extra-rounded": 0.5, "classy": 0.5, "classy-rounded": 0.5}[s.Dots]
			switch s.Dots {
			case "dots":
				sh.kind = "circle"
			case "classy", "classy-rounded":
				// Leaf shape: only the top-left and bottom-right corners are rounded.
				free[1], free[3] = false, false
				if s.Dots == "classy-rounded" {
					free[1], free[3] = !up && !right && !down && !left, !up && !right && !down && !left
				}
			}
			if radius > 0 {
				for i, ok := range free {
					if ok {
						sh.r[i] = radius
					}
				}
			}
			l.shapes = append(l.shapes, sh)
		}
	}
	for _, o := range [][2]int{{0, 0}, {n - 7, 0}, {0, n - 7}} {
		ox, oy := m+float64(o[0]), m+float64(o[1])
		fr := shape{x: ox, y: oy, w: 7, part: 1, kind: "ring-rect"}
		switch s.Corners {
		case "extra-rounded":
			fr.r = uniform(0.3)
		case "dot":
			fr.kind = "ring-circle"
		}
		ce := shape{x: ox + 2, y: oy + 2, w: 3, part: 2, kind: "rect"}
		if s.CornerDots == "dot" {
			ce.kind = "circle"
		}
		l.shapes = append(l.shapes, fr, ce)
	}
	return l, nil
}

// quietZone converts the designer margin (pixels at a 300 px preview) into modules.
func (s Style) quietZone() int {
	q := (s.Margin + 2) / 4
	if q > 10 {
		q = 10
	}
	return q
}

func (l *layout) total() float64 { return float64(l.n + 2*l.margin) }

// --- PNG ---

func (sh shape) raster(z *vector.Rasterizer, u float32) {
	sh.path(&rasterPen{z: z, u: float64(u)})
}

type gradientImage struct {
	a, b   color.RGBA
	radial bool
	size   float64
}

func (g gradientImage) ColorModel() color.Model { return color.RGBAModel }
func (g gradientImage) Bounds() image.Rectangle {
	return image.Rect(-1e6, -1e6, 1e6, 1e6)
}
func (g gradientImage) At(x, y int) color.Color {
	var t float64
	if g.radial {
		dx, dy := float64(x)-g.size/2, float64(y)-g.size/2
		t = math.Min(1, math.Hypot(dx, dy)/(g.size/math.Sqrt2))
	} else {
		t = math.Min(1, math.Max(0, (float64(x)+float64(y))/(2*g.size)))
	}
	mix := func(p, q uint8) uint8 { return uint8(float64(p) + (float64(q)-float64(p))*t + 0.5) }
	return color.RGBA{mix(g.a.R, g.b.R), mix(g.a.G, g.b.G), mix(g.a.B, g.b.B), 255}
}

func rgba(h string) color.RGBA {
	c, _ := palette.ParseHex(h)
	return color.RGBA{c.R, c.G, c.B, 255}
}

// PNG renders the code at size×size pixels. logo (optional) is drawn as-is in
// the cleared centre: no plate or tint is added behind it.
func PNG(data string, s Style, size int, logo image.Image) ([]byte, error) {
	l, err := build(data, s, logo != nil && s.Logo != "none")
	if err != nil {
		return nil, err
	}
	u := float32(float64(size) / l.total())
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	if !s.Transparent {
		draw.Draw(dst, dst.Bounds(), image.NewUniform(rgba(s.Background)), image.Point{}, draw.Src)
	}
	var dotsSrc image.Image = image.NewUniform(rgba(s.Color))
	if s.Gradient != "none" {
		dotsSrc = gradientImage{a: rgba(s.Color), b: rgba(s.Color2), radial: s.Gradient == "radial", size: float64(size)}
	}
	srcs := []image.Image{dotsSrc, image.NewUniform(rgba(s.EyeFrame)), image.NewUniform(rgba(s.EyeCenter))}
	for part := 0; part < 3; part++ {
		z := vector.NewRasterizer(size, size)
		for _, sh := range l.shapes {
			if sh.part == part {
				sh.raster(z, u)
			}
		}
		z.Draw(dst, dst.Bounds(), srcs[part], image.Point{})
	}
	if l.hole[2] > 0 && logo != nil {
		pad := 0.4
		box := image.Rect(int((l.hole[0]+float64(l.margin)+pad)*float64(u)), int((l.hole[1]+float64(l.margin)+pad)*float64(u)),
			int((l.hole[0]+float64(l.margin)+l.hole[2]-pad)*float64(u)), int((l.hole[1]+float64(l.margin)+l.hole[3]-pad)*float64(u)))
		xdraw.CatmullRom.Scale(dst, fit(logo.Bounds(), box), logo, logo.Bounds(), xdraw.Over, nil)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// fit returns the largest rectangle with src's aspect ratio centred in box.
func fit(src, box image.Rectangle) image.Rectangle {
	sw, sh := float64(src.Dx()), float64(src.Dy())
	bw, bh := float64(box.Dx()), float64(box.Dy())
	if sw <= 0 || sh <= 0 {
		return box
	}
	k := math.Min(bw/sw, bh/sh)
	w, h := int(sw*k), int(sh*k)
	x := box.Min.X + (box.Dx()-w)/2
	y := box.Min.Y + (box.Dy()-h)/2
	return image.Rect(x, y, x+w, y+h)
}

// --- SVG ---

func f(v float64) string {
	s := fmt.Sprintf("%.3f", v)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "" || s == "-0" {
		return "0"
	}
	return s
}

func (sh shape) svg(b *strings.Builder) {
	sh.path(&svgPen{b: b})
}

// SVG renders the code as a standalone SVG document (viewBox in modules).
// logoHref, when set, is embedded as an <image> in the cleared centre.
func SVG(data string, s Style, logoHref string) ([]byte, error) {
	l, err := build(data, s, logoHref != "" && s.Logo != "none")
	if err != nil {
		return nil, err
	}
	t := l.total()
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %s %s" width="1024" height="1024" shape-rendering="geometricPrecision">`, f(t), f(t))
	dotsFill := s.Color
	if s.Gradient != "none" {
		if s.Gradient == "radial" {
			fmt.Fprintf(&b, `<defs><radialGradient id="g" cx="50%%" cy="50%%" r="70.7%%"><stop offset="0" stop-color="%s"/><stop offset="1" stop-color="%s"/></radialGradient></defs>`, s.Color, s.Color2)
		} else {
			fmt.Fprintf(&b, `<defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient></defs>`, s.Color, s.Color2)
		}
		dotsFill = "url(#g)"
	}
	if !s.Transparent {
		fmt.Fprintf(&b, `<rect width="%s" height="%s" fill="%s"/>`, f(t), f(t), s.Background)
	}
	fills := []string{dotsFill, s.EyeFrame, s.EyeCenter}
	for part := 0; part < 3; part++ {
		var p strings.Builder
		for _, sh := range l.shapes {
			if sh.part == part {
				sh.svg(&p)
			}
		}
		fmt.Fprintf(&b, `<path fill="%s" fill-rule="nonzero" d="%s"/>`, fills[part], p.String())
	}
	if l.hole[2] > 0 && logoHref != "" {
		pad := 0.4
		m := float64(l.margin)
		fmt.Fprintf(&b, `<image href="%s" x="%s" y="%s" width="%s" height="%s" preserveAspectRatio="xMidYMid meet"/>`,
			xmlEscape(logoHref), f(l.hole[0]+m+pad), f(l.hole[1]+m+pad), f(l.hole[2]-2*pad), f(l.hole[3]-2*pad))
	}
	b.WriteString(`</svg>`)
	return []byte(b.String()), nil
}

func xmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;").Replace(s)
}
