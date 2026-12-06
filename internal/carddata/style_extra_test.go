package carddata_test

import (
	"testing"

	"github.com/PAPAMICA/web-card/internal/carddata"
)

func TestSanitizeNormalizesWelcomeExtraBackground(t *testing.T) {
	stored := carddata.Data{"welcome_extra": map[string]interface{}{
		"zoom": float64(50), "background": "rgb(255, 128, 0)",
	}}
	in := carddata.Data{"welcome_extra": map[string]interface{}{
		"zoom": float64(80), "background": "rgba(0, 128, 255, 0.5)",
	}}
	out, err := carddata.Sanitize(stored, in)
	if err != nil {
		t.Fatal(err)
	}
	m := out["welcome_extra"].(map[string]interface{})
	if m["background"] != "#0080ff" {
		t.Fatalf("background: %v", m["background"])
	}
	if m["zoom"] != float64(80) {
		t.Fatalf("zoom: %v", m["zoom"])
	}
}

func TestSanitizeWelcomeExtraLegacyFormats(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{"white", "#ffffff"},
		{"#fff", "#ffffff"},
		{"FF6600", "#ff6600"},
		{"linear-gradient(red,blue)", "#ffffff"},
		{"", "#ffffff"},
	}
	for _, tc := range cases {
		out, err := carddata.Sanitize(carddata.Data{}, carddata.Data{
			"welcome_extra": map[string]interface{}{"background": tc.raw, "zoom": float64(50)},
		})
		if err != nil {
			t.Fatalf("%q: %v", tc.raw, err)
		}
		m := out["welcome_extra"].(map[string]interface{})
		if m["background"] != tc.want {
			t.Fatalf("%q → %v, want %s", tc.raw, m["background"], tc.want)
		}
	}
}

func TestNormalizeStyleExtrasOnRead(t *testing.T) {
	d := carddata.Data{
		"welcome_extra": map[string]interface{}{"background": "rgb(10, 20, 30)", "zoom": float64(50)},
		"avatar_extra":  map[string]interface{}{"background": "#abc", "zoom": float64(100)},
	}
	n := carddata.Normalize(d, nil)
	w := n["welcome_extra"].(map[string]interface{})
	a := n["avatar_extra"].(map[string]interface{})
	if w["background"] != "#0a141e" || a["background"] != "#aabbcc" {
		t.Fatalf("welcome=%v avatar=%v", w["background"], a["background"])
	}
}
