package httpapi

import "testing"

func TestCsvSafeFirstCharOnly(t *testing.T) {
	if csvSafe("a+b@c") != "a+b@c" {
		t.Fatal("ne doit pas altérer le milieu")
	}
	if csvSafe("+33123456789") != "'+33123456789" {
		t.Fatal("prefixer + en tête")
	}
	if csvSafe("user@example.com") != "user@example.com" {
		t.Fatal("email intact")
	}
}