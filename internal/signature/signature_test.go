package signature

import (
	"regexp"
	"strings"
	"testing"

	"github.com/PAPAMICA/web-card/internal/carddata"
)

func sample() carddata.Data {
	return carddata.Data{
		"firstname": "Ada", "lastname": `Lovelace<script>`, "job": "CTO", "company": "Analytical",
		"phones": []interface{}{
			map[string]interface{}{"type": "mobile", "value": "+33 6 12 34 56 78"},
			map[string]interface{}{"type": "work", "value": "+33 4 50 00 00 00"},
		},
		"emails":    []interface{}{map[string]interface{}{"type": "work", "value": "ada@example.com"}},
		"website":   "https://example.com",
		"addresses": []interface{}{map[string]interface{}{"street": "1 rue des Lilas", "zip": "74100", "city": "Annemasse"}},
		"links":     []interface{}{map[string]interface{}{"label": "Evil", "url": "javascript:alert(1)"}},
		"code": map[string]interface{}{"channels": []interface{}{
			map[string]interface{}{"name": "LinkedIn", "link": "https://linkedin.com/in/ada"},
		}},
	}
}

var assets = Assets{
	CardURL: "https://web-card.fr/abc?src=email", PhotoURL: "https://web-card.fr/abc/assets/avatar.jpg", LogoURL: "https://web-card.fr/abc/assets/logo.png",
	BannerURL: "https://web-card.fr/abc/assets/banner.jpg", QRURL: "https://web-card.fr/abc/qr.png?size=200",
	VCardURL: "https://web-card.fr/abc/vcard.vcf", AppleURL: "https://web-card.fr/abc/wallet.pkpass", GoogleURL: "https://web-card.fr/abc/wallet/google",
}

func all() map[string]bool {
	m := map[string]bool{}
	for _, f := range Fields {
		m[f] = true
	}
	return m
}

func TestRenderAllLayouts(t *testing.T) {
	if len(Layouts) < 10 {
		t.Fatalf("expected at least 10 layouts, got %d", len(Layouts))
	}
	seen := map[string]string{}
	for _, l := range Layouts {
		out := Render(sample(), assets, Options{Layout: l, Show: all(), Color: "#ff0000", CTAText: "Prendre RDV", CTAURL: "https://cal.example/ada", Banner: true})
		if strings.Contains(out, "<script>") || strings.Contains(out, "javascript:") {
			t.Fatalf("%s: unsafe output", l)
		}
		if strings.Contains(out, "<div") && !strings.HasPrefix(out, "<table") {
			t.Fatalf("%s: signature must be table based", l)
		}
		for _, want := range []string{`href="tel:+33612345678"`, `href="mailto:ada@example.com"`, `href="https://web-card.fr/abc?src=email"`, "#ff0000",
			`src="https://web-card.fr/abc/qr.png?size=200"`, "vCard", "Apple Wallet", "Annemasse", "linkedin.com/in/ada", "Lovelace&lt;script&gt;"} {
			if !strings.Contains(out, want) {
				t.Fatalf("%s: missing %s in %s", l, want, out)
			}
		}
		if !strings.Contains(out, "https://cal.example/ada") {
			t.Fatalf("%s: CTA missing", l)
		}
		for other, html := range seen {
			if html == out {
				t.Fatalf("layouts %s and %s render the same markup", l, other)
			}
		}
		seen[l] = out
	}
}

func TestFieldsCanBeHidden(t *testing.T) {
	show := all()
	for _, f := range Fields {
		show[f] = false
	}
	for _, l := range Layouts {
		out := Render(sample(), assets, Options{Layout: l, Show: show})
		for _, unwanted := range []string{"tel:", "mailto:", "example.com", "Annemasse", "<img", "linkedin", "CTO", "Analytical", "vCard", "Wallet", "src=email"} {
			if strings.Contains(out, unwanted) {
				t.Fatalf("%s: hidden content %q still rendered", l, unwanted)
			}
		}
		if !strings.Contains(out, "Ada") {
			t.Fatalf("%s: name must always be shown", l)
		}
	}
}

func TestOptionsApply(t *testing.T) {
	out := Render(sample(), assets, Options{Layout: "photo-left", Show: all(), PhotoShape: "square", PhotoSize: 100, Font: "georgia",
		NameSize: 22, TextSize: 14, LinkColor: "#00aa00", DividerColor: "#123456", SocialStyle: "outline", SocialSize: 30, Divider: "dashed", Disclaimer: "Confidentiel\nNe pas diffuser"})
	for _, want := range []string{`width="100" height="100"`, "Georgia", "font-size:22px", "color:#00aa00", "border:1px solid #1d4ed8", `width="30"`, "Confidentiel<br>Ne pas diffuser"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %s", want, out)
		}
	}
	if strings.Contains(out, "border-radius:50px") {
		t.Fatal("square photo must not be rounded")
	}
	out = Render(sample(), assets, Options{Layout: "stacked", Show: all(), Divider: "dashed", DividerColor: "#123456"})
	if !strings.Contains(out, "dashed #123456") {
		t.Fatal("divider style not applied")
	}
}

func TestLogoNeverGetsABackground(t *testing.T) {
	re := regexp.MustCompile(`<img src="https://web-card.fr/abc/assets/logo.png"[^>]*>`)
	for _, l := range Layouts {
		out := Render(sample(), assets, Options{Layout: l, Show: all()})
		for _, tag := range re.FindAllString(out, -1) {
			if strings.Contains(tag, "background") {
				t.Fatalf("%s: logo with a background: %s", l, tag)
			}
		}
	}
}

func TestLayoutAliasExecutive(t *testing.T) {
	a := Render(sample(), assets, Options{Layout: "block", Show: all()})
	b := Render(sample(), assets, Options{Layout: "executive", Show: all()})
	if a != b {
		t.Fatal("block must map to executive")
	}
}

func TestRenderRejectsBadOptions(t *testing.T) {
	out := Render(sample(), Assets{PhotoURL: "javascript:x", LogoURL: "data:image/png;base64,xx"}, Options{Layout: "nope", Color: `red;background:url(x)`, CTAURL: "javascript:alert(1)", CTAText: "x"})
	if strings.Contains(out, "url(x)") || strings.Contains(out, "javascript:") || strings.Contains(out, "<img") {
		t.Fatal(out)
	}
}
