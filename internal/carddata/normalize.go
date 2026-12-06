package carddata

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/PAPAMICA/web-card/internal/vcard"
)

type Data = map[string]interface{}

func Parse(raw []byte) Data {
	d := Data{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &d)
	}
	if d == nil {
		d = Data{}
	}
	return d
}

func Str(d Data, k string) string {
	v, ok := d[k]
	if !ok || v == nil {
		return ""
	}
	s := strings.TrimSpace(fmt.Sprint(v))
	if s == "<"+k+">" {
		return ""
	}
	return s
}

func decode[T any](d Data, k string) ([]T, bool) {
	v, ok := d[k]
	if !ok || v == nil {
		return nil, false
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, false
	}
	var out []T
	if json.Unmarshal(b, &out) != nil {
		return nil, false
	}
	return out, true
}

func Phones(d Data) []Phone {
	if p, ok := decode[Phone](d, "phones"); ok {
		return p
	}
	return flatPhones(d)
}

func Emails(d Data) []Email {
	if e, ok := decode[Email](d, "emails"); ok {
		return e
	}
	return flatEmails(d)
}

func Addresses(d Data) []Address {
	if a, ok := decode[Address](d, "addresses"); ok {
		return a
	}
	return flatAddresses(d)
}

func Links(d Data) []Link {
	l, _ := decode[Link](d, "links")
	return l
}

func Channels(d Data) []Channel {
	code, ok := d["code"].(map[string]interface{})
	if !ok {
		return nil
	}
	b, _ := json.Marshal(code["channels"])
	var out []Channel
	_ = json.Unmarshal(b, &out)
	var kept []Channel
	for _, c := range out {
		l := strings.TrimSpace(c.Link)
		if l == "" || strings.HasPrefix(l, "<") {
			continue
		}
		kept = append(kept, c)
	}
	return kept
}

func flatPhones(d Data) []Phone {
	var keys []string
	for k := range d {
		if strings.HasPrefix(k, "numbers_") {
			keys = append(keys, k)
		}
	}
	rank := func(k string) int {
		switch k {
		case "numbers_mobile":
			return 0
		case "numbers_phone":
			return 1
		case "numbers_fax":
			return 2
		}
		return 3
	}
	sort.Slice(keys, func(i, j int) bool {
		if rank(keys[i]) != rank(keys[j]) {
			return rank(keys[i]) < rank(keys[j])
		}
		return keys[i] < keys[j]
	})
	var out []Phone
	for _, k := range keys {
		v := Str(d, k)
		if v == "" {
			continue
		}
		t := "work"
		switch {
		case strings.Contains(k, "mobile"):
			t = "mobile"
		case strings.Contains(k, "fax"):
			t = "fax"
		}
		out = append(out, Phone{Type: t, Value: v})
	}
	return out
}

func flatEmails(d Data) []Email {
	var out []Email
	for _, k := range []string{"email", "email2", "email3"} {
		if v := Str(d, k); v != "" {
			out = append(out, Email{Type: "work", Value: v})
		}
	}
	return out
}

func flatAddresses(d Data) []Address {
	var out []Address
	for i, suf := range []string{"", "2", "3"} {
		a := Address{
			Type:         AddressTypes[i],
			Venue:        Str(d, "venue"+suf),
			Street:       Str(d, "street"+suf),
			StreetNumber: Str(d, "street_number"+suf),
			Zip:          Str(d, "zip"+suf),
			City:         Str(d, "city"+suf),
			State:        Str(d, "state"+suf),
			Country:      Str(d, "country"+suf),
		}
		if !a.Empty() {
			out = append(out, a)
		}
	}
	return out
}

