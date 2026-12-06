package httpapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/PAPAMICA/web-card/internal/config"
)

func testServer(t *testing.T) *Server {
	t.Helper()
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "proxy.pac"), []byte("function FindProxyForURL(){return \"DIRECT\";}"), 0o644)
	cfg := config.Config{
		PublicBaseURL:       "http://localhost:8080",
		SessionSecret:       "01234567890123456789012345678901",
		LegacyStaticRoot:    dir,
		APIMaxBodyBytes:     1 << 20,
		FrameAncestorsEmbed: "*",
	}
	return New(cfg, nil, nil)
}

func TestUploadRequiresAuth(t *testing.T) {
	s := testServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/cards/00000000-0000-0000-0000-000000000000/upload", nil)
	rec := httptest.NewRecorder()
	s.Router().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestGetCardIDORUnauthorized(t *testing.T) {
	s := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/cards/00000000-0000-0000-0000-000000000000", nil)
	rec := httptest.NewRecorder()
	s.Router().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestProxyPACContentType(t *testing.T) {
	s := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/proxy.pac", nil)
	rec := httptest.NewRecorder()
	s.Router().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/x-ns-proxy-autoconfig" {
		t.Fatalf("ct %s", ct)
	}
}

func TestUnknownRouteNotSPA(t *testing.T) {
	s := testServer(t)
	// no staticFS — still 404
	req := httptest.NewRequest(http.MethodGet, "/chemin-inconnu-xyz", nil)
	rec := httptest.NewRecorder()
	s.Router().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestMagicLinkLanding(t *testing.T) {
	s := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/auth/verify?token=abc", nil)
	rec := httptest.NewRecorder()
	s.Router().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if !contains(rec.Body.String(), "Se connecter") {
		t.Fatal("missing confirm button")
	}
}

func contains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && stringIndex(s, sub) >= 0)
}

func stringIndex(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}