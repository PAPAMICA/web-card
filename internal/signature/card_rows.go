package signature

import (
	"fmt"
	"strings"
)

func cardTDRadiusCSS(radius int, first, last bool) string {
	if radius <= 0 {
		return ""
	}
	var b strings.Builder
	if first {
		fmt.Fprintf(&b, "border-top-left-radius:%dpx;border-top-right-radius:%dpx;", radius, radius)
	}
	if last {
		fmt.Fprintf(&b, "border-bottom-left-radius:%dpx;border-bottom-right-radius:%dpx;", radius, radius)
	}
	if first || last {
		b.WriteString("overflow:hidden;")
	}
	return b.String()
}

// finishCardRows adds bgcolor, explicit colours and corner radii to each inner
// surface td so iOS Mail dark mode cannot invert a row that lost the outer bgcolor.
func finishCardRows(rows []string, cardBG, textColor string, radius int) []string {
	if len(rows) == 0 {
		return rows
	}
	out := make([]string, len(rows))
	for i, row := range rows {
		out[i] = finishCardRow(row, cardBG, textColor, cardTDRadiusCSS(radius, i == 0, i == len(rows)-1))
	}
	return out
}

func finishCardRow(row, cardBG, textColor, radiusCSS string) string {
	const prefix = "<tr><td"
	if !strings.HasPrefix(row, prefix) {
		return row
	}
	rest := row[len(prefix):]
	gt := strings.Index(rest, ">")
	if gt < 0 {
		return row
	}
	open, tail := rest[:gt], rest[gt:]
	bg := cardBGFromRow(prefix+open, cardBG)
	if bg == "" {
		bg = cardBG
	}
	if !strings.Contains(open, `bgcolor="`) {
		open = fmt.Sprintf(` bgcolor="%s"%s`, bg, open)
	}
	inject := ""
	if !hasCSSProperty(open, "background-color") {
		inject += "background-color:" + bg + ";"
	}
	if textColor != "" && !hasCSSProperty(open, "color") {
		inject += "color:" + textColor + ";-webkit-text-fill-color:" + textColor + ";"
	} else if textColor != "" && !hasCSSProperty(open, "-webkit-text-fill-color") {
		inject += "-webkit-text-fill-color:" + textColor + ";"
	}
	inject += radiusCSS
	if j := strings.Index(open, `style="`); j >= 0 {
		k := j + len(`style="`)
		open = open[:k] + inject + open[k:]
	} else if inject != "" {
		open += ` style="` + inject + `"`
	}
	return prefix + open + tail
}

func hasCSSProperty(s, name string) bool {
	// Match a CSS property name, not a suffix (e.g. color vs background-color).
	// s is the opening tag only, so nested markup cannot leak a false positive.
	for _, n := range []string{`style="` + name + ":", ";" + name + ":"} {
		if strings.Contains(s, n) {
			return true
		}
	}
	return false
}

func cardBGFromRow(row, fallback string) string {
	if i := strings.Index(row, `bgcolor="`); i >= 0 {
		start := i + len(`bgcolor="`)
		if end := strings.Index(row[start:], `"`); end > 0 {
			return row[start : start+end]
		}
	}
	return fallback
}
