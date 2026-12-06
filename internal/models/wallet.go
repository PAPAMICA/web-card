package models

import "encoding/json"

type WalletPassTheme string

const (
	WalletThemeClassic WalletPassTheme = "classic"
	WalletThemeModern  WalletPassTheme = "modern"
	WalletThemeMinimal WalletPassTheme = "minimal"
	WalletThemeDark    WalletPassTheme = "dark"
)

type WalletPassStyle struct {
	Theme           WalletPassTheme `json:"theme"`
	BackgroundColor string          `json:"background_color"`
	ForegroundColor string          `json:"foreground_color"`
	LabelColor      string          `json:"label_color"`
}

func DefaultWalletPassStyle(color1, color2 string) WalletPassStyle {
	bg := NormalizeWalletColor(color1, "#0288d1")
	fg := NormalizeWalletColor("", "#ffffff")
	lbl := NormalizeWalletColor(color2, "#e0e0e0")
	return WalletPassStyle{
		Theme:           WalletThemeClassic,
		BackgroundColor: bg,
		ForegroundColor: fg,
		LabelColor:      lbl,
	}
}

func ParseWalletPassStyle(raw json.RawMessage, color1, color2 string) WalletPassStyle {
	def := DefaultWalletPassStyle(color1, color2)
	if len(raw) == 0 || string(raw) == "null" {
		return def
	}
	var w WalletPassStyle
	if err := json.Unmarshal(raw, &w); err != nil {
		return def
	}
	if w.Theme == "" {
		w.Theme = def.Theme
	}
	if w.BackgroundColor == "" {
		w.BackgroundColor = def.BackgroundColor
	}
	if w.ForegroundColor == "" {
		w.ForegroundColor = def.ForegroundColor
	}
	if w.LabelColor == "" {
		w.LabelColor = def.LabelColor
	}
	w.BackgroundColor = NormalizeWalletColor(w.BackgroundColor, def.BackgroundColor)
	w.ForegroundColor = NormalizeWalletColor(w.ForegroundColor, def.ForegroundColor)
	w.LabelColor = NormalizeWalletColor(w.LabelColor, def.LabelColor)
	return w
}

func (w WalletPassTheme) Preset(style WalletPassStyle, c1, c2 string) WalletPassStyle {
	switch w {
	case WalletThemeModern:
		return WalletPassStyle{Theme: w, BackgroundColor: "#ffffff", ForegroundColor: "#212121", LabelColor: NormalizeWalletColor(c1, "#212121")}
	case WalletThemeMinimal:
		return WalletPassStyle{Theme: w, BackgroundColor: "#fafafa", ForegroundColor: "#000000", LabelColor: "#787878"}
	case WalletThemeDark:
		return WalletPassStyle{Theme: w, BackgroundColor: "#121212", ForegroundColor: "#ffffff", LabelColor: "#a0a0a0"}
	default:
		return DefaultWalletPassStyle(c1, c2)
	}
}
