package signature

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/PAPAMICA/web-card/internal/carddata"
)

var blockOrderAllowed = map[string]bool{
	"identity": true, "contacts": true, "socials": true, "actions": true, "cta": true,
}

// NormalizeStored validates JSON persisted per card. Empty input is a no-op; rendering
// still runs Options.normalize with card data.
func NormalizeStored(raw json.RawMessage) (Options, error) {
	var o Options
	if len(raw) == 0 || string(raw) == "null" {
		return o, nil
	}
	var in map[string]interface{}
	if err := json.Unmarshal(raw, &in); err != nil {
		return o, err
	}
	out, err := sanitizeStoredMap(in)
	if err != nil {
		return o, err
	}
	b, _ := json.Marshal(out)
	if err := json.Unmarshal(b, &o); err != nil {
		return o, err
	}
	return o, nil
}

// MarshalStored validates and compacts options for database storage.
func MarshalStored(o Options) (json.RawMessage, error) {
	var in map[string]interface{}
	b, err := json.Marshal(o)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &in); err != nil {
		return nil, err
	}
	out, err := sanitizeStoredMap(in)
	if err != nil {
		return nil, err
	}
	return json.Marshal(out)
}

func sanitizeStoredMap(in map[string]interface{}) (map[string]interface{}, error) {
	out := map[string]interface{}{}
	stringKeys := []string{
		"layout", "photo_pos", "logo_pos", "photo_shape", "logo_tone", "font", "divider", "icon_style", "spacing",
		"accent", "text", "divider_color", "background", "border_color",
		"card_label", "cta_text", "cta_url", "booking_label", "booking_url", "address",
		"preamble", "postamble", "display_name", "job_text", "company_text", "department_text",
		"photo_source", "logo_source", "button_position",
	}
	for _, k := range stringKeys {
		if v, ok := in[k].(string); ok {
			v = strings.TrimSpace(v)
			switch k {
			case "preamble", "postamble", "display_name":
				out[k] = cutStr(v, 800)
			case "address":
				out[k] = cutStr(v, 200)
			case "card_label":
				out[k] = cutStr(v, 60)
			case "cta_text":
				out[k] = cutStr(v, 80)
			case "booking_label":
				out[k] = cutStr(v, 40)
			case "job_text", "company_text", "department_text":
				out[k] = cutStr(v, 120)
			default:
				if v != "" {
					out[k] = v
				}
			}
		}
	}
	intBounds := map[string]struct{ lo, hi int }{
		"photo_size": {40, 140}, "logo_width": {40, 240}, "name_size": {13, 28},
		"text_size": {10, 16}, "icon_size": {12, 22}, "social_size": {16, 32},
		"border_radius": {0, 24}, "padding": {0, 32}, "border_width": {0, 6},
	}
	for k, bounds := range intBounds {
		if n, ok := jsonInt(in[k]); ok && n != 0 {
			if n < bounds.lo {
				n = bounds.lo
			}
			if n > bounds.hi {
				n = bounds.hi
			}
			out[k] = n
		}
	}
	for _, k := range []string{"banner", "swap_photo_logo", "use_sig_photo", "use_sig_logo"} {
		if v, ok := in[k].(bool); ok {
			out[k] = v
		}
	}
	if show, ok := in["show"].(map[string]interface{}); ok {
		m := map[string]bool{}
		for _, f := range Toggles {
			if v, ok := show[f].(bool); ok {
				m[f] = v
			}
		}
		if len(m) > 0 {
			out["show"] = m
		}
	}
	if disc, ok := in["disclaimer"].(string); ok {
		out["disclaimer"] = cutStr(strings.TrimSpace(disc), 800)
	}
	if order, ok := in["block_order"].([]interface{}); ok {
		var blocks []string
		seen := map[string]bool{}
		for _, x := range order {
			s, _ := x.(string)
			if !blockOrderAllowed[s] || seen[s] {
				continue
			}
			seen[s] = true
			blocks = append(blocks, s)
		}
		if len(blocks) > 0 {
			out["block_order"] = blocks
		}
	}
	if err := storedPhones(in, out); err != nil {
		return nil, err
	}
	if err := storedEntries(in, "emails", out, 4, true); err != nil {
		return nil, err
	}
	if err := storedEntries(in, "websites", out, 4, false); err != nil {
		return nil, err
	}
	if err := storedSocials(in, out); err != nil {
		return nil, err
	}
	for _, k := range []string{"accent", "text", "divider_color", "background", "border_color"} {
		if s, ok := out[k].(string); ok && s != "" {
			if !carddata.ValidHexColor(s) {
				delete(out, k)
			} else {
				out[k] = strings.ToLower(s)
			}
		}
	}
	if s, _ := out["photo_source"].(string); s != "" && s != "card" && s != "signature" {
		return nil, errors.New("option de signature invalide : photo_source")
	}
	if s, _ := out["logo_source"].(string); s != "" && s != "card" && s != "signature" && s != "org" {
		return nil, errors.New("option de signature invalide : logo_source")
	}
	if s, _ := out["button_position"].(string); s != "" && s != "text" && s != "media" {
		return nil, errors.New("option de signature invalide : button_position")
	}
	return out, nil
}

