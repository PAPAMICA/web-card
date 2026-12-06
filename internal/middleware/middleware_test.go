package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"net"
)

func cidrs(t *testing.T, list ...string) []*net.IPNet {
	var out []*net.IPNet
	for _, c := range list {
		_, n, err := net.ParseCIDR(c)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, n)
	}
	return out
}

func clientIPThrough(h func(http.Handler) http.Handler, remote, xff string) string {
	var got string
	handler := h(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = ClientIP(r) }))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = remote
	if xff != "" {
		req.Header.Set("X-Forwarded-For", xff)
	}
	handler.ServeHTTP(httptest.NewRecorder(), req)
	return got
}

func TestTrustedProxyRealIP(t *testing.T) {
	mw := TrustedProxyRealIP(cidrs(t, "172.16.0.0/12", "10.0.0.0/8"))
	cases := []struct{ remote, xff, want string }{
		{"203.0.113.9:1234", "1.2.3.4", "203.0.113.9"},      // untrusted peer: header ignored
		{"172.18.0.2:1234", "1.2.3.4", "1.2.3.4"},           // Traefik on the docker network
		{"172.18.0.2:1234", "6.6.6.6, 1.2.3.4", "1.2.3.4"},  // spoofed left-most entry ignored
		{"172.18.0.2:1234", "1.2.3.4, 10.0.0.5", "1.2.3.4"}, // chained trusted proxies skipped
		{"172.18.0.2:1234", "", "172.18.0.2"},               // no header
		{"172.18.0.2:1234", "garbage", "172.18.0.2"},        // invalid header
	}
	for _, c := range cases {
		if got := clientIPThrough(mw, c.remote, c.xff); got != c.want {
			t.Errorf("remote=%s xff=%q: got %s want %s", c.remote, c.xff, got, c.want)
		}
	}
	if got := clientIPThrough(TrustedProxyRealIP(nil), "172.18.0.2:1", "1.2.3.4"); got != "172.18.0.2" {
		t.Fatalf("no trusted proxies must ignore XFF, got %s", got)
	}
}

func TestSameOrigin(t *testing.T) {
	h := SameOrigin("webcard.test")(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }))
	do := func(method string, headers map[string]string) int {
		req := httptest.NewRequest(method, "http://webcard.test/api/x", nil)
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	if do("POST", map[string]string{"Origin": "https://evil.test"}) != 403 {
		t.Fatal("cross-origin POST accepted")
	}
	if do("DELETE", map[string]string{"Referer": "https://evil.test/page"}) != 403 {
		t.Fatal("cross-origin referer accepted")
	}
	if do("POST", map[string]string{"Sec-Fetch-Site": "cross-site"}) != 403 {
		t.Fatal("cross-site fetch accepted")
	}
	if do("POST", map[string]string{"Origin": "https://webcard.test"}) != 204 {
		t.Fatal("same-origin POST rejected")
	}
	if do("GET", map[string]string{"Origin": "https://evil.test"}) != 204 {
		t.Fatal("GET must pass")
	}
}

func TestServeFSFileNeverLists(t *testing.T) {
	fsys := fstest.MapFS{
		"assets/app.js":   {Data: []byte("x")},
		"assets/.secret":  {Data: []byte("s")},
		"assets/sub/a.js": {Data: []byte("a")},
	}
	h := NoListFileServer("/", fsys, "")
	for path, want := range map[string]int{
		"/assets/app.js": 200, "/assets/": 404, "/assets": 404, "/assets/sub/": 404,
		"/assets/.secret": 404, "/assets/../assets/app.js": 200, "/assets/%2e%2e/x": 404,
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://x"+path, nil))
		if rec.Code != want {
			t.Errorf("%s: got %d want %d", path, rec.Code, want)
		}
	}
}

func TestSecurityHeaders(t *testing.T) {
	h := SecurityHeaders(true)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	csp := rec.Header().Get("Content-Security-Policy")
	for _, want := range []string{"style-src 'self'", "script-src 'self'", "object-src 'none'", "frame-ancestors 'none'"} {
		if !contains(csp, want) {
			t.Fatalf("CSP missing %q: %s", want, csp)
		}
	}
	if contains(csp, "unsafe-inline") || contains(csp, "http") {
		t.Fatalf("CSP must not allow inline code or external origins: %s", csp)
	}
	if rec.Header().Get("Strict-Transport-Security") == "" || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("missing hardening headers")
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
