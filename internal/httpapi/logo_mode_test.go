package httpapi

import (
	"context"
	"image/color"
	"net/http"
	"strings"
	"testing"

	"github.com/PAPAMICA/web-card/internal/models"
)

func strp(s string) *string { return &s }

func TestUsesBrandLogo(t *testing.T) {
	brand := &models.OrgBrand{LogoURL: "/o/logo.png"}
	own := "/cards/x/logo.png"

	tests := []struct {
		name string
		c    *models.ContactCard
		b    *models.OrgBrand
		want bool
	}{
		{"no brand", &models.ContactCard{}, nil, false},
		{"empty brand url", &models.ContactCard{}, &models.OrgBrand{LogoURL: ""}, false},
		{"lock forces org", &models.ContactCard{LogoPath: strp(own)}, &models.OrgBrand{LogoURL: "/o/l.png", LockLogo: true}, true},
		{"own logo wins", &models.ContactCard{LogoPath: strp(own)}, brand, false},
		{"none hides org", &models.ContactCard{LogoMode: models.LogoModeNone}, brand, false},
		{"org fallback", &models.ContactCard{LogoMode: models.LogoModeOrg}, brand, true},
		{"default org", &models.ContactCard{}, brand, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := usesBrandLogo(tc.c, tc.b); got != tc.want {
				t.Fatalf("usesBrandLogo() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCardLogoModeAPIAndPublic404(t *testing.T) {
	e := newEnv(t)
	_, card, as := e.ownedCard("logo-mode@example.com", `{"firstname":"Test"}`)
	pid := card.PublicID

	must(t, e.st.SetOrgBrand(context.Background(), card.OrganizationID, models.OrgBrand{
		LogoURL: "/brand/x/logo.png",
	}))

	rec := e.do("PUT", "/api/cards/"+card.ID.String(), map[string]interface{}{"logo_mode": "none"}, as)
	expect(t, rec, 200, "set logo_mode none")

	var view map[string]interface{}
	decode(t, rec, &view)
	if view["logo_mode"] != "none" {
		t.Fatalf("logo_mode: %v", view["logo_mode"])
	}
	assets := view["assets"].(map[string]interface{})
	if assets["logo"] != nil && assets["logo"] != "" {
		t.Fatalf("expected no logo in assets, got %v", assets["logo"])
	}

	expect(t, e.do("GET", "/"+pid+"/logo.png", nil), http.StatusNotFound, "public logo 404")

	rec = e.do("PUT", "/api/cards/"+card.ID.String(), map[string]interface{}{"logo_mode": "org"}, as)
	expect(t, rec, 200, "restore org logo_mode")
	decode(t, rec, &view)
	assets = view["assets"].(map[string]interface{})
	if assets["logo"] == nil || assets["logo"] == "" {
		t.Fatal("expected org logo in assets")
	}
}

// logo_source=card in the stored signature options must never bypass the organisation lock_logo.
func TestSignatureLogoSourceCardRespectsLockLogo(t *testing.T) {
	e := newEnv(t)
	_, card, as := e.ownedCard("sig-lock@example.com", `{"firstname":"Test","lastname":"Lock"}`)
	base := "/api/cards/" + card.ID.String()
	expect(t, e.do("POST", base+"/images/logo", fileUpload(t, "l.png", pngOf(t, color.NRGBA{20, 20, 20, 255}, 60, 20)), as), 200, "own logo")
	expect(t, e.do("PUT", base+"/signature-options", map[string]interface{}{"logo_source": "card"}, as), 200, "store logo_source card")

	frag := func() string {
		rec := e.do("GET", base+"/signature?format=fragment", nil, as)
		expect(t, rec, 200, "fragment")
		var out map[string]string
		decode(t, rec, &out)
		return out["html"]
	}

	must(t, e.st.SetOrgBrand(context.Background(), card.OrganizationID, models.OrgBrand{LogoURL: "/brand/x/logo.png"}))
	if h := frag(); !strings.Contains(h, "/"+card.PublicID+"/logo.png") {
		t.Fatalf("without lock, the card logo is used: %s", h)
	}

	must(t, e.st.SetOrgBrand(context.Background(), card.OrganizationID, models.OrgBrand{LogoURL: "/brand/x/logo.png", LockLogo: true}))
	h := frag()
	if strings.Contains(h, "/"+card.PublicID+"/logo.png") {
		t.Fatalf("lock_logo must win over logo_source=card: %s", h)
	}
	if !strings.Contains(h, "/brand/x/logo.png") {
		t.Fatalf("locked organisation logo expected: %s", h)
	}
}
