package signature

import (
	"strings"
	"testing"

	"github.com/PAPAMICA/web-card/internal/carddata"
)

func sample() carddata.Data {
	return carddata.Data{
		"firstname": "Ada", "lastname": `Lovelace<script>`, "job": "CTO", "company": "Analytical",
		"phones":  []interface{}{map[string]interface{}{"type": "mobile", "value": "+33 6 12 34 56 78"}},
		"emails":  []interface{}{map[string]interface{}{"type": "work", "value": "ada@example.com"}},
		"website": "https://example.com",
		"links":   []interface{}{map[string]interface{}{"label": "Evil", "url": "javascript:alert(1)"}},
		"code": map[string]interface{}{"channels": []interface{}{
			map[string]interface{}{"name": "LinkedIn", "link": "https://linkedin.com/in/ada"},
		}},
	}
}

func TestRenderAllLayouts(t *testing.T) {
	for _, l := range Layouts {
		out := Render(sample(), Assets{CardURL: "https://card.example/abc", PhotoURL: "https://card.example/a.jpg", BannerURL: "https://card.example/b.jpg"},
			Options{Layout: l, ShowPhoto: true, ShowSocials: true, ShowCard: true, Color: "#ff0000"})
		if strings.Contains(out, "<script>") || strings.Contains(out, "javascript:") {
			t.Fatalf("%s: unsafe output", l)
		}
		for _, want := range []string{`href="tel:+33612345678"`, `href="mailto:ada@example.com"`, `href="https://card.example/abc"`, "#ff0000"} {
			if !strings.Contains(out, want) {
				t.Fatalf("%s: missing %s in %s", l, want, out)
			}
		}
	}
}

func TestRenderRejectsBadOptions(t *testing.T) {
	out := Render(sample(), Assets{PhotoURL: "javascript:x"}, Options{Layout: "nope", Color: `red;background:url(x)`, ShowPhoto: true})
	if strings.Contains(out, "url(x)") || strings.Contains(out, "javascript:") || strings.Contains(out, "<img") {
		t.Fatal(out)
	}
}
