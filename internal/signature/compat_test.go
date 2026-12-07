package signature

import (
	"strings"
	"testing"
)

// Cards without stored options must keep rendering exactly as before the per-card
// signature settings: no MSO wrapper for the historical custom background, and a
// square card photo whatever the natural size of the avatar.
func TestDefaultRenderBackwardCompatible(t *testing.T) {
	nonSquare := assets
	nonSquare.Photo = Image{URL: "https://web-card.fr/abc/avatar.png?v=1", W: 800, H: 600}
	for _, l := range Layouts {
		out := Render(sample(), nonSquare, Options{Layout: l, Show: all(), Background: "#e5e7eb"})
		if strings.Contains(out, "<!--[if mso]>") {
			t.Fatalf("%s: custom background must not add an MSO wrapper by default", l)
		}
		if strings.Contains(out, `width="88" height="66"`) {
			t.Fatalf("%s: card photo must stay square", l)
		}
	}
	out := Render(sample(), assets, Options{Layout: "corporate", Show: all(), BorderRadius: 12})
	if !strings.Contains(out, "<!--[if mso]>") || !strings.Contains(out, "border-radius:12px") {
		t.Fatal("explicit border radius should apply with an MSO fallback")
	}
}
