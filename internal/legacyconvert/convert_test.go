package legacyconvert

import (
	"encoding/json"
	"testing"

	"github.com/PAPAMICA/web-card/internal/carddata"
	"github.com/PAPAMICA/web-card/internal/models"
)

func TestBuildV2DataMapsCoreFields(t *testing.T) {
	raw := []byte(`{"firstname":"Jeanne","lastname":"Dupont","job":"CEO","company":"ACME","email":"a@b.c",
		"numbers_mobile":"+1","website":"https://ex.com","bio":"Hi",
		"code":{"channels":[{"name":"LinkedIn","link":"https://li.test"}]},
		"custom_legacy_flag":true}`)
	legacy := &models.ContactCard{PublicID: "pid-1", Color1: "#111111", Color2: "#222222", Theme: "legacy", Data: raw}
	data, pv, err := BuildV2Data(legacy, nil, "pid-1")
	if err != nil {
		t.Fatal(err)
	}
	d := carddata.Parse(data)
	if carddata.DisplayName(d) != "Jeanne Dupont" {
		t.Fatalf("name: %s", carddata.DisplayName(d))
	}
	if len(carddata.Phones(d)) != 1 || carddata.Emails(d)[0].Value != "a@b.c" {
		t.Fatalf("phones/emails: %+v %+v", carddata.Phones(d), carddata.Emails(d))
	}
	ex, _ := d["legacy_import_extras"].(map[string]interface{})
	if ex["custom_legacy_flag"] != true {
		t.Fatalf("extras: %v", ex)
	}
	if pv.Theme != "modern" || pv.PublicURL != "pid-1" {
		t.Fatalf("preview: %+v", pv)
	}
	b, _ := json.Marshal(d)
	if len(b) == 0 {
		t.Fatal("empty output")
	}
}

func TestBuildV2DataNormalizesWelcomeExtraColors(t *testing.T) {
	raw := []byte(`{"firstname":"A","lastname":"B",
		"welcome_extra":{"zoom":60,"background":"rgb(255, 0, 128)"},
		"avatar_extra":{"zoom":90,"background":"#abc"}}`)
	legacy := &models.ContactCard{PublicID: "pid-rgb", Theme: "legacy", Data: raw}
	data, _, err := BuildV2Data(legacy, nil, "pid-rgb")
	if err != nil {
		t.Fatal(err)
	}
	d := carddata.Parse(data)
	w := d["welcome_extra"].(map[string]interface{})
	a := d["avatar_extra"].(map[string]interface{})
	if w["background"] != "#ff0080" || a["background"] != "#aabbcc" {
		t.Fatalf("welcome=%v avatar=%v", w["background"], a["background"])
	}
}

func TestPreviewJSONEncodesEmptyListFields(t *testing.T) {
	raw := []byte(`{"firstname":"A","lastname":"B"}`)
	legacy := &models.ContactCard{PublicID: "pid-2", Theme: "legacy", Data: raw}
	_, pv, err := BuildV2Data(legacy, nil, "pid-2")
	if err != nil {
		t.Fatal(err)
	}
	if len(pv.Warnings) != 0 || len(pv.Unmapped) != 0 {
		t.Fatalf("expected no warnings/unmapped, got warnings=%v unmapped=%v", pv.Warnings, pv.Unmapped)
	}
	b, err := json.Marshal(pv)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"warnings", "unmapped_keys", "rows"} {
		raw := m[key]
		if len(raw) == 0 {
			t.Fatalf("%s missing from JSON", key)
		}
		if raw[0] == 'n' {
			t.Fatalf("%s encoded as null, want []", key)
		}
		if raw[0] != '[' {
			t.Fatalf("%s encoded as %s, want array", key, raw)
		}
	}
}
