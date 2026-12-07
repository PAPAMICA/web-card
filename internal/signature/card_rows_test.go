package signature

import (
	"strings"
	"testing"
)

func TestFinishCardRowTopRadius(t *testing.T) {
	row := `<tr><td bgcolor="#f8f9fb" style="background-color:#f8f9fb;padding:0 0 12px 0;">x</td></tr>`
	got := finishCardRow(row, "#f8f9fb", "#1f2937", cardTDRadiusCSS(24, true, false))
	if !strings.Contains(got, "border-top-left-radius:24px") || !strings.Contains(got, "overflow:hidden") {
		t.Fatalf("missing top radius: %s", got)
	}
	if !strings.Contains(got, `bgcolor="#f8f9fb"`) || !strings.Contains(got, "-webkit-text-fill-color:#1f2937") {
		t.Fatalf("must keep bgcolor and add fill colour: %s", got)
	}
}

func TestFinishCardRowBodyKeepsBgcolorAndColors(t *testing.T) {
	row := `<tr><td style="padding:0;">BODY with <td bgcolor="#1d4ed8" style="background-color:#1d4ed8;color:#fff;">btn</td></td></tr>`
	got := finishCardRow(row, "#f8f9fb", "#1f2937", cardTDRadiusCSS(24, false, false))
	open := got[:strings.Index(got, ">BODY")+1]
	for _, want := range []string{`bgcolor="#f8f9fb"`, "background-color:#f8f9fb", "color:#1f2937", "-webkit-text-fill-color:#1f2937"} {
		if !strings.Contains(open, want) {
			t.Fatalf("missing %s in opening tag %s", want, open)
		}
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
func TestRadiusSurfaceTDsKeepBgcolorAndExplicitColors(t *testing.T) {
	disc := "Mention confidentielle"
	o := Options{
		Layout: "corporate", Show: all(), Background: "#f8f9fb", Text: "#1f2937",
		BorderRadius: 24, BorderWidth: 1, BorderColor: "#d6dae1",
		Preamble: "Cordialement,", Postamble: "Confidentiel", Disclaimer: &disc,
		BookingURL: "https://cal.example/ada", BookingLabel: "Prendre RDV",
	}
	for _, layout := range Layouts {
		t.Run(layout, func(t *testing.T) {
			o.Layout = layout
			out := Render(sample(), assets, o)
			for _, row := range surfaceRows(out) {
				if !strings.Contains(row, `bgcolor="#f8f9fb"`) || !strings.Contains(row, "background-color:#f8f9fb") {
					t.Fatalf("surface td must keep bgcolor + background-color: %s", row)
				}
				if !strings.Contains(row, "color:") || !strings.Contains(row, "-webkit-text-fill-color:") {
					t.Fatalf("surface td must set explicit text colours: %s", row)
				}
			}
		})
	}
}

// surfaceRows returns the opening tags of the inner card table's direct tr>td (preamble, body, legal).
func surfaceRows(html string) []string {
	start := strings.Index(html, `class="wc-sig-bg"`)
	if start < 0 {
		return nil
	}
	mark := `<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="border-collapse:collapse;">`
	inner := strings.Index(html[start:], mark)
	if inner < 0 {
		return nil
	}
	i := start + inner + len(mark)
	var rows []string
	depth := 1
	for depth > 0 && i < len(html) {
		open := strings.Index(html[i:], "<table")
		close := strings.Index(html[i:], "</table>")
		tr := strings.Index(html[i:], "<tr><td")
		type hit struct {
			at   int
			kind string
		}
		best := hit{len(html), ""}
		if open >= 0 && i+open < best.at {
			best = hit{i + open, "open"}
		}
		if close >= 0 && i+close < best.at {
			best = hit{i + close, "close"}
		}
		if depth == 1 && tr >= 0 && i+tr < best.at {
			tagStart := i + tr
			gt := strings.Index(html[tagStart+len("<tr><td"):], ">")
			if gt >= 0 {
				rows = append(rows, html[tagStart:tagStart+len("<tr><td")+gt+1])
			}
			i = tagStart + len("<tr><td")
			continue
		}
		switch best.kind {
		case "open":
			depth++
			i = best.at + 6
		case "close":
			depth--
			i = best.at + 8
		default:
			return rows
		}
	}
	return rows
}
