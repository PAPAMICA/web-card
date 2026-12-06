package httpapi

import "testing"

func TestValidHexColor(t *testing.T) {
	if !validHexColor("#0288d1") {
		t.Fatal("expected valid")
	}
	if validHexColor("0288d1") || validHexColor("#gggggg") {
		t.Fatal("expected invalid")
	}
}