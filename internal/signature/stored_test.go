package signature

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNormalizeStoredRejectsBadColors(t *testing.T) {
	raw, _ := json.Marshal(map[string]interface{}{"accent": "not-a-color", "text": "#112233"})
	o, err := NormalizeStored(raw)
	if err != nil {
		t.Fatal(err)
	}
	if o.Accent != "" || o.Text != "#112233" {
		t.Fatalf("bad accent stripped: %+v", o)
	}
}

func TestMarshalStoredRoundTrip(t *testing.T) {
	in := Options{Layout: "corporate", Accent: "#1D4ED8", Preamble: "Bonjour,", BlockOrder: []string{"contacts", "identity", "nope", "socials"}}
	raw, err := MarshalStored(in)
	if err != nil {
		t.Fatal(err)
	}
	o, err := NormalizeStored(raw)
	if err != nil {
		t.Fatal(err)
	}
	if o.Layout != "corporate" || o.Accent != "#1d4ed8" || o.Preamble != "Bonjour," {
		t.Fatalf("round trip: %+v", o)
	}
	if len(o.BlockOrder) != 3 || o.BlockOrder[0] != "contacts" || o.BlockOrder[1] != "identity" || o.BlockOrder[2] != "socials" {
		t.Fatalf("block order: %v", o.BlockOrder)
	}
}

func TestBackwardCompatEmptyStoredMatchesDefaults(t *testing.T) {
	empty := Render(sample(), assets, Options{})
	stored, err := NormalizeStored(json.RawMessage(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	fromDB := Render(sample(), assets, stored)
	if fromDB != empty {
		t.Fatal("empty stored options must render like zero Options")
	}
	if !strings.Contains(empty, "Ada") {
		t.Fatal("baseline signature must render sample name")
	}
}
