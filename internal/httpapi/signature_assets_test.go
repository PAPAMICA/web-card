package httpapi

import (
	"image/color"
	"regexp"
	"strings"
	"testing"
)

func TestSignatureAssetURLsAbsoluteHTTPS(t *testing.T) {
	e := newEnv(t)
	_, card, as := e.ownedCard("urls@example.com", `{"firstname":"Test","company":"ACME"}`)
	base := "/api/cards/" + card.ID.String()
	c := color.NRGBA{200, 30, 30, 255}
	expect(t, e.do("POST", base+"/images/avatar", fileUpload(t, "a.png", pngOf(t, c, 40, 40)), as), 200, "avatar")
	expect(t, e.do("POST", base+"/images/logo", fileUpload(t, "l.png", pngOf(t, c, 60, 20)), as), 200, "logo")

	frag := e.do("GET", base+"/signature?format=fragment&qr=1", nil, as)
	expect(t, frag, 200, "fragment")
	body := frag.Body.String()
	re := regexp.MustCompile(`<img[^>]+src="([^"]+)"`)
	for _, m := range re.FindAllStringSubmatch(body, -1) {
		src := strings.ReplaceAll(m[1], "&amp;", "&")
		if strings.HasPrefix(strings.ToLower(src), "data:") || strings.HasPrefix(strings.ToLower(src), "blob:") {
			t.Fatalf("forbidden src %q", src)
		}
		if !strings.HasPrefix(src, e.cfg.PublicBaseURL+"/") {
			t.Fatalf("image must be absolute on app host: %q", src)
		}
		if strings.Contains(strings.ToLower(src), ".svg") {
			t.Fatalf("svg image in signature: %q", src)
		}
	}
	if !strings.Contains(body, "/avatar.png?v=") || !strings.Contains(body, "/logo.png?v=") {
		t.Fatalf("expected stable raster URLs, got %s", truncate(body))
	}

	pub := e.do("GET", "/"+card.PublicID+"/signature?qr=1", nil)
	expect(t, pub, 200, "public signature page")
	if pub.Header().Get("X-Frame-Options") != "SAMEORIGIN" {
		t.Fatalf("public signature X-Frame-Options: %q", pub.Header().Get("X-Frame-Options"))
	}
	csp := pub.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "frame-ancestors 'self'") {
		t.Fatalf("public signature CSP lacks frame-ancestors: %q", csp)
	}
	pubBody := pub.Body.String()
	if !strings.Contains(pubBody, "<div id=\"signature\"") {
		t.Fatal("public page must expose selectable signature block")
	}
	for _, hint := range []string{
		"Appuyez longuement",
		"Long-press the signature",
		"touchez Sélectionner tout",
		"choose Select All",
		"collez dans votre signature",
		"paste into your signature",
	} {
		if strings.Contains(pubBody, hint) {
			t.Fatalf("public signature page must not include copy instructions %q", hint)
		}
	}

	raster := e.do("GET", "/"+card.PublicID+"/avatar.png?v=1", nil)
	expect(t, raster, 200, "stable avatar url")
}
