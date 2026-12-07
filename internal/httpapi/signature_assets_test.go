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
	if !strings.Contains(pubBody, "wc-sig-bg") || strings.Contains(pubBody, "Sélectionner tout") || strings.Contains(pubBody, "Select All") {
		t.Fatalf("public page must be fragment-only, got %s", truncate(pubBody))
	}

	mobile := e.do("GET", "/"+card.PublicID+"/signature?format=mobile&qr=1", nil)
	expect(t, mobile, 200, "public mobile signature page")
	mob := mobile.Body.String()
	if strings.Contains(mob, `width="600"`) || !strings.Contains(mob, "wc-sig-ios") {
		t.Fatalf("mobile public page must be fluid iOS shell, got %s", truncate(mob))
	}
	if strings.Contains(mob, "qr.png") {
		t.Fatal("mobile public page must not include QR")
	}

	raster := e.do("GET", "/"+card.PublicID+"/avatar.png?v=1", nil)
	expect(t, raster, 200, "stable avatar url")
}
