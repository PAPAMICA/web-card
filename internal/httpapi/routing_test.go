package httpapi

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/PAPAMICA/web-card/internal/config"
)

func testServerWithDist(t *testing.T) *Server {
	t.Helper()
	dist := filepath.Join("..", "..", "frontend", "dist")
	if _, err := os.Stat(dist); err != nil {
		t.Skip("frontend/dist absent — lancer npm run build")
	}
	staticFS, err := fs.Sub(os.DirFS(dist), ".")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "proxy.pac"), []byte(`function FindProxyForURL(){return "DIRECT";}`), 0o644)
	cfg := config.Config{
		PublicBaseURL:       "http://localhost:8080",
		SessionSecret:       "01234567890123456789012345678901",
		LegacyStaticRoot:    dir,
		APIMaxBodyBytes:     1 << 20,
		FrameAncestorsEmbed: "*",
	}
	return New(cfg, nil, staticFS)
}

func TestRoutingFrontAssets(t *testing.T) {
	s := testServerWithDist(t)
	entries, _ := fs.ReadDir(s.staticFS, "assets")
	if len(entries) == 0 {
		t.Skip("pas de bundle assets")
	}
	name := entries[0].Name()
	req := httptest.NewRequest(http.MethodGet, "/assets/"+name, nil)
	rec := httptest.NewRecorder()
	s.Router().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("assets status %d", rec.Code)
	}
}

func TestRoutingSPAPages(t *testing.T) {
	s := testServerWithDist(t)
	for _, p := range []string{"/app/login", "/qr"} {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		rec := httptest.NewRecorder()
		s.Router().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status %d", p, rec.Code)
		}
	}
}

func TestRoutingPublicCardUUID(t *testing.T) {
	s := testServerWithDist(t)
	id := "550e8400-e29b-41d4-a716-446655440000"
	req := httptest.NewRequest(http.MethodGet, "/"+id+"/", nil)
	rec := httptest.NewRecorder()
	s.Router().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("uuid sans carte attendu 404, reçu %d", rec.Code)
	}
}