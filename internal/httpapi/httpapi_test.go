package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/auth"
	"github.com/PAPAMICA/web-card/internal/config"
	"github.com/PAPAMICA/web-card/internal/importlegacy"
	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/store"
	"github.com/PAPAMICA/web-card/internal/testutil"
)

const (
	testHost   = "webcard.test"
	legacyID   = "ee4238e6e-b453-4425-ke74-ca60271302f9"
	templateID = "template"
)

type env struct {
	t       *testing.T
	st      *store.Store
	h       http.Handler
	cfg     config.Config
	legacy  string
	fixture string
}

func newEnv(t *testing.T) *env {
	t.Helper()
	pool := testutil.MigratedDB(t)
	st := store.New(pool)
	legacyStatic := t.TempDir()
	must(t, os.WriteFile(filepath.Join(legacyStatic, "proxy.pac"), []byte("function FindProxyForURL(url, host) { return \"DIRECT\"; }\n"), 0o644))
	must(t, os.WriteFile(filepath.Join(legacyStatic, "sign.html"), []byte("<html><body><img src=\"https://send.genevois-informatique.com/x.png\"></body></html>"), 0o644))
	must(t, os.WriteFile(filepath.Join(legacyStatic, "README.md"), []byte("internal"), 0o644))
	cfg := config.Config{
		PublicBaseURL:         "http://" + testHost,
		UploadDir:             t.TempDir(),
		SessionSecret:         strings.Repeat("s", 32),
		SessionTTL:            time.Hour,
		MagicLinkTTL:          15 * time.Minute,
		InvitationTTL:         24 * time.Hour,
		RateLimitAuthPerMin:   5,
		RateLimitFormsPerHour: 5,
		RateLimitLeadsPerHour: 5,
		APIMaxBodyBytes:       1 << 20,
		MaxUploadBytes:        5 << 20,
		MaxCSVImportRows:      100,
		FrameAncestorsEmbed:   "*",
		LegacyStaticRoot:      legacyStatic,
		LegalCompany:          "Genevois Informatique",
	}
	web := fstest.MapFS{
		"index.html":           {Data: []byte(`<!doctype html><html lang="fr"><head><title>WebCard</title><!--webcard:head--></head><body><div id="root"></div></body></html>`)},
		"assets/app.js":        {Data: []byte("console.log(1)")},
		"assets/app.css":       {Data: []byte("body{}")},
		"classic/classic.css":  {Data: []byte("body{}")},
		"fonts/inter.woff2":    {Data: []byte("font")},
		"favicon.svg":          {Data: []byte("<svg xmlns=\"http://www.w3.org/2000/svg\"/>")},
		"site/themes/demo.png": {Data: []byte("png")},
	}
	srv := New(cfg, st, web)
	e := &env{t: t, st: st, h: srv.Router(), cfg: cfg, fixture: filepath.Join(testutil.RepoRoot(), "internal", "testdata", "legacy")}
	return e
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func (e *env) importLegacy() {
	e.t.Helper()
	rep, err := importlegacy.Run(context.Background(), e.st, importlegacy.Options{Dir: e.fixture, UploadDir: e.cfg.UploadDir, OrgName: "Importé"})
	if err != nil || len(rep.Errors) > 0 {
		e.t.Fatalf("import legacy: %+v %v", rep, err)
	}
}

type reqOpt func(*http.Request)

// rawJSONBody sends a literal JSON payload (not json.Marshal-wrapped).
type rawJSONBody string

func withCookie(c *http.Cookie) reqOpt { return func(r *http.Request) { r.AddCookie(c) } }
func withHeader(k, v string) reqOpt    { return func(r *http.Request) { r.Header.Set(k, v) } }

func (e *env) do(method, path string, body interface{}, opts ...reqOpt) *httptest.ResponseRecorder {
	e.t.Helper()
	var rdr io.Reader
	ct := ""
	switch b := body.(type) {
	case nil:
	case url.Values:
		rdr = strings.NewReader(b.Encode())
		ct = "application/x-www-form-urlencoded"
	case *multipartBody:
		rdr = &b.buf
		ct = b.ct
	case rawJSONBody:
		rdr = strings.NewReader(string(b))
		ct = "application/json"
	default:
		raw, _ := json.Marshal(b)
		rdr = bytes.NewReader(raw)
		ct = "application/json"
	}
	req := httptest.NewRequest(method, "http://"+testHost+path, rdr)
	req.RemoteAddr = "198.51.100.7:4242"
	if ct != "" {
		req.Header.Set("Content-Type", ct)
	}
	if method != http.MethodGet && method != http.MethodHead {
		req.Header.Set("Origin", "http://"+testHost)
	}
	for _, o := range opts {
		o(req)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec
}

func (e *env) user(email string, superAdmin bool) (*models.User, *http.Cookie) {
	e.t.Helper()
	ctx := context.Background()
	u, _, err := e.st.EnsureUser(ctx, email, "")
	must(e.t, err)
	if superAdmin {
		must(e.t, e.st.AdminUpdateUser(ctx, u.ID, "", true, false))
	}
	tok := uuid.NewString()
	must(e.t, e.st.CreateSession(ctx, u.ID, auth.HashToken(tok), time.Now().Add(time.Hour), "test", "127.0.0.1"))
	return u, &http.Cookie{Name: sessionCookie, Value: tok}
}

func decode(t *testing.T, rec *httptest.ResponseRecorder, v interface{}) {
	t.Helper()
	if err := json.Unmarshal(rec.Body.Bytes(), v); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
}

func expect(t *testing.T, rec *httptest.ResponseRecorder, status int, what string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("%s: status %d, want %d: %s", what, rec.Code, status, truncate(rec.Body.String()))
	}
}

func truncate(s string) string {
	if len(s) > 300 {
		return s[:300] + "…"
	}
	return s
}

// --- Legacy public URLs and vCard parity -----------------------------------

func TestLegacyPublicRoutes(t *testing.T) {
	e := newEnv(t)
	e.importLegacy()
	origVCF, err := os.ReadFile(filepath.Join(e.fixture, legacyID, "vcard.vcf"))
	must(t, err)

	for _, p := range []string{"/" + legacyID, "/" + legacyID + "/", "/" + legacyID + "/index.html", "/template/", "/template"} {
		rec := e.do("GET", p, nil)
		expect(t, rec, 200, p)
		if !strings.Contains(rec.Header().Get("Content-Type"), "text/html") || !strings.Contains(rec.Body.String(), `<div id="root">`) {
			t.Fatalf("%s: not the SPA shell", p)
		}
	}
	page := e.do("GET", "/"+legacyID+"/", nil).Body.String()
	if !strings.Contains(page, "Jeanne Dupont-Martin") || !strings.Contains(page, "/"+legacyID+"/og.png") {
		t.Fatalf("card page meta missing: %s", truncate(page))
	}

	rec := e.do("GET", "/"+legacyID+"/vcard.vcf", nil)
	expect(t, rec, 200, "legacy vcard")
	if !bytes.Equal(rec.Body.Bytes(), origVCF) {
		t.Fatalf("pristine vCard differs from the original file:\n%s", rec.Body.String())
	}
	if !strings.Contains(rec.Header().Get("Content-Disposition"), "vcard.vcf") || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/vcard") {
		t.Fatalf("legacy vcard headers: %v", rec.Header())
	}
	expect(t, e.do("GET", "/template/vcard.vcf", nil), 200, "template vcard")

	js := e.do("GET", "/"+legacyID+"/json_data.js", nil)
	expect(t, js, 200, "json_data.js")
	if !strings.HasPrefix(js.Body.String(), "json_data = ") || !strings.Contains(js.Body.String(), "Jeanne") {
		t.Fatalf("json_data.js: %s", truncate(js.Body.String()))
	}

	api := e.do("GET", "/api/public/cards/"+legacyID, nil)
	expect(t, api, 200, "public api legacy")
	expect(t, e.do("GET", "/api/public/cards/template", nil), 200, "public api template")

	img := e.do("GET", "/"+legacyID+"/img/logo.png", nil)
	expect(t, img, 200, "legacy img path")
	if !strings.HasPrefix(img.Header().Get("Content-Type"), "image/") {
		t.Fatalf("legacy img content-type %s", img.Header().Get("Content-Type"))
	}
	for _, p := range []string{"/" + legacyID + "/assets/", "/" + legacyID + "/assets/original.vcf", "/" + legacyID + "/assets/..%2f..%2fetc%2fpasswd"} {
		if rec := e.do("GET", p, nil); rec.Code != 404 {
			t.Fatalf("%s must be 404, got %d", p, rec.Code)
		}
	}
	expect(t, e.do("GET", "/"+legacyID+"/qr.png", nil), 200, "qr")
	expect(t, e.do("GET", "/"+legacyID+"/card.css", nil), 200, "card.css")
	embed := e.do("GET", "/"+legacyID+"/embed", nil)
	expect(t, embed, 200, "embed")
	if csp := embed.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "frame-ancestors *") || embed.Header().Get("X-Frame-Options") != "" {
		t.Fatalf("embed must be frameable, got CSP %q XFO %q", csp, embed.Header().Get("X-Frame-Options"))
	}
	for _, p := range []string{"/" + legacyID + "/", "/" + legacyID, "/template/"} {
		page := e.do("GET", p, nil)
		if csp := page.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "frame-ancestors 'none'") || page.Header().Get("X-Frame-Options") != "DENY" {
			t.Fatalf("%s must refuse framing, got CSP %q XFO %q", p, csp, page.Header().Get("X-Frame-Options"))
		}
	}
	if e.do("GET", "/ffffffff-ffff-4fff-8fff-ffffffffffff/", nil).Code != 404 {
		t.Fatal("unknown card must be 404")
	}
}

