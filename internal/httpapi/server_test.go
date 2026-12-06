package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/PAPAMICA/web-card/internal/config"
)

func TestHealthz(t *testing.T) {
	cfg := config.Config{PublicBaseURL: "http://localhost:8080", SessionSecret: "01234567890123456789012345678901"}
	s := New(cfg, nil, nil)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	s.Router().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
}