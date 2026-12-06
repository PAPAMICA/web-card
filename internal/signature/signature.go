// Package signature renders e-mail signatures as table-based HTML with inline
// attributes and styles, the only markup reliably supported by Gmail, Outlook
// and Apple Mail. The output is never inserted in the application DOM: it is
// served on its own endpoint (sandboxed preview) and copied to the clipboard.
package signature

import (
	"fmt"
	"html"
	"strings"

	"github.com/PAPAMICA/web-card/internal/carddata"
	"github.com/PAPAMICA/web-card/internal/logos"
)

// Layouts lists the available designs, in the order shown to the user.
var Layouts = []string{"classic", "horizontal", "stacked", "compact", "photo-left", "photo-right", "logo-center", "banner", "minimal", "executive", "two-column"}

// layoutAliases maps retired layout ids to their corporate successor.
var layoutAliases = map[string]string{"block": "executive"}

const labelMuted = "#64748b"

// Fonts are e-mail safe stacks (installed on Windows, macOS, iOS and Android).
var Fonts = map[string]string{
	"arial":     "Arial,Helvetica,sans-serif",
	"helvetica": "'Helvetica Neue',Helvetica,Arial,sans-serif",
	"verdana":   "Verdana,Geneva,sans-serif",
	"tahoma":    "Tahoma,Verdana,Segoe,sans-serif",
	"trebuchet": "'Trebuchet MS',Helvetica,sans-serif",
	"segoe":     "'Segoe UI',Tahoma,Arial,sans-serif",
	"georgia":   "Georgia,'Times New Roman',serif",
	"times":     "'Times New Roman',Times,serif",
	"garamond":  "Garamond,Baskerville,'Baskerville Old Face',Georgia,serif",
	"courier":   "'Courier New',Courier,monospace",
}

// Fields that can be shown or hidden one by one.
var Fields = []string{"photo", "logo", "job", "company", "phone", "mobile", "email", "website", "address", "socials", "qr", "card", "vcard", "wallet"}

type Options struct {
	Layout string
	Show   map[string]bool

	PhotoShape string // round | rounded | square
	PhotoSize  int    // px
	LogoWidth  int    // px

	Font     string
	NameSize int // px
	TextSize int // px

	Color        string // primary: name, labels, buttons
	TextColor    string
	LinkColor    string
	DividerColor string

	SocialStyle string // color | mono | outline | text
	SocialSize  int    // px

	Divider string // solid | dashed | dotted | double | none

	CardLabel string
	CTAText   string
	CTAURL    string
	Banner    bool // show the card banner image, linked to the CTA (or the card)

	Disclaimer string
	Spacing    string // compact | normal | airy

	// Background of the signature block; empty keeps the mail client's own
	// background (assumed light). The logo variant follows its luminance.
	Background string
}

type Assets struct {
	CardURL  string
	PhotoURL string
	LogoURL  string
	// LogoDarkURL is the optional logo for dark backgrounds.
	LogoDarkURL string
	BannerURL   string
	QRURL       string
	VCardURL    string
	AppleURL    string
	GoogleURL   string
}

