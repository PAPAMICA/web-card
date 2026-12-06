package signature

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

// Icons are PNG files served by the application (absolute URLs, cacheable,
// rendered at 4x for retina screens) because mail clients ignore SVG and
// icon fonts. Contact icons reuse the application's stroke icon set; social
// networks use the glyphs of the card icon font, so every place shows the same
// logos.

//go:embed assets/social-icons.ttf
var socialTTF []byte

// IconPixels is the rendered size; signatures display icons at 14–32 px.
const IconPixels = 96

// IconStyles lists the visual treatments: a glyph in the accent colour, or a
// white glyph on an accent disc.
var IconStyles = []string{"outline", "filled"}

// Stroke glyphs on a 24-unit grid (same paths as the application icons).
var strokeGlyphs = map[string][]string{
	"phone":    {"M5 3h3.5l1.8 4.5-2.3 1.4a11 11 0 0 0 7.1 7.1l1.4-2.3L21 15.5V19a2 2 0 0 1-2 2A16 16 0 0 1 3 5a2 2 0 0 1 2-2Z"},
	"mobile":   {rectPath(6, 2, 12, 20, 2.5), "M11 18h2"},
	"fax":      {"M6 9V3h12v6", "M6 18H4a2 2 0 0 1-2-2v-5a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v5a2 2 0 0 1-2 2h-2", rectPath(6, 14, 12, 7, 0)},
	"email":    {rectPath(3, 5, 18, 14, 2), "M3.5 6 12 13 20.5 6"},
	"web":      {circlePath(12, 12, 9), "M3 12h18", "M12 3c2.5 2.6 3.8 5.6 3.8 9s-1.3 6.4-3.8 9c-2.5-2.6-3.8-5.6-3.8-9S9.5 5.6 12 3Z"},
	"address":  {"M12 21s-7-6.2-7-11.5a7 7 0 0 1 14 0C19 14.8 12 21 12 21Z", circlePath(12, 9.5, 2.5)},
	"calendar": {rectPath(3, 4.5, 18, 16.5, 2), "M3 9.5h18", "M8 2.5v4", "M16 2.5v4"},
	"link":     {"M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1", "M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1"},
	"x":        {"M4.5 4h4l11 16h-4Z", "M19.5 4 13.6 10.6", "M4.5 20l5.9-6.6"},
}

// socialRunes maps networks to the glyphs of the card icon font.
var socialRunes = map[string]rune{
	"dribbble": 'N', "facebook": 'O', "flickr": 'P', "github": 'R', "instagram": 'S', "line": 'T', "linkedin": 'U',
	"pinterest": 'V', "reddit": 'W', "skype": 'X', "snapchat": 'Y', "tripadvisor": 'Z', "tumblr": '0', "twitter": '1',
	"youtube": '2', "vimeo": '3', "vkontakte": '4', "wechat": '6', "whatsapp": '7', "xing": '8', "messenger": ';',
	"telegram": '<', "tiktok": '=', "google-review": '>', "yelp": '?', "applemusic": '@', "soundcloud": ']', "spotify": '^',
}

// SocialIcon returns the icon name used for a social network label.
func SocialIcon(network string) string {
	n := strings.ToLower(strings.TrimSpace(network))
	n = strings.NewReplacer(" ", "-", "_", "-").Replace(n)
	switch n {
	case "x", "x-(twitter)", "x-twitter":
		return "x"
	case "google", "google-avis", "google-reviews":
		return "google-review"
	case "apple-music":
		return "applemusic"
	}
	if _, ok := socialRunes[n]; ok {
		return n
	}
	for k := range socialRunes {
		if strings.Contains(n, k) {
			return k
		}
	}
	return "link"
}

// IconNames lists every renderable icon.
func IconNames() []string {
	var out []string
	for k := range strokeGlyphs {
		out = append(out, k)
	}
	for k := range socialRunes {
		out = append(out, k)
	}
	return out
}

func validIcon(name string) bool {
	if _, ok := strokeGlyphs[name]; ok {
		return true
	}
	_, ok := socialRunes[name]
	return ok
}

var iconFile = regexp.MustCompile(`^(outline|filled)-([a-z-]+)-([0-9a-f]{6})\.png$`)

// IconCacheVersion is appended as ?v= on icon URLs so mail clients pick up glyph updates.
const IconCacheVersion = "2"

