package webhook

import "testing"

func TestSignStable(t *testing.T) {
	b := []byte(`{"event":"lead.created"}`)
	s1 := Sign(b, "secret")
	s2 := Sign(b, "secret")
	if s1 == "" || s1 != s2 {
		t.Fatalf("signature unstable")
	}
}