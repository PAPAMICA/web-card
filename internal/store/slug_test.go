package store

import "testing"

func TestReservedSlug(t *testing.T) {
	if err := ValidateSlug("app"); err == nil {
		t.Fatal("expected reserved")
	}
	if err := ValidateSlug("mon-slug"); err != nil {
		t.Fatal(err)
	}
}
