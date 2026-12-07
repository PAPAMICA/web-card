package signature

import (
	"strings"
	"testing"
)

func TestFinishCardRowTopRadius(t *testing.T) {
	row := `<tr><td bgcolor="#f8f9fb" style="background-color:#f8f9fb;padding:0 0 12px 0;">x</td></tr>`
	got := finishCardRow(row, "#f8f9fb", cardTDRadiusCSS(24, true, false))
	if !strings.Contains(got, "border-top-left-radius:24px") || !strings.Contains(got, "overflow:hidden") {
		t.Fatalf("missing top radius: %s", got)
	}
}

func TestCardCornerRadiusAllLayouts(t *testing.T) {
	o := Options{
		Show: all(), Background: "#f8f9fb", BorderRadius: 24, BorderWidth: 1, BorderColor: "#d6dae1",
		Preamble: "Cordialement,", BookingURL: "https://cal.example/ada", BookingLabel: "Prendre RDV",
	}
	o.Disclaimer = ptr("Mention confidentielle")
	for _, layout := range Layouts {
		t.Run(layout, func(t *testing.T) {
			o.Layout = layout
			out := Render(sample(), assets, o)
			if !strings.Contains(out, "border-top-left-radius:24px") || !strings.Contains(out, "border-bottom-right-radius:24px") {
				t.Fatal("rounded card must set top and bottom corner radii on surface tds")
			}
			if strings.Count(out, "border-top-left-radius:24px") < 1 {
				t.Fatal("expected at least one top-left radius on the first surface row")
			}
		})
	}
}