// IconPath is the URL path of an icon (served by the HTTP layer under /sig-icons/).
func IconPath(style, name, hex string) string {
	return fmt.Sprintf("/sig-icons/%s-%s-%s.png?v=%s", style, name, strings.ToLower(strings.TrimPrefix(hex, "#")), IconCacheVersion)
}

// ParseIconFile validates an icon file name and returns its parts.
func ParseIconFile(file string) (style, name, hex string, ok bool) {
	m := iconFile.FindStringSubmatch(file)
	if m == nil || !validIcon(m[2]) {
		return "", "", "", false
	}
	return m[1], m[2], m[3], true
}

var iconCache sync.Map

// IconPNG renders an icon; results are cached in memory (the set is small).
func IconPNG(style, name, hex string) ([]byte, error) {
	key := style + "|" + name + "|" + hex
	if b, ok := iconCache.Load(key); ok {
		return b.([]byte), nil
	}
	if !validIcon(name) || (style != "outline" && style != "filled") {
		return nil, fmt.Errorf("unknown icon %q", name)
	}
	accent := parseHex(hex)
	img := image.NewRGBA(image.Rect(0, 0, IconPixels, IconPixels))
	S := float64(IconPixels)
	ink := accent
	if style == "filled" {
		fillPolys(img, [][]pt{circlePoly(S/2, S/2, S/2, 64)}, accent)
		ink = color.RGBA{255, 255, 255, 255}
	}
	if glyph, ok := strokeGlyphs[name]; ok {
		scale, off := S/24, 0.0
		if style == "filled" {
			scale = S * 0.56 / 24
			off = (S - 24*scale) / 2
		}
		var polys [][]pt
		for _, d := range glyph {
			for _, sub := range flattenPath(d) {
				for i := range sub.pts {
					sub.pts[i] = pt{sub.pts[i].x*scale + off, sub.pts[i].y*scale + off}
				}
				polys = append(polys, strokePolys(sub, 2*scale)...)
			}
		}
		fillPolys(img, polys, ink)
	} else if err := drawFontGlyph(img, socialRunes[name], ink, style == "filled"); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	iconCache.Store(key, buf.Bytes())
	return buf.Bytes(), nil
}

var (
	socialFontOnce sync.Once
	socialFont     *opentype.Font
	socialFontErr  error
)

func drawFontGlyph(img *image.RGBA, r rune, ink color.RGBA, filled bool) error {
	socialFontOnce.Do(func() { socialFont, socialFontErr = opentype.Parse(socialTTF) })
	if socialFontErr != nil {
		return socialFontErr
	}
	S := float64(IconPixels)
	box := S * 0.96
	if filled {
		box = S * 0.58
	}
	measure := func(size float64) (font.Face, fixed.Rectangle26_6, error) {
		f, err := opentype.NewFace(socialFont, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingNone})
		if err != nil {
			return nil, fixed.Rectangle26_6{}, err
		}
		b, _ := font.BoundString(f, string(r))
		return f, b, nil
	}
	_, b, err := measure(100)
	if err != nil {
		return err
	}
	w := float64(b.Max.X-b.Min.X) / 64
	h := float64(b.Max.Y-b.Min.Y) / 64
	if w <= 0 || h <= 0 {
		return fmt.Errorf("empty glyph %q", r)
	}
	size := 100 * box / math.Max(w, h)
	face, b, err := measure(size)
	if err != nil {
		return err
	}
	w = float64(b.Max.X-b.Min.X) / 64
	h = float64(b.Max.Y-b.Min.Y) / 64
	x := (S-w)/2 - float64(b.Min.X)/64
	y := (S-h)/2 - float64(b.Min.Y)/64
	d := font.Drawer{Dst: img, Src: image.NewUniform(ink), Face: face, Dot: fixed.Point26_6{X: fixed.Int26_6(x * 64), Y: fixed.Int26_6(y * 64)}}
	d.DrawString(string(r))
	return nil
}

func parseHex(s string) color.RGBA {
	s = strings.TrimPrefix(s, "#")
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil || len(s) != 6 {
		return color.RGBA{0x1d, 0x4e, 0xd8, 255}
	}
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
}

// --- minimal SVG path flattening and stroking ---

type pt struct{ x, y float64 }

type subpath struct {
	pts    []pt
	closed bool
}

