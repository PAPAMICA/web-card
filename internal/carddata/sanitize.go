package carddata

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	maxShort = 200
	maxLong  = 4000
	maxItems = 20
)

var shortFields = []string{
	"firstname", "lastname", "prefix", "suffix", "pronouns", "job", "company", "department",
	"headline", "website",
}
var longFields = []string{"bio", "note"}
var boolFields = []string{"sharing", "show_directions", "leads_enabled", "seo_index", "show_qr", "show_wallet"}

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func ValidHexColor(c string) bool { return hexColor.MatchString(c) }

// Sanitize merges the editor payload into the stored data. Unknown keys sent by
// the client are dropped; unknown keys already stored (legacy json_data extras)
// are preserved. Asset paths are never taken from the client.
func Sanitize(stored Data, in Data) (Data, error) {
	out := Data{}
	for k, v := range stored {
		out[k] = v
	}
	for _, k := range shortFields {
		if v, ok := in[k]; ok {
			s, err := text(v, maxShort, k)
			if err != nil {
				return nil, err
			}
			out[k] = s
		}
	}
	for _, k := range longFields {
		if v, ok := in[k]; ok {
			s, err := text(v, maxLong, k)
			if err != nil {
				return nil, err
			}
			out[k] = s
		}
	}
	for _, k := range boolFields {
		if v, ok := in[k]; ok {
			b, isBool := v.(bool)
			if !isBool {
				return nil, fmt.Errorf("%s: booléen attendu", k)
			}
			out[k] = b
		}
	}
	if w := Str(out, "website"); w != "" {
		fixed, err := safeURL(w)
		if err != nil {
			return nil, fmt.Errorf("site web: %w", err)
		}
		out["website"] = fixed
	}
	if v, ok := in["phones"]; ok {
		list, err := decodeList[Phone](v, "phones")
		if err != nil {
			return nil, err
		}
		var clean []Phone
		for _, p := range list {
			p.Value = strings.TrimSpace(p.Value)
			if p.Value == "" {
				continue
			}
			if utf8.RuneCountInString(p.Value) > 40 || utf8.RuneCountInString(p.Label) > 60 {
				return nil, fmt.Errorf("téléphone trop long")
			}
			p.Type = oneOf(p.Type, PhoneTypes, "work")
			clean = append(clean, p)
		}
		out["phones"] = nonNil(clean)
	}
	if v, ok := in["emails"]; ok {
		list, err := decodeList[Email](v, "emails")
		if err != nil {
			return nil, err
		}
		var clean []Email
		for _, e := range list {
			e.Value = strings.TrimSpace(e.Value)
			if e.Value == "" {
				continue
			}
			if len(e.Value) > 254 || !strings.Contains(e.Value, "@") || strings.ContainsAny(e.Value, " <>\"\r\n") {
				return nil, fmt.Errorf("e-mail invalide: %s", e.Value)
			}
			e.Type = oneOf(e.Type, EmailTypes, "work")
			clean = append(clean, e)
		}
		out["emails"] = nonNil(clean)
	}
	if v, ok := in["addresses"]; ok {
		list, err := decodeList[Address](v, "addresses")
		if err != nil {
			return nil, err
		}
		var clean []Address
		for _, a := range list {
			for _, f := range []*string{&a.Label, &a.Venue, &a.Street, &a.StreetNumber, &a.POBox, &a.Ext, &a.Zip, &a.City, &a.State, &a.Country} {
				*f = strings.TrimSpace(*f)
				if utf8.RuneCountInString(*f) > maxShort {
					return nil, fmt.Errorf("adresse trop longue")
				}
			}
			if a.Empty() {
				continue
			}
			a.Type = oneOf(a.Type, AddressTypes, "work")
			clean = append(clean, a)
		}
		out["addresses"] = nonNil(clean)
	}
	if v, ok := in["links"]; ok {
		list, err := decodeList[Link](v, "links")
		if err != nil {
			return nil, err
		}
		var clean []Link
		for _, l := range list {
			l.Label = strings.TrimSpace(l.Label)
			if strings.TrimSpace(l.URL) == "" {
				continue
			}
			u, err := safeURL(l.URL)
			if err != nil {
				return nil, fmt.Errorf("lien %q: %w", l.Label, err)
			}
			if utf8.RuneCountInString(l.Label) > 80 {
				return nil, fmt.Errorf("libellé de lien trop long")
			}
			l.URL = u
			clean = append(clean, l)
		}
		out["links"] = nonNil(clean)
	}
	if v, ok := in["code"]; ok {
		m, isMap := v.(map[string]interface{})
		if !isMap {
			return nil, fmt.Errorf("code: objet attendu")
		}
		list, err := decodeList[Channel](m["channels"], "réseaux")
		if err != nil {
			return nil, err
		}
		var clean []Channel
		for _, c := range list {
			c.Link = strings.TrimSpace(c.Link)
			c.Name = strings.TrimSpace(c.Name)
			if c.Name == "" || c.Link == "" || strings.HasPrefix(c.Link, "<") {
				continue
			}
			if len(c.Link) > 300 || len(c.Name) > 40 || len(c.Label) > 80 {
				return nil, fmt.Errorf("réseau social trop long")
			}
			if strings.Contains(c.Link, "://") {
				if _, err := safeURL(c.Link); err != nil {
					return nil, fmt.Errorf("réseau %s: %w", c.Name, err)
				}
			} else if strings.ContainsAny(c.Link, " <>\"'") {
				return nil, fmt.Errorf("réseau %s: identifiant invalide", c.Name)
			}
			clean = append(clean, c)
		}
		out["code"] = map[string]interface{}{"channels": nonNil(clean)}
	}
	if v, ok := in["showPreview"]; ok {
		switch x := v.(type) {
		case string:
			if x != "infinite" {
				return nil, fmt.Errorf("showPreview invalide")
			}
			out["showPreview"] = x
		case float64:
			if x < 0 || x > 10 {
				return nil, fmt.Errorf("showPreview invalide")
			}
			out["showPreview"] = x
		default:
			return nil, fmt.Errorf("showPreview invalide")
		}
	}
	for _, k := range []string{"welcome_extra", "avatar_extra"} {
		if v, ok := in[k]; ok {
			m, isMap := v.(map[string]interface{})
			if !isMap {
				return nil, fmt.Errorf("%s: objet attendu", k)
			}
			clean := map[string]interface{}{}
			if bg, ok := m["background"].(string); ok && bg != "" {
				if !ValidHexColor(bg) {
					return nil, fmt.Errorf("%s.background invalide", k)
				}
				clean["background"] = bg
			}
			if z, ok := m["zoom"].(float64); ok {
				if z < 10 || z > 200 {
					return nil, fmt.Errorf("%s.zoom invalide", k)
				}
				clean["zoom"] = z
			}
			out[k] = clean
		}
	}
	SyncFlat(out)
	b, _ := json.Marshal(out)
	if len(b) > 256<<10 {
		return nil, fmt.Errorf("fiche trop volumineuse")
	}
	return out, nil
}

