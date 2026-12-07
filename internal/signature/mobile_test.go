package signature

import (
	"strings"
	"testing"
)

func TestMobileExportNoFixed600Width(t *testing.T) {
	o := Options{
		Show: all(), Background: "#f8f9fb", BorderRadius: 24, BorderWidth: 1, BorderColor: "#d6dae1",
		Preamble: "Cordialement,", BookingURL: "https://cal.example/ada", BookingLabel: "Prendre RDV",
	}
	o.Disclaimer = ptr("Mention confidentielle")
	o.ExportFormat = "mobile"
	out := Render(sample(), assets, o)
	if strings.Contains(out, `width="600"`) || strings.Contains(out, "width:600px") {
		t.Fatal("mobile export must not use a fixed 600px width")
	}
	if !strings.Contains(out, "max-width:380px") || !strings.Contains(out, "wc-sig-ios") {
		t.Fatal("mobile export must wrap in a fluid iOS shell")
	}
	if strings.Contains(out, "qr.png") {
		t.Fatal("mobile export must hide the QR code")
	}
	if !strings.Contains(out, "Cordialement,") || !strings.Contains(out, "Mention confidentielle") {
		t.Fatal("preamble and disclaimer must stay in the mobile fragment")
	}
}

func TestMobileDistinctPhoneIcons(t *testing.T) {
	o := Options{Show: all(), ExportFormat: "mobile"}
	out := Render(sample(), assets, o)
	if !strings.Contains(out, "slot=0") || !strings.Contains(out, "slot=1") {
		t.Fatal("contact icons must use distinct icon URLs")
	}
}

func TestDesktopRenderStill600px(t *testing.T) {
	out := Render(sample(), assets, Options{Show: all()})
	if !strings.Contains(out, `width="600"`) {
		t.Fatal("default desktop export must keep 600px width")
	}
}
