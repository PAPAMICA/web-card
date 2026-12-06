// Package palette extracts the dominant colours of a logo and proposes an
// accessible card palette (primary, secondary, accent). Everything runs locally.
package palette

import (
	"fmt"
	"image"
	"math"
	"sort"
	"strconv"
	"strings"
)

type RGB struct{ R, G, B uint8 }

func (c RGB) Hex() string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

func ParseHex(s string) (RGB, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return RGB{}, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return RGB{}, false
	}
	return RGB{uint8(v >> 16), uint8(v >> 8), uint8(v)}, true
}

func channel(v uint8) float64 {
	c := float64(v) / 255
	if c <= 0.03928 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

// Luminance is the WCAG relative luminance.
func (c RGB) Luminance() float64 {
	return 0.2126*channel(c.R) + 0.7152*channel(c.G) + 0.0722*channel(c.B)
}

// Contrast is the WCAG contrast ratio between two colours (1 to 21).
func Contrast(a, b RGB) float64 {
	la, lb := a.Luminance(), b.Luminance()
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

var (
	White = RGB{255, 255, 255}
	Black = RGB{0, 0, 0}
)

func (c RGB) hsl() (h, s, l float64) {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	mx, mn := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	l = (mx + mn) / 2
	if mx == mn {
		return 0, 0, l
	}
	d := mx - mn
	if l > 0.5 {
		s = d / (2 - mx - mn)
	} else {
		s = d / (mx + mn)
	}
	switch mx {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	return h * 60, s, l
}

func fromHSL(h, s, l float64) RGB {
	h = math.Mod(h+360, 360) / 360
	if s == 0 {
		v := uint8(math.Round(l * 255))
		return RGB{v, v, v}
	}
	q := l * (1 + s)
	if l >= 0.5 {
		q = l + s - l*s
	}
	p := 2*l - q
	f := func(t float64) uint8 {
		if t < 0 {
			t++
		}
		if t > 1 {
			t--
		}
		var v float64
		switch {
		case t < 1.0/6:
			v = p + (q-p)*6*t
		case t < 0.5:
			v = q
		case t < 2.0/3:
			v = p + (q-p)*(2.0/3-t)*6
		default:
			v = p
		}
		return uint8(math.Round(v * 255))
	}
	return RGB{f(h + 1.0/3), f(h), f(h - 1.0/3)}
}

// Darken lowers the lightness until the colour reaches the target contrast
// against bg (used to make white text readable on a brand colour).
func EnsureContrast(c, bg RGB, target float64) RGB {
	if Contrast(c, bg) >= target {
		return c
	}
	h, s, l := c.hsl()
	darker := bg.Luminance() > 0.5
	for i := 0; i < 100; i++ {
		if darker {
			l -= 0.01
		} else {
			l += 0.01
		}
		if l <= 0 || l >= 1 {
			break
		}
		if n := fromHSL(h, s, l); Contrast(n, bg) >= target {
			return n
		}
	}
	if darker {
		return Black
	}
	return White
}

func dist(a, b RGB) float64 {
	dr, dg, db := float64(a.R)-float64(b.R), float64(a.G)-float64(b.G), float64(a.B)-float64(b.B)
	return math.Sqrt(2*dr*dr + 4*dg*dg + 3*db*db)
}

func hueDist(a, b float64) float64 {
	d := math.Abs(a - b)
	if d > 180 {
		d = 360 - d
	}
	return d
}

// Swatch is one dominant colour with its share of the opaque pixels.
type Swatch struct {
	Color  RGB
	Weight float64
}

// Extract returns up to max dominant colours of img, most frequent first.
// Transparent pixels are ignored; near-white and near-black backgrounds are
// kept but weighted down since a logo's identity lives in its chromatic colours.
func Extract(img image.Image, max int) []Swatch {
	b := img.Bounds()
	step := 1
	if n := b.Dx() * b.Dy(); n > 40000 {
		step = int(math.Ceil(math.Sqrt(float64(n) / 40000)))
	}
	type bucket struct {
		r, g, b, n float64
	}
	buckets := map[uint16]*bucket{}
	total := 0.0
	for y := b.Min.Y; y < b.Max.Y; y += step {
		for x := b.Min.X; x < b.Max.X; x += step {
			r, g, bl, a := img.At(x, y).RGBA()
			if a < 0x8000 {
				continue
			}
			// Un-premultiply.
			r, g, bl = r*0xffff/a, g*0xffff/a, bl*0xffff/a
			c := RGB{uint8(r >> 8), uint8(g >> 8), uint8(bl >> 8)}
			w := 1.0
			if _, s, l := c.hsl(); l > 0.94 || l < 0.06 || s < 0.08 {
				w = 0.15
			}
			key := uint16(c.R>>4)<<8 | uint16(c.G>>4)<<4 | uint16(c.B>>4)
			bk := buckets[key]
			if bk == nil {
				bk = &bucket{}
				buckets[key] = bk
			}
			bk.r += float64(c.R) * w
			bk.g += float64(c.G) * w
			bk.b += float64(c.B) * w
			bk.n += w
			total += w
		}
	}
	if total == 0 {
		return nil
	}
	var all []Swatch
	for _, bk := range buckets {
		all = append(all, Swatch{RGB{uint8(bk.r / bk.n), uint8(bk.g / bk.n), uint8(bk.b / bk.n)}, bk.n / total})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Weight > all[j].Weight })
	// Merge perceptually close buckets.
	var out []Swatch
	for _, sw := range all {
		merged := false
		for i := range out {
			if dist(out[i].Color, sw.Color) < 60 {
				out[i].Weight += sw.Weight
				merged = true
				break
			}
		}
		if !merged {
			out = append(out, sw)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Weight > out[j].Weight })
	if len(out) > max {
		out = out[:max]
	}
	return out
}

// Suggestion is the palette proposed for a card.
type Suggestion struct {
	Primary   string   `json:"primary"`
	Secondary string   `json:"secondary"`
	Accent    string   `json:"accent"`
	Colors    []string `json:"colors"`
	// Contrast of white text on the primary and accent colours (WCAG ratio).
	PrimaryContrast float64 `json:"primary_contrast"`
	AccentContrast  float64 `json:"accent_contrast"`
	// Adjusted is true when a logo colour had to be darkened for readability.
	Adjusted bool `json:"adjusted"`
}

func chroma(c RGB) float64 {
	_, s, l := c.hsl()
	return s * (1 - math.Abs(2*l-1))
}

// Suggest builds an accessible palette from extracted swatches: the primary
// colour carries white text (≥ 4.5:1), the accent works for icons and links on
// white (≥ 3:1), and the secondary is a distinct hue or a lighter tint.
func Suggest(sw []Swatch) Suggestion {
	if len(sw) == 0 {
		return Suggestion{}
	}
	colors := make([]string, 0, len(sw))
	for _, s := range sw {
		colors = append(colors, s.Color.Hex())
	}
	// Prefer weighty chromatic colours for the primary.
	best, bestScore := sw[0].Color, -1.0
	for _, s := range sw {
		score := s.Weight * (0.25 + chroma(s.Color))
		if score > bestScore {
			best, bestScore = s.Color, score
		}
	}
	h, sat, _ := best.hsl()
	var second *RGB
	for _, s := range sw {
		sh, ss, _ := s.Color.hsl()
		if s.Color != best && ss > 0.15 && hueDist(sh, h) > 25 {
			c := s.Color
			second = &c
			break
		}
	}
	secondary := fromHSL(h+30, math.Min(sat+0.1, 1), 0.55)
	if second != nil {
		secondary = *second
	} else if sat < 0.1 {
		secondary = fromHSL(0, 0, 0.45)
	}
	accentBase := secondary
	if chroma(accentBase) < 0.15 {
		accentBase = best
	}
	primary := EnsureContrast(best, White, 4.5)
	accent := EnsureContrast(accentBase, White, 3)
	return Suggestion{
		Primary:         primary.Hex(),
		Secondary:       secondary.Hex(),
		Accent:          accent.Hex(),
		Colors:          colors,
		PrimaryContrast: math.Round(Contrast(primary, White)*100) / 100,
		AccentContrast:  math.Round(Contrast(accent, White)*100) / 100,
		Adjusted:        primary != best,
	}
}
