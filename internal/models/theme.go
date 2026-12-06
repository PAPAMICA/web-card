package models

func ValidCardTheme(t CardTheme) bool {
	switch t {
	case ThemeLegacy, ThemeModern, ThemeMinimal, ThemeBold:
		return true
	default:
		return false
	}
}