func text(v interface{}, max int, field string) (string, error) {
	if v == nil {
		return "", nil
	}
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("%s: texte attendu", field)
	}
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > max {
		return "", fmt.Errorf("%s: trop long (max %d)", field, max)
	}
	return s, nil
}

func decodeList[T any](v interface{}, field string) ([]T, error) {
	if v == nil {
		return nil, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("%s invalide", field)
	}
	var out []T
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, fmt.Errorf("%s invalide", field)
	}
	if len(out) > maxItems {
		return nil, fmt.Errorf("%s: %d éléments maximum", field, maxItems)
	}
	return out, nil
}

// safeURL accepts http(s), mailto and tel links; a bare domain gets https://.
func safeURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if len(raw) > 500 {
		return "", fmt.Errorf("URL trop longue")
	}
	lower := strings.ToLower(raw)
	switch {
	case strings.HasPrefix(lower, "mailto:"), strings.HasPrefix(lower, "tel:"):
		if strings.ContainsAny(raw, " <>\"'") {
			return "", fmt.Errorf("lien invalide")
		}
		return raw, nil
	case strings.HasPrefix(lower, "http://"), strings.HasPrefix(lower, "https://"):
	case strings.Contains(lower, "://"), strings.HasPrefix(lower, "javascript:"), strings.HasPrefix(lower, "data:"):
		return "", fmt.Errorf("schéma non autorisé")
	default:
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || strings.ContainsAny(raw, " <>\"'") {
		return "", fmt.Errorf("URL invalide")
	}
	return raw, nil
}

// SafeURL is exported for other packages (brand website, banners…).
func SafeURL(raw string) (string, error) { return safeURL(raw) }