func unfolded(vcf string) []string {
	vcf = strings.ReplaceAll(vcf, "\r\n", "\n")
	vcf = strings.ReplaceAll(vcf, "\n ", "")
	return strings.Split(strings.TrimSpace(vcf), "\n")
}

func TestVCardParityAfterEdit(t *testing.T) {
	e := newEnv(t)
	e.importLegacy()
	_, admin := e.user("admin@example.com", true)
	origVCF, _ := os.ReadFile(filepath.Join(e.fixture, legacyID, "vcard.vcf"))
	c, err := e.st.GetCardByPublicID(context.Background(), legacyID)
	must(t, err)
	path := "/api/cards/" + c.ID.String()

	var view struct {
		Data  map[string]interface{} `json:"data"`
		Theme string                 `json:"theme"`
	}
	rec := e.do("GET", path, nil, withCookie(admin))
	expect(t, rec, 200, "get card")
	decode(t, rec, &view)

	// A visual-only change keeps the original vCard bytes.
	expect(t, e.do("PUT", path, map[string]interface{}{"data": view.Data, "color1": "#123456"}, withCookie(admin)), 200, "visual update")
	if got := e.do("GET", "/"+legacyID+"/vcard.vcf", nil).Body.Bytes(); !bytes.Equal(got, origVCF) {
		t.Fatalf("visual edit changed the vCard:\n%s", got)
	}

	// A content change regenerates the vCard but keeps every address, phone, email and the NOTE.
	view.Data["job"] = "Directrice générale"
	expect(t, e.do("PUT", path, map[string]interface{}{"data": view.Data}, withCookie(admin)), 200, "content update")
	got := string(e.do("GET", "/"+legacyID+"/vcard.vcf", nil).Body.Bytes())
	lines := unfolded(got)
	has := func(l string) bool {
		for _, x := range lines {
			if x == l {
				return true
			}
		}
		return false
	}
	for _, l := range unfolded(string(origVCF)) {
		key := strings.ToUpper(strings.SplitN(l, ":", 2)[0])
		if strings.Contains(key, "ADR") || strings.HasPrefix(key, "TEL") || strings.HasPrefix(key, "EMAIL") || strings.HasPrefix(key, "NOTE") || strings.HasPrefix(key, "BDAY") || strings.HasPrefix(key, "URL") {
			if !has(l) {
				t.Errorf("line lost after edit: %q\n%s", l, got)
			}
		}
	}
	if !strings.Contains(got, "TITLE:Directrice générale") {
		t.Fatalf("edited title missing:\n%s", got)
	}

	// Admin can restore the original vCard.
	expect(t, e.do("POST", "/api/admin/cards/"+c.ID.String()+"/restore-vcard", nil, withCookie(admin)), 200, "restore vcard")
	if got := e.do("GET", "/"+legacyID+"/vcard.vcf", nil).Body.Bytes(); !bytes.Equal(got, origVCF) {
		t.Fatal("restore-vcard did not bring back the original")
	}
}

