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