func cutStr(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

func jsonInt(v interface{}) (int, bool) {
	switch x := v.(type) {
	case float64:
		return int(x), true
	case int:
		return x, true
	case int64:
		return int(x), true
	case json.Number:
		i, err := x.Int64()
		return int(i), err == nil
	default:
		return 0, false
	}
}

func storedPhones(in, out map[string]interface{}) error {
	raw, ok := in["phones"].([]interface{})
	if !ok {
		return nil
	}
	var list []map[string]interface{}
	for _, row := range raw {
		m, ok := row.(map[string]interface{})
		if !ok {
			continue
		}
		kind, _ := m["kind"].(string)
		label, _ := m["label"].(string)
		val, _ := m["value"].(string)
		val = strings.TrimSpace(val)
		if val == "" || len(list) >= 6 {
			continue
		}
		list = append(list, map[string]interface{}{
			"kind":  cutStr(strings.TrimSpace(kind), 16),
			"label": cutStr(strings.TrimSpace(label), 24),
			"value": cutStr(val, 40),
		})
	}
	if len(list) > 0 {
		out["phones"] = list
	}
	return nil
}

func storedEntries(in map[string]interface{}, key string, out map[string]interface{}, max int, email bool) error {
	raw, ok := in[key].([]interface{})
	if !ok {
		return nil
	}
	var list []map[string]interface{}
	for _, row := range raw {
		m, ok := row.(map[string]interface{})
		if !ok {
			continue
		}
		label, _ := m["label"].(string)
		val, _ := m["value"].(string)
		val = strings.TrimSpace(val)
		if val == "" || len(list) >= max {
			continue
		}
		if email && (!strings.Contains(val, "@") || strings.ContainsAny(val, " <>\"")) {
			continue
		}
		list = append(list, map[string]interface{}{
			"label": cutStr(strings.TrimSpace(label), 24),
			"value": cutStr(val, 200),
		})
	}
	if len(list) > 0 {
		out[key] = list
	}
	return nil
}

func storedSocials(in, out map[string]interface{}) error {
	raw, ok := in["socials"].([]interface{})
	if !ok {
		return nil
	}
	var list []map[string]interface{}
	for _, row := range raw {
		m, ok := row.(map[string]interface{})
		if !ok {
			continue
		}
		name, _ := m["name"].(string)
		url, _ := m["url"].(string)
		url = strings.TrimSpace(url)
		if url == "" || len(list) >= 10 {
			continue
		}
		list = append(list, map[string]interface{}{
			"name": cutStr(strings.TrimSpace(name), 40),
			"url":  cutStr(url, 500),
		})
	}
	if len(list) > 0 {
		out["socials"] = list
	}
	return nil
}
