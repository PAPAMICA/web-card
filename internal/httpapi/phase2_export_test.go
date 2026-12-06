package httpapi

import "testing"

func TestValidateLeadPayloadEmailAndScalars(t *testing.T) {
	err := validateLeadPayload(map[string]interface{}{
		"email": "bad",
		"firstname": "x",
	})
	if err == nil {
		t.Fatal("email invalide")
	}
	err = validateLeadPayload(map[string]interface{}{
		"email": "a@b.fr",
		"meta": map[string]string{"nested": "x"},
	})
	if err == nil {
		t.Fatal("nested interdit")
	}
	if err := validateLeadPayload(map[string]interface{}{
		"email": "a@b.fr", "firstname": "Ann", "lastname": "B",
	}); err != nil {
		t.Fatal(err)
	}
}

func TestValidateBannerImagePath(t *testing.T) {
	if err := validateBannerImagePath("/uploads/x.png"); err != nil {
		t.Fatal(err)
	}
	if err := validateBannerImagePath("https://cdn.example/x.png"); err != nil {
		t.Fatal(err)
	}
	if err := validateBannerImagePath("http://evil/x.png"); err == nil {
		t.Fatal("http interdit")
	}
}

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