func TestLegacyStaticFiles(t *testing.T) {
	e := newEnv(t)
	rec := e.do("GET", "/proxy.pac", nil)
	expect(t, rec, 200, "proxy.pac")
	if rec.Header().Get("Content-Type") != "application/x-ns-proxy-autoconfig" || !strings.Contains(rec.Body.String(), "FindProxyForURL") {
		t.Fatalf("proxy.pac: %v %s", rec.Header(), rec.Body.String())
	}
	rec = e.do("GET", "/sign.html", nil)
	expect(t, rec, 200, "sign.html")
	if !strings.Contains(rec.Header().Get("Content-Security-Policy"), "https://send.genevois-informatique.com") {
		t.Fatalf("sign.html CSP: %s", rec.Header().Get("Content-Security-Policy"))
	}
	for _, p := range []string{"/legacy-static/", "/legacy-static/README.md", "/legacy/"} {
		if rec := e.do("GET", p, nil); rec.Code == 200 && !strings.Contains(rec.Body.String(), `<div id="root">`) {
			t.Fatalf("%s must not expose files (got %d)", p, rec.Code)
		}
	}
}

// --- Routing -----------------------------------------------------------------

func TestRouteOrdering(t *testing.T) {
	e := newEnv(t)
	cases := []struct {
		path, ctype string
		status      int
	}{
		{"/assets/app.js", "javascript", 200},
		{"/assets/app.css", "text/css", 200},
		{"/classic/classic.css", "text/css", 200},
		{"/fonts/inter.woff2", "", 200},
		{"/favicon.svg", "image/svg+xml", 200},
		{"/assets/", "", 404},
		{"/assets", "", 404},
		{"/assets/missing.js", "", 404},
		{"/fonts/", "", 404},
		{"/site/themes/", "", 404},
		{"/app", "text/html", 200},
		{"/app/cards/123/editor", "text/html", 200},
		{"/admin", "text/html", 200},
		{"/admin/users", "text/html", 200},
		{"/login", "text/html", 200},
		{"/", "text/html", 200},
		{"/features", "text/html", 200},
		{"/themes", "text/html", 200},
		{"/faq", "text/html", 200},
		{"/contact", "text/html", 200},
		{"/request-access", "text/html", 200},
		{"/legal/notice", "text/html", 200},
		{"/legal/terms", "text/html", 200},
		{"/legal/privacy", "text/html", 200},
		{"/en", "text/html", 200},
		{"/en/features", "text/html", 200},
		{"/en/legal/privacy", "text/html", 200},
		{"/robots.txt", "text/plain", 200},
		{"/sitemap.xml", "xml", 200},
		{"/healthz", "", 200},
		{"/og.png", "image/png", 200},
		{"/api/unknown", "json", 404},
		{"/does-not-exist", "text/html", 404},
		{"/uploads/", "", 404},
	}
	for _, c := range cases {
		rec := e.do("GET", c.path, nil)
		if rec.Code != c.status || !strings.Contains(rec.Header().Get("Content-Type"), c.ctype) {
			t.Errorf("%s: %d %q, want %d %q", c.path, rec.Code, rec.Header().Get("Content-Type"), c.status, c.ctype)
		}
	}
	feat := e.do("GET", "/en/features", nil).Body.String()
	if !strings.Contains(feat, `<html lang="en">`) || !strings.Contains(feat, `hreflang="fr"`) || !strings.Contains(feat, `rel="canonical"`) {
		t.Fatalf("site SEO meta missing: %s", truncate(feat))
	}
	if app := e.do("GET", "/app", nil).Body.String(); !strings.Contains(app, "noindex") {
		t.Fatal("app shell must be noindex")
	}
	sm := e.do("GET", "/sitemap.xml", nil).Body.String()
	if !strings.Contains(sm, "http://webcard.test/en/features") || strings.Contains(sm, "/app") {
		t.Fatalf("sitemap: %s", sm)
	}
	csp := e.do("GET", "/features", nil).Header().Get("Content-Security-Policy")
	if strings.Contains(csp, "unsafe-inline") || !strings.Contains(csp, "style-src 'self'") {
		t.Fatalf("site CSP: %s", csp)
	}
}

// --- Authentication ------------------------------------------------------------

