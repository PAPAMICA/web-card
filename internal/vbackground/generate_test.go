package vbackground

import (
	"bytes"
	"image/png"
	"testing"
)

func TestGeneratePNG(t *testing.T) {
	for _, s := range append(Styles, "light", "dark", "gradient", "unknown") {
		b, err := GeneratePNG(Options{Style: s, Dark: s == "dark", Position: map[bool]string{true: "right"}[s == "brand"], Width: 640, Height: 360, Name: "Ada Lovelace", Job: "CTO", Company: "ACME", CardURL: "https://x.example/abc", WithQR: true})
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil || img.Bounds().Dx() != 640 {
			t.Fatalf("%s: %v", s, err)
		}
	}
	if _, err := OGImage("WebCard", "Cartes de visite", "Genevois Informatique", "", ""); err != nil {
		t.Fatal(err)
	}
}
