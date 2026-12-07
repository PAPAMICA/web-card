package signature

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var rePxLineHeight = regexp.MustCompile(`<([a-z]+)\b[^>]*style="[^"]*line-height:(\d+(?:\.\d+)?)px`)

// The standard export must survive the Mail iOS rewrite: no px line-height on text
// (only images keep one, it only drives vertical-align), a relative one calibrated to
// the historical px value, inline font-size on text spans, text-size-adjust pinned.
func TestStandardExportIsIOSResistant(t *testing.T) {
	o := Options{Show: all(), Background: "#f8f9fb", BorderRadius: 10, Preamble: "Cordialement,",
		BookingURL: "https://cal.example/ada", BookingLabel: "Prendre RDV", ButtonPosition: "media"}
	d := "Mentions légales"
	o.Disclaimer = &d
	for _, l := range Layouts {
		o.Layout = l
		out := Render(sample(), assets, o)
		for _, m := range rePxLineHeight.FindAllStringSubmatch(out, -1) {
			if m[1] != "img" {
				t.Fatalf("%s: <%s> keeps a px line-height (%spx)", l, m[1], m[2])
			}
		}
		for _, sp := range regexp.MustCompile(`<span class="wc-sig-[ta]"[^>]*>`).FindAllString(out, -1) {
			if !strings.Contains(sp, "font-size:") {
				t.Fatalf("%s: text span without inline font-size: %s", l, sp)
			}
		}
		if !strings.Contains(out, "-webkit-text-size-adjust:100%") {
			t.Fatalf("%s: text-size-adjust must be inline", l)
		}
		if strings.Count(out, "mso-line-height-alt:") < 5 {
			t.Fatalf("%s: Outlook needs the exact px through mso-line-height-alt", l)
		}
		if strings.Contains(out, ">&nbsp;</td>") {
			t.Fatalf("%s: spacer cells must not hold a text node iOS can re-type", l)
		}
	}
}

func TestHardenRatioIsCalibrated(t *testing.T) {
	for _, c := range []struct{ line, size float64 }{{19, 13}, {14, 10}, {25, 19}, {17, 11}, {16, 12}, {20, 14}, {22, 16}} {
		r, _ := strconv.ParseFloat(ratio(c.line, c.size), 64)
		if r*c.size < c.line || r*c.size > c.line+0.001 {
			t.Fatalf("ratio(%v,%v)=%v gives %v px", c.line, c.size, r, r*c.size)
		}
	}
}

func TestHardenKeepsPxForInheritedLineHeightOnNestedFontSize(t *testing.T) {
	in := `<table style="font-size:13px;line-height:19px;"><tr><td style="font-size:10px;">x</td></tr></table>`
	out := hardenForIOS(in)
	if !strings.Contains(out, `font-size:10px;line-height:1.9;mso-line-height-alt:19px;`) {
		t.Fatalf("nested font-size must keep the inherited 19px line box, got %s", out)
	}
}

// Images with their own column are centred in it, horizontally and vertically, in every layout.
func TestColumnImagesAreCentered(t *testing.T) {
	o := Options{Show: all(), PhotoPos: "left", LogoPos: "left", BookingURL: "https://cal.example/ada", BookingLabel: "Prendre RDV", ButtonPosition: "media"}
	for _, l := range []string{"corporate", "split", "executive", "compact"} {
		o.Layout = l
		out := Render(sample(), assets, o)
		if !strings.Contains(out, `<td align="center" valign="middle" width=`) {
			t.Fatalf("%s: image column must be centred (align=center valign=middle)", l)
		}
		if !strings.Contains(out, `display:block;margin:0 auto;`) {
			t.Fatalf("%s: images in a column need margin:0 auto", l)
		}
		if !strings.Contains(out, `align="center" style="border-collapse:collapse;margin:0 auto;`) || !strings.Contains(out, `<td align="center" style="padding:0 0 0px 0;text-align:center;`) {
			t.Fatalf("%s: booking button under the logo must be centred", l)
		}
	}
}
