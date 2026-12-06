package logos

import "testing"

func TestPick(t *testing.T) {
	cases := []struct{ light, dark, bg, want string }{
		{"l", "d", "#ffffff", "l"},
		{"l", "d", "#0f172a", "d"},
		{"l", "", "#0f172a", "l"},
		{"", "d", "#ffffff", "d"},
		{"l", "d", "#1d4ed8", "d"},
		{"l", "d", "#fde047", "l"},
		{"l", "d", "not-a-colour", "l"},
	}
	for _, c := range cases {
		if got := Pick(c.light, c.dark, c.bg); got != c.want {
			t.Errorf("Pick(%q,%q,%q) = %q, want %q", c.light, c.dark, c.bg, got, c.want)
		}
	}
}
