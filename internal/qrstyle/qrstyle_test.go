package qrstyle

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

func near(c color.Color, want string, tol int) bool {
	r, g, b, a := c.RGBA()
	w := rgba(want)
	d := func(x uint32, y uint8) int {
		v := int(x>>8) - int(y)
		if v < 0 {
			return -v
		}
		return v
	}
	return a>>8 == 255 && d(r, w.R) <= tol && d(g, w.G) <= tol && d(b, w.B) <= tol
}

func render(t *testing.T, s Style) (image.Image, *layout) {
	t.Helper()
	s.normalize(s.Color)
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	raw, err := PNG("https://web-card.fr/abc?src=qr", s, 600, nil)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	l, _ := build("https://web-card.fr/abc?src=qr", s, false)
	return img, l
}

func TestSeparateColoursReachModulesAndEyes(t *testing.T) {
	s := Style{Dots: "square", Corners: "square", CornerDots: "square", Color: "#b91c1c", EyeFrame: "#1d4ed8", EyeCenter: "#065f46", Background: "#ffffff", Margin: 8}
	img, l := render(t, s)
	u := 600 / l.total()
	px := func(mx, my float64) color.Color { return img.At(int((mx+0.5)*u), int((my+0.5)*u)) }
	m := float64(l.margin)
	if !near(px(m, m), "#1d4ed8", 2) {
		t.Fatalf("eye frame colour not applied: %v", px(m, m))
	}
	if !near(px(m+3, m+3), "#065f46", 2) {
		t.Fatalf("eye centre colour not applied: %v", px(m+3, m+3))
	}
	found := false
	for _, sh := range l.shapes {
		if sh.part == 0 {
			if !near(px(sh.x, sh.y), "#b91c1c", 2) {
				t.Fatalf("data module colour not applied: %v", px(sh.x, sh.y))
			}
			found = true
			break
		}
	}
	if !found {
		t.Fatal("no data modules")
	}
	if !near(px(m+1, m+1), "#ffffff", 2) {
		t.Fatal("eye frame must be a ring")
	}
}

func TestGradientOnDataModules(t *testing.T) {
	s := Style{Dots: "square", Color: "#000000", Color2: "#1d4ed8", Gradient: "linear"}
	img, l := render(t, s)
	u := 600 / l.total()
	var first, last color.Color
	for _, sh := range l.shapes {
		if sh.part != 0 {
			continue
		}
		c := img.At(int((sh.x+0.5)*u), int((sh.y+0.5)*u))
		if first == nil {
			first = c
		}
		last = c
	}
	if first == last {
		t.Fatal("gradient must vary across data modules")
	}
	if _, _, b, _ := last.RGBA(); b>>8 < 100 {
		t.Fatalf("modules far from the origin should approach the end colour, got %v", last)
	}
}

func TestContrastGuard(t *testing.T) {
	for _, s := range []Style{
		{Color: "#e5e7eb"},
		{Color: "#000000", EyeFrame: "#fde68a"},
		{Color: "#000000", Color2: "#f1f5f9", Gradient: "linear"},
		{Color: "#ffffff", Background: "#000000"},
	} {
		s.normalize("#000000")
		if s.Validate() == nil {
			t.Fatalf("style %+v should be refused", s)
		}
	}
	st := Parse(json.RawMessage(`{"color":"#1d4ed8"}`), "#000000")
	if st.EyeFrame != "#1d4ed8" || st.EyeCenter != "#1d4ed8" || st.Validate() != nil {
		t.Fatalf("eye colours default to the module colour: %+v", st)
	}
	if st := Parse(json.RawMessage(`{"gradient":true,"color2":"#0000aa"}`), "#000000"); st.Gradient != "linear" {
		t.Fatal("boolean gradient flags from older front-ends are understood")
	}
}

func TestDefaultAvoidsLightColours(t *testing.T) {
	st := Parse(nil, "#fde68a")
	if st.Color != "#0f172a" {
		t.Fatal("a light card colour must not be used for the QR")
	}
}

func TestSVG(t *testing.T) {
	s := Style{Color: "#111111", Color2: "#1d4ed8", Gradient: "radial", EyeFrame: "#b91c1c", Logo: "logo"}
	s.normalize("#111111")
	b, err := SVG("https://web-card.fr/x", s, `https://web-card.fr/x/assets/logo.png?a=1&b="2"`)
	if err != nil {
		t.Fatal(err)
	}
	out := string(b)
	for _, want := range []string{"radialGradient", `fill="url(#g)"`, `fill="#b91c1c"`, "&amp;b=&quot;2&quot;", "preserveAspectRatio"} {
		if !strings.Contains(out, want) {
			t.Fatalf("SVG misses %q", want)
		}
	}
}
