package vcard

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/PAPAMICA/web-card/internal/models"
)

func Build(card *models.ContactCard, photoBytes []byte) string {
	var d models.CardData
	_ = json.Unmarshal(card.Data, &d)
	phones, addrs, note := collectFromJSON(card.Data)

	first := d.Firstname
	last := d.Lastname
	fn := strings.TrimSpace(first + " " + last)
	if fn == "" {
		fn = d.Company
	}

	var b strings.Builder
	b.WriteString("BEGIN:VCARD\r\n")
	b.WriteString("VERSION:4.0\r\n")
	b.WriteString("PRODID:-//WebCard//FR\r\n")
	b.WriteString(fmt.Sprintf("N:%s;%s;;;\r\n", escape(last), escape(first)))
	b.WriteString(fmt.Sprintf("FN:%s\r\n", escape(fn)))
	if d.Company != "" {
		b.WriteString(fmt.Sprintf("ORG:%s\r\n", escape(d.Company)))
	}
	if d.Job != "" {
		b.WriteString(fmt.Sprintf("TITLE:%s\r\n", escape(d.Job)))
	}
	if d.Email != "" {
		b.WriteString(fmt.Sprintf("EMAIL;TYPE=work:%s\r\n", escape(d.Email)))
	}
	if len(phones) == 0 {
		if d.NumbersMobile != "" {
			phones = append(phones, d.NumbersMobile)
		}
		if d.NumbersPhone != "" {
			phones = append(phones, d.NumbersPhone)
		}
		if d.NumbersFax != "" {
			phones = append(phones, d.NumbersFax)
		}
	}
	seenPhone := map[string]struct{}{}
	for _, p := range phones {
		if _, ok := seenPhone[p]; ok {
			continue
		}
		seenPhone[p] = struct{}{}
		b.WriteString(fmt.Sprintf("TEL;TYPE=voice:%s\r\n", escape(p)))
	}
	if len(addrs) == 0 {
		if adr := formatAdr(d.Venue, d.StreetNumber, d.Street, d.City, d.State, d.Zip, d.Country); adr != "" {
			b.WriteString(fmt.Sprintf("ADR;TYPE=work:%s\r\n", adr))
		}
	} else {
		for _, a := range addrs {
			adr := formatAdr(a.venue, "", a.street, a.city, a.state, a.zip, a.country)
			if adr != "" {
				t := "work"
				if a.suffix == "2" {
					t = "home"
				} else if a.suffix == "3" {
					t = "other"
				}
				b.WriteString(fmt.Sprintf("ADR;TYPE=%s:%s\r\n", t, adr))
			}
		}
	}
	if d.Website != "" {
		b.WriteString(fmt.Sprintf("URL:%s\r\n", escape(d.Website)))
	}
	if len(photoBytes) > 0 {
		enc := base64.StdEncoding.EncodeToString(photoBytes)
		b.WriteString(fmt.Sprintf("PHOTO;ENCODING=b;TYPE=JPEG:%s\r\n", foldLine(enc)))
	}
	if note != "" {
		b.WriteString(fmt.Sprintf("NOTE:%s\r\n", escape(note)))
	}
	b.WriteString(fmt.Sprintf("REV:%s\r\n", time.Now().UTC().Format("2006-01-02T15:04:05Z")))
	b.WriteString("END:VCARD\r\n")
	return b.String()
}

func BuildV3(card *models.ContactCard, photoBytes []byte) string {
	v4 := Build(card, photoBytes)
	return strings.Replace(v4, "VERSION:4.0", "VERSION:3.0", 1)
}

func formatAdr(venue, streetNum, street, city, state, zip, country string) string {
	line := strings.TrimSpace(streetNum + " " + street)
	if line == "" && venue != "" {
		line = venue
	}
	parts := []string{"", "", line, city, state, zip, country}
	if strings.Trim(strings.Join(parts[2:], " "), " ") == "" {
		return ""
	}
	for i, p := range parts {
		parts[i] = escape(p)
	}
	return strings.Join(parts, ";")
}

func escape(s string) string {
	return strings.NewReplacer("\\", "\\\\", ";", "\\;", ",", "\\,", "\n", "\\n").Replace(s)
}

func foldLine(s string) string {
	if len(s) <= 70 {
		return s
	}
	var out strings.Builder
	for i := 0; i < len(s); i += 70 {
		end := i + 70
		if end > len(s) {
			end = len(s)
		}
		if i > 0 {
			out.WriteString("\r\n ")
		}
		out.WriteString(s[i:end])
	}
	return out.String()
}

func LoadPhoto(path string) ([]byte, error) {
	if path == "" {
		return nil, nil
	}
	return os.ReadFile(path)
}