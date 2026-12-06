package models

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	walletRGB  = regexp.MustCompile(`(?i)^rgb\(\s*(\d{1,3})\s*,\s*(\d{1,3})\s*,\s*(\d{1,3})\s*\)$`)
	walletRGBA = regexp.MustCompile(`(?i)^rgba\(\s*(\d{1,3})\s*,\s*(\d{1,3})\s*,\s*(\d{1,3})\s*,`)
)

var walletNamedColors = map[string]string{
	"white":       "#ffffff",
	"black":       "#000000",
	"red":         "#ff0000",
	"green":       "#008000",
	"blue":        "#0000ff",
	"yellow":      "#ffff00",
	"gray":        "#808080",
	"grey":        "#808080",
	"silver":      "#c0c0c0",
	"transparent": "",
}

// WalletColorToHex parses common color formats into lowercase #rrggbb.
func WalletColorToHex(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", false
	}
	if h, ok := hexDigitsToWallet(s); ok {
		return h, true
	}
	if m := walletRGB.FindStringSubmatch(s); len(m) == 4 {
		return rgbPartsToHex(m[1], m[2], m[3])
	}
	if m := walletRGBA.FindStringSubmatch(s); len(m) == 4 {
		return rgbPartsToHex(m[1], m[2], m[3])
	}
	if h, ok := walletNamedColors[strings.ToLower(s)]; ok && h != "" {
		return h, true
	}
	return "", false
}

func hexDigitsToWallet(s string) (string, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	switch len(s) {
	case 3:
		r, g, b := s[0:1], s[1:2], s[2:3]
		s = r + r + g + g + b + b
	case 6:
		// ok
	case 8:
		s = s[:6]
	default:
		return "", false
	}
	if _, err := strconv.ParseUint(s, 16, 32); err != nil {
		return "", false
	}
	return "#" + strings.ToLower(s), true
}

func rgbPartsToHex(rs, gs, bs string) (string, bool) {
	r, err1 := strconv.Atoi(rs)
	g, err2 := strconv.Atoi(gs)
	b, err3 := strconv.Atoi(bs)
	if err1 != nil || err2 != nil || err3 != nil {
		return "", false
	}
	if r < 0 || r > 255 || g < 0 || g > 255 || b < 0 || b > 255 {
		return "", false
	}
	return fmt.Sprintf("#%02x%02x%02x", r, g, b), true
}

// NormalizeWalletColor returns a stored #rrggbb value, or fallback when raw is empty or unparseable.
func NormalizeWalletColor(raw, fallback string) string {
	if h, ok := WalletColorToHex(raw); ok {
		return h
	}
	if strings.TrimSpace(raw) == "" {
		if h, ok := WalletColorToHex(fallback); ok {
			return h
		}
	}
	if h, ok := WalletColorToHex(fallback); ok {
		return h
	}
	return "#000000"
}

// ParseWalletColorInput validates one wallet colour on save. Empty uses defaultColor.
func ParseWalletColorInput(raw, defaultColor string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		if h, ok := WalletColorToHex(defaultColor); ok {
			return h, nil
		}
		return "", fmt.Errorf("couleur Wallet invalide")
	}
	if h, ok := WalletColorToHex(raw); ok {
		return h, nil
	}
	return "", fmt.Errorf("couleur Wallet invalide")
}

// WalletColorToAppleRGB converts a stored hex colour to Apple's rgb(r, g, b) string.
func WalletColorToAppleRGB(hex string) string {
	h, ok := WalletColorToHex(hex)
	if !ok {
		return "rgb(0, 0, 0)"
	}
	h = strings.TrimPrefix(h, "#")
	r, _ := strconv.ParseInt(h[0:2], 16, 64)
	g, _ := strconv.ParseInt(h[2:4], 16, 64)
	b, _ := strconv.ParseInt(h[4:6], 16, 64)
	return fmt.Sprintf("rgb(%d, %d, %d)", r, g, b)
}
