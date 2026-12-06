package carddata

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/PAPAMICA/web-card/internal/vcard"
)

type VCardOptions struct {
	// Photo is embedded as PHOTO when non-empty (JPEG or PNG bytes).
	Photo []byte
	// Original is the vCard shipped with an imported legacy card. Lines whose
	// value is unchanged are written back verbatim and properties the editor does
	// not model (BDAY, X-…) are preserved.
	Original []byte
	// CardURL is the canonical public page URL (slug when configured). Set only
	// for non-legacy cards so imported vCards stay byte-identical when pristine.
	CardURL string
	Now     time.Time
}

type genLine struct {
	name   string
	params string
	value  string // already escaped
	match  func(vcard.Property) bool
}

// BuildVCard renders a vCard 3.0 for the card data.
func BuildVCard(d Data, opt VCardOptions) string {
	if opt.Now.IsZero() {
		opt.Now = time.Now()
	}
	orig := vcard.Parse(opt.Original)
	used := make([]bool, len(orig))

	first, last := Str(d, "firstname"), Str(d, "lastname")
	fn := strings.TrimSpace(strings.Join(nonEmpty(Str(d, "prefix"), first, last, Str(d, "suffix")), " "))
	if fn == "" {
		fn = Str(d, "company")
	}
	var lines []genLine
	add := func(l genLine) { lines = append(lines, l) }

	nComps := []string{last, first, "", Str(d, "prefix"), Str(d, "suffix")}
	add(genLine{name: "N", value: joinComps(nComps), match: func(p vcard.Property) bool {
		c := p.Components()
		return len(c) >= 2 && fold(c[0]) == fold(last) && fold(c[1]) == fold(first)
	}})
	add(genLine{name: "FN", value: vcard.Escape(fn), match: textMatch(fn)})
	if company := Str(d, "company"); company != "" {
		v := vcard.Escape(company)
		if dep := Str(d, "department"); dep != "" {
			v += ";" + vcard.Escape(dep)
		}
		add(genLine{name: "ORG", value: v, match: func(p vcard.Property) bool {
			c := p.Components()
			return len(c) > 0 && fold(c[0]) == fold(company)
		}})
	}
	if job := Str(d, "job"); job != "" {
		add(genLine{name: "TITLE", value: vcard.Escape(job), match: textMatch(job)})
	}
	for _, e := range Emails(d) {
		if strings.TrimSpace(e.Value) == "" {
			continue
		}
		val := strings.TrimSpace(e.Value)
		add(genLine{name: "EMAIL", params: "TYPE=INTERNET," + strings.ToUpper(oneOf(e.Type, EmailTypes, "work")), value: vcard.Escape(val),
			match: func(p vcard.Property) bool {
				return strings.EqualFold(strings.TrimPrefix(p.Text(), "mailto:"), val)
			}})
	}
	for _, ph := range Phones(d) {
		if strings.TrimSpace(ph.Value) == "" {
			continue
		}
		val := strings.TrimSpace(ph.Value)
		add(genLine{name: "TEL", params: phoneParams(ph.Type), value: vcard.Escape(val),
			match: func(p vcard.Property) bool { return samePhone(strings.TrimPrefix(p.Text(), "tel:"), val) }})
	}
	for _, a := range Addresses(d) {
		if a.Empty() {
			continue
		}
		addr := a
		street := strings.TrimSpace(strings.Join(nonEmpty(a.StreetNumber, a.Street), " "))
		if street == "" {
			street = a.Venue
		}
		comps := []string{a.POBox, a.Ext, street, a.City, a.State, a.Zip, a.Country}
		add(genLine{name: "ADR", params: "TYPE=" + strings.ToUpper(oneOf(a.Type, AddressTypes, "work")), value: joinComps(comps),
			match: func(p vcard.Property) bool {
				o := addressFromVCard(p)
				return addressKey(o) == addressKey(addr) || sameWords(addressKeyLoose(o), addressKeyLoose(addr))
			}})
	}
	if w := Str(d, "website"); w != "" {
		add(genLine{name: "URL", value: vcard.Escape(w), match: textMatch(w)})
	}
	if u := strings.TrimSpace(opt.CardURL); u != "" {
		add(genLine{name: "URL", value: vcard.Escape(u), match: textMatch(u)})
	}
	if len(opt.Original) == 0 {
		for _, l := range Links(d) {
			if strings.TrimSpace(l.URL) != "" {
				add(genLine{name: "URL", value: vcard.Escape(strings.TrimSpace(l.URL))})
			}
		}
		for _, c := range Channels(d) {
			add(genLine{name: "X-SOCIALPROFILE", params: "TYPE=" + socialType(c.Name), value: vcard.Escape(ChannelURL(c))})
		}
	}
	if note := noteText(d); note != "" {
		add(genLine{name: "NOTE", value: vcard.Escape(note), match: textMatch(note)})
	}

	var b strings.Builder
	write := func(s string) { b.WriteString(vcard.Fold(s)); b.WriteString("\r\n") }
	writeRaw := func(s string) { b.WriteString(s); b.WriteString("\r\n") }
	write("BEGIN:VCARD")
	write("VERSION:3.0")
	write("PRODID:-//WebCard//FR")
	for _, l := range lines {
		if l.match != nil {
			if i := findUnused(orig, used, l.name, l.match); i >= 0 {
				used[i] = true
				writeRaw(orig[i].Raw)
				continue
			}
		}
		head := l.name
		if l.params != "" {
			head += ";" + l.params
		}
		write(head + ":" + l.value)
	}
	if len(opt.Photo) > 0 {
		t := "JPEG"
		if http.DetectContentType(opt.Photo) == "image/png" {
			t = "PNG"
		}
		write(fmt.Sprintf("PHOTO;ENCODING=b;TYPE=%s:%s", t, base64.StdEncoding.EncodeToString(opt.Photo)))
	}
	modelled := map[string]bool{
		"BEGIN": true, "END": true, "VERSION": true, "PRODID": true, "REV": true, "N": true, "FN": true,
		"ORG": true, "TITLE": true, "EMAIL": true, "TEL": true, "ADR": true, "URL": true, "NOTE": true,
	}
	for i, p := range orig {
		if used[i] || modelled[p.Name] {
			continue
		}
		if p.Name == "PHOTO" && (len(opt.Photo) > 0 || strings.TrimSpace(p.Value) == "") {
			continue
		}
		if strings.TrimSpace(p.Value) == "" {
			continue
		}
		writeRaw(p.Raw)
	}
	write("REV:" + opt.Now.UTC().Format("2006-01-02T15:04:05Z"))
	write("END:VCARD")
	return b.String()
}

