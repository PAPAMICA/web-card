package legacyconvert

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/PAPAMICA/web-card/internal/carddata"
	"github.com/PAPAMICA/web-card/internal/models"
)

// MappingRow describes one legacy → v2 field mapping for admin preview.
type MappingRow struct {
	Source   string `json:"source"`
	Target   string `json:"target"`
	Value    string `json:"value,omitempty"`
	Warn     bool   `json:"warn,omitempty"`
	WarnNote string `json:"warn_note,omitempty"`
}

// Preview is the dry-run result shown before converting.
type Preview struct {
	Rows      []MappingRow `json:"rows"`
	Warnings  []string     `json:"warnings"`
	Unmapped  []string     `json:"unmapped_keys"`
	Theme     string       `json:"theme"`
	PublicURL string       `json:"public_url_id"`
}

// ForJSON returns a copy whose list fields are non-nil so they encode as [] not null.
func (p Preview) ForJSON() Preview {
	if p.Rows == nil {
		p.Rows = make([]MappingRow, 0)
	}
	if p.Warnings == nil {
		p.Warnings = make([]string, 0)
	}
	if p.Unmapped == nil {
		p.Unmapped = make([]string, 0)
	}
	return p
}

var knownDataKeys = map[string]bool{
	"show_directions": true, "showPreview": true, "sharing": true, "url": true,
	"firstname": true, "lastname": true, "prefix": true, "suffix": true, "pronouns": true,
	"numbers_mobile": true, "numbers_phone": true, "numbers_fax": true,
	"email": true, "email2": true, "email3": true,
	"company": true, "job": true, "department": true, "headline": true,
	"venue": true, "street": true, "street_number": true, "state": true, "city": true, "zip": true, "country": true,
	"venue2": true, "street2": true, "street_number2": true, "state2": true, "city2": true, "zip2": true, "country2": true,
	"venue3": true, "street3": true, "street_number3": true, "state3": true, "city3": true, "zip3": true, "country3": true,
	"website": true, "bio": true, "note": true,
	"avatar": true, "avatar_extra": true, "welcome_screen": true, "welcome_extra": true,
	"logo": true, "banner": true, "form": true, "code": true,
	"phones": true, "emails": true, "addresses": true, "links": true,
	"leads_enabled": true, "seo_index": true, "show_qr": true, "show_wallet": true,
	"color1": true, "color2": true,
}

// BuildV2Data maps a legacy card into normalized v2 card JSON (structured lists + extras).
func BuildV2Data(legacy *models.ContactCard, origVCard []byte, publicURLID string) (json.RawMessage, Preview, error) {
	raw := carddata.Parse(legacy.Data)
	d := carddata.Normalize(raw, origVCard)
	pv := Preview{
		Theme: "modern", PublicURL: publicURLID,
		Rows: make([]MappingRow, 0), Warnings: make([]string, 0), Unmapped: make([]string, 0),
	}

	rows := make([]MappingRow, 0)
	add := func(src, tgt, val string) {
		if val == "" {
			return
		}
		rows = append(rows, MappingRow{Source: src, Target: tgt, Value: trimPreview(val)})
	}

	add("firstname", "data.firstname", carddata.Str(d, "firstname"))
	add("lastname", "data.lastname", carddata.Str(d, "lastname"))
	add("job", "data.job", carddata.Str(d, "job"))
	add("company", "data.company", carddata.Str(d, "company"))
	add("bio", "data.bio", carddata.Str(d, "bio"))
	add("note", "data.note", carddata.Str(d, "note"))
	add("website", "data.website", carddata.Str(d, "website"))

	for _, p := range carddata.Phones(d) {
		add("phones", "data.phones[]", fmt.Sprintf("%s (%s)", p.Value, p.Type))
	}
	for _, e := range carddata.Emails(d) {
		add("emails", "data.emails[]", fmt.Sprintf("%s (%s)", e.Value, e.Type))
	}
	for i, a := range carddata.Addresses(d) {
		add(fmt.Sprintf("address%d", i+1), "data.addresses[]", formatAddr(a))
	}
	for _, ch := range carddata.Channels(d) {
		add("code.channels", "data.code.channels[]", fmt.Sprintf("%s: %s", ch.Name, ch.Link))
	}

	add("color1", "card.color1", legacy.Color1)
	add("color2", "card.color2", legacy.Color2)
	add("wallet", "card.wallet", string(legacy.Wallet))
	pv.Rows = append(pv.Rows, rows...)
	pv.Rows = append(pv.Rows,
		MappingRow{Source: "theme", Target: "card.theme", Value: pv.Theme},
		MappingRow{Source: "public_id", Target: "public_url_id", Value: publicURLID},
	)

	// Links from channels + website.
	var links []carddata.Link
	if w := carddata.Str(d, "website"); w != "" {
		links = append(links, carddata.Link{Label: "Site web", URL: w})
	}
	for _, ch := range carddata.Channels(d) {
		links = append(links, carddata.Link{Label: ch.Name, URL: ch.Link})
	}
	d["links"] = links
	carddata.SyncFlat(d)

	// Preserve legacy-only keys in legacy_import_extras.
	extras := map[string]interface{}{}
	for k, v := range raw {
		if knownDataKeys[k] {
			continue
		}
		if strings.HasPrefix(k, "numbers_") {
			continue
		}
		extras[k] = v
		pv.Unmapped = append(pv.Unmapped, k)
	}
	if len(extras) > 0 {
		d["legacy_import_extras"] = extras
		pv.Warnings = append(pv.Warnings, fmt.Sprintf("%d clé(s) historique conservée(s) dans data.legacy_import_extras", len(extras)))
		for k := range extras {
			pv.Rows = append(pv.Rows, MappingRow{
				Source: k, Target: "data.legacy_import_extras." + k, Warn: true,
				WarnNote: "champ non mappé explicitement",
			})
		}
	}

	// v2 editor defaults where legacy omitted structured toggles.
	if _, ok := d["leads_enabled"]; !ok {
		d["leads_enabled"] = true
	}
	if _, ok := d["show_qr"]; !ok {
		d["show_qr"] = true
	}
	if _, ok := d["show_wallet"]; !ok {
		d["show_wallet"] = true
	}

	delete(d, "color1")
	delete(d, "color2")
	carddata.NormalizeStyleExtras(d)

	out, err := json.Marshal(d)
	if err != nil {
		return nil, pv, err
	}
	sort.Strings(pv.Unmapped)
	return out, pv.ForJSON(), nil
}

func formatAddr(a carddata.Address) string {
	parts := []string{a.Venue, strings.TrimSpace(a.StreetNumber + " " + a.Street), a.Zip, a.City, a.Country}
	var kept []string
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			kept = append(kept, strings.TrimSpace(p))
		}
	}
	return strings.Join(kept, ", ")
}

func trimPreview(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 120 {
		return s[:117] + "…"
	}
	return s
}
