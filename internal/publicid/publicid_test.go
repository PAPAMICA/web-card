package publicid

import "testing"

func TestLegacyProductionIDs(t *testing.T) {
	for _, id := range []string{
		"ee4238e6e-b453-4425-ke74-ca60271302f9",
		"k74238e6e-b453-4425-ke74-ca602713b1f7",
		"template",
	} {
		if !Valid(id) {
			t.Fatalf("expected valid %q", id)
		}
	}
}

func TestRejectRandom(t *testing.T) {
	if Valid("not-a-card") {
		t.Fatal("should reject")
	}
}