// Normalize returns a copy of the stored data where the structured lists are always
// present. When the original vCard of an imported card is available, its phones,
// e-mails, addresses and NOTE are merged so the editor shows everything the vCard
// contained.
func Normalize(d Data, original []byte) Data {
	out := Data{}
	for k, v := range d {
		out[k] = v
	}
	phones := Phones(d)
	emails := Emails(d)
	addrs := Addresses(d)
	_, hasNote := d["note"]
	if len(original) > 0 {
		for _, p := range vcard.Parse(original) {
			switch p.Name {
			case "TEL":
				v := strings.TrimPrefix(p.Text(), "tel:")
				if v != "" && !containsPhone(phones, v) {
					phones = append(phones, Phone{Type: phoneTypeFromVCard(p), Value: v})
				}
			case "EMAIL":
				v := strings.TrimPrefix(p.Text(), "mailto:")
				if v != "" && !containsEmail(emails, v) {
					emails = append(emails, Email{Type: typeFromVCard(p, "work"), Value: v})
				}
			case "ADR":
				a := addressFromVCard(p)
				if !a.Empty() && !containsAddress(addrs, a) {
					addrs = append(addrs, a)
				}
			case "NOTE":
				if !hasNote {
					out["note"] = p.Text()
					hasNote = true
				}
			case "N":
				c := p.Components()
				if Str(out, "lastname") == "" && Str(out, "firstname") == "" && len(c) >= 2 {
					out["lastname"], out["firstname"] = c[0], c[1]
				}
			case "ORG":
				if Str(out, "company") == "" {
					out["company"] = p.Components()[0]
				}
			case "TITLE":
				if Str(out, "job") == "" {
					out["job"] = p.Text()
				}
			case "URL":
				if Str(out, "website") == "" {
					out["website"] = p.Text()
				}
			}
		}
	}
	out["phones"] = nonNil(phones)
	out["emails"] = nonNil(emails)
	out["addresses"] = nonNil(addrs)
	if _, ok := out["links"]; !ok {
		out["links"] = []Link{}
	}
	NormalizeStyleExtras(out)
	return out
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func phoneTypeFromVCard(p vcard.Property) string {
	switch {
	case p.HasType("cell"):
		return "mobile"
	case p.HasType("fax"):
		return "fax"
	case p.HasType("home"):
		return "home"
	case p.HasType("work"):
		return "work"
	}
	return "other"
}

func typeFromVCard(p vcard.Property, def string) string {
	switch {
	case p.HasType("home"):
		return "home"
	case p.HasType("work"):
		return "work"
	}
	return def
}

func addressFromVCard(p vcard.Property) Address {
	c := p.Components()
	for len(c) < 7 {
		c = append(c, "")
	}
	return Address{
		Type: typeFromVCard(p, "work"), POBox: c[0], Ext: c[1], Street: c[2],
		City: c[3], State: c[4], Zip: c[5], Country: c[6],
	}
}

// SyncFlat rewrites the historical flat keys from the structured lists.
func SyncFlat(d Data) {
	phones := Phones(d)
	for _, k := range []string{"numbers_mobile", "numbers_phone", "numbers_fax"} {
		d[k] = ""
	}
	for _, p := range phones {
		k := "numbers_phone"
		switch p.Type {
		case "mobile":
			k = "numbers_mobile"
		case "fax":
			k = "numbers_fax"
		}
		if Str(d, k) == "" {
			d[k] = p.Value
		}
	}
	emails := Emails(d)
	d["email"] = ""
	if len(emails) > 0 {
		d["email"] = emails[0].Value
	}
	addrs := Addresses(d)
	for i, suf := range []string{"", "2", "3"} {
		var a Address
		if i < len(addrs) {
			a = addrs[i]
		}
		d["venue"+suf] = a.Venue
		d["street"+suf] = a.Street
		d["street_number"+suf] = a.StreetNumber
		d["zip"+suf] = a.Zip
		d["city"+suf] = a.City
		d["state"+suf] = a.State
		d["country"+suf] = a.Country
	}
}

func digits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func samePhone(a, b string) bool {
	da, db := digits(a), digits(b)
	if da == "" || db == "" {
		return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
	}
	if da == db {
		return true
	}
	// +41 22 … vs 022 …: compare national significant numbers.
	ta, tb := strings.TrimLeft(da, "0"), strings.TrimLeft(db, "0")
	if len(ta) >= 8 && len(tb) >= 8 {
		return strings.HasSuffix(ta, tb) || strings.HasSuffix(tb, ta)
	}
	return false
}

func containsPhone(list []Phone, v string) bool {
	for _, p := range list {
		if samePhone(p.Value, v) {
			return true
		}
	}
	return false
}

func containsEmail(list []Email, v string) bool {
	for _, e := range list {
		if strings.EqualFold(strings.TrimSpace(e.Value), strings.TrimSpace(v)) {
			return true
		}
	}
	return false
}

func fold(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

func addressKey(a Address) string {
	street := strings.TrimSpace(a.StreetNumber + " " + a.Street)
	if street == "" {
		street = a.Venue
	}
	return fold(street + "|" + a.City + "|" + a.Zip)
}

func addressKeyLoose(a Address) string {
	return strings.Join(strings.Fields(strings.NewReplacer(",", " ", "|", " ").Replace(
		fold(a.StreetNumber+" "+a.Street+" "+a.City+" "+a.Zip))), " ")
}

func containsAddress(list []Address, a Address) bool {
	for _, x := range list {
		if addressKey(x) == addressKey(a) || sameWords(addressKeyLoose(x), addressKeyLoose(a)) {
			return true
		}
	}
	return false
}

// sameWords is true when both strings contain the same multiset of words
// ("12 rue X" vs "rue X 12").
func sameWords(a, b string) bool {
	wa, wb := strings.Fields(a), strings.Fields(b)
	if len(wa) == 0 || len(wa) != len(wb) {
		return false
	}
	sort.Strings(wa)
	sort.Strings(wb)
	return strings.Join(wa, " ") == strings.Join(wb, " ")
}
