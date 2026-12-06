// Package logos picks between the regular logo and the optional dark-background logo.
package logos

import "github.com/PAPAMICA/web-card/internal/palette"

// DarkBackground reports whether text or artwork on bg should be light, i.e.
// whether white contrasts better with bg than black does.
func DarkBackground(bg string) bool {
	c, ok := palette.ParseHex(bg)
	if !ok {
		return false
	}
	return palette.Contrast(c, palette.White) > palette.Contrast(c, palette.RGB{})
}

// Pick returns the logo to draw on bg: the dark variant on dark backgrounds
// when it exists, the regular logo otherwise.
func Pick(light, dark, bg string) string {
	if dark != "" && DarkBackground(bg) {
		return dark
	}
	if light == "" {
		return dark
	}
	return light
}