func TestMagicLinkFlow(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	u, _, err := e.st.EnsureUser(ctx, "alice@example.com", "Alice")
	must(t, err)

	// Same answer for known and unknown addresses.
	for _, email := range []string{"alice@example.com", "nobody@example.com"} {
		rec := e.do("POST", "/api/auth/magic-link", map[string]string{"email": email})
		expect(t, rec, 200, "magic link "+email)
	}

	tok := "known-token-value"
	must(t, e.st.CreateMagicLink(ctx, u.Email, auth.HashToken(tok), time.Now().Add(time.Minute)))

	// GET only renders a confirmation page: link scanners cannot consume the token.
	rec := e.do("GET", "/auth/verify?token="+tok, nil)
	expect(t, rec, 200, "verify landing")
	if len(rec.Result().Cookies()) != 0 || !strings.Contains(rec.Body.String(), `method="post"`) {
		t.Fatal("GET must not log in")
	}
	if strings.Contains(rec.Body.String(), "style=") {
		t.Fatal("auth page must not use inline styles")
	}

	// A cross-site POST cannot log the victim into another account.
	rec = e.do("POST", "/auth/verify", url.Values{"token": {tok}}, withHeader("Origin", "https://evil.test"))
	expect(t, rec, 403, "cross-site verify")

	rec = e.do("POST", "/auth/verify", url.Values{"token": {tok}})
	if rec.Code != http.StatusSeeOther || !strings.HasPrefix(rec.Header().Get("Location"), "/app") {
		t.Fatalf("consume: %d %s", rec.Code, rec.Header().Get("Location"))
	}
	var session *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == sessionCookie {
			session = c
		}
	}
	if session == nil || !session.HttpOnly || session.SameSite != http.SameSiteLaxMode {
		t.Fatalf("session cookie: %+v", session)
	}
	me := e.do("GET", "/api/me", nil, withCookie(session))
	expect(t, me, 200, "me")
	if !strings.Contains(me.Body.String(), "alice@example.com") {
		t.Fatal("wrong user")
	}

	// Tokens are single use.
	rec = e.do("POST", "/auth/verify", url.Values{"token": {tok}})
	if !strings.Contains(rec.Header().Get("Location"), "error=") {
		t.Fatalf("token reuse must fail: %s", rec.Header().Get("Location"))
	}

	// Logout invalidates the session server-side.
	expect(t, e.do("POST", "/api/auth/logout", nil, withCookie(session)), 200, "logout")
	expect(t, e.do("GET", "/api/me", nil, withCookie(session)), 401, "me after logout")
}

func TestMagicLinkRateLimit(t *testing.T) {
	e := newEnv(t)
	limited := false
	for i := 0; i < 10; i++ {
		if e.do("POST", "/api/auth/magic-link", map[string]string{"email": "spam@example.com"}).Code == http.StatusTooManyRequests {
			limited = true
			break
		}
	}
	if !limited {
		t.Fatal("magic link requests are not rate limited")
	}
}

func TestInvitationFlow(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	owner, ownerCookie := e.user("owner@example.com", false)
	org, err := e.st.CreateOrganization(ctx, "ACME")
	must(t, err)
	must(t, e.st.AddOrgMember(ctx, org.ID, owner.ID, models.RoleOwner))

	rec := e.do("POST", "/api/orgs/"+org.ID.String()+"/invitations", map[string]string{"email": "bob@example.com", "role": "member"}, withCookie(ownerCookie))
	expect(t, rec, 201, "invite")
	tok := "invite-token"
	_, err = e.st.CreateInvitation(ctx, org.ID, "carol@example.com", models.RoleMember, auth.HashToken(tok), time.Now().Add(time.Hour), owner.ID)
	must(t, err)

	rec = e.do("GET", "/invite?token="+tok, nil)
	expect(t, rec, 200, "invite landing")
	if !strings.Contains(rec.Body.String(), "ACME") || len(rec.Result().Cookies()) != 0 {
		t.Fatal("invite landing")
	}
	rec = e.do("POST", "/invite", url.Values{"token": {tok}})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("accept: %d", rec.Code)
	}
	carol, err := e.st.GetUserByEmail(ctx, "carol@example.com")
	must(t, err)
	if role, ok, _ := e.st.UserOrgRole(ctx, org.ID, carol.ID); !ok || role != models.RoleMember {
		t.Fatalf("carol role %v %v", role, ok)
	}
}

func TestCSRFOnAPI(t *testing.T) {
	e := newEnv(t)
	_, c := e.user("alice@example.com", false)
	rec := e.do("PUT", "/api/me", map[string]string{"display_name": "x"}, withCookie(c), withHeader("Origin", "https://evil.test"))
	expect(t, rec, 403, "cross-origin PUT")
	expect(t, e.do("PUT", "/api/me", map[string]string{"display_name": "Alice"}, withCookie(c)), 200, "same-origin PUT")
}

// --- Permissions ---------------------------------------------------------------

