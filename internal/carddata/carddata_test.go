package carddata_test

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/PAPAMICA/web-card/internal/carddata"
	"github.com/PAPAMICA/web-card/internal/legacyjson"
	"github.com/PAPAMICA/web-card/internal/vcard"
)

const legacyID = "ee4238e6e-b453-4425-ke74-ca60271302f9"

func fixture(t *testing.T, id string) (carddata.Data, []byte) {
	t.Helper()
	dir := filepath.Join("..", "testdata", "legacy", id)
	data, _, _, err := legacyjson.ParseFile(filepath.Join(dir, "json_data.js"))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := legacyjson.ToRaw(data)
	vcf, _ := os.ReadFile(filepath.Join(dir, "vcard.vcf"))
	return carddata.Parse(raw), vcf
}

// contentSet returns the comparable content of a vCard: every property except
// volatile ones, as "NAME;sorted-types:unescaped value".
func contentSet(src []byte) []string {
	var out []string
	for _, p := range vcard.Parse(src) {
		switch p.Name {
		case "BEGIN", "END", "VERSION", "PRODID", "REV":
			continue
		}
		types := p.Types()
		sort.Strings(types)
		out = append(out, p.Name+";"+strings.Join(types, ",")+":"+p.Text())
	}
	sort.Strings(out)
	return out
}

func TestNormalizeMergesOriginalVCard(t *testing.T) {
	d, vcf := fixture(t, legacyID)
	n := carddata.Normalize(d, vcf)
	phones := carddata.Phones(n)
	if len(phones) != 3 {
		t.Fatalf("phones: %+v", phones)
	}
	if phones[0].Value != "+41 79 123 45 67" || phones[0].Type != "mobile" {
		t.Fatalf("display value from json_data must be kept: %+v", phones[0])
	}
	if phones[2].Type != "fax" {
		t.Fatalf("fax from vCard: %+v", phones[2])
	}
	if got := len(carddata.Emails(n)); got != 2 {
		t.Fatalf("emails: %d", got)
	}
	if got := len(carddata.Addresses(n)); got != 3 {
		t.Fatalf("addresses: %+v", carddata.Addresses(n))
	}
	if !strings.Contains(carddata.Str(n, "note"), "TVA CHE-123.456.789") {
		t.Fatalf("note: %q", carddata.Str(n, "note"))
	}
}

// An imported card edited in V2 without touching its contact data must export
// exactly the same vCard content as the original file.
func TestVCardParityAfterEditorRoundTrip(t *testing.T) {
	d, vcf := fixture(t, legacyID)
	normalized := carddata.Normalize(d, vcf)
	saved, err := carddata.Sanitize(d, normalized)
	if err != nil {
		t.Fatal(err)
	}
	out := carddata.BuildVCard(saved, carddata.VCardOptions{Original: vcf, Now: time.Unix(0, 0)})
	want := contentSet(vcf)
	got := contentSet([]byte(out))
	if strings.Join(want, "\n") != strings.Join(got, "\n") {
		t.Fatalf("vCard content differs\nwant:\n%s\n\ngot:\n%s\n\nraw:\n%s", strings.Join(want, "\n"), strings.Join(got, "\n"), out)
	}
	for _, line := range []string{
		"TEL;type=CELL;type=VOICE;type=pref:+41791234567",
		"item2.ADR;type=HOME:;;Chemin des Vignes 4;Carouge;GE;1227;Suisse",
		`NOTE:Conseil & intégration\; depuis 1998\nHoraires : lun-ven 8h-18h\nTVA CHE-123.456.789`,
		"BDAY:1975-04-12",
	} {
		if !strings.Contains(out, line) {
			t.Fatalf("original line not preserved verbatim: %s\n%s", line, out)
		}
	}
}

func TestVCardEditedValueReplacesOriginal(t *testing.T) {
	d, vcf := fixture(t, legacyID)
	n := carddata.Normalize(d, vcf)
	phones := carddata.Phones(n)
	phones[1].Value = "+41 22 999 00 00"
	n["phones"] = phones
	saved, err := carddata.Sanitize(d, n)
	if err != nil {
		t.Fatal(err)
	}
	out := carddata.BuildVCard(saved, carddata.VCardOptions{Original: vcf})
	if strings.Contains(out, "+41 22 345 67 89") || !strings.Contains(out, "TEL;TYPE=WORK,VOICE:+41 22 999 00 00") {
		t.Fatalf("edited phone not applied:\n%s", out)
	}
}

// Cards without original vCard (created by earlier V2 builds) keep every phone,
// address and the NOTE built from bio.
func TestVCardFromFlatLegacyFields(t *testing.T) {
	d, _ := fixture(t, "550e8400-e29b-41d4-a716-446655440000")
	out := carddata.BuildVCard(d, carddata.VCardOptions{})
	for _, want := range []string{
		"N:Muller;Paul;;;", "FN:Paul Muller", "ORG:Muller SARL", "TITLE:Gérant",
		"EMAIL;TYPE=INTERNET,WORK:paul@example.fr",
		"TEL;TYPE=CELL,VOICE:+33 6 12 34 56 78",
		"ADR;TYPE=WORK:;;3 Avenue de Genève;Annemasse;;74100;France",
		"ADR;TYPE=HOME:;;Rue des Artisans;Saint-Julien;;74160;France",
		"URL:https://muller.example.fr",
		`NOTE:Plomberie\, chauffage`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in\n%s", want, out)
		}
	}
}

func TestVCardCanonicalCardURL(t *testing.T) {
	out := carddata.BuildVCard(carddata.Data{"firstname": "Ada", "lastname": "Lovelace"}, carddata.VCardOptions{
		CardURL: "https://web-card.fr/card/ada-lovelace",
	})
	if !strings.Contains(out, "URL:https://web-card.fr/card/ada-lovelace") {
		t.Fatalf("missing card url in vcard: %s", out)
	}
}

func TestSanitizeRejectsDangerousLinks(t *testing.T) {
	_, err := carddata.Sanitize(carddata.Data{}, carddata.Data{
		"links": []interface{}{map[string]interface{}{"label": "x", "url": "javascript:alert(1)"}},
	})
	if err == nil {
		t.Fatal("javascript: link must be rejected")
	}
	out, err := carddata.Sanitize(carddata.Data{"legacy_extra": "kept"}, carddata.Data{
		"website": "exemple.ch", "avatar": "/etc/passwd", "evil": "x",
	})
	if err != nil {
		t.Fatal(err)
	}
	if out["website"] != "https://exemple.ch" || out["legacy_extra"] != "kept" {
		t.Fatalf("unexpected: %+v", out)
	}
	if _, ok := out["evil"]; ok {
		t.Fatal("unknown client key must be dropped")
	}
	if _, ok := out["avatar"]; ok {
		t.Fatal("asset path must not come from client")
	}
}

func TestFoldKeepsUTF8(t *testing.T) {
	line := "NOTE:" + strings.Repeat("é", 80)
	folded := vcard.Fold(line)
	back := vcard.Parse([]byte("BEGIN:VCARD\r\n" + folded + "\r\nEND:VCARD\r\n"))
	if len(back) != 2 || back[1].Text() != strings.Repeat("é", 80) {
		t.Fatalf("fold/unfold mismatch: %+v", back)
	}
}
