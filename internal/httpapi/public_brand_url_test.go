package httpapi

import (
	"testing"

	"github.com/google/uuid"
)

func TestParseBrandAssetURL(t *testing.T) {
	id := uuid.New().String()
	okURL := "/brand/" + id + "/logo.png?v=1"
	org, file, ok := parseBrandAssetURL(okURL)
	if !ok || org != id || file != "logo.png" {
		t.Fatalf("valid: %q => %q %q %v", okURL, org, file, ok)
	}
	for _, bad := range []string{
		"",
		"/brand/not-a-uuid/x.png",
		"/brand/" + id + "/../secret.png",
		"/brand/../" + id + "/x.png",
		"/brand/" + id + "/sub/x.png",
		"https://evil/brand/" + id + "/x.png",
		"/brand/" + id,
		"/uploads/" + id + "/x.png",
	} {
		if _, _, ok := parseBrandAssetURL(bad); ok {
			t.Fatalf("%q must be rejected", bad)
		}
	}
}
