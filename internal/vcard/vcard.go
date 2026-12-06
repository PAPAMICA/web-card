// Package vcard parses and serializes vCard 3.0/4.0 text at the property level.
package vcard

import (
	"io"
	"mime/quotedprintable"
	"os"
	"strings"
	"unicode/utf8"
)

// Property is one content line. Raw keeps the original unfolded line so it can be
// written back byte-for-byte.
type Property struct {
	Group  string
	Name   string
	Params map[string][]string
	Value  string
	Raw    string
}

// Types returns the lower-cased TYPE parameter values, including v2.1 bare types.
func (p Property) Types() []string {
	var out []string
	for _, v := range p.Params["TYPE"] {
		for _, t := range strings.Split(v, ",") {
			if t = strings.ToLower(strings.TrimSpace(t)); t != "" {
				out = append(out, t)
			}
		}
	}
	return out
}

func (p Property) HasType(t string) bool {
	for _, x := range p.Types() {
		if x == t {
			return true
		}
	}
	return false
}

// Text returns the unescaped value.
func (p Property) Text() string { return Unescape(p.Value) }

// Components splits a structured value (N, ADR, ORG) on unescaped semicolons.
func (p Property) Components() []string {
	parts := splitUnescaped(p.Value, ';')
	for i := range parts {
		parts[i] = Unescape(parts[i])
	}
	return parts
}

// Parse returns the properties of the first vCard in src.
func Parse(src []byte) []Property {
	text := strings.ReplaceAll(string(src), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	text = strings.TrimPrefix(text, "\ufeff")
	var lines []string
	for _, l := range strings.Split(text, "\n") {
		if len(lines) > 0 && (strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t")) {
			lines[len(lines)-1] += l[1:]
			continue
		}
		if len(lines) > 0 && strings.HasSuffix(lines[len(lines)-1], "=") && isQP(lines[len(lines)-1]) {
			lines[len(lines)-1] = lines[len(lines)-1][:len(lines[len(lines)-1])-1] + l
			continue
		}
		lines = append(lines, l)
	}
	var out []Property
	for _, l := range lines {
		if strings.TrimSpace(l) == "" {
			continue
		}
		p, ok := parseLine(l)
		if !ok {
			continue
		}
		if p.Name == "END" && strings.EqualFold(p.Value, "VCARD") {
			break
		}
		out = append(out, p)
	}
	return out
}

func isQP(line string) bool {
	head := line
	if i := strings.Index(line, ":"); i >= 0 {
		head = line[:i]
	}
	return strings.Contains(strings.ToUpper(head), "QUOTED-PRINTABLE")
}

func parseLine(l string) (Property, bool) {
	colon := indexOutsideQuotes(l, ':')
	if colon < 0 {
		return Property{}, false
	}
	head, value := l[:colon], l[colon+1:]
	segs := splitOutsideQuotes(head, ';')
	name := segs[0]
	p := Property{Params: map[string][]string{}, Raw: l, Value: value}
	if i := strings.Index(name, "."); i >= 0 {
		p.Group, name = name[:i], name[i+1:]
	}
	p.Name = strings.ToUpper(strings.TrimSpace(name))
	if p.Name == "" {
		return Property{}, false
	}
	for _, s := range segs[1:] {
		k, v, found := strings.Cut(s, "=")
		if !found {
			p.Params["TYPE"] = append(p.Params["TYPE"], s)
			continue
		}
		k = strings.ToUpper(strings.TrimSpace(k))
		p.Params[k] = append(p.Params[k], strings.Trim(v, `"`))
	}
	for _, enc := range p.Params["ENCODING"] {
		if strings.EqualFold(enc, "QUOTED-PRINTABLE") {
			if b, err := io.ReadAll(quotedprintable.NewReader(strings.NewReader(value))); err == nil {
				p.Value = Escape(string(b))
			}
		}
	}
	return p, true
}

func indexOutsideQuotes(s string, c byte) int {
	in := false
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			in = !in
		case c:
			if !in {
				return i
			}
		}
	}
	return -1
}

func splitOutsideQuotes(s string, c byte) []string {
	var out []string
	in := false
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			in = !in
		case c:
			if !in {
				out = append(out, s[start:i])
				start = i + 1
			}
		}
	}
	return append(out, s[start:])
}

func splitUnescaped(s string, sep byte) []string {
	var out []string
	var cur strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			cur.WriteByte(s[i])
			cur.WriteByte(s[i+1])
			i++
			continue
		}
		if s[i] == sep {
			out = append(out, cur.String())
			cur.Reset()
			continue
		}
		cur.WriteByte(s[i])
	}
	return append(out, cur.String())
}

func Unescape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			switch s[i+1] {
			case 'n', 'N':
				b.WriteByte('\n')
			default:
				b.WriteByte(s[i+1])
			}
			i++
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func Escape(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.NewReplacer("\\", "\\\\", ";", "\\;", ",", "\\,", "\n", "\\n").Replace(s)
}

// EscapeComponent escapes one component of a structured value.
func EscapeComponent(s string) string { return Escape(s) }

// Fold splits a content line at 75 octets without breaking UTF-8 sequences.
func Fold(line string) string {
	const max = 75
	if len(line) <= max {
		return line
	}
	var b strings.Builder
	limit := max
	for len(line) > limit {
		cut := limit
		for cut > 0 && !utf8.RuneStart(line[cut]) {
			cut--
		}
		b.WriteString(line[:cut])
		b.WriteString("\r\n ")
		line = line[cut:]
		limit = max - 1
	}
	b.WriteString(line)
	return b.String()
}

func LoadPhoto(path string) ([]byte, error) {
	if path == "" {
		return nil, nil
	}
	return os.ReadFile(path)
}
