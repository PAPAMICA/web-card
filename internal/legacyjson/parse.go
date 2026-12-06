package legacyjson

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/PAPAMICA/web-card/internal/models"
)

var trailingComma = regexp.MustCompile(`,(\s*[}\]])`)

// ParseFile reads legacy json_data.js (assignment form) into CardData + colors.
func ParseFile(path string) (models.CardData, string, string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return models.CardData{}, "", "", err
	}
	return ParseJS(string(b))
}

// ParseRawFile returns every key of a legacy json_data.js (colors included).
func ParseRawFile(path string) (map[string]interface{}, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseRaw(string(b))
}

func ParseRaw(src string) (map[string]interface{}, error) {
	body, err := jsObjectToJSON(src)
	if err != nil {
		return nil, err
	}
	var raw map[string]interface{}
	if err := json.Unmarshal([]byte(body), &raw); err != nil {
		return nil, fmt.Errorf("parse JSON: %w", err)
	}
	return raw, nil
}

func ParseJS(src string) (models.CardData, string, string, error) {
	raw, err := ParseRaw(src)
	if err != nil {
		return models.CardData{}, "", "", err
	}

	color1, _ := raw["color1"].(string)
	color2, _ := raw["color2"].(string)
	delete(raw, "color1")
	delete(raw, "color2")

	// Remarshal subset into CardData
	b2, _ := json.Marshal(raw)
	var data models.CardData
	if err := json.Unmarshal(b2, &data); err != nil {
		return models.CardData{}, "", "", err
	}
	if color1 == "" {
		color1 = "#0288d1"
	}
	if color2 == "" {
		color2 = "#64b5f6"
	}
	return data, color1, color2, nil
}

var bareKey = regexp.MustCompile(`([{,]\s*)([a-zA-Z_][a-zA-Z0-9_]*)(\s*:)`)

func quoteBareKeys(s string) string {
	return bareKey.ReplaceAllString(s, `$1"$2"$3`)
}

func jsObjectToJSON(src string) (string, error) {
	src = strings.TrimSpace(src)
	idx := strings.Index(src, "{")
	if idx < 0 {
		return "", fmt.Errorf("objet JSON introuvable")
	}
	body := src[idx:]
	if j := strings.LastIndex(body, "};"); j > 0 {
		body = body[:j+1]
	} else if j := strings.LastIndex(body, "}"); j > 0 {
		body = body[:j+1]
	}
	body = stripLineComments(body)
	body = trailingComma.ReplaceAllString(body, "$1")
	body = quoteBareKeys(body)
	return body, nil
}

func stripLineComments(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if j := strings.Index(line, "//"); j >= 0 {
			// keep URLs http://
			if j > 0 && line[j-1] == ':' {
				continue
			}
			lines[i] = line[:j]
		}
	}
	return strings.Join(lines, "\n")
}

func ToRaw(data models.CardData) ([]byte, error) {
	return json.Marshal(data)
}
