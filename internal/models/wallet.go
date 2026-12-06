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
	return WalletPassStyle{
		Theme:           WalletThemeClassic,
		BackgroundColor: color1,
		ForegroundColor: "rgb(255, 255, 255)",
		LabelColor:      color2,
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
	return w
}

func (w WalletPassTheme) Preset(style WalletPassStyle, c1, c2 string) WalletPassStyle {
	switch w {
	case WalletThemeModern:
		return WalletPassStyle{Theme: w, BackgroundColor: "rgb(255, 255, 255)", ForegroundColor: "rgb(33, 33, 33)", LabelColor: c1}
	case WalletThemeMinimal:
		return WalletPassStyle{Theme: w, BackgroundColor: "rgb(250, 250, 250)", ForegroundColor: "rgb(0, 0, 0)", LabelColor: "rgb(120, 120, 120)"}
	case WalletThemeDark:
		return WalletPassStyle{Theme: w, BackgroundColor: "rgb(18, 18, 18)", ForegroundColor: "rgb(255, 255, 255)", LabelColor: "rgb(160, 160, 160)"}
	default:
		return WalletPassStyle{Theme: WalletThemeClassic, BackgroundColor: c1, ForegroundColor: "rgb(255, 255, 255)", LabelColor: c2}
	}
}