func rectPath(x, y, w, h, r float64) string {
	if r <= 0 {
		return fmt.Sprintf("M%g %gh%gv%gh%gZ", x, y, w, h, -w)
	}
	return fmt.Sprintf("M%g %gh%ga%g %g 0 0 1 %g %gv%ga%g %g 0 0 1 %g %gh%ga%g %g 0 0 1 %g %gv%ga%g %g 0 0 1 %g %gZ",
		x+r, y, w-2*r, r, r, r, r, h-2*r, r, r, -r, r, -(w - 2*r), r, r, -r, -r, -(h - 2*r), r, r, r, -r)
}

func circlePath(cx, cy, r float64) string {
	return fmt.Sprintf("M%g %ga%g %g 0 1 0 %g 0a%g %g 0 1 0 %g 0Z", cx-r, cy, r, r, 2*r, r, r, -2*r)
}

var pathToken = regexp.MustCompile(`[MmLlHhVvCcSsQqTtAaZz]|[-+]?(?:\d+\.?\d*|\.\d+)(?:[eE][-+]?\d+)?`)

func flattenPath(d string) []subpath {
	toks := pathToken.FindAllString(d, -1)
	var out []subpath
	var cur subpath
	var p, start, ctrl pt
	cmd := byte(0)
	i := 0
	num := func() float64 {
		if i >= len(toks) {
			return 0
		}
		v, _ := strconv.ParseFloat(toks[i], 64)
		i++
		return v
	}
	isNum := func() bool { return i < len(toks) && !strings.ContainsAny(toks[i][:1], "MmLlHhVvCcSsQqTtAaZz") }
	flush := func() {
		if len(cur.pts) > 1 {
			out = append(out, cur)
		}
		cur = subpath{}
	}
	lineTo := func(q pt) {
		if len(cur.pts) == 0 {
			cur.pts = append(cur.pts, p)
		}
		cur.pts = append(cur.pts, q)
		p = q
	}
	cubic := func(c1, c2, e pt) {
		s := p
		for k := 1; k <= 16; k++ {
			t := float64(k) / 16
			u := 1 - t
			lineTo(pt{u*u*u*s.x + 3*u*u*t*c1.x + 3*u*t*t*c2.x + t*t*t*e.x, u*u*u*s.y + 3*u*u*t*c1.y + 3*u*t*t*c2.y + t*t*t*e.y})
		}
		ctrl = c2
	}
	for i < len(toks) {
		if !isNum() {
			cmd = toks[i][0]
			i++
		}
		rel := cmd >= 'a'
		base := pt{}
		if rel {
			base = p
		}
		switch cmd | 0x20 {
		case 'm':
			flush()
			p = pt{base.x + num(), base.y + num()}
			start = p
			cur.pts = []pt{p}
			if rel {
				cmd = 'l'
			} else {
				cmd = 'L'
			}
		case 'l':
			lineTo(pt{base.x + num(), base.y + num()})
		case 'h':
			x := num()
			if rel {
				x += p.x
			}
			lineTo(pt{x, p.y})
		case 'v':
			y := num()
			if rel {
				y += p.y
			}
			lineTo(pt{p.x, y})
		case 'c':
			c1 := pt{base.x + num(), base.y + num()}
			c2 := pt{base.x + num(), base.y + num()}
			cubic(c1, c2, pt{base.x + num(), base.y + num()})
			continue
		case 's':
			c1 := pt{2*p.x - ctrl.x, 2*p.y - ctrl.y}
			c2 := pt{base.x + num(), base.y + num()}
			cubic(c1, c2, pt{base.x + num(), base.y + num()})
			continue
		case 'q':
			c := pt{base.x + num(), base.y + num()}
			e := pt{base.x + num(), base.y + num()}
			cubic(pt{p.x + 2.0/3*(c.x-p.x), p.y + 2.0/3*(c.y-p.y)}, pt{e.x + 2.0/3*(c.x-e.x), e.y + 2.0/3*(c.y-e.y)}, e)
			continue
		case 'a':
			rx, ry, rot := num(), num(), num()
			large, sweep := num() != 0, num() != 0
			e := pt{base.x + num(), base.y + num()}
			for _, q := range arcPoints(p, e, rx, ry, rot, large, sweep) {
				lineTo(q)
			}
		case 'z':
			cur.closed = true
			p = start
			flush()
			cur.pts = []pt{p}
		default:
			i++
		}
		ctrl = p
	}
	flush()
	return out
}

