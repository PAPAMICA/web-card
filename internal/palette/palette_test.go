package palette

import (
	"image"
	"image/color"
	"testing"
)

func TestContrast(t *testing.T) {
	if c := Contrast(White, Black); c < 20.9 || c > 21.1 {
		t.Fatalf("white/black = %v", c)
	}
	if c := Contrast(White, White); c != 1 {
		t.Fatalf("white/white = %v", c)
	}
}

func logo() image.Image {
	// Transparent canvas, large orange shape, small navy text block.
	img := image.NewNRGBA(image.Rect(0, 0, 200, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 200; x++ {
			switch {
			case x < 120 && y < 80:
				img.Set(x, y, color.NRGBA{0xf9, 0x73, 0x16, 0xff})
			case x >= 140 && y >= 40:
				img.Set(x, y, color.NRGBA{0x1e, 0x3a, 0x8a, 0xff})
			}
		}
	}
	return img
}

func TestExtractIgnoresTransparency(t *testing.T) {
	sw := Extract(logo(), 6)
	if len(sw) != 2 {
		t.Fatalf("expected 2 swatches, got %+v", sw)
	}
	if sw[0].Color.Hex() != "#f97316" || sw[1].Color.Hex() != "#1e3a8a" {
		t.Fatalf("unexpected swatches %+v", sw)
	}
}

func TestSuggestIsAccessible(t *testing.T) {
	s := Suggest(Extract(logo(), 6))
	p, _ := ParseHex(s.Primary)
	a, _ := ParseHex(s.Accent)
	if Contrast(p, White) < 4.5 {
		t.Fatalf("primary %s not readable with white text", s.Primary)
	}
	if Contrast(a, White) < 3 {
		t.Fatalf("accent %s too light", s.Accent)
	}
	if s.Secondary != "#1e3a8a" {
		t.Fatalf("secondary should be the second logo hue, got %s", s.Secondary)
	}
	if !s.Adjusted {
		t.Fatal("orange needs darkening for white text")
	}
}

func TestSuggestEmpty(t *testing.T) {
	if s := Suggest(nil); s.Primary != "" {
		t.Fatal(s)
	}
	if sw := Extract(image.NewNRGBA(image.Rect(0, 0, 10, 10)), 5); sw != nil {
		t.Fatal("fully transparent image has no colour")
	}
}
