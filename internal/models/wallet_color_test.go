package models

import (
	"encoding/json"
	"testing"
)

func TestWalletColorToHex(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in, want string
		ok       bool
	}{
		{"", "", false},
		{"  #abc  ", "#aabbcc", true},
		{"#AABBCC", "#aabbcc", true},
		{"aabbcc", "#aabbcc", true},
		{"rgb(255, 255, 255)", "#ffffff", true},
		{"RGB(2,136,209)", "#0288d1", true},
		{"rgba(10, 20, 30, 0.5)", "#0a141e", true},
		{"#11223344", "#112233", true},
		{"white", "#ffffff", true},
		{"not-a-color", "", false},
		{"#gggggg", "", false},
	}
	for _, tc := range cases {
		got, ok := WalletColorToHex(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("WalletColorToHex(%q) = %q, %v; want %q, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestParseWalletPassStyleLegacyRGB(t *testing.T) {
	t.Parallel()
	raw := json.RawMessage(`{
		"theme":"classic",
		"background_color":"rgb(2, 136, 209)",
		"foreground_color":"rgb(255, 255, 255)",
		"label_color":"rgb(224, 224, 224)"
	}`)
	w := ParseWalletPassStyle(raw, "#1a237e", "#ff6f00")
	if w.BackgroundColor != "#0288d1" || w.ForegroundColor != "#ffffff" || w.LabelColor != "#e0e0e0" {
		t.Fatalf("normalized colors: %+v", w)
	}
}

func TestParseWalletPassStylePartialLegacy(t *testing.T) {
	t.Parallel()
	raw := json.RawMessage(`{"theme":"classic"}`)
	w := ParseWalletPassStyle(raw, "#1a237e", "#ff6f00")
	if w.BackgroundColor != "#1a237e" || w.ForegroundColor != "#ffffff" || w.LabelColor != "#ff6f00" {
		t.Fatalf("defaults from card brand: %+v", w)
	}
}

func TestParseWalletPassStyleNamedForeground(t *testing.T) {
	t.Parallel()
	raw := json.RawMessage(`{"theme":"classic","foreground_color":"white"}`)
	w := ParseWalletPassStyle(raw, "#0288d1", "#64b5f6")
	if w.ForegroundColor != "#ffffff" {
		t.Fatalf("named color: %s", w.ForegroundColor)
	}
}

func TestParseWalletColorInput(t *testing.T) {
	t.Parallel()
	h, err := ParseWalletColorInput("  #F00 ", "#000000")
	if err != nil || h != "#ff0000" {
		t.Fatalf("parse short hex: %s %v", h, err)
	}
	h, err = ParseWalletColorInput("", "#0288d1")
	if err != nil || h != "#0288d1" {
		t.Fatalf("empty uses default: %s %v", h, err)
	}
	if _, err := ParseWalletColorInput("cyan", "#000"); err == nil {
		t.Fatal("unknown color must fail save validation")
	}
}

func TestWalletColorToAppleRGB(t *testing.T) {
	t.Parallel()
	if got := WalletColorToAppleRGB("#0288d1"); got != "rgb(2, 136, 209)" {
		t.Fatalf("apple rgb: %s", got)
	}
	if got := WalletColorToAppleRGB("rgb(255, 255, 255)"); got != "rgb(255, 255, 255)" {
		t.Fatalf("legacy rgb input: %s", got)
	}
}