// arcPoints converts an SVG endpoint arc to points (SVG spec, appendix B.2.4).
func arcPoints(p0, p1 pt, rx, ry, phiDeg float64, large, sweep bool) []pt {
	if rx == 0 || ry == 0 {
		return []pt{p1}
	}
	rx, ry = math.Abs(rx), math.Abs(ry)
	phi := phiDeg * math.Pi / 180
	cos, sin := math.Cos(phi), math.Sin(phi)
	dx, dy := (p0.x-p1.x)/2, (p0.y-p1.y)/2
	x1 := cos*dx + sin*dy
	y1 := -sin*dx + cos*dy
	if l := x1*x1/(rx*rx) + y1*y1/(ry*ry); l > 1 {
		rx *= math.Sqrt(l)
		ry *= math.Sqrt(l)
	}
	num := rx*rx*ry*ry - rx*rx*y1*y1 - ry*ry*x1*x1
	den := rx*rx*y1*y1 + ry*ry*x1*x1
	co := 0.0
	if den != 0 && num > 0 {
		co = math.Sqrt(num / den)
	}
	if large == sweep {
		co = -co
	}
	cx1 := co * rx * y1 / ry
	cy1 := -co * ry * x1 / rx
	cx := cos*cx1 - sin*cy1 + (p0.x+p1.x)/2
	cy := sin*cx1 + cos*cy1 + (p0.y+p1.y)/2
	ang := func(ux, uy, vx, vy float64) float64 { return math.Atan2(ux*vy-uy*vx, ux*vx+uy*vy) }
	t1 := ang(1, 0, (x1-cx1)/rx, (y1-cy1)/ry)
	dt := ang((x1-cx1)/rx, (y1-cy1)/ry, (-x1-cx1)/rx, (-y1-cy1)/ry)
	if !sweep && dt > 0 {
		dt -= 2 * math.Pi
	} else if sweep && dt < 0 {
		dt += 2 * math.Pi
	}
	n := int(math.Ceil(math.Abs(dt) / (math.Pi / 16)))
	if n < 2 {
		n = 2
	}
	out := make([]pt, 0, n)
	for k := 1; k <= n; k++ {
		t := t1 + dt*float64(k)/float64(n)
		x, y := rx*math.Cos(t), ry*math.Sin(t)
		out = append(out, pt{cos*x - sin*y + cx, sin*x + cos*y + cy})
	}
	return out
}

func area(poly []pt) float64 {
	a := 0.0
	for i := range poly {
		j := (i + 1) % len(poly)
		a += poly[i].x*poly[j].y - poly[j].x*poly[i].y
	}
	return a
}

// positive orients every polygon the same way: the rasterizer adds coverage,
// so overlapping strokes merge instead of cancelling out.
func positive(poly []pt) []pt {
	if area(poly) < 0 {
		for i, j := 0, len(poly)-1; i < j; i, j = i+1, j-1 {
			poly[i], poly[j] = poly[j], poly[i]
		}
	}
	return poly
}

func circlePoly(cx, cy, r float64, n int) []pt {
	out := make([]pt, n)
	for k := 0; k < n; k++ {
		a := 2 * math.Pi * float64(k) / float64(n)
		out[k] = pt{cx + r*math.Cos(a), cy + r*math.Sin(a)}
	}
	return positive(out)
}

// strokePolys outlines a polyline with round joins and caps.
func strokePolys(s subpath, width float64) [][]pt {
	pts := s.pts
	if s.closed && len(pts) > 0 {
		pts = append(append([]pt{}, pts...), pts[0])
	}
	h := width / 2
	var out [][]pt
	for i := 0; i+1 < len(pts); i++ {
		a, b := pts[i], pts[i+1]
		dx, dy := b.x-a.x, b.y-a.y
		l := math.Hypot(dx, dy)
		if l < 1e-9 {
			continue
		}
		nx, ny := -dy/l*h, dx/l*h
		out = append(out, positive([]pt{{a.x + nx, a.y + ny}, {b.x + nx, b.y + ny}, {b.x - nx, b.y - ny}, {a.x - nx, a.y - ny}}))
	}
	for _, p := range pts {
		out = append(out, circlePoly(p.x, p.y, h, 12))
	}
	return out
}

func fillPolys(img *image.RGBA, polys [][]pt, c color.RGBA) {
	b := img.Bounds()
	z := vector.NewRasterizer(b.Dx(), b.Dy())
	for _, poly := range polys {
		if len(poly) < 3 {
			continue
		}
		z.MoveTo(float32(poly[0].x), float32(poly[0].y))
		for _, q := range poly[1:] {
			z.LineTo(float32(q.x), float32(q.y))
		}
		z.ClosePath()
	}
	z.Draw(img, b, image.NewUniform(c), image.Point{})
}
