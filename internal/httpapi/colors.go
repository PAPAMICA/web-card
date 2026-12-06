package httpapi

import "regexp"

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func validHexColor(c string) bool {
	return hexColor.MatchString(c)
}