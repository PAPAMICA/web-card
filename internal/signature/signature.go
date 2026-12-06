// Package signature renders e-mail signatures as table-based HTML with inline
// styles, the only markup reliably supported by Gmail, Outlook and Apple Mail.
// The output is never inserted in the application DOM: it is served on its own
// endpoint (sandboxed preview) and copied to the clipboard.
package signature

import (
	"fmt"
	"html"
	"strings"

	"github.com/PAPAMICA/web-card/internal/carddata"
)

var Layouts = []string{"classic", "horizontal", "compact", "banner"}
var Fonts = map[string]string{
	"arial":     "Arial,Helvetica,sans-serif",
	"verdana":   "Verdana,Geneva,sans-serif",
	"georgia":   "Georgia,'Times New Roman',serif",
	"trebuchet": "'Trebuchet MS',Helvetica,sans-serif",
	"tahoma":    "Tahoma,Verdana,sans-serif",
}

type Options struct {
	Layout      string
	Color       string
	TextColor   string
	Font        string
	ShowPhoto   bool
	ShowLogo    bool
	ShowSocials bool
	ShowCard    bool
	CardLabel   string
	Disclaimer  string
}

type Assets struct {
	CardURL   string
	PhotoURL  string
	LogoURL   string
	BannerURL string
}

