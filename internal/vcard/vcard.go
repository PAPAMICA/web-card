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
	if d.NumbersMobile != "" {
		b.WriteString(fmt.Sprintf("TEL;TYPE=cell,voice:%s\r\n", escape(d.NumbersMobile)))
	}
	if d.NumbersPhone != "" {
		b.WriteString(fmt.Sprintf("TEL;TYPE=work,voice:%s\r\n", escape(d.NumbersPhone)))
	}
	if d.NumbersFax != "" {
		b.WriteString(fmt.Sprintf("TEL;TYPE=fax:%s\r\n", escape(d.NumbersFax)))
	}
	adr := formatAdr(d)
	if adr != "" {
		b.WriteString(fmt.Sprintf("ADR;TYPE=work:%s\r\n", adr))
	}
	if d.Website != "" {
		b.WriteString(fmt.Sprintf("URL:%s\r\n", escape(d.Website)))
	}
	if len(photoBytes) > 0 {
		enc := base64.StdEncoding.EncodeToString(photoBytes)
		b.WriteString(fmt.Sprintf("PHOTO;ENCODING=b;TYPE=JPEG:%s\r\n", foldLine(enc)))
	}
	if d.Bio != "" {
		b.WriteString(fmt.Sprintf("NOTE:%s\r\n", escape(d.Bio)))
	}
	b.WriteString(fmt.Sprintf("REV:%s\r\n", time.Now().UTC().Format("2006-01-02T15:04:05Z")))
	b.WriteString("END:VCARD\r\n")
	return b.String()
}

func BuildV3(card *models.ContactCard, photoBytes []byte) string {
	v4 := Build(card, photoBytes)
	return strings.Replace(v4, "VERSION:4.0", "VERSION:3.0", 1)
}

func formatAdr(d models.CardData) string {
	parts := []string{
		"", // PO box
		"", // extended
		strings.TrimSpace(d.StreetNumber + " " + d.Street),
		d.City,
		d.State,
		d.Zip,
		d.Country,
	}
	if strings.Trim(strings.Join(parts[2:], " "), " ") == "" && d.Venue == "" {
		return ""
	}
	if parts[2] == "" && d.Venue != "" {
		parts[2] = d.Venue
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