func findUnused(orig []vcard.Property, used []bool, name string, match func(vcard.Property) bool) int {
	for i, p := range orig {
		if !used[i] && p.Name == name && match(p) {
			return i
		}
	}
	return -1
}

func textMatch(v string) func(vcard.Property) bool {
	return func(p vcard.Property) bool { return fold(p.Text()) == fold(v) }
}

func joinComps(c []string) string {
	out := make([]string, len(c))
	for i, s := range c {
		out[i] = vcard.Escape(s)
	}
	return strings.Join(out, ";")
}

func nonEmpty(s ...string) []string {
	var out []string
	for _, x := range s {
		if strings.TrimSpace(x) != "" {
			out = append(out, strings.TrimSpace(x))
		}
	}
	return out
}

func phoneParams(t string) string {
	switch t {
	case "mobile":
		return "TYPE=CELL,VOICE"
	case "home":
		return "TYPE=HOME,VOICE"
	case "fax":
		return "TYPE=WORK,FAX"
	case "other":
		return "TYPE=VOICE"
	}
	return "TYPE=WORK,VOICE"
}

// noteText is the vCard NOTE: the explicit note when set, otherwise the
// historical behaviour (bio followed by a free-text "form" mention).
func noteText(d Data) string {
	if v, ok := d["note"]; ok && v != nil {
		if s := strings.TrimSpace(fmt.Sprint(v)); s != "" {
			return s
		}
	}
	note := Str(d, "bio")
	if f, ok := d["form"].(string); ok {
		if frag := strings.TrimSpace(f); frag != "" {
			if note != "" {
				note += "\n"
			}
			note += frag
		}
	}
	return note
}

func socialType(name string) string {
	return strings.ToLower(strings.ReplaceAll(name, " ", ""))
}

// ChannelURL turns a stored social handle into an absolute URL.
func ChannelURL(c Channel) string {
	raw := strings.TrimSpace(c.Link)
	if raw == "" {
		return ""
	}
	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "http://") {
		return raw
	}
	handle := strings.TrimPrefix(raw, "@")
	switch c.Name {
	case "Twitter", "X":
		return "https://x.com/" + handle
	case "Instagram":
		return "https://instagram.com/" + handle
	case "Snapchat":
		return "https://snapchat.com/add/" + handle
	case "TikTok":
		if !strings.Contains(raw, ".") {
			return "https://www.tiktok.com/@" + handle
		}
	case "WhatsApp":
		return "https://wa.me/" + digits(raw)
	case "GitHub":
		if !strings.Contains(raw, ".") {
			return "https://github.com/" + handle
		}
	}
	return "https://" + raw
}