func (o *Options) normalize() {
	if !contains(Layouts, o.Layout) {
		o.Layout = "classic"
	}
	if !carddata.ValidHexColor(o.Color) {
		o.Color = "#1d4ed8"
	}
	if !carddata.ValidHexColor(o.TextColor) {
		o.TextColor = "#1f2937"
	}
	if _, ok := Fonts[o.Font]; !ok {
		o.Font = "arial"
	}
	if o.CardLabel == "" {
		o.CardLabel = "Ma carte de visite"
	}
	if len([]rune(o.CardLabel)) > 60 {
		o.CardLabel = string([]rune(o.CardLabel)[:60])
	}
	if len([]rune(o.Disclaimer)) > 600 {
		o.Disclaimer = string([]rune(o.Disclaimer)[:600])
	}
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func esc(s string) string { return html.EscapeString(s) }

func safeHref(raw string) string {
	l := strings.ToLower(strings.TrimSpace(raw))
	if strings.HasPrefix(l, "https://") || strings.HasPrefix(l, "http://") || strings.HasPrefix(l, "mailto:") || strings.HasPrefix(l, "tel:") {
		return strings.TrimSpace(raw)
	}
	return ""
}

func displayURL(u string) string {
	u = strings.TrimPrefix(strings.TrimPrefix(u, "https://"), "http://")
	return strings.TrimSuffix(u, "/")
}

type renderer struct {
	o Options
	d carddata.Data
	a Assets
}

func (r renderer) link(href, label string, extra string) string {
	h := safeHref(href)
	if h == "" {
		return esc(label)
	}
	return fmt.Sprintf(`<a href="%s" style="color:%s;text-decoration:none;%s">%s</a>`, esc(h), r.o.Color, extra, esc(label))
}

func (r renderer) img(src string, w, h int, radius string) string {
	s := safeHref(src)
	if s == "" || !strings.HasPrefix(strings.ToLower(s), "http") {
		return ""
	}
	hAttr := ""
	if h > 0 {
		hAttr = fmt.Sprintf(` height="%d"`, h)
	}
	return fmt.Sprintf(`<img src="%s" alt="" width="%d"%s style="display:block;border:0;outline:none;max-width:100%%;%s">`, esc(s), w, hAttr, radius)
}

func (r renderer) name() string {
	n := strings.TrimSpace(strings.Join(nonEmpty(carddata.Str(r.d, "prefix"), carddata.Str(r.d, "firstname"), carddata.Str(r.d, "lastname")), " "))
	if n == "" {
		n = carddata.Str(r.d, "company")
	}
	return n
}

func (r renderer) role() string {
	return strings.Join(nonEmpty(carddata.Str(r.d, "job"), carddata.Str(r.d, "department")), " · ")
}

func nonEmpty(v ...string) []string {
	var out []string
	for _, s := range v {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func (r renderer) contactLines() []string {
	var lines []string
	phones := carddata.Phones(r.d)
	for i, p := range phones {
		if i >= 2 || p.Type == "fax" {
			continue
		}
		prefix := "T"
		if p.Type == "mobile" {
			prefix = "M"
		}
		tel := "tel:" + strings.Map(func(c rune) rune {
			if (c >= '0' && c <= '9') || c == '+' {
				return c
			}
			return -1
		}, p.Value)
		lines = append(lines, fmt.Sprintf(`<span style="color:%s;font-weight:bold;">%s</span>&nbsp;%s`, r.o.Color, prefix, r.link(tel, p.Value, "color:"+r.o.TextColor+";")))
	}
	if emails := carddata.Emails(r.d); len(emails) > 0 {
		lines = append(lines, fmt.Sprintf(`<span style="color:%s;font-weight:bold;">E</span>&nbsp;%s`, r.o.Color, r.link("mailto:"+emails[0].Value, emails[0].Value, "color:"+r.o.TextColor+";")))
	}
	if w := carddata.Str(r.d, "website"); w != "" {
		lines = append(lines, fmt.Sprintf(`<span style="color:%s;font-weight:bold;">W</span>&nbsp;%s`, r.o.Color, r.link(w, displayURL(w), "color:"+r.o.TextColor+";")))
	}
	if addrs := carddata.Addresses(r.d); len(addrs) > 0 {
		a := addrs[0]
		street := strings.TrimSpace(strings.Join(nonEmpty(a.StreetNumber, a.Street), " "))
		city := strings.TrimSpace(strings.Join(nonEmpty(a.Zip, a.City), " "))
		if s := strings.Join(nonEmpty(street, city, a.Country), ", "); s != "" {
			lines = append(lines, fmt.Sprintf(`<span style="color:%s;font-weight:bold;">A</span>&nbsp;%s`, r.o.Color, esc(s)))
		}
	}
	return lines
}

func (r renderer) socials() string {
	if !r.o.ShowSocials {
		return ""
	}
	var parts []string
	for _, c := range carddata.Channels(r.d) {
		u := carddata.ChannelURL(c)
		if safeHref(u) == "" {
			continue
		}
		parts = append(parts, r.link(u, c.Name, "font-weight:bold;"))
		if len(parts) >= 6 {
			break
		}
	}
	for _, l := range carddata.Links(r.d) {
		if len(parts) >= 8 {
			break
		}
		if l.Label != "" && safeHref(l.URL) != "" {
			parts = append(parts, r.link(l.URL, l.Label, "font-weight:bold;"))
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return `<div style="padding-top:8px;font-size:12px;">` + strings.Join(parts, ` <span style="color:#9ca3af;">|</span> `) + `</div>`
}

func (r renderer) cardButton() string {
	if !r.o.ShowCard || safeHref(r.a.CardURL) == "" {
		return ""
	}
	return fmt.Sprintf(`<table cellpadding="0" cellspacing="0" border="0" style="margin-top:10px;border-collapse:collapse;"><tr><td style="background:%s;border-radius:4px;padding:6px 12px;"><a href="%s" style="color:#ffffff;text-decoration:none;font-size:12px;font-weight:bold;">%s</a></td></tr></table>`,
		r.o.Color, esc(r.a.CardURL), esc(r.o.CardLabel))
}

func (r renderer) disclaimer() string {
	if strings.TrimSpace(r.o.Disclaimer) == "" {
		return ""
	}
	return fmt.Sprintf(`<tr><td colspan="3" style="padding-top:12px;font-size:10px;line-height:14px;color:#9ca3af;">%s</td></tr>`, strings.ReplaceAll(esc(r.o.Disclaimer), "\n", "<br>"))
}

// Render returns the signature HTML fragment.
func Render(d carddata.Data, a Assets, o Options) string {
	o.normalize()
	r := renderer{o: o, d: d, a: a}
	font := Fonts[o.Font]
	var b strings.Builder
	fmt.Fprintf(&b, `<table cellpadding="0" cellspacing="0" border="0" style="border-collapse:collapse;font-family:%s;font-size:13px;line-height:19px;color:%s;">`, font, o.TextColor)
	name := fmt.Sprintf(`<div style="font-size:17px;line-height:22px;font-weight:bold;color:%s;">%s</div>`, o.Color, esc(r.name()))
	role := ""
	if s := r.role(); s != "" {
		role = fmt.Sprintf(`<div style="font-size:13px;color:%s;">%s</div>`, o.TextColor, esc(s))
	}
	company := ""
	if s := carddata.Str(d, "company"); s != "" && s != r.name() {
		company = fmt.Sprintf(`<div style="font-size:13px;font-weight:bold;color:%s;">%s</div>`, o.TextColor, esc(s))
	}
	lines := r.contactLines()
	photo := ""
	if o.ShowPhoto {
		photo = r.img(a.PhotoURL, 84, 84, "border-radius:50%;")
	}
	logo := ""
	if o.ShowLogo {
		logo = r.img(a.LogoURL, 110, 0, "")
	}
	switch o.Layout {
	case "horizontal":
		b.WriteString(`<tr>`)
		if photo != "" || logo != "" {
			fmt.Fprintf(&b, `<td style="vertical-align:middle;padding-right:16px;">%s%s</td>`, photo, wrapTop(logo, photo != ""))
		}
		fmt.Fprintf(&b, `<td style="vertical-align:middle;padding-right:16px;border-right:2px solid %s;">%s%s%s</td>`, o.Color, name, role, company)
		fmt.Fprintf(&b, `<td style="vertical-align:middle;padding-left:16px;font-size:12px;">%s%s%s</td></tr>`, joinLines(lines), r.socials(), r.cardButton())
	case "compact":
		fmt.Fprintf(&b, `<tr><td style="padding-bottom:4px;">%s</td></tr>`, name)
		inline := strings.Join(nonEmpty(r.role(), carddata.Str(d, "company")), " — ")
		if inline != "" {
			fmt.Fprintf(&b, `<tr><td style="font-size:12px;">%s</td></tr>`, esc(inline))
		}
		fmt.Fprintf(&b, `<tr><td style="font-size:12px;padding-top:2px;">%s</td></tr>`, strings.Join(lines, ` <span style="color:#9ca3af;">·</span> `))
		if s := r.socials() + r.cardButton(); s != "" {
			fmt.Fprintf(&b, `<tr><td>%s</td></tr>`, s)
		}
	case "banner":
		if banner := r.img(a.BannerURL, 520, 0, "border-radius:6px;"); banner != "" {
			fmt.Fprintf(&b, `<tr><td colspan="3" style="padding-bottom:12px;">%s</td></tr>`, wrapLink(banner, a.CardURL))
		}
		b.WriteString(`<tr>`)
		if photo != "" {
			fmt.Fprintf(&b, `<td style="vertical-align:top;padding-right:14px;">%s</td>`, photo)
		}
		fmt.Fprintf(&b, `<td style="vertical-align:top;">%s%s%s<div style="padding-top:6px;font-size:12px;">%s</div>%s%s</td>`, name, role, company, joinLines(lines), r.socials(), r.cardButton())
		if logo != "" {
			fmt.Fprintf(&b, `<td style="vertical-align:top;padding-left:14px;">%s</td>`, logo)
		}
		b.WriteString(`</tr>`)
	default:
		b.WriteString(`<tr>`)
		if photo != "" || logo != "" {
			fmt.Fprintf(&b, `<td style="vertical-align:top;padding-right:14px;">%s%s</td>`, photo, wrapTop(logo, photo != ""))
		}
		fmt.Fprintf(&b, `<td style="vertical-align:top;border-left:3px solid %s;padding-left:14px;">%s%s%s<div style="padding-top:8px;font-size:12px;">%s</div>%s%s</td></tr>`,
			o.Color, name, role, company, joinLines(lines), r.socials(), r.cardButton())
	}
	b.WriteString(r.disclaimer())
	b.WriteString(`</table>`)
	return b.String()
}

func wrapTop(logo string, spaced bool) string {
	if logo == "" || !spaced {
		return logo
	}
	return `<div style="padding-top:10px;">` + logo + `</div>`
}

func wrapLink(inner, href string) string {
	if h := safeHref(href); h != "" {
		return `<a href="` + esc(h) + `" style="text-decoration:none;">` + inner + `</a>`
	}
	return inner
}

func joinLines(lines []string) string {
	return strings.Join(lines, "<br>")
}

// Document wraps the fragment in a standalone HTML page (preview and .htm download).
func Document(fragment string) string {
	return `<!DOCTYPE html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Signature</title></head><body style="margin:0;padding:16px;background:#ffffff;">` + fragment + `</body></html>`
}