func TestPermissions(t *testing.T) {
	e := newEnv(t)
	e.importLegacy()
	ctx := context.Background()
	owner, ownerC := e.user("owner@example.com", false)
	editor, editorC := e.user("editor@example.com", false)
	m1, m1C := e.user("m1@example.com", false)
	m2, _ := e.user("m2@example.com", false)
	_, outsiderC := e.user("outsider@example.com", false)
	_, adminC := e.user("root@example.com", true)
	org, _ := e.st.CreateOrganization(ctx, "ACME")
	must(t, e.st.AddOrgMember(ctx, org.ID, owner.ID, models.RoleOwner))
	must(t, e.st.AddOrgMember(ctx, org.ID, editor.ID, models.RoleEditor))
	must(t, e.st.AddOrgMember(ctx, org.ID, m1.ID, models.RoleMember))
	must(t, e.st.AddOrgMember(ctx, org.ID, m2.ID, models.RoleMember))
	mk := func(owner uuid.UUID, name string) *models.ContactCard {
		c, err := e.st.CreateCard(ctx, store.NewCard{OrgID: org.ID, PublicID: uuid.NewString(), Data: json.RawMessage(`{"firstname":"` + name + `"}`), OwnerID: &owner})
		must(t, err)
		return c
	}
	c1 := mk(m1.ID, "M1")
	c2 := mk(m2.ID, "M2")
	cardPath := func(c *models.ContactCard) string { return "/api/cards/" + c.ID.String() }
	upd := map[string]interface{}{"data": map[string]string{"firstname": "Hacked"}}

	expect(t, e.do("GET", "/api/me", nil), 401, "anonymous")
	expect(t, e.do("GET", cardPath(c1), nil, withCookie(m1C)), 200, "member reads own card")
	expect(t, e.do("PUT", cardPath(c1), upd, withCookie(m1C)), 200, "member edits own card")
	expect(t, e.do("GET", cardPath(c2), nil, withCookie(m1C)), 404, "member reads other card")
	expect(t, e.do("PUT", cardPath(c2), upd, withCookie(m1C)), 404, "member edits other card")
	expect(t, e.do("DELETE", cardPath(c2), nil, withCookie(m1C)), 404, "member deletes other card")
	expect(t, e.do("GET", cardPath(c2), nil, withCookie(outsiderC)), 404, "outsider")
	expect(t, e.do("PUT", cardPath(c2), upd, withCookie(editorC)), 200, "editor edits org card")
	expect(t, e.do("POST", "/api/orgs/"+org.ID.String()+"/invitations", map[string]string{"email": "x@example.com", "role": "member"}, withCookie(m1C)), 403, "member invites")
	expect(t, e.do("POST", "/api/orgs/"+org.ID.String()+"/invitations", map[string]string{"email": "x@example.com", "role": "owner"}, withCookie(editorC)), 403, "editor invites")
	expect(t, e.do("PUT", "/api/orgs/"+org.ID.String()+"/members/"+m1.ID.String(), map[string]string{"role": "owner"}, withCookie(m1C)), 403, "member promotes self")
	expect(t, e.do("DELETE", "/api/orgs/"+org.ID.String()+"/members/"+owner.ID.String(), nil, withCookie(ownerC)), 409, "last owner leaves")
	expect(t, e.do("GET", "/api/orgs/"+org.ID.String()+"/members", nil, withCookie(outsiderC)), 404, "outsider org")

	var contacts []map[string]interface{}
	rec := e.do("GET", "/api/orgs/"+org.ID.String()+"/contacts", nil, withCookie(m1C))
	expect(t, rec, 200, "member contacts")
	decode(t, rec, &contacts)

	for _, p := range []string{"/api/admin/stats", "/api/admin/users", "/api/admin/orgs", "/api/admin/legacy"} {
		expect(t, e.do("GET", p, nil, withCookie(ownerC)), 403, "owner on "+p)
		expect(t, e.do("GET", p, nil, withCookie(adminC)), 200, "admin on "+p)
	}
	expect(t, e.do("POST", "/api/admin/smtp-test", map[string]string{"to": "x@example.com"}, withCookie(ownerC)), 403, "smtp test")

	// Legacy cards cannot be deleted by organisation owners, only by superadmins.
	legacy, _ := e.st.GetCardByPublicID(ctx, legacyID)
	importOrg, _ := e.st.GetOrganizationByName(ctx, "Importé")
	must(t, e.st.AddOrgMember(ctx, importOrg.ID, owner.ID, models.RoleOwner))
	expect(t, e.do("DELETE", cardPath(legacy), nil, withCookie(ownerC)), 403, "owner deletes legacy")
	expect(t, e.do("GET", cardPath(legacy), nil, withCookie(ownerC)), 200, "owner reads legacy")

	// Disabled cards and cards of disabled organisations disappear publicly.
	must(t, e.st.SetCardDisabled(ctx, c1.ID, true))
	expect(t, e.do("GET", "/"+c1.PublicID+"/vcard.vcf", nil), 404, "disabled card vcf")
	expect(t, e.do("GET", "/api/public/cards/"+c1.PublicID, nil), 404, "disabled card api")
	expect(t, e.do("PUT", "/api/admin/orgs/"+importOrg.ID.String(), map[string]interface{}{"name": "Importé", "disabled": true}, withCookie(adminC)), 200, "disable org")
	expect(t, e.do("GET", "/"+legacyID+"/vcard.vcf", nil), 404, "disabled org")
	expect(t, e.do("PUT", "/api/admin/orgs/"+importOrg.ID.String(), map[string]interface{}{"name": "Importé", "disabled": false}, withCookie(adminC)), 200, "enable org")
	expect(t, e.do("GET", "/"+legacyID+"/vcard.vcf", nil), 200, "re-enabled org")

	// A superadmin cannot remove their own superadmin flag.
	var me struct {
		User struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	decode(t, e.do("GET", "/api/me", nil, withCookie(adminC)), &me)
	expect(t, e.do("PUT", "/api/admin/users/"+me.User.ID, map[string]interface{}{"is_super_admin": false}, withCookie(adminC)), 409, "self demotion")
}

// --- Uploads -------------------------------------------------------------------

type multipartBody struct {
	buf bytes.Buffer
	ct  string
}

func fileUpload(t *testing.T, name string, content []byte) *multipartBody {
	b := &multipartBody{}
	w := multipart.NewWriter(&b.buf)
	fw, err := w.CreateFormFile("file", name)
	must(t, err)
	_, _ = fw.Write(content)
	must(t, w.Close())
	b.ct = w.FormDataContentType()
	return b
}

func TestUploadValidation(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	u, c := e.user("alice@example.com", false)
	org, _ := e.st.CreateOrganization(ctx, "ACME")
	must(t, e.st.AddOrgMember(ctx, org.ID, u.ID, models.RoleOwner))
	card, err := e.st.CreateCard(ctx, store.NewCard{OrgID: org.ID, PublicID: uuid.NewString(), Data: json.RawMessage(`{}`), OwnerID: &u.ID})
	must(t, err)
	p := "/api/cards/" + card.ID.String() + "/images/avatar"

	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>`)
	expect(t, e.do("POST", p, fileUpload(t, "x.svg", svg), withCookie(c)), 400, "svg upload")
	expect(t, e.do("POST", p, fileUpload(t, "x.png", []byte("<html><script>alert(1)</script>")), withCookie(c)), 400, "html disguised as png")

	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	img.Set(1, 1, color.RGBA{255, 0, 0, 255})
	var buf bytes.Buffer
	must(t, png.Encode(&buf, img))
	expect(t, e.do("POST", p, fileUpload(t, "x.png", buf.Bytes()), withCookie(c)), 200, "png upload")

	files, _ := filepath.Glob(filepath.Join(e.cfg.UploadDir, "cards", card.PublicID, "avatar.*"))
	if len(files) != 1 {
		t.Fatalf("expected one stored avatar, got %v", files)
	}
	rec := e.do("GET", "/"+card.PublicID+"/assets/"+filepath.Base(files[0]), nil)
	expect(t, rec, 200, "serve avatar")
	if !strings.Contains(rec.Header().Get("Content-Security-Policy"), "sandbox") || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("uploaded asset headers: %v", rec.Header())
	}
}

// --- Leads and CSV export -------------------------------------------------------

func TestLeadConsentAndCSVInjection(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	u, c := e.user("alice@example.com", false)
	org, _ := e.st.CreateOrganization(ctx, "ACME")
	must(t, e.st.AddOrgMember(ctx, org.ID, u.ID, models.RoleOwner))
	card, err := e.st.CreateCard(ctx, store.NewCard{OrgID: org.ID, PublicID: uuid.NewString(), Data: json.RawMessage(`{"firstname":"Alice","leads_enabled":true}`), OwnerID: &u.ID})
	must(t, err)
	p := "/api/public/cards/" + card.PublicID + "/leads"
	fields := map[string]string{"name": "=HYPERLINK(\"http://evil\")", "email": "lead@example.com", "company": "+cmd|' /C calc'!A0"}

	expect(t, e.do("POST", p, map[string]interface{}{"fields": fields}), 400, "lead without consent")
	expect(t, e.do("POST", p, map[string]interface{}{"fields": fields, "consent": true, "consent_version": consentVersion}), 201, "lead with consent")

	rec := e.do("GET", "/api/orgs/"+org.ID.String()+"/contacts/export.csv", nil, withCookie(c))
	expect(t, rec, 200, "csv export")
	body := rec.Body.String()
	if strings.Contains(body, ";=HYPERLINK") || strings.Contains(body, "\"=HYPERLINK") || strings.Contains(body, ";+cmd") || strings.Contains(body, "\"+cmd") {
		t.Fatalf("CSV formula injection not neutralised:\n%s", body)
	}
	if !strings.Contains(body, "'=HYPERLINK") {
		t.Fatalf("expected escaped formula:\n%s", body)
	}

	var contacts []struct {
		ConsentText    string `json:"consent_text"`
		ConsentVersion string `json:"consent_version"`
	}
	decode(t, e.do("GET", "/api/orgs/"+org.ID.String()+"/contacts", nil, withCookie(c)), &contacts)
	if len(contacts) != 1 || contacts[0].ConsentVersion != consentVersion || contacts[0].ConsentText == "" {
		t.Fatalf("consent not stored: %+v", contacts)
	}
	var def string
	must(t, e.st.Pool().QueryRow(context.Background(), `SELECT column_default FROM information_schema.columns WHERE table_name = 'lead_submissions' AND column_name = 'consent_version'`).Scan(&def))
	if !strings.Contains(def, "'"+consentVersion+"'") {
		t.Fatalf("consent_version default %q does not match %q", def, consentVersion)
	}
	if fr := consentText("fr", ""); !strings.Contains(fr, "transmises au titulaire de cette carte") {
		t.Fatalf("French consent text: %s", fr)
	}
	if fr := consentText("fr", "Alice Martin"); !strings.Contains(fr, "transmises à Alice Martin") {
		t.Fatalf("French consent text: %s", fr)
	}
}

func TestPublicFormsRateLimitedAndHoneypot(t *testing.T) {
	e := newEnv(t)
	body := map[string]interface{}{"name": "Bob", "email": "bob@example.com", "company": "Bob SA", "message": "Bonjour", "consent": true}
	expect(t, e.do("POST", "/api/site/access-request", body), 201, "access request")
	reqs, err := e.st.ListAccessRequests(context.Background(), "pending")
	must(t, err)
	if len(reqs) != 1 {
		t.Fatalf("access request not stored: %d", len(reqs))
	}
	bot := map[string]interface{}{"name": "Bot", "email": "bot@example.com", "message": "spam", "consent": true, "website": "http://spam"}
	expect(t, e.do("POST", "/api/site/contact", bot), 201, "honeypot")
	msgs, _ := e.st.ListContactMessages(context.Background(), "")
	if len(msgs) != 0 {
		t.Fatal("honeypot message stored")
	}
	limited := false
	for i := 0; i < 20; i++ {
		if e.do("POST", "/api/site/contact", map[string]interface{}{"name": "A", "email": "a@example.com", "message": "m", "consent": true}).Code == http.StatusTooManyRequests {
			limited = true
			break
		}
	}
	if !limited {
		t.Fatal("contact form not rate limited")
	}
}

func TestAdminApprovesAccessRequest(t *testing.T) {
	e := newEnv(t)
	_, adminC := e.user("root@example.com", true)
	expect(t, e.do("POST", "/api/site/access-request", map[string]interface{}{"name": "Bob", "email": "bob@example.com", "company": "Bob SA", "consent": true}), 201, "request")
	reqs, _ := e.st.ListAccessRequests(context.Background(), "pending")
	id := reqs[0].ID.String()
	expect(t, e.do("POST", "/api/admin/access-requests/"+id+"/approve", map[string]interface{}{"org_name": "Bob SA"}, withCookie(adminC)), 200, "approve")
	expect(t, e.do("POST", "/api/admin/access-requests/"+id+"/approve", map[string]interface{}{}, withCookie(adminC)), 409, "approve twice")
	invs, err := e.st.ListInvitations(context.Background(), nil)
	must(t, err)
	if len(invs) != 1 || invs[0].Email != "bob@example.com" || invs[0].Role != models.RoleOwner {
		t.Fatalf("invitation: %+v", invs)
	}
	var audit []map[string]interface{}
	decode(t, e.do("GET", "/api/admin/audit", nil, withCookie(adminC)), &audit)
	if len(audit) == 0 {
		t.Fatal("approval not audited")
	}
}

func TestSuperAdminManagesLegacyCards(t *testing.T) {
	e := newEnv(t)
	e.importLegacy()
	_, admin := e.user("contact@genevois-informatique.com", true)
	ctx := context.Background()
	c, err := e.st.GetCardByPublicID(ctx, legacyID)
	must(t, err)
	if c.OwnerUserID != nil {
		t.Fatal("imported legacy cards have no owner")
	}
	id := c.ID.String()

	var view map[string]interface{}
	rec := e.do("GET", "/api/cards/"+id, nil, withCookie(admin))
	expect(t, rec, 200, "super-admin reads legacy card")
	decode(t, rec, &view)
	// Exactly what the editor sends back on "Enregistrer".
	payload := map[string]interface{}{
		"label": view["label"], "theme": view["theme"], "color_mode": view["color_mode"], "color1": view["color1"], "color2": view["color2"],
		"font_family": view["font_family"], "profile": view["profile"], "data": view["data"], "wallet": view["wallet"], "slug": "", "video_url": "",
	}
	payload["label"] = "Carte historique"
	expect(t, e.do("PUT", "/api/cards/"+id, payload, withCookie(admin)), 200, "super-admin updates legacy card")
	expect(t, e.do("POST", "/api/cards/"+id+"/publish", map[string]bool{"published": false}, withCookie(admin)), 200, "super-admin unpublishes")
	expect(t, e.do("POST", "/api/cards/"+id+"/publish", map[string]bool{"published": true}, withCookie(admin)), 200, "super-admin publishes")
	for _, p := range []string{"/share", "/analytics", "/signature", "/signature?format=fragment", "/vcard.vcf", "/virtual-background.png"} {
		expect(t, e.do("GET", "/api/cards/"+id+p, nil, withCookie(admin)), 200, "super-admin tool "+p)
	}
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	img.Set(2, 2, color.NRGBA{200, 0, 0, 255})
	var buf bytes.Buffer
	must(t, png.Encode(&buf, img))
	expect(t, e.do("POST", "/api/cards/"+id+"/images/logo", fileUpload(t, "logo.png", buf.Bytes()), withCookie(admin)), 200, "super-admin uploads")
	expect(t, e.do("DELETE", "/api/cards/"+id+"/images/logo", nil, withCookie(admin)), 200, "super-admin deletes image")

	vcf := e.do("GET", "/"+legacyID+"/vcard.vcf", nil).Body.Bytes()
	orig, err := os.ReadFile(filepath.Join(e.fixture, legacyID, "vcard.vcf"))
	must(t, err)
	if !bytes.Equal(vcf, orig) {
		t.Fatal("label/publish/logo edits must keep the original vCard byte for byte")
	}

	_, outsider := e.user("outsider@example.com", false)
	if rec := e.do("PUT", "/api/cards/"+id, payload, withCookie(outsider)); rec.Code != 404 && rec.Code != 403 {
		t.Fatalf("non-member update must be refused, got %d", rec.Code)
	}
	for _, p := range []string{"", "/share", "/signature", "/analytics"} {
		if rec := e.do("GET", "/api/cards/"+id+p, nil, withCookie(outsider)); rec.Code != 404 {
			t.Fatalf("non-member GET %s must be 404, got %d", p, rec.Code)
		}
	}
	expect(t, e.do("DELETE", "/api/cards/"+id, nil, withCookie(admin)), 200, "super-admin deletes legacy card")
}

func TestLegacyConvertPreviewRevertAndAdminAuth(t *testing.T) {
	e := newEnv(t)
	e.importLegacy()
	ctx := context.Background()
	_, admin := e.user("contact@genevois-informatique.com", true)
	owner, ownerC := e.user("owner@example.com", false)

	legacy, err := e.st.GetCardByPublicID(ctx, legacyID)
	must(t, err)
	importOrg, _ := e.st.GetOrganizationByName(ctx, "Importé")
	must(t, e.st.AddOrgMember(ctx, importOrg.ID, owner.ID, models.RoleOwner))

	origVCF, _ := os.ReadFile(filepath.Join(e.fixture, legacyID, "vcard.vcf"))
	path := "/api/admin/legacy/" + legacy.ID.String()
	slug := "legacy-jeanne"
	must(t, e.st.UpdateCard(ctx, legacy.ID, store.CardUpdate{
		Label: legacy.Label, Theme: legacy.Theme, ColorMode: legacy.ColorMode, Color1: legacy.Color1, Color2: legacy.Color2,
		Data: legacy.Data, Wallet: legacy.Wallet, Slug: &slug, Profile: legacy.Profile, FontFamily: legacy.FontFamily,
		KeepPristine: true,
	}))
	must(t, e.st.SetCardDisabled(ctx, legacy.ID, true))
	expect(t, e.do("GET", "/api/public/cards/"+legacyID, nil), 404, "disabled legacy public")

	for _, p := range []string{path + "/convert-preview", path + "/convert", path + "/revert"} {
		expect(t, e.do("POST", p, nil), 401, "anonymous "+p)
	}
	expect(t, e.do("PATCH", path, map[string]interface{}{"organization_id": importOrg.ID.String()}), 401, "anonymous assign")
	expect(t, e.do("POST", path+"/convert-preview", nil, withCookie(ownerC)), 403, "owner preview")
	expect(t, e.do("POST", path+"/convert", nil, withCookie(ownerC)), 403, "owner convert")
	expect(t, e.do("PATCH", path, map[string]interface{}{"organization_id": importOrg.ID.String()}, withCookie(ownerC)), 403, "owner assign")
	expect(t, e.do("POST", path+"/revert", nil, withCookie(ownerC)), 403, "owner revert")

	userCardList := func() []map[string]interface{} {
		t.Helper()
		var list []map[string]interface{}
		rec := e.do("GET", "/api/cards", nil, withCookie(ownerC))
		expect(t, rec, 200, "my cards")
		decode(t, rec, &list)
		return list
	}
	listHas := func(list []map[string]interface{}, cardID string) bool {
		for _, c := range list {
			if c["id"] == cardID {
				return true
			}
		}
		return false
	}
	before := len(userCardList())

	expect(t, e.do("POST", path+"/convert", rawJSONBody(`{`), withCookie(admin)), 400, "malformed convert body")
	rec := e.do("POST", path+"/convert-preview", nil, withCookie(admin))
	expect(t, rec, 200, "preview")
	var previewBody map[string]json.RawMessage
	decode(t, rec, &previewBody)
	for _, key := range []string{"warnings", "unmapped_keys", "rows"} {
		raw, ok := previewBody[key]
		if !ok {
			t.Fatalf("preview missing %q", key)
		}
		if len(raw) == 0 || raw[0] == 'n' {
			t.Fatalf("preview %q must be a JSON array, got %s", key, raw)
		}
	}
	rec = e.do("POST", path+"/convert", nil, withCookie(admin))
	expect(t, rec, 200, "convert empty body")
	var out struct {
		Card struct {
			ID    string `json:"id"`
			Theme string `json:"theme"`
		} `json:"card"`
	}
	decode(t, rec, &out)
	if out.Card.Theme != "modern" {
		t.Fatalf("expected modern theme, got %s", out.Card.Theme)
	}
	expect(t, e.do("GET", "/api/public/cards/"+legacyID, nil), 404, "disabled stays offline after convert")
	expect(t, e.do("GET", "/card/"+slug, nil), 404, "disabled slug after convert")

	list := userCardList()
	if len(list) != before {
		t.Fatalf("Mes cartes count after convert: before=%d after=%d (legacy masquée, v2 ajoutée)", before, len(list))
	}
	if listHas(list, legacy.ID.String()) {
		t.Fatal("legacy convertie encore listée dans Mes cartes")
	}
	if !listHas(list, out.Card.ID) {
		t.Fatal("carte v2 absente de Mes cartes après conversion")
	}

	expect(t, e.do("POST", path+"/revert", nil, withCookie(admin)), 200, "revert")
	expect(t, e.do("GET", "/api/public/cards/"+legacyID, nil), 404, "legacy still disabled after revert")
	list = userCardList()
	if len(list) != before {
		t.Fatalf("Mes cartes count after revert: want %d got %d", before, len(list))
	}
	if !listHas(list, legacy.ID.String()) {
		t.Fatal("carte legacy absente de Mes cartes après revert")
	}
	if listHas(list, out.Card.ID) {
		t.Fatal("carte v2 encore listée après revert")
	}

	must(t, e.st.SetCardDisabled(ctx, legacy.ID, false))
	if got := e.do("GET", "/"+legacyID+"/vcard.vcf", nil).Body.Bytes(); !bytes.Equal(got, origVCF) {
		t.Fatal("legacy vcard not byte-identical after revert when re-enabled")
	}
	expect(t, e.do("POST", path+"/convert", nil, withCookie(admin)), 200, "re-convert after revert")
	var pub2 map[string]interface{}
	rec = e.do("GET", "/api/public/cards/"+legacyID, nil)
	expect(t, rec, 200, "public after re-convert")
	decode(t, rec, &pub2)
	if pub2["theme"] != "modern" {
		t.Fatalf("re-convert theme: %v", pub2["theme"])
	}
	rec = e.do("GET", "/api/public/cards/"+slug, nil)
	expect(t, rec, 200, "slug serves v2 after re-convert")
	decode(t, rec, &pub2)
	if pub2["theme"] != "modern" {
		t.Fatalf("slug route still served legacy: %v", pub2["theme"])
	}
}

// Mutations use native verbs; X-HTTP-Method-Override is a restricted header for the
// proxy WAF (OWASP CRS 920450) and must never change the method.
func TestNativeMethodsWithoutOverride(t *testing.T) {
	e := newEnv(t)
	e.importLegacy()
	_, admin := e.user("contact@genevois-informatique.com", true)
	c, err := e.st.GetCardByPublicID(context.Background(), legacyID)
	must(t, err)
	p := "/api/cards/" + c.ID.String()
	override := func(m string) reqOpt { return withHeader("X-HTTP-Method-Override", m) }

	var view map[string]interface{}
	rec := e.do("GET", p, nil, withCookie(admin))
	expect(t, rec, 200, "read")
	decode(t, rec, &view)

	view["label"] = "Via POST"
	expect(t, e.do("POST", p, view, withCookie(admin), override("PUT")), 405, "override header is ignored")
	view["label"] = "Via PUT"
	expect(t, e.do("PUT", p, view, withCookie(admin)), 200, "native PUT updates")
	decode(t, e.do("GET", p, nil, withCookie(admin)), &view)
	if view["label"] != "Via PUT" {
		t.Fatalf("native PUT did not update: %v", view["label"])
	}

	for _, m := range []string{"PUT", "PATCH", "DELETE"} {
		rec = e.do(m, p, view, withCookie(admin), withHeader("Origin", "https://evil.example"))
		expect(t, rec, 403, m+" keeps the CSRF check")
		if !strings.Contains(rec.Body.String(), `"csrf"`) {
			t.Fatalf("%s: expected csrf rejection, got %s", m, rec.Body.String())
		}
	}

	_, outsider := e.user("outsider@example.com", false)
	expect(t, e.do("PUT", p, view, withCookie(outsider)), 404, "permission checks apply")
	expect(t, e.do("POST", p, nil, withCookie(admin), override("DELETE")), 405, "override cannot delete")
	expect(t, e.do("GET", p, nil, withCookie(admin)), 200, "card still exists")
	expect(t, e.do("DELETE", p, nil, withCookie(admin)), 200, "native DELETE deletes")
}
