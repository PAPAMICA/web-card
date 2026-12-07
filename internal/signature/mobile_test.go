package signature

import (
	"strings"
	"testing"
)

func TestMobileExportNoFixed600Width(t *testing.T) {
	o := Options{
		Show: all(), Background: "#f8f9fb", BorderRadius: 24, BorderWidth: 1, BorderColor: "#d6dae1",
		Preamble: "Cordialement,", BookingURL: "https://cal.example/ada", BookingLabel: "📅 Prendre RDV",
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
	if strings.Contains(out, "font-size:10px;line-height:14px") || strings.Contains(out, "font-size:11px;line-height:14px") {
		t.Fatal("mobile legal text must not use a fixed px line-height")
	}
	if !strings.Contains(out, "line-height:1.45;") {
		t.Fatal("mobile export must use a relative line-height")
	}
	if !strings.Contains(out, "-webkit-text-size-adjust:100%") {
		t.Fatal("mobile export must pin text-size-adjust")
	}
	if strings.Count(out, "-webkit-text-size-adjust:100%") < 8 {
		t.Fatalf("text-size-adjust should be inlined on elements, got %d", strings.Count(out, "-webkit-text-size-adjust:100%"))
	}
	if !strings.Contains(out, "calendar") || strings.Contains(out, "📅") {
		t.Fatal("mobile booking button must show the calendar icon and drop a leading emoji")
	}
	if strings.Contains(out, "min-width:148px") {
		t.Fatal("mobile booking button must not force a 148px min-width")
	}
	if strings.Contains(out, "white-space:nowrap") {
		t.Fatal("mobile export must allow wrapping so iOS Dynamic Type cannot overflow")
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
	if !strings.Contains(out, `width="576"`) || !strings.Contains(out, "width:576px") {
		t.Fatal("default desktop export must keep the 576px inner table")
	}
	if strings.Contains(out, "slot=") {
		t.Fatal("default desktop export must not add slot= on icon URLs")
	}
	if strings.Contains(out, "wc-sig-ios") || strings.Contains(out, "text-size-adjust") {
		t.Fatal("default desktop export must not use the mobile shell")
	}
	if !strings.Contains(out, "white-space:nowrap") {
		t.Fatal("default desktop export must keep nowrap contact markup")
	}
}

func TestDesktopDefaultMatchesStableContactMarkup(t *testing.T) {
	out := Render(sample(), assets, Options{Show: all()})
	if !strings.Contains(out, `style="font-size:13px;line-height:19px;color:`) {
		t.Fatal("default contact cells must keep historical line-height markup")
	}
	// The extra -webkit-text-fill-color on the contact <td> is mobile-only.
	if strings.Contains(out, `line-height:19px;color:#1f2937;-webkit-text-fill-color:#1f2937;`) {
		t.Fatal("default contact td must not gain mobile-only text-fill")
	}
}
