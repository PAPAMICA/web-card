package signature

import (
	"strings"
	"testing"
)

const testBase = "https://web-card.fr"

func TestPublicAssetPath(t *testing.T) {
	got := PublicAssetPath("abc", "avatar", 1700000000)
	want := "/abc/avatar.png?v=1700000000"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	if PublicAssetPath("", "avatar", 1) != "" || PublicAssetPath("x", "nope", 1) != "" {
		t.Fatal("invalid kind or empty id")
	}
}

func TestAbsoluteHTTPS(t *testing.T) {
	accept := []string{
		testBase + "/abc/avatar.png?v=1",
		testBase + "/sig-icons/outline-email-1d4ed8.png",
		"/abc/logo.png?v=2",
	}
	for _, u := range accept {
		want := u
		if strings.HasPrefix(u, "/") {
			want = testBase + u
		}
		if got := AbsoluteHTTPS(testBase, u); got != want {
			t.Fatalf("%q => %q want %q", u, got, want)
		}
	}
	for _, u := range []string{
		"data:image/png;base64,xx",
		"blob:https://web-card.fr/x",
		"javascript:alert(1)",
		"https://evil.example/x.png",
		"/x/logo.svg",
		"http://evil.example/a.png",
		"logo.png",
	} {
		if got := AbsoluteHTTPS(testBase, u); got != "" {
			t.Fatalf("%q should be rejected, got %q", u, got)
		}
	}
}
