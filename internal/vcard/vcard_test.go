package vcard

import (
	"encoding/json"
	"testing"

	"github.com/PAPAMICA/web-card/internal/models"
)

func TestMultiAddressAndPhones(t *testing.T) {
	raw, _ := json.Marshal(map[string]string{
		"firstname": "A", "lastname": "B",
		"venue": "Siège", "street": "rue A", "city": "Genève", "zip": "1200", "country": "CH",
		"venue2": "Bureau", "street2": "rue B", "city2": "Lausanne",
		"numbers_mobile": "+111", "numbers_phone": "+222",
		"bio": "Note principale", "form": "Mention légale",
	})
	card := &models.ContactCard{Data: raw}
	out := Build(card, nil)
	if !containsAll(out, "ADR;TYPE=work:", "ADR;TYPE=home:", "TEL;TYPE=voice:+111", "TEL;TYPE=voice:+222", "NOTE:") {
		t.Fatalf("missing fields:\n%s", out)
	}
}

func containsAll(s string, parts ...string) bool {
	for _, p := range parts {
		if !stringsContains(s, p) {
			return false
		}
	}
	return true
}

func stringsContains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}