package signature

import (
	"bytes"
	"image/png"
	"regexp"
	"strings"
	"testing"

	"github.com/PAPAMICA/web-card/internal/carddata"
)

func sample() carddata.Data {
	return carddata.Data{
		"firstname": "Ada", "lastname": `Lovelace<script>`, "job": "CTO", "company": "Analytical", "department": "R&D",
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
	CardURL:  "https://web-card.fr/abc?src=email",
	Photo:    Image{URL: "https://web-card.fr/abc/assets/avatar.jpg", W: 400, H: 400},
	Logo:     Image{URL: "https://web-card.fr/abc/assets/logo.png", W: 300, H: 100},
	LogoDark: Image{URL: "https://web-card.fr/abc/assets/logo_dark.png", W: 300, H: 100},
	Banner:   Image{URL: "https://web-card.fr/abc/assets/banner.jpg", W: 1200, H: 300},
	QRURL:    "https://web-card.fr/abc/qr.png?size=240", VCardURL: "https://web-card.fr/abc/vcard.vcf",
	AppleURL: "https://web-card.fr/abc/wallet.pkpass", GoogleURL: "https://web-card.fr/abc/wallet/google",
	IconBase: "https://web-card.fr",
}

func all() map[string]bool {
	m := map[string]bool{}
	for _, f := range Toggles {
		m[f] = true
	}
	return m
}

func TestSixLayoutsRender(t *testing.T) {
	if len(Layouts) != 6 {
		t.Fatalf("expected 6 layouts, got %d", len(Layouts))
	}
	seen := map[string]string{}
	for _, l := range Layouts {
		out := Render(sample(), assets, Options{Layout: l, Show: all(), Accent: "#ff0000", CTAText: "Découvrez notre offre", CTAURL: "https://example.com/offre",
			BookingURL: "https://cal.example/ada"})
		if strings.Contains(out, "<script>") || strings.Contains(out, "javascript:") {
			t.Fatalf("%s: unsafe output", l)
		}
		if !strings.Contains(out, `<table role="presentation" class="wc-sig-bg"`) || strings.Contains(out, "<div") {
			t.Fatalf("%s: signature must be table based", l)
		}
		for _, want := range []string{`href="tel:+33612345678"`, `href="tel:+33450000000"`, `href="mailto:ada@example.com"`, `href="https://web-card.fr/abc?src=email"`, "#ff0000",
			`src="https://web-card.fr/abc/qr.png?size=240"`, "vCard", "Apple Wallet", "Annemasse", "linkedin.com/in/ada", "Lovelace&lt;script&gt;",
			"https://cal.example/ada", "Prendre rendez-vous", "https://example.com/offre", "/sig-icons/outline-mobile-ff0000.png", "/sig-icons/outline-linkedin-ff0000.png"} {
			if !strings.Contains(out, want) {
				t.Fatalf("%s: missing %s in %s", l, want, out)
			}
		}
		for other, html := range seen {
			if html == out {
				t.Fatalf("layouts %s and %s render the same markup", l, other)
			}
		}
		seen[l] = out
	}
}

func TestEveryImageHasSize(t *testing.T) {
	re := regexp.MustCompile(`<img [^>]*>`)
	for _, l := range Layouts {
		out := Render(sample(), assets, Options{Layout: l, Show: all(), Banner: true})
		for _, tag := range re.FindAllString(out, -1) {
			if !strings.Contains(tag, ` width="`) || !strings.Contains(tag, ` height="`) || !strings.Contains(tag, `src="https://`) {
				t.Fatalf("%s: image without absolute src or size: %s", l, tag)
			}
		}
	}
	out := Render(sample(), assets, Options{Layout: "corporate", LogoWidth: 120})
	if !strings.Contains(out, `src="https://web-card.fr/abc/assets/logo.png" alt="Analytical" width="120" height="40"`) {
		t.Fatalf("logo must keep its aspect ratio: %s", out)
	}
}

func TestLegacyLayoutsKeepWorking(t *testing.T) {
	for id, a := range legacyLayouts {
		if NormalizeLayout(id) != a.layout || !contains(Layouts, a.layout) {
			t.Fatalf("%s maps to %s", id, NormalizeLayout(id))
		}
		out := Render(sample(), assets, Options{Layout: id})
		if !strings.Contains(out, "Ada") {
			t.Fatalf("%s: nothing rendered", id)
		}
	}
	right := Render(sample(), assets, Options{Layout: "photo-right"})
	direct := Render(sample(), assets, Options{Layout: "corporate", PhotoPos: "right", LogoPos: "right"})
	if right != direct {
		t.Fatal("photo-right must map to corporate with the photo on the right")
	}
	if NormalizeLayout("nope") != "corporate" {
		t.Fatal("unknown layouts fall back to corporate")
	}
}

func TestFieldsAndListsCanBeHidden(t *testing.T) {
	show := all()
	for _, f := range Toggles {
		show[f] = false
	}
	for _, l := range Layouts {
		out := Render(sample(), assets, Options{Layout: l, Show: show, PhotoPos: "none", LogoPos: "none"})
		for _, unwanted := range []string{"tel:", "mailto:", "example.com", "Annemasse", "<img", "linkedin", "CTO", "Analytical", "vCard", "Wallet", "src=email"} {
			if strings.Contains(out, unwanted) {
				t.Fatalf("%s: hidden content %q still rendered", l, unwanted)
			}
		}
		if !strings.Contains(out, "Ada") {
			t.Fatalf("%s: name must always be shown", l)
		}
	}
	out := Render(sample(), assets, Options{Phones: []Phone{}, Emails: []Entry{}, Show: all()})
	if strings.Contains(out, "tel:") || strings.Contains(out, "mailto:") {
		t.Fatal("empty lists must hide phones and e-mails")
	}
}

func TestPhonesOrderLabelsAndKinds(t *testing.T) {
	out := Render(sample(), assets, Options{IconStyle: "none", Show: all(), Phones: []Phone{
		{Kind: "fax", Value: "+41 22 000 00 01"},
		{Kind: "direct", Label: "Ligne directe", Value: "+41 22 000 00 02"},
		{Kind: "nope", Value: "+41 22 000 00 03"},
		{Kind: "mobile", Value: ""},
	}})
	fax, direct := strings.Index(out, "+41 22 000 00 01"), strings.Index(out, "+41 22 000 00 02")
	if fax < 0 || direct < fax || !strings.Contains(out, "Ligne directe") || !strings.Contains(out, ">Fax<") || !strings.Contains(out, ">Bureau<") {
		t.Fatalf("phones must keep their order and labels: %s", out)
	}
	if strings.Contains(out, "/sig-icons/") {
		t.Fatal("icon style none must not use icons")
	}
	filled := Render(sample(), assets, Options{IconStyle: "filled", Accent: "#123456", Show: all()})
	if !strings.Contains(filled, "/sig-icons/filled-email-123456.png") {
		t.Fatal("filled icons use the accent colour")
	}
}

func TestPreambleAndCustomName(t *testing.T) {
	out := Render(sample(), assets, Options{Preamble: "Cordialement,", DisplayName: "Ada L.", JobText: "Ingénieure"})
	if !strings.Contains(out, "Cordialement,") || !strings.Contains(out, "Ada L.") || !strings.Contains(out, "Ingénieure") {
		t.Fatalf("custom preamble/text: %s", out)
	}
}

func TestSwapPhotoLogoToggle(t *testing.T) {
	left := Render(sample(), assets, Options{PhotoPos: "left", LogoPos: "right"})
	swapped := Render(sample(), assets, Options{PhotoPos: "left", LogoPos: "right", SwapPhotoLogo: true})
	if left == swapped {
		t.Fatal("swap_photo_logo must change the layout")
	}
}

func TestPositionsSwap(t *testing.T) {
	photo := `assets/avatar.jpg`
	logo := `assets/logo.png`
	a := Render(sample(), assets, Options{PhotoPos: "left", LogoPos: "right"})
	b := Render(sample(), assets, Options{PhotoPos: "right", LogoPos: "left"})
	if strings.Index(a, photo) > strings.Index(a, logo) || strings.Index(b, logo) > strings.Index(b, photo) {
		t.Fatal("photo and logo positions must swap")
	}
	top := Render(sample(), assets, Options{LogoPos: "top"})
	if strings.Index(top, logo) > strings.Index(top, "Ada") {
		t.Fatal("top logo must come before the name")
	}
}

func TestOptionsApply(t *testing.T) {
	out := Render(sample(), assets, Options{Layout: "corporate", Show: all(), PhotoShape: "square", PhotoSize: 100, Font: "georgia",
		NameSize: 22, TextSize: 14, DividerColor: "#123456", Divider: "dashed", Disclaimer: ptr("Confidentiel\nNe pas diffuser")})
	for _, want := range []string{`width="100" height="100"`, "Georgia", "font-size:22px", "dashed #123456", "Confidentiel<br>Ne pas diffuser"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %s", want, out)
		}
	}
	if strings.Contains(out, "border-radius:50px") {
		t.Fatal("square photo must not be rounded")
	}
}

func TestLogoVariantFollowsBackground(t *testing.T) {
	light := Render(sample(), assets, Options{})
	dark := Render(sample(), assets, Options{Background: "#0f172a"})
	if !strings.Contains(light, "/assets/logo.png") || !strings.Contains(dark, "/assets/logo_dark.png") {
		t.Fatal("logo variant must follow the background")
	}
	forced := Render(sample(), assets, Options{LogoTone: "dark"})
	if !strings.Contains(forced, "/assets/logo_dark.png") {
		t.Fatal("logo tone can be forced")
	}
	re := regexp.MustCompile(`<img src="https://web-card.fr/abc/assets/logo[^"]*"[^>]*>`)
	for _, l := range Layouts {
		for _, tag := range re.FindAllString(Render(sample(), assets, Options{Layout: l}), -1) {
			if strings.Contains(tag, "background") {
				t.Fatalf("%s: logo with a background: %s", l, tag)
			}
		}
	}
}

func TestRenderRejectsBadOptions(t *testing.T) {
	out := Render(sample(), Assets{Photo: Image{URL: "javascript:x"}, Logo: Image{URL: "data:image/png;base64,xx"}}, Options{Layout: "nope", Accent: `red;background:url(x)`,
		CTAURL: "javascript:alert(1)", CTAText: "x", BookingURL: "javascript:1", Socials: []Social{{Name: "x", URL: "javascript:1"}}, Websites: []Entry{{Value: "javascript:1"}}})
	if strings.Contains(out, "url(x)") || strings.Contains(out, "javascript:") || strings.Contains(out, "<img") {
		t.Fatal(out)
	}
}

func TestIcons(t *testing.T) {
	for _, n := range IconNames() {
		for _, s := range IconStyles {
			b, err := IconPNG(s, n, "1d4ed8")
			if err != nil {
				t.Fatal(n, err)
			}
			img, err := png.Decode(bytes.NewReader(b))
			if err != nil || img.Bounds().Dx() != IconPixels {
				t.Fatalf("%s/%s: %v", s, n, err)
			}
			opaque := 0
			for y := 0; y < IconPixels; y += 4 {
				for x := 0; x < IconPixels; x += 4 {
					if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
						opaque++
					}
				}
			}
			if opaque < 20 {
				t.Fatalf("%s/%s: empty icon", s, n)
			}
		}
	}
	if st, n, hex, ok := ParseIconFile("filled-linkedin-0a66c2.png"); !ok || st != "filled" || n != "linkedin" || hex != "0a66c2" {
		t.Fatal("icon file parsing")
	}
	for _, bad := range []string{"filled-../x-000000.png", "outline-nope-000000.png", "filled-email-zzzzzz.png", "solid-email-000000.png"} {
		if _, _, _, ok := ParseIconFile(bad); ok {
			t.Fatalf("%s must be rejected", bad)
		}
	}
	if SocialIcon("LinkedIn") != "linkedin" || SocialIcon("X") != "x" || SocialIcon("Mastodon") != "link" {
		t.Fatal("social icon mapping")
	}
}

func ptr(s string) *string { return &s }
