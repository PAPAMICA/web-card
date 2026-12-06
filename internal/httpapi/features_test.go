package httpapi

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/auth"
	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/store"
)

func pngOf(t *testing.T, c color.Color, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	must(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func (e *env) ownedCard(email string, data string) (*models.User, *models.ContactCard, reqOpt) {
	e.t.Helper()
	ctx := context.Background()
	u, c := e.user(email, false)
	org, err := e.st.CreateOrganization(ctx, "Org "+email)
	must(e.t, err)
	must(e.t, e.st.AddOrgMember(ctx, org.ID, u.ID, models.RoleOwner))
	card, err := e.st.CreateCard(ctx, store.NewCard{OrgID: org.ID, PublicID: uuid.NewString(), Data: json.RawMessage(data), OwnerID: &u.ID})
	must(e.t, err)
	return u, card, withCookie(c)
}

var imgSrc = regexp.MustCompile(`<img src="([^"]+)"`)

// The signature preview is a sandboxed document: every image must be an absolute
// URL that a cross-origin (opaque) document is allowed to load.
func TestSignaturePreviewImagesLoad(t *testing.T) {
	e := newEnv(t)
	_, card, as := e.ownedCard("sig@example.com", `{"firstname":"Ada","lastname":"Lovelace","company":"ACME","emails":[{"type":"work","value":"ada@example.com"}]}`)
	base := "/api/cards/" + card.ID.String()
	expect(t, e.do("POST", base+"/images/avatar", fileUpload(t, "a.png", pngOf(t, color.NRGBA{200, 30, 30, 255}, 40, 40)), as), 200, "avatar")
	expect(t, e.do("POST", base+"/images/logo", fileUpload(t, "l.png", pngOf(t, color.NRGBA{20, 20, 20, 255}, 60, 20)), as), 200, "logo")
	expect(t, e.do("POST", base+"/images/logo_dark", fileUpload(t, "d.png", pngOf(t, color.NRGBA{250, 250, 250, 255}, 60, 20)), as), 200, "dark logo")

	rec := e.do("GET", base+"/signature?qr=1", nil, as)
	expect(t, rec, 200, "signature document")
	csp := rec.Header().Get("Content-Security-Policy")
	for _, want := range []string{"img-src 'self' https: http: data:", "sandbox allow-same-origin", "default-src 'none'"} {
		if !strings.Contains(csp, want) {
			t.Fatalf("preview CSP lacks %q: %s", want, csp)
		}
	}
	if strings.Contains(csp, "allow-scripts") {
		t.Fatalf("preview must never run scripts: %s", csp)
	}
	srcs := imgSrc.FindAllStringSubmatch(rec.Body.String(), -1)
	if len(srcs) < 3 {
		t.Fatalf("expected photo, logo and QR images, got %v", srcs)
	}
	var logoSrc string
	for _, m := range srcs {
		src := strings.ReplaceAll(m[1], "&amp;", "&")
		if !strings.HasPrefix(src, e.cfg.PublicBaseURL+"/") {
			t.Fatalf("image URL must be absolute: %s", src)
		}
		if strings.Contains(src, "/logo.png") || strings.Contains(src, "/assets/logo") {
			logoSrc = src
		}
		u, _ := url.Parse(src)
		img := e.do("GET", u.RequestURI(), nil)
		expect(t, img, 200, "image "+src)
		if ct := img.Header().Get("Content-Type"); !strings.HasPrefix(ct, "image/") {
			t.Fatalf("%s served as %q", src, ct)
		}
		if corp := img.Header().Get("Cross-Origin-Resource-Policy"); corp != "cross-origin" {
			t.Fatalf("%s has CORP %q: blocked in the sandboxed preview and webmails", src, corp)
		}
		cfg, _, err := image.DecodeConfig(bytes.NewReader(img.Body.Bytes()))
		if err != nil || cfg.Width == 0 {
			t.Fatalf("%s does not decode (naturalWidth 0): %v", src, err)
		}
	}
	if !strings.Contains(logoSrc, "/logo.png") && !strings.Contains(logoSrc, "/assets/logo.") {
		t.Fatalf("light background must use the regular logo, got %q", logoSrc)
	}
	dark := e.do("GET", base+"/signature?format=fragment&background=%230f172a", nil, as)
	expect(t, dark, 200, "dark fragment")
	bodyDark := dark.Body.String()
	if !strings.Contains(bodyDark, "/logo-dark.png") && !strings.Contains(bodyDark, "/assets/logo_dark.") {
		t.Fatalf("dark background must use the dark logo: %s", truncate(bodyDark))
	}
	cfg := base64.RawURLEncoding.EncodeToString([]byte(`{"layout":"executive","photo_pos":"none","accent":"#7c2d12","phones":[{"kind":"office","value":"+33 4 50 00 00 00"}]}`))
	rich := e.do("GET", base+"/signature?format=fragment&cfg="+cfg, nil, as)
	expect(t, rich, 200, "configured fragment")
	if body := rich.Body.String(); !strings.Contains(body, "#7c2d12") || !strings.Contains(body, "+33 4 50 00 00 00") || strings.Contains(body, "/assets/avatar") {
		t.Fatalf("configuration not applied: %s", truncate(body))
	}
	expect(t, e.do("GET", base+"/signature?cfg=@@@", nil, as), 400, "bad configuration")
	expect(t, e.do("GET", "/sig-icons/outline-nope-000000.png", nil), 404, "unknown icon")
}

func TestDeleteCardImages(t *testing.T) {
	e := newEnv(t)
	_, card, as := e.ownedCard("img-del@example.com", `{"firstname":"Test"}`)
	base := "/api/cards/" + card.ID.String()
	kinds := []string{"avatar", "logo", "logo_dark", "banner", "welcome"}
	for _, kind := range kinds {
		name := kind + ".png"
		if kind == "welcome" {
			name = "welcome.png"
		}
		expect(t, e.do("POST", base+"/images/"+kind, fileUpload(t, name, pngOf(t, color.NRGBA{40, 80, 120, 255}, 32, 32)), as), 200, "upload "+kind)
		expect(t, e.do("DELETE", base+"/images/"+kind, nil, as), 200, "delete "+kind)
		var view struct {
			Assets cardAssets             `json:"assets"`
			Data   map[string]interface{} `json:"data"`
		}
		decode(t, e.do("GET", base, nil, as), &view)
		if kind == "logo_dark" {
			if view.Assets.LogoDark != "" {
				t.Fatalf("logo_dark asset must be empty, got %q", view.Assets.LogoDark)
			}
			continue
		}
		a, _ := json.Marshal(view.Assets)
		if strings.Contains(string(a), "/assets/") {
			t.Fatalf("assets after delete %s: %s", kind, a)
		}
	}
	// Stale editor draft must not resurrect a removed logo via PUT.
	expect(t, e.do("POST", base+"/images/logo", fileUpload(t, "l.png", pngOf(t, color.NRGBA{10, 10, 10, 255}, 20, 20)), as), 200, "upload logo again")
	var full map[string]interface{}
	decode(t, e.do("GET", base, nil, as), &full)
	data, _ := full["data"].(map[string]interface{})
	if data == nil {
		data = map[string]interface{}{}
	}
	data["logo"] = "/evil/assets/logo.png"
	payload := map[string]interface{}{
		"label": full["label"], "theme": full["theme"], "color_mode": full["color_mode"],
		"color1": "#123456", "color2": "#654321", "font_family": full["font_family"],
		"profile": full["profile"], "data": data, "wallet": full["wallet"], "slug": "", "video_url": "",
	}
	expect(t, e.do("DELETE", base+"/images/logo", nil, as), 200, "delete logo before stale save")
	expect(t, e.do("PUT", base, payload, as), 200, "save stale draft")
	var view struct {
		Assets cardAssets             `json:"assets"`
		Data   map[string]interface{} `json:"data"`
	}
	decode(t, e.do("GET", base, nil, as), &view)
	if view.Assets.Logo != "" {
		t.Fatalf("stale data.logo must not restore asset: %+v", view.Assets)
	}
	_, stranger := e.user("stranger@example.com", false)
	if rec := e.do("DELETE", base+"/images/avatar", nil, withCookie(stranger)); rec.Code != 404 {
		t.Fatalf("outsider delete must be 404, got %d", rec.Code)
	}
}

func TestDarkLogoAssetsAndLegacyVCard(t *testing.T) {
	e := newEnv(t)
	e.importLegacy()
	_, admin := e.user("admin@example.com", true)
	orig, _ := os.ReadFile(filepath.Join(e.fixture, legacyID, "vcard.vcf"))
	c, err := e.st.GetCardByPublicID(context.Background(), legacyID)
	must(t, err)
	base := "/api/cards/" + c.ID.String()

	rec := e.do("POST", base+"/images/logo_dark", fileUpload(t, "d.png", pngOf(t, color.NRGBA{250, 250, 250, 255}, 30, 10)), withCookie(admin))
	expect(t, rec, 200, "dark logo on legacy card")
	var view struct {
		Assets cardAssets `json:"assets"`
	}
	decode(t, rec, &view)
	if view.Assets.LogoDark != "" {
		t.Fatalf("a dark logo without a regular logo must not be exposed: %+v", view.Assets)
	}
	expect(t, e.do("POST", base+"/images/logo", fileUpload(t, "l.png", pngOf(t, color.NRGBA{10, 10, 10, 255}, 30, 10)), withCookie(admin)), 200, "logo")
	decode(t, e.do("GET", "/api/public/cards/"+legacyID, nil), &view)
	if view.Assets.Logo == "" || view.Assets.LogoDark == "" {
		t.Fatalf("public card must expose both logos: %+v", view.Assets)
	}
	if got := e.do("GET", "/"+legacyID+"/vcard.vcf", nil).Body.Bytes(); !bytes.Equal(got, orig) {
		t.Fatalf("logo uploads changed the legacy vCard:\n%s", got)
	}
	expect(t, e.do("DELETE", base+"/images/logo_dark", nil, withCookie(admin)), 200, "delete dark logo")
}

func TestVirtualBackgroundSaved(t *testing.T) {
	e := newEnv(t)
	_, card, as := e.ownedCard("vbg@example.com", `{"firstname":"Ada"}`)
	p := "/api/cards/" + card.ID.String() + "/virtual-background"
	expect(t, e.do("PUT", p, map[string]interface{}{"template": "nope"}, as), 400, "unknown template")
	expect(t, e.do("PUT", p, map[string]interface{}{"template": "block", "color1": "red"}, as), 400, "bad colour")
	expect(t, e.do("PUT", p, map[string]interface{}{"template": "studio", "tagline": strings.Repeat("x", 61)}, as), 400, "long tagline")
	opts := map[string]interface{}{"template": "nameplate", "tone": "dark", "color1": "#112233", "side": "right", "qr": true, "qrPos": "corner", "plate": "logo", "tagline": "Expert cloud", "showPhone": true, "logoSize": 150, "preset": "uhd", "format": "jpg", "evil": "<script>"}
	expect(t, e.do("PUT", p, opts, as), 200, "save")
	var view struct {
		VbgOptions map[string]interface{} `json:"vbg_options"`
	}
	decode(t, e.do("GET", "/api/cards/"+card.ID.String(), nil, as), &view)
	if view.VbgOptions["template"] != "nameplate" || view.VbgOptions["preset"] != "uhd" || view.VbgOptions["logoSize"] != float64(150) || view.VbgOptions["qrPos"] != "corner" || view.VbgOptions["tagline"] != "Expert cloud" {
		t.Fatalf("saved options not reloaded: %v", view.VbgOptions)
	}
	if _, ok := view.VbgOptions["evil"]; ok {
		t.Fatal("unknown keys must be dropped")
	}
	// Retired template ids are mapped to the closest current design.
	expect(t, e.do("PUT", p, map[string]interface{}{"template": "qrcorner", "showContact": true}, as), 200, "legacy template")
	decode(t, e.do("GET", "/api/cards/"+card.ID.String(), nil, as), &view)
	if view.VbgOptions["template"] != "frame" || view.VbgOptions["showEmail"] != true {
		t.Fatalf("legacy template not mapped: %v", view.VbgOptions)
	}
	_, _, other := e.ownedCard("other@example.com", `{}`)
	expect(t, e.do("PUT", p, opts, other), 404, "other user")
}

func TestQRStyleSavedAndPublic(t *testing.T) {
	e := newEnv(t)
	_, card, as := e.ownedCard("qr@example.com", `{"firstname":"Ada"}`)
	p := "/api/cards/" + card.ID.String() + "/qr-style"
	low := map[string]interface{}{"dots": "rounded", "corners": "square", "cornerDots": "square", "color": "#eeeeee", "color2": "#eeeeee", "gradient": "none", "eyeFrame": "#eeeeee", "eyeCenter": "#eeeeee", "background": "#ffffff", "margin": 10, "logo": "none"}
	rec := e.do("PUT", p, low, as)
	expect(t, rec, 400, "low contrast")
	if !strings.Contains(rec.Body.String(), "qr_unreadable") {
		t.Fatalf("error code: %s", rec.Body.String())
	}
	ok := map[string]interface{}{"dots": "dots", "corners": "extra-rounded", "cornerDots": "dot", "color": "#7c2d12", "color2": "#1e3a8a", "gradient": "linear", "eyeFrame": "#14532d", "eyeCenter": "#581c87", "background": "#ffffff", "margin": 10, "logo": "logo"}
	expect(t, e.do("PUT", p, ok, as), 200, "save style")
	svg := e.do("GET", "/"+card.PublicID+"/qr.svg", nil)
	expect(t, svg, 200, "public svg")
	for _, c := range []string{"#7c2d12", "#1e3a8a", "#14532d", "#581c87"} {
		if !strings.Contains(svg.Body.String(), c) {
			t.Fatalf("public SVG lacks saved colour %s", c)
		}
	}
	pngRec := e.do("GET", "/"+card.PublicID+"/qr.png", nil)
	expect(t, pngRec, 200, "public png")
	if pngRec.Header().Get("Cross-Origin-Resource-Policy") != "cross-origin" {
		t.Fatal("public QR must be embeddable in signatures")
	}
}

func TestDesignApplyPropagateUnlink(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	u, c1, as := e.ownedCard("design@example.com", `{"firstname":"One"}`)
	c2, err := e.st.CreateCard(ctx, store.NewCard{OrgID: c1.OrganizationID, PublicID: uuid.NewString(), Data: json.RawMessage(`{"firstname":"Two"}`), OwnerID: &u.ID})
	must(t, err)
	expect(t, e.do("PUT", "/api/cards/"+c1.ID.String(), map[string]interface{}{"data": map[string]string{"firstname": "One"}, "color1": "#123456", "color2": "#654321", "accent_color": "#ff8800", "theme": "bold"}, as), 200, "style card 1")

	var d struct {
		ID string `json:"id"`
	}
	rec := e.do("POST", "/api/designs", map[string]interface{}{"from_card_id": c1.ID.String(), "name": "Maison"}, as)
	expect(t, rec, 201, "create design")
	decode(t, rec, &d)
	expect(t, e.do("POST", "/api/designs/"+d.ID+"/apply", map[string]interface{}{"card_ids": []string{c1.ID.String(), c2.ID.String()}}, as), 200, "apply")

	got, _ := e.st.GetCard(ctx, c2.ID)
	if got.Color1 != "#123456" || got.AccentColor != "#ff8800" || got.Theme != "bold" || got.DesignID == nil {
		t.Fatalf("design not applied: %+v", got)
	}
	expect(t, e.do("PUT", "/api/designs/"+d.ID, map[string]interface{}{"color1": "#0a0a0a"}, as), 200, "edit design")
	if got, _ = e.st.GetCard(ctx, c2.ID); got.Color1 != "#0a0a0a" {
		t.Fatalf("linked card not updated: %s", got.Color1)
	}
	expect(t, e.do("PUT", "/api/cards/"+c2.ID.String(), map[string]interface{}{"data": map[string]string{"firstname": "Two"}, "color1": "#00ff00"}, as), 200, "own colour")
	if got, _ = e.st.GetCard(ctx, c2.ID); got.DesignID != nil {
		t.Fatal("editing the design of a card must make it independent")
	}
	if got, _ = e.st.GetCard(ctx, c1.ID); got.DesignID == nil {
		t.Fatal("other linked cards stay linked")
	}

	_, _, other := e.ownedCard("intruder@example.com", `{}`)
	expect(t, e.do("POST", "/api/designs/"+d.ID+"/apply", map[string]interface{}{"card_ids": []string{c1.ID.String()}}, other), 404, "other user's design")
	expect(t, e.do("POST", "/api/designs", map[string]interface{}{"from_card_id": c1.ID.String(), "name": "Vol"}, other), 404, "other user's card")
}

func TestAdminAssignAndPreassignedInvitation(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	_, admin := e.user("root@example.com", true)
	bob, _ := e.user("bob@example.com", false)
	org, _ := e.st.CreateOrganization(ctx, "ACME")
	card, err := e.st.CreateCard(ctx, store.NewCard{OrgID: org.ID, PublicID: uuid.NewString(), Data: json.RawMessage(`{"firstname":"Shared"}`)})
	must(t, err)

	rec := e.do("POST", "/api/admin/cards/assign", map[string]interface{}{"card_ids": []string{card.ID.String()}, "organization_id": org.ID.String(), "user_id": bob.ID.String(), "role": "member"}, withCookie(admin))
	expect(t, rec, 200, "assign to existing user")
	if got, _ := e.st.GetCard(ctx, card.ID); got.OwnerUserID == nil || *got.OwnerUserID != bob.ID {
		t.Fatal("card not given to bob")
	}
	if role, ok, _ := e.st.UserOrgRole(ctx, org.ID, bob.ID); !ok || role != models.RoleMember {
		t.Fatal("bob not added to the organisation")
	}

	rec = e.do("POST", "/api/admin/cards/assign", map[string]interface{}{"card_ids": []string{card.ID.String()}, "organization_id": org.ID.String(), "email": "new@example.com", "lang": "en"}, withCookie(admin))
	expect(t, rec, 200, "assign to new user")
	if !strings.Contains(rec.Body.String(), "invited") {
		t.Fatalf("expected an invitation: %s", rec.Body.String())
	}

	// Pre-assigned cards are handed over when the invitation is accepted.
	tok := "carol-token"
	invID, err := e.st.CreateInvitation(ctx, org.ID, "carol@example.com", models.RoleMember, auth.HashToken(tok), time.Now().Add(time.Hour), bob.ID)
	must(t, err)
	must(t, e.st.SetInvitationDetails(ctx, invID, "en", []uuid.UUID{card.ID}))
	if r := e.do("POST", "/invite", url.Values{"token": {tok}}); r.Code != 303 {
		t.Fatalf("accept: %d", r.Code)
	}
	carol, err := e.st.GetUserByEmail(ctx, "carol@example.com")
	must(t, err)
	if got, _ := e.st.GetCard(ctx, card.ID); got.OwnerUserID == nil || *got.OwnerUserID != carol.ID {
		t.Fatal("pre-assigned card not given to carol on first login")
	}
}

func TestInvitationMailContent(t *testing.T) {
	e := newEnv(t)
	srv := New(e.cfg, e.st, nil)
	exp := time.Date(2026, 12, 24, 17, 0, 0, 0, time.UTC)
	cards := []store.InvitedCard{{Label: "Carte Ada"}, {Label: "Carte Bob"}}
	fr := srv.invitationMail("fr", "Alice", "ACME", models.RoleMember, cards, "https://web-card.fr/invite?token=x", exp)
	html, text := fr.HTML(), fr.Text()
	for _, want := range []string{"ACME", "Carte Ada", "Carte Bob", "https://web-card.fr/invite?token=x", "24 décembre 2026"} {
		if !strings.Contains(html, want) || !strings.Contains(text, want) {
			t.Errorf("French invitation lacks %q", want)
		}
	}
	if strings.Contains(html, "<script") || !strings.Contains(html, `lang="fr"`) {
		t.Fatal("unsafe or wrong-language HTML")
	}
	en := srv.invitationMail("en", "", "ACME", models.RoleOwner, nil, "https://web-card.fr/invite?token=y", exp)
	if !strings.Contains(en.Text(), "December 24, 2026") || !strings.Contains(en.HTML(), `lang="en"`) {
		t.Fatalf("English invitation: %s", en.Text())
	}
}

func TestCanonicalSlugURLs(t *testing.T) {
	e := newEnv(t)
	_, card, as := e.ownedCard("slug@example.com", `{"firstname":"Ada","lastname":"Lovelace","company":"ACME"}`)
	base := "/api/cards/" + card.ID.String()
	expect(t, e.do("PUT", base, map[string]interface{}{"slug": "ada-lovelace", "data": map[string]string{"firstname": "Ada"}}, as), 200, "save slug")
	var view struct {
		URL string `json:"url"`
	}
	decode(t, e.do("GET", base, nil, as), &view)
	want := e.cfg.PublicBaseURL + "/card/ada-lovelace"
	if view.URL != want {
		t.Fatalf("card view url: got %s want %s", view.URL, want)
	}
	var share struct {
		URL         string `json:"url"`
		PublicIDURL string `json:"public_id_url"`
		QRURL       string `json:"qr_url"`
		VCardURL    string `json:"vcard_url"`
		EmbedURL    string `json:"embed_url"`
	}
	decode(t, e.do("GET", base+"/share", nil, as), &share)
	if share.URL != want || share.QRURL != want+"?src=qr" {
		t.Fatalf("share urls: %+v", share)
	}
	if share.PublicIDURL != e.cfg.PublicBaseURL+"/"+card.PublicID+"/" {
		t.Fatal("permanent url missing")
	}
	if share.VCardURL != want+"/vcard.vcf" || share.EmbedURL != want+"/embed" {
		t.Fatalf("public paths: vcard=%s embed=%s", share.VCardURL, share.EmbedURL)
	}
	expect(t, e.do("GET", base+"/qr.png", nil, as), 200, "api qr")
	expect(t, e.do("GET", "/card/ada-lovelace", nil), 200, "slug page")
	expect(t, e.do("GET", "/card/ada-lovelace/embed", nil), 200, "slug embed")
	expect(t, e.do("GET", "/card/ada-lovelace/vcard.vcf", nil), 200, "slug vcard")
	expect(t, e.do("GET", "/card/ada-lovelace/qr.png", nil), 200, "slug qr")
	expect(t, e.do("GET", "/"+card.PublicID+"/", nil), 200, "uuid still works")

	vcf := e.do("GET", "/card/ada-lovelace/vcard.vcf", nil).Body.String()
	if !strings.Contains(vcf, want) {
		t.Fatalf("vcard must list canonical card url, got %s", truncate(vcf))
	}

	e.importLegacy()
	orig, _ := os.ReadFile(filepath.Join(e.fixture, legacyID, "vcard.vcf"))
	lc, err := e.st.GetCardByPublicID(context.Background(), legacyID)
	must(t, err)
	if got := e.do("GET", "/"+legacyID+"/vcard.vcf", nil).Body.Bytes(); !bytes.Equal(got, orig) {
		t.Fatal("legacy pristine vcard changed")
	}
	_ = lc
}
