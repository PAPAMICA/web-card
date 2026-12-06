package identifier

import "testing"

func TestValidateSegmentReserved(t *testing.T) {
	for _, seg := range []string{"api", "admin", "card", "sig-icons"} {
		if err := ValidateSegment(seg); err == nil {
			t.Fatalf("expected reserved %q", seg)
		}
	}
}

func TestValidateSegmentOK(t *testing.T) {
	if err := ValidateSegment("jean-dupont"); err != nil {
		t.Fatal(err)
	}
}

func TestValidateSegmentLength(t *testing.T) {
	if err := ValidateSegment("ab"); err == nil {
		t.Fatal("too short")
	}
}
