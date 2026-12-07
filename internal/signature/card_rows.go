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

// finishCardRows adds bgcolor and corner radii to each inner row td (iOS dark mode + rounded card).
func finishCardRows(rows []string, cardBG string, radius int) []string {
	if len(rows) == 0 {
		return rows
	}
	out := make([]string, len(rows))
	for i, row := range rows {
		out[i] = finishCardRow(row, cardBG, cardTDRadiusCSS(radius, i == 0, i == len(rows)-1))
	}
	return out
}

func finishCardRow(row, cardBG, radiusCSS string) string {
	const prefix = "<tr><td"
	if !strings.HasPrefix(row, prefix) {
		return row
	}
	rest := row[len(prefix):]
	bg := cardBGFromRow(row, cardBG)
	surface := "background-color:" + bg + ";"
	if radiusCSS != "" {
		surface += radiusCSS
	}
	if j := strings.Index(rest, `style="`); j >= 0 {
		k := j + len(`style="`)
		inject := radiusCSS
		if !strings.Contains(rest[j:], "background-color:") {
			inject = "background-color:" + bg + ";" + inject
		}
		return prefix + rest[:k] + inject + rest[k:]
	}
	return fmt.Sprintf(`%s bgcolor="%s" style="%s"%s`, prefix, bg, surface, rest)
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