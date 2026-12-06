package vcard

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type addrSet struct {
	suffix string
	venue  string
	street string
	city   string
	state  string
	zip    string
	country string
}

func collectFromJSON(data []byte) (phones []string, addrs []addrSet, note string) {
	var raw map[string]interface{}
	if json.Unmarshal(data, &raw) != nil {
		return nil, nil, ""
	}
	keys := make([]string, 0, len(raw))
	for k := range raw {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if !strings.HasPrefix(k, "numbers_") {
			continue
		}
		v := strings.TrimSpace(fmt.Sprint(raw[k]))
		if v != "" && v != "<"+k+">" {
			phones = append(phones, v)
		}
	}
	for _, suf := range []string{"", "2", "3"} {
		a := addrSet{suffix: suf}
		a.venue = strField(raw, "venue"+suf)
		a.street = strings.TrimSpace(strField(raw, "street_number"+suf) + " " + strField(raw, "street"+suf))
		a.city = strField(raw, "city"+suf)
		a.state = strField(raw, "state"+suf)
		a.zip = strField(raw, "zip"+suf)
		a.country = strField(raw, "country"+suf)
		if strings.Trim(a.street+" "+a.city, " ") != "" || a.venue != "" {
			addrs = append(addrs, a)
		}
	}
	note = strField(raw, "bio")
	if f, ok := raw["form"]; ok && f != nil {
		frag := strings.TrimSpace(fmt.Sprint(f))
		if frag != "" && !strings.HasPrefix(frag, "[") {
			if note != "" {
				note += "\n"
			}
			note += frag
		}
	}
	return phones, addrs, note
}

func strField(m map[string]interface{}, k string) string {
	if v, ok := m[k]; ok {
		return strings.TrimSpace(fmt.Sprint(v))
	}
	return ""
}