func clamp(v, lo, hi, def int) int {
	if v == 0 {
		return def
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func cut(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

func (o *Options) normalize() {
	if a, ok := layoutAliases[o.Layout]; ok {
		o.Layout = a
	}
	if !contains(Layouts, o.Layout) {
		o.Layout = "classic"
	}
	if o.Show == nil {
		o.Show = map[string]bool{}
	}
	for _, f := range Fields {
		if _, set := o.Show[f]; !set {
			o.Show[f] = f != "qr" && f != "wallet" && f != "vcard"
		}
	}
	if !carddata.ValidHexColor(o.Color) {
		o.Color = "#1d4ed8"
	}
	if !carddata.ValidHexColor(o.TextColor) {
		o.TextColor = "#1f2937"
	}
	if !carddata.ValidHexColor(o.LinkColor) {
		o.LinkColor = o.Color
	}
	if !carddata.ValidHexColor(o.DividerColor) {
		o.DividerColor = "#e2e8f0"
	}
	if !carddata.ValidHexColor(o.Background) {
		o.Background = ""
	}
	if _, ok := Fonts[o.Font]; !ok {
		o.Font = "arial"
	}
	switch o.PhotoShape {
	case "round", "rounded", "square":
	default:
		o.PhotoShape = "round"
	}
	switch o.SocialStyle {
	case "color", "mono", "outline", "text":
	default:
		o.SocialStyle = "color"
	}
	switch o.Divider {
	case "solid", "dashed", "dotted", "double", "none":
	default:
		o.Divider = "solid"
	}
	switch o.Spacing {
	case "compact", "normal", "airy":
	default:
		o.Spacing = "normal"
	}
	o.PhotoSize = clamp(o.PhotoSize, 40, 140, 84)
	o.LogoWidth = clamp(o.LogoWidth, 40, 220, 110)
	o.NameSize = clamp(o.NameSize, 13, 28, 17)
	o.TextSize = clamp(o.TextSize, 10, 16, 13)
	o.SocialSize = clamp(o.SocialSize, 16, 36, 22)
	if o.CardLabel == "" {
		o.CardLabel = "Ma carte de visite"
	}
	o.CardLabel = cut(o.CardLabel, 60)
	o.CTAText = cut(strings.TrimSpace(o.CTAText), 60)
	if safeHref(o.CTAURL) == "" || strings.HasPrefix(strings.ToLower(o.CTAURL), "tel:") {
		o.CTAURL = ""
	}
	o.Disclaimer = cut(o.Disclaimer, 800)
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
	u = strings.TrimPrefix(u, "www.")
	return strings.TrimSuffix(u, "/")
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

type renderer struct {
	o    Options
	d    carddata.Data
	a    Assets
	font string
	gap  int // vertical rhythm in px
}

func (r renderer) on(f string) bool { return r.o.Show[f] }

func (r renderer) link(href, label, color string, bold bool) string {
	h := safeHref(href)
	if h == "" {
		return esc(label)
	}
	w := ""
	if bold {
		w = "font-weight:bold;"
	}
	return fmt.Sprintf(`<a href="%s" target="_blank" style="color:%s;text-decoration:none;%s">%s</a>`, esc(h), color, w, esc(label))
}

func httpURL(s string) string {
	h := safeHref(s)
	if h == "" || !strings.HasPrefix(strings.ToLower(h), "http") {
		return ""
	}
	return h
}

func (r renderer) img(src string, w, h int, radius int, alt string) string {
	s := httpURL(src)
	if s == "" {
		return ""
	}
	hAttr, hCSS := "", ""
	if h > 0 {
		hAttr, hCSS = fmt.Sprintf(` height="%d"`, h), fmt.Sprintf("height:%dpx;", h)
	}
	rad := ""
	if radius > 0 {
		rad = fmt.Sprintf("border-radius:%dpx;", radius)
	}
	return fmt.Sprintf(`<img src="%s" alt="%s" width="%d"%s border="0" style="display:block;border:0;outline:none;text-decoration:none;width:%dpx;%smax-width:100%%;%s">`,
		esc(s), esc(alt), w, hAttr, w, hCSS, rad)
}

func (r renderer) photo() string {
	if !r.on("photo") {
		return ""
	}
	s := r.o.PhotoSize
	rad := map[string]int{"round": s / 2, "rounded": s / 6, "square": 0}[r.o.PhotoShape]
	return r.img(r.a.PhotoURL, s, s, rad, r.name())
}

// logo keeps the image as-is: no background or tint is ever added behind it.
func (r renderer) logo() string {
	if !r.on("logo") {
		return ""
	}
	bg := r.o.Background
	if bg == "" {
		bg = "#ffffff"
	}
	return r.img(logos.Pick(r.a.LogoURL, r.a.LogoDarkURL, bg), r.o.LogoWidth, 0, 0, carddata.Str(r.d, "company"))
}

func (r renderer) name() string {
	n := strings.TrimSpace(strings.Join(nonEmpty(carddata.Str(r.d, "prefix"), carddata.Str(r.d, "firstname"), carddata.Str(r.d, "lastname")), " "))
	if n == "" {
		n = carddata.Str(r.d, "company")
	}
	return n
}

func (r renderer) company() string {
	if !r.on("company") {
		return ""
	}
	if c := carddata.Str(r.d, "company"); c != r.name() {
		return c
	}
	return ""
}

func (r renderer) job() string {
	if !r.on("job") {
		return ""
	}
	return strings.Join(nonEmpty(carddata.Str(r.d, "job"), carddata.Str(r.d, "department")), " · ")
}

func (r renderer) p(content, style string) string {
	if content == "" {
		return ""
	}
	return fmt.Sprintf(`<p style="margin:0;%s">%s</p>`, style, content)
}

func (r renderer) identity(nameColor, textColor string, align string) string {
	al := ""
	if align != "" {
		al = "text-align:" + align + ";"
	}
	var b strings.Builder
	b.WriteString(r.p(esc(r.name()), fmt.Sprintf("font-size:%dpx;line-height:%dpx;font-weight:bold;color:%s;%s", r.o.NameSize, r.o.NameSize+5, nameColor, al)))
	if j := r.job(); j != "" {
		b.WriteString(r.p(esc(j), fmt.Sprintf("font-size:%dpx;line-height:%dpx;color:%s;%s", r.o.TextSize, r.o.TextSize+6, textColor, al)))
	}
	if c := r.company(); c != "" {
		b.WriteString(r.p(esc(c), fmt.Sprintf("font-size:%dpx;line-height:%dpx;font-weight:bold;color:%s;%s", r.o.TextSize, r.o.TextSize+6, textColor, al)))
	}
	return b.String()
}

type contact struct{ label, html string }

func telHref(v string) string {
	return "tel:" + strings.Map(func(c rune) rune {
		if (c >= '0' && c <= '9') || c == '+' {
			return c
		}
		return -1
	}, v)
}

func (r renderer) contacts(textColor string) []contact {
	var out []contact
	phoneDone, mobileDone := false, false
	for _, p := range carddata.Phones(r.d) {
		switch {
		case p.Type == "fax":
			continue
		case p.Type == "mobile" && r.on("mobile") && !mobileDone:
			mobileDone = true
			out = append(out, contact{"M", r.link(telHref(p.Value), p.Value, textColor, false)})
		case p.Type != "mobile" && r.on("phone") && !phoneDone:
			phoneDone = true
			out = append(out, contact{"T", r.link(telHref(p.Value), p.Value, textColor, false)})
		}
	}
	if r.on("email") {
		if emails := carddata.Emails(r.d); len(emails) > 0 {
			out = append(out, contact{"E", r.link("mailto:"+emails[0].Value, emails[0].Value, r.o.LinkColor, false)})
		}
	}
	if r.on("website") {
		if w := carddata.Str(r.d, "website"); w != "" {
			out = append(out, contact{"W", r.link(w, displayURL(w), r.o.LinkColor, false)})
		}
	}
	if r.on("address") {
		if addrs := carddata.Addresses(r.d); len(addrs) > 0 {
			a := addrs[0]
			street := strings.TrimSpace(strings.Join(nonEmpty(a.StreetNumber, a.Street), " "))
			city := strings.TrimSpace(strings.Join(nonEmpty(a.Zip, a.City), " "))
			if s := strings.Join(nonEmpty(street, city, a.Country), ", "); s != "" {
				out = append(out, contact{"A", esc(s)})
			}
		}
	}
	return out
}

// contactRows renders one contact per line with a coloured initial.
func (r renderer) contactRows(textColor string) string {
	cs := r.contacts(textColor)
	if len(cs) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="border-collapse:collapse;">`)
	for _, c := range cs {
		fmt.Fprintf(&b, `<tr><td valign="top" width="16" style="padding:0 8px 4px 0;font-size:%dpx;line-height:%dpx;font-weight:600;color:%s;letter-spacing:0.02em;">%s</td><td valign="top" style="padding:0 0 4px 0;font-size:%dpx;line-height:%dpx;color:%s;">%s</td></tr>`,
			r.o.TextSize-1, r.o.TextSize+6, labelMuted, c.label, r.o.TextSize-1, r.o.TextSize+6, textColor, c.html)
	}
	b.WriteString(`</table>`)
	return b.String()
}

// contactInline renders contacts on one line separated by dots.
func (r renderer) contactInline(textColor, align string) string {
	cs := r.contacts(textColor)
	if len(cs) == 0 {
		return ""
	}
	parts := make([]string, 0, len(cs))
	for _, c := range cs {
		parts = append(parts, c.html)
	}
	al := ""
	if align != "" {
		al = "text-align:" + align + ";"
	}
	return r.p(strings.Join(parts, ` <span style="color:#9ca3af;">&nbsp;·&nbsp;</span> `), fmt.Sprintf("font-size:%dpx;line-height:%dpx;color:%s;%s", r.o.TextSize-1, r.o.TextSize+7, textColor, al))
}

type network struct{ label, color string }

var networks = map[string]network{
	"linkedin": {"in", "#0a66c2"}, "facebook": {"f", "#1877f2"}, "instagram": {"IG", "#e1306c"}, "twitter": {"X", "#000000"},
	"x": {"X", "#000000"}, "youtube": {"YT", "#ff0000"}, "github": {"GH", "#24292f"}, "tiktok": {"TT", "#000000"},
	"whatsapp": {"WA", "#25d366"}, "telegram": {"TG", "#26a5e4"}, "pinterest": {"P", "#e60023"}, "snapchat": {"SC", "#f7b500"},
	"twitch": {"TW", "#9146ff"}, "discord": {"DC", "#5865f2"}, "skype": {"S", "#00aff0"}, "viadeo": {"V", "#f07355"},
	"malt": {"M", "#fc5757"}, "mastodon": {"MA", "#6364ff"}, "threads": {"@", "#000000"}, "bluesky": {"BS", "#1185fe"},
}

func networkOf(name string) network {
	key := strings.ToLower(strings.TrimSpace(name))
	if n, ok := networks[key]; ok {
		return n
	}
	for k, n := range networks {
		if strings.Contains(key, k) {
			return n
		}
	}
	r := []rune(strings.TrimSpace(name))
	if len(r) > 2 {
		r = r[:2]
	}
	return network{strings.ToUpper(string(r)), "#475569"}
}

// socials renders image-free badges (table cells carry the colours, so they
// show in Outlook and when images are blocked).
func (r renderer) socials(align string) string {
	if !r.on("socials") {
		return ""
	}
	type item struct{ name, url string }
	var items []item
	for _, c := range carddata.Channels(r.d) {
		if u := httpURL(carddata.ChannelURL(c)); u != "" {
			items = append(items, item{c.Name, u})
		}
		if len(items) >= 8 {
			break
		}
	}
	if len(items) == 0 {
		return ""
	}
	s := r.o.SocialSize
	var b strings.Builder
	al := ""
	if align == "center" {
		al = ` align="center"`
	}
	fmt.Fprintf(&b, `<table role="presentation" cellpadding="0" cellspacing="0" border="0"%s style="border-collapse:separate;margin-top:%dpx;"><tr>`, al, r.gap)
	for _, it := range items {
		n := networkOf(it.name)
		if r.o.SocialStyle == "text" {
			fmt.Fprintf(&b, `<td style="padding:0 10px 0 0;font-size:%dpx;line-height:%dpx;">%s</td>`, r.o.TextSize-1, r.o.TextSize+6, r.link(it.url, it.name, r.o.LinkColor, true))
			continue
		}
		bg, fg, border := n.color, "#ffffff", n.color
		switch r.o.SocialStyle {
		case "mono":
			bg, border = r.o.Color, r.o.Color
		case "outline":
			bg, fg, border = "#ffffff", r.o.Color, r.o.Color
		}
		fs := s * 9 / 20
		rad := s / 4
		if r.o.SocialStyle == "outline" || r.o.SocialStyle == "mono" {
			rad = s / 5
		}
		fmt.Fprintf(&b, `<td style="padding:0 6px 0 0;"><table role="presentation" cellpadding="0" cellspacing="0" border="0" style="border-collapse:separate;"><tr><td width="%d" height="%d" align="center" valign="middle" bgcolor="%s" style="width:%dpx;height:%dpx;background-color:%s;border:1px solid %s;border-radius:%dpx;font-family:Arial,Helvetica,sans-serif;font-size:%dpx;line-height:%dpx;font-weight:600;"><a href="%s" target="_blank" title="%s" style="color:%s;text-decoration:none;display:block;">%s</a></td></tr></table></td>`,
			s, s, bg, s, s, bg, border, rad, fs, s, esc(it.url), esc(it.name), fg, esc(n.label))
	}
	b.WriteString(`</tr></table>`)
	return b.String()
}

func (r renderer) button(label, href string) string {
	h := httpURL(href)
	if h == "" || label == "" {
		return ""
	}
	return fmt.Sprintf(`<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="border-collapse:separate;"><tr><td align="center" bgcolor="%s" style="background-color:%s;border-radius:4px;padding:8px 16px;"><a href="%s" target="_blank" style="color:#ffffff;text-decoration:none;font-size:%dpx;line-height:18px;font-weight:600;font-family:%s;display:inline-block;letter-spacing:0.01em;">%s</a></td></tr></table>`,
		r.o.Color, r.o.Color, esc(h), r.o.TextSize-1, r.font, esc(label))
}

// actions: card button, CTA, vCard and Wallet links.
func (r renderer) actions(align string) string {
	var cells []string
	if r.on("card") {
		if b := r.button(r.o.CardLabel, r.a.CardURL); b != "" {
			cells = append(cells, b)
		}
	}
	if r.o.CTAText != "" && r.o.CTAURL != "" && r.o.Layout != "banner" {
		cells = append(cells, r.button(r.o.CTAText, r.o.CTAURL))
	}
	var links []string
	if r.on("vcard") && httpURL(r.a.VCardURL) != "" {
		links = append(links, r.link(r.a.VCardURL, "vCard", r.o.LinkColor, true))
	}
	if r.on("wallet") {
		if httpURL(r.a.AppleURL) != "" {
			links = append(links, r.link(r.a.AppleURL, "Apple Wallet", r.o.LinkColor, true))
		}
		if httpURL(r.a.GoogleURL) != "" {
			links = append(links, r.link(r.a.GoogleURL, "Google Wallet", r.o.LinkColor, true))
		}
	}
	if len(cells) == 0 && len(links) == 0 {
		return ""
	}
	var b strings.Builder
	al := ""
	if align == "center" {
		al = ` align="center"`
	}
	fmt.Fprintf(&b, `<table role="presentation" cellpadding="0" cellspacing="0" border="0"%s style="border-collapse:collapse;margin-top:%dpx;"><tr>`, al, r.gap)
	for _, c := range cells {
		fmt.Fprintf(&b, `<td style="padding:0 8px 0 0;">%s</td>`, c)
	}
	if len(links) > 0 {
		fmt.Fprintf(&b, `<td style="font-size:%dpx;line-height:16px;">%s</td>`, r.o.TextSize-2, strings.Join(links, ` <span style="color:#9ca3af;">|</span> `))
	}
	b.WriteString(`</tr></table>`)
	return b.String()
}

func (r renderer) qr() string {
	if !r.on("qr") {
		return ""
	}
	return r.img(r.a.QRURL, 76, 76, 0, "QR code")
}

func (r renderer) banner() string {
	if !r.o.Banner {
		return ""
	}
	img := r.img(r.a.BannerURL, 480, 0, 6, r.o.CTAText)
	if img == "" {
		return ""
	}
	href := r.o.CTAURL
	if href == "" {
		href = r.a.CardURL
	}
	if h := httpURL(href); h != "" {
		img = `<a href="` + esc(h) + `" target="_blank" style="text-decoration:none;">` + img + `</a>`
	}
	return img
}

func (r renderer) border(side string, width int) string {
	if r.o.Divider == "none" {
		return ""
	}
	if r.o.Divider == "double" {
		width = 3
	}
	if width > 1 && r.o.Divider == "solid" {
		width = 1
	}
	return fmt.Sprintf("border-%s:%dpx %s %s;", side, width, r.o.Divider, r.o.DividerColor)
}

func (r renderer) accentCell() string {
	return fmt.Sprintf(`<td width="3" bgcolor="%s" style="width:3px;background-color:%s;font-size:0;line-height:0;">&nbsp;</td>`, r.o.Color, r.o.Color)
}

func (r renderer) hr() string {
	if r.o.Divider == "none" {
		return fmt.Sprintf(`<tr><td style="padding:%dpx 0 0 0;font-size:0;line-height:0;">&nbsp;</td></tr>`, r.gap)
	}
	return fmt.Sprintf(`<tr><td style="padding:%dpx 0 %dpx 0;"><table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0"><tr><td style="%sfont-size:0;line-height:0;height:1px;">&nbsp;</td></tr></table></td></tr>`,
		r.gap, r.gap, r.border("top", 1))
}

func (r renderer) disclaimer(cols int) string {
	if strings.TrimSpace(r.o.Disclaimer) == "" {
		return ""
	}
	return fmt.Sprintf(`<tr><td colspan="%d" style="padding-top:%dpx;font-size:10px;line-height:14px;color:#9ca3af;">%s</td></tr>`, cols, r.gap+4, strings.ReplaceAll(esc(r.o.Disclaimer), "\n", "<br>"))
}

func stack(parts ...string) string {
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(p)
	}
	return b.String()
}

func spaced(gap int, parts ...string) string {
	var out []string
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	for i := 1; i < len(out); i++ {
		out[i] = fmt.Sprintf(`<div style="padding-top:%dpx;">%s</div>`, gap, out[i])
	}
	return strings.Join(out, "")
}

// Render returns the signature HTML fragment.
func Render(d carddata.Data, a Assets, o Options) string {
	o.normalize()
	r := renderer{o: o, d: d, a: a, font: Fonts[o.Font], gap: map[string]int{"compact": 4, "normal": 8, "airy": 14}[o.Spacing]}
	pad := r.gap * 2
	var b strings.Builder
	bgAttr, bgCSS := "", ""
	if o.Background != "" {
		bgAttr = fmt.Sprintf(` bgcolor="%s"`, o.Background)
		bgCSS = fmt.Sprintf("background-color:%s;border-collapse:separate;padding:%dpx;border-radius:8px;", o.Background, pad)
	}
	fmt.Fprintf(&b, `<table role="presentation" cellpadding="0" cellspacing="0" border="0"%s style="border-collapse:collapse;font-family:%s;font-size:%dpx;line-height:%dpx;color:%s;%s">`,
		bgAttr, r.font, o.TextSize, o.TextSize+6, o.TextColor, bgCSS)
	cols := 1
	photo, logo, qr := r.photo(), r.logo(), r.qr()
	switch o.Layout {
	case "horizontal":
		b.WriteString(`<tr>`)
		cols = 2
		if left := spaced(r.gap, photo, logo); left != "" {
			fmt.Fprintf(&b, `<td valign="middle" style="padding-right:%dpx;">%s</td>`, pad, left)
			cols++
		}
		fmt.Fprintf(&b, `<td valign="middle" style="padding-right:%dpx;%s">%s</td>`, pad, r.border("right", 1), r.identity(o.Color, o.TextColor, ""))
		fmt.Fprintf(&b, `<td valign="middle" style="padding-left:%dpx;">%s%s%s</td>`, pad, r.contactRows(o.TextColor), r.socials(""), r.actions(""))
		if qr != "" {
			fmt.Fprintf(&b, `<td valign="middle" style="padding-left:%dpx;">%s</td>`, pad, qr)
			cols++
		}
		b.WriteString(`</tr>`)
	case "stacked":
		if photo != "" {
			fmt.Fprintf(&b, `<tr><td align="center" style="padding-bottom:%dpx;">%s</td></tr>`, r.gap, photo)
		}
		fmt.Fprintf(&b, `<tr><td align="center">%s</td></tr>`, r.identity(o.Color, o.TextColor, "center"))
		b.WriteString(r.hr())
		fmt.Fprintf(&b, `<tr><td align="center">%s%s%s</td></tr>`, r.contactInline(o.TextColor, "center"), r.socials("center"), r.actions("center"))
		if s := centerImgs(logo, qr); s != "" {
			fmt.Fprintf(&b, `<tr><td align="center" style="padding-top:%dpx;">%s</td></tr>`, r.gap+4, s)
		}
	case "compact":
		name := fmt.Sprintf(`<span style="font-size:%dpx;font-weight:bold;color:%s;">%s</span>`, o.NameSize-2, o.Color, esc(r.name()))
		if meta := strings.Join(nonEmpty(r.job(), r.company()), " · "); meta != "" {
			name += fmt.Sprintf(` <span style="color:%s;">&nbsp;|&nbsp; %s</span>`, o.DividerColor, esc(meta))
		}
		fmt.Fprintf(&b, `<tr><td style="font-size:%dpx;line-height:%dpx;">%s</td></tr>`, o.TextSize, o.NameSize+4, name)
		fmt.Fprintf(&b, `<tr><td>%s</td></tr>`, r.contactInline(o.TextColor, ""))
		if s := r.socials("") + r.actions(""); s != "" {
			fmt.Fprintf(&b, `<tr><td>%s</td></tr>`, s)
		}
		if s := spacedRow(photo, logo, qr); s != "" {
			fmt.Fprintf(&b, `<tr><td style="padding-top:%dpx;">%s</td></tr>`, r.gap, s)
		}
	case "photo-left":
		b.WriteString(`<tr>`)
		if photo != "" {
			fmt.Fprintf(&b, `<td valign="top" style="padding-right:%dpx;">%s</td>`, pad, photo)
			cols++
		}
		extraLogo := ""
		if photo != "" && logo != "" {
			extraLogo = fmt.Sprintf(`<div style="padding-top:%dpx;">%s</div>`, r.gap+2, logo)
		} else if photo == "" && logo != "" {
			extraLogo = logo
		}
		fmt.Fprintf(&b, `<td valign="top"><table role="presentation" cellpadding="0" cellspacing="0" border="0"><tr>%s<td style="padding-left:%dpx;">%s<div style="padding-top:%dpx;">%s</div>%s%s%s</td></tr></table></td>`,
			r.accentCell(), pad-2, r.identity(o.Color, o.TextColor, ""), r.gap, r.contactRows(o.TextColor), r.socials(""), r.actions(""), extraLogo)
		if qr != "" {
			fmt.Fprintf(&b, `<td valign="top" style="padding-left:%dpx;">%s</td>`, pad, qr)
			cols++
		}
		b.WriteString(`</tr>`)
	case "photo-right":
		b.WriteString(`<tr>`)
		fmt.Fprintf(&b, `<td valign="top"><table role="presentation" cellpadding="0" cellspacing="0" border="0"><tr>%s<td style="padding-left:%dpx;">%s<div style="padding-top:%dpx;">%s</div>%s%s</td></tr></table></td>`,
			r.accentCell(), pad-2, r.identity(o.Color, o.TextColor, ""), r.gap, r.contactRows(o.TextColor), r.socials(""), r.actions(""))
		if photo != "" {
			fmt.Fprintf(&b, `<td valign="top" style="padding-left:%dpx;">%s</td>`, pad, photo)
			cols++
		}
		if logo != "" {
			fmt.Fprintf(&b, `<td valign="middle" style="padding-left:%dpx;text-align:right;">%s</td>`, pad, logo)
			cols++
		}
		if qr != "" {
			fmt.Fprintf(&b, `<td valign="top" style="padding-left:%dpx;">%s</td>`, pad, qr)
			cols++
		}
		b.WriteString(`</tr>`)
	case "logo-center":
		if logo != "" {
			fmt.Fprintf(&b, `<tr><td align="center" style="padding-bottom:%dpx;">%s</td></tr>`, r.gap+4, logo)
		}
		fmt.Fprintf(&b, `<tr><td align="center" style="padding-bottom:%dpx;%s">%s</td></tr>`, r.gap, r.border("bottom", 1)+"padding-bottom:"+fmt.Sprint(r.gap+4)+"px;", r.identity(o.Color, o.TextColor, "center"))
		fmt.Fprintf(&b, `<tr><td align="center" style="padding-top:%dpx;">%s%s%s</td></tr>`, r.gap, r.contactInline(o.TextColor, "center"), r.socials("center"), r.actions("center"))
		if s := centerImgs(photo, qr); s != "" {
			fmt.Fprintf(&b, `<tr><td align="center" style="padding-top:%dpx;">%s</td></tr>`, r.gap, s)
		}
	case "banner":
		b.WriteString(`<tr>`)
		if photo != "" {
			fmt.Fprintf(&b, `<td valign="top" style="padding-right:%dpx;">%s</td>`, pad, photo)
			cols++
		}
		fmt.Fprintf(&b, `<td valign="top"><table role="presentation" cellpadding="0" cellspacing="0" border="0"><tr>%s<td style="padding-left:%dpx;">%s<div style="padding-top:%dpx;">%s</div>%s%s</td></tr></table></td>`, r.accentCell(), pad-4, r.identity(o.Color, o.TextColor, ""), r.gap, r.contactRows(o.TextColor), r.socials(""), r.actions(""))
		if s := spaced(r.gap, logo, qr); s != "" {
			fmt.Fprintf(&b, `<td valign="top" style="padding-left:%dpx;">%s</td>`, pad, s)
			cols++
		}
		b.WriteString(`</tr>`)
		ctaRow := ""
		if bn := r.banner(); bn != "" {
			ctaRow = bn
		} else if o.CTAText != "" && o.CTAURL != "" {
			ctaRow = r.button(o.CTAText, o.CTAURL)
		}
		if ctaRow != "" {
			fmt.Fprintf(&b, `<tr><td colspan="%d" style="padding-top:%dpx;">%s</td></tr>`, cols, r.gap+6, ctaRow)
		}
	case "minimal":
		fmt.Fprintf(&b, `<tr><td>%s</td></tr>`, r.p(esc(r.name()), fmt.Sprintf("font-size:%dpx;line-height:%dpx;font-weight:bold;color:%s;", o.NameSize-1, o.NameSize+4, o.TextColor)))
		if meta := strings.Join(nonEmpty(r.job(), r.company()), ", "); meta != "" {
			fmt.Fprintf(&b, `<tr><td>%s</td></tr>`, r.p(esc(meta), fmt.Sprintf("font-size:%dpx;color:#6b7280;", o.TextSize)))
		}
		fmt.Fprintf(&b, `<tr><td style="padding-top:%dpx;">%s</td></tr>`, r.gap/2, r.contactInline(o.TextColor, ""))
		if s := r.socials("") + r.actions(""); s != "" {
			fmt.Fprintf(&b, `<tr><td>%s</td></tr>`, s)
		}
		if s := spacedRow(logo, qr); s != "" {
			fmt.Fprintf(&b, `<tr><td style="padding-top:%dpx;">%s</td></tr>`, r.gap, s)
		}
	case "executive":
		b.WriteString(`<tr>`)
		fmt.Fprintf(&b, `<td valign="middle" bgcolor="%s" style="background-color:%s;padding:%dpx %dpx;">%s%s</td>`,
			o.Color, o.Color, pad+4, pad+6, centerImgs(photo), r.identity("#ffffff", "#e2e8f0", ""))
		fmt.Fprintf(&b, `<td valign="middle" style="padding:%dpx %dpx;border-top:1px solid #e5e7eb;border-right:1px solid #e5e7eb;border-bottom:1px solid #e5e7eb;">%s%s%s%s</td>`,
			pad+4, pad+6, r.contactRows(o.TextColor), r.socials(""), r.actions(""), wrapPad(r.gap, spaced(r.gap, logo, qr)))
		b.WriteString(`</tr>`)
		cols = 2
	case "two-column":
		fmt.Fprintf(&b, `<tr><td colspan="2" style="padding-bottom:%dpx;">%s</td></tr>`, r.gap, stack(centerless(photo, r.gap), r.identity(o.Color, o.TextColor, "")))
		b.WriteString(r.hrCols(2))
		cs := r.contacts(o.TextColor)
		half := (len(cs) + 1) / 2
		col := func(list []contact) string {
			var s strings.Builder
			for _, c := range list {
				fmt.Fprintf(&s, `<p style="margin:0 0 4px 0;font-size:%dpx;line-height:%dpx;"><span style="color:%s;font-weight:600;">%s</span>&nbsp; %s</p>`, o.TextSize-1, o.TextSize+6, labelMuted, c.label, c.html)
			}
			return s.String()
		}
		fmt.Fprintf(&b, `<tr><td valign="top" style="padding-right:%dpx;">%s</td><td valign="top">%s</td></tr>`, pad*2, col(cs[:half]), col(cs[half:]))
		if s := r.socials("") + r.actions(""); s != "" {
			fmt.Fprintf(&b, `<tr><td colspan="2">%s</td></tr>`, s)
		}
		if s := spacedRow(logo, qr); s != "" {
			fmt.Fprintf(&b, `<tr><td colspan="2" style="padding-top:%dpx;">%s</td></tr>`, r.gap+2, s)
		}
		cols = 2
	default: // classic
		b.WriteString(`<tr>`)
		if left := spaced(r.gap+2, photo, logo); left != "" {
			fmt.Fprintf(&b, `<td valign="top" style="padding-right:%dpx;">%s</td>`, pad, left)
			cols++
		}
		fmt.Fprintf(&b, `<td valign="top"><table role="presentation" cellpadding="0" cellspacing="0" border="0"><tr>%s<td style="padding-left:%dpx;">%s<div style="padding-top:%dpx;">%s</div>%s%s</td></tr></table></td>`,
			r.accentCell(), pad, r.identity(o.Color, o.TextColor, ""), r.gap, r.contactRows(o.TextColor), r.socials(""), r.actions(""))
		if qr != "" {
			fmt.Fprintf(&b, `<td valign="top" style="padding-left:%dpx;">%s</td>`, pad, qr)
			cols++
		}
		b.WriteString(`</tr>`)
	}
	b.WriteString(r.disclaimer(cols))
	b.WriteString(`</table>`)
	return b.String()
}

func (r renderer) hrCols(cols int) string {
	h := r.hr()
	return strings.Replace(h, "<tr><td ", fmt.Sprintf(`<tr><td colspan="%d" `, cols), 1)
}

func wrapPad(gap int, s string) string {
	if s == "" {
		return ""
	}
	return fmt.Sprintf(`<div style="padding-top:%dpx;">%s</div>`, gap+2, s)
}

func centerless(img string, gap int) string {
	if img == "" {
		return ""
	}
	return fmt.Sprintf(`<div style="padding-bottom:%dpx;">%s</div>`, gap, img)
}

// centerImgs lays images side by side in a centred table.
func centerImgs(imgs ...string) string {
	var cells []string
	for _, i := range imgs {
		if i != "" {
			cells = append(cells, `<td valign="middle" style="padding:0 6px;">`+i+`</td>`)
		}
	}
	if len(cells) == 0 {
		return ""
	}
	return `<table role="presentation" cellpadding="0" cellspacing="0" border="0" align="center" style="border-collapse:collapse;margin:0 auto 8px auto;"><tr>` + strings.Join(cells, "") + `</tr></table>`
}

func spacedRow(imgs ...string) string {
	var cells []string
	for _, i := range imgs {
		if i != "" {
			cells = append(cells, `<td valign="middle" style="padding:0 14px 0 0;">`+i+`</td>`)
		}
	}
	if len(cells) == 0 {
		return ""
	}
	return `<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="border-collapse:collapse;"><tr>` + strings.Join(cells, "") + `</tr></table>`
}

// Document wraps the fragment in a standalone HTML page (preview and .html
// download). dark previews the signature in a dark-mode mail client.
func Document(fragment string, dark bool) string {
	bg := "#ffffff"
	if dark {
		bg = "#1f2937"
	}
	return `<!DOCTYPE html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Signature</title></head><body style="margin:0;padding:20px;background-color:` + bg + `;">` + fragment + `</body></html>`
}
