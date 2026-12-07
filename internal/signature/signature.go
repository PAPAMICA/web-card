// Package signature renders e-mail signatures as table-based HTML with inline
// attributes and styles, the only markup reliably supported by Outlook, Gmail
// and Apple Mail. The output is never inserted in the application DOM: it is
// served on its own endpoint (sandboxed preview) and copied to the clipboard.
package signature

import (
	"fmt"
	"html"
	"math"
	"strings"

	"github.com/PAPAMICA/web-card/internal/carddata"
	"github.com/PAPAMICA/web-card/internal/logos"
)

// Layouts lists the available designs, in the order shown to the user.
var Layouts = []string{"corporate", "split", "modern", "executive", "compact", "centered"}

// emailTableWidth is the fixed outer signature width (px). Apple Mail on iOS scales wide
// tables down to fit the viewport; a narrow max-width squeezes the contact column.
const emailTableWidth = 600

const nowrapContact = "white-space:nowrap;word-break:keep-all;"

// emailDefaultCardBG is applied when the user leaves background empty so Apple Mail
// dark mode does not paint body text colour over a light signature card.
const emailDefaultCardBG = "#ffffff"

type alias struct {
	layout, photoPos, logoPos string
}

// legacyLayouts maps every retired layout id to the closest current design, so
// signatures saved before the redesign keep rendering.
var legacyLayouts = map[string]alias{
	"classic":     {"corporate", "", ""},
	"photo-left":  {"corporate", "left", ""},
	"photo-right": {"corporate", "right", "right"},
	"horizontal":  {"split", "", ""},
	"two-column":  {"split", "", ""},
	"stacked":     {"centered", "", ""},
	"logo-center": {"centered", "", "top"},
	"banner":      {"corporate", "", ""},
	"compact":     {"compact", "", ""},
	"minimal":     {"compact", "none", ""},
	"executive":   {"executive", "", ""},
	"block":       {"executive", "", ""},
	"dark":        {"executive", "", ""},
	"light":       {"modern", "", ""},
	"brand":       {"corporate", "", ""},
}

// NormalizeLayout returns the current layout for any saved id.
func NormalizeLayout(id string) string {
	if contains(Layouts, id) {
		return id
	}
	if a, ok := legacyLayouts[id]; ok {
		return a.layout
	}
	return "corporate"
}

// Fonts are e-mail safe stacks (installed on Windows, macOS, iOS and Android).
var Fonts = map[string]string{
	"arial":     "Arial,Helvetica,sans-serif",
	"helvetica": "'Helvetica Neue',Helvetica,Arial,sans-serif",
	"segoe":     "'Segoe UI',Tahoma,Arial,sans-serif",
	"verdana":   "Verdana,Geneva,sans-serif",
	"tahoma":    "Tahoma,Verdana,Segoe,sans-serif",
	"trebuchet": "'Trebuchet MS',Helvetica,sans-serif",
	"georgia":   "Georgia,'Times New Roman',serif",
	"times":     "'Times New Roman',Times,serif",
	"garamond":  "Garamond,Baskerville,'Baskerville Old Face',Georgia,serif",
	"courier":   "'Courier New',Courier,monospace",
}

// Toggles are the parts that can be shown or hidden one by one.
var Toggles = []string{"job", "department", "company", "phones", "emails", "websites", "address", "socials", "qr", "card", "vcard", "wallet", "labels"}

var hiddenByDefault = map[string]bool{"department": true, "qr": true, "vcard": true, "wallet": true, "labels": true}

// PhoneKinds are the phone line types, each with its own icon.
var PhoneKinds = []string{"mobile", "office", "direct", "fax"}

var phoneIcon = map[string]string{"mobile": "mobile", "office": "phone", "direct": "phone", "fax": "fax"}
var phoneLabel = map[string]string{"mobile": "Mobile", "office": "Bureau", "direct": "Direct", "fax": "Fax"}

type Phone struct {
	Kind  string `json:"kind"`
	Label string `json:"label"`
	Value string `json:"value"`
}

type Entry struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type Social struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// Options is the user configuration (sent by the editor as JSON). Lists left
// nil are filled from the card; an empty list hides that kind of line.
type Options struct {
	Layout   string `json:"layout"`
	PhotoPos string `json:"photo_pos"` // left | right | top | none
	LogoPos  string `json:"logo_pos"`  // left | right | top | bottom | none

	PhotoShape string `json:"photo_shape"` // round | rounded | square
	PhotoSize  int    `json:"photo_size"`
	LogoWidth  int    `json:"logo_width"`
	LogoTone   string `json:"logo_tone"` // auto | light | dark

	Font     string `json:"font"`
	NameSize int    `json:"name_size"`
	TextSize int    `json:"text_size"`

	Accent       string `json:"accent"`
	Text         string `json:"text"`
	DividerColor string `json:"divider_color"`
	Divider      string `json:"divider"`    // solid | dashed | dotted | none
	IconStyle    string `json:"icon_style"` // outline | filled | none
	IconSize     int    `json:"icon_size"`
	SocialSize   int    `json:"social_size"`
	Spacing      string `json:"spacing"` // compact | normal | airy

	Show map[string]bool `json:"show"`

	Phones   []Phone  `json:"phones"`
	Emails   []Entry  `json:"emails"`
	Websites []Entry  `json:"websites"`
	Address  string   `json:"address"`
	Socials  []Social `json:"socials"`

	CardLabel    string  `json:"card_label"`
	CTAText      string  `json:"cta_text"`
	CTAURL       string  `json:"cta_url"`
	Banner       bool    `json:"banner"`
	BookingLabel string  `json:"booking_label"`
	BookingURL   string  `json:"booking_url"`
	Disclaimer   *string `json:"disclaimer"`

	// Background of the signature block; empty keeps the mail client's own
	// background (assumed light). The logo variant follows its luminance.
	Background string `json:"background"`

	// SwapPhotoLogo exchanges photo and logo positions (one click in the editor).
	SwapPhotoLogo bool `json:"swap_photo_logo"`

	Preamble       string `json:"preamble"`
	Postamble      string `json:"postamble"`
	DisplayName    string `json:"display_name"`
	JobText        string `json:"job_text"`
	CompanyText    string `json:"company_text"`
	DepartmentText string `json:"department_text"`

	BorderRadius int    `json:"border_radius"`
	Padding      int    `json:"padding"`
	BorderWidth  int    `json:"border_width"`
	BorderColor  string `json:"border_color"`

	BlockOrder []string `json:"block_order"`

	// PhotoSource / LogoSource: card (default), signature (dedicated upload), org (logo only, default when brand applies).
	PhotoSource string `json:"photo_source"`
	LogoSource  string `json:"logo_source"`

	// ButtonPosition places bulletproof CTA buttons under contacts (text, default) or under the side media column (media).
	ButtonPosition string `json:"button_position"`

	// ExportFormat selects an alternate HTML target ("mobile" = iOS Mail paste). Request-only, not stored.
	ExportFormat string `json:"-"`
}

// Image is an absolute image URL with its natural size (0 when unknown).
type Image struct {
	URL  string
	W, H int
}

type Assets struct {
	CardURL  string
	Photo    Image
	SigPhoto Image
	Logo     Image
	LogoDark Image
	SigLogo  Image
	Banner   Image
	QRURL    string
	VCardURL string
	// AppleURL and GoogleURL are empty when the wallet is not configured.
	AppleURL  string
	GoogleURL string
	// IconBase is the absolute origin icons are served from.
	IconBase string
}

func clamp(v, lo, hi, def int) int {
	if v == 0 {
		return def
	}
	return max(lo, min(hi, v))
}

func cut(s string, n int) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

func oneOf(v string, list []string, def string) string {
	if contains(list, v) {
		return v
	}
	return def
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func (o *Options) normalize(d carddata.Data) {
	if a, ok := legacyLayouts[o.Layout]; ok && !contains(Layouts, o.Layout) {
		o.Layout = a.layout
		if o.PhotoPos == "" {
			o.PhotoPos = a.photoPos
		}
		if o.LogoPos == "" {
			o.LogoPos = a.logoPos
		}
	}
	o.Layout = oneOf(o.Layout, Layouts, "corporate")
	o.PhotoPos = oneOf(o.PhotoPos, []string{"left", "right", "top", "none"}, "left")
	o.LogoPos = oneOf(o.LogoPos, []string{"left", "right", "top", "bottom", "none"}, map[string]string{
		"corporate": "left", "split": "left", "modern": "top", "executive": "right", "compact": "left", "centered": "top",
	}[o.Layout])
	switch o.Layout {
	case "centered":
		if o.PhotoPos == "left" || o.PhotoPos == "right" {
			o.PhotoPos = "top"
		}
		if o.LogoPos == "left" || o.LogoPos == "right" {
			o.LogoPos = "top"
		}
	case "compact":
		if o.PhotoPos == "top" {
			o.PhotoPos = "left"
		}
		if o.LogoPos == "top" {
			o.LogoPos = "left"
		}
	}
	if o.Show == nil {
		o.Show = map[string]bool{}
	}
	for _, f := range Toggles {
		if _, set := o.Show[f]; !set {
			o.Show[f] = !hiddenByDefault[f]
		}
	}
	if !carddata.ValidHexColor(o.Accent) {
		o.Accent = "#1d4ed8"
	}
	if !carddata.ValidHexColor(o.Text) {
		o.Text = "#1f2937"
	}
	if !carddata.ValidHexColor(o.DividerColor) {
		o.DividerColor = "#d6dae1"
	}
	if !carddata.ValidHexColor(o.Background) {
		o.Background = ""
	}
	o.Accent, o.Text, o.DividerColor, o.Background = strings.ToLower(o.Accent), strings.ToLower(o.Text), strings.ToLower(o.DividerColor), strings.ToLower(o.Background)
	if _, ok := Fonts[o.Font]; !ok {
		o.Font = "arial"
	}
	o.PhotoShape = oneOf(o.PhotoShape, []string{"round", "rounded", "square"}, "round")
	o.LogoTone = oneOf(o.LogoTone, []string{"auto", "light", "dark"}, "auto")
	o.Divider = oneOf(o.Divider, []string{"solid", "dashed", "dotted", "none"}, "solid")
	o.IconStyle = oneOf(o.IconStyle, []string{"outline", "filled", "none"}, "outline")
	o.Spacing = oneOf(o.Spacing, []string{"compact", "normal", "airy"}, "normal")
	o.PhotoSize = clamp(o.PhotoSize, 40, 140, 88)
	if o.Layout == "compact" {
		o.PhotoSize = min(o.PhotoSize, 64)
	}
	o.LogoWidth = clamp(o.LogoWidth, 40, 240, 120)
	o.NameSize = clamp(o.NameSize, 13, 28, 18)
	o.TextSize = clamp(o.TextSize, 10, 16, 13)
	o.IconSize = clamp(o.IconSize, 12, 22, 14)
	o.SocialSize = clamp(o.SocialSize, 16, 32, 20)

	if o.Phones == nil {
		for _, p := range carddata.Phones(d) {
			kind := map[string]string{"mobile": "mobile", "fax": "fax", "work": "office"}[p.Type]
			if kind == "" {
				kind = "direct"
			}
			o.Phones = append(o.Phones, Phone{Kind: kind, Value: p.Value})
		}
	}
	phones := o.Phones[:0:0]
	for _, p := range o.Phones {
		p.Kind = oneOf(p.Kind, PhoneKinds, "office")
		p.Label, p.Value = cut(p.Label, 24), cut(p.Value, 40)
		if p.Label == "" {
			p.Label = phoneLabel[p.Kind]
		}
		if p.Value != "" && len(phones) < 6 {
			phones = append(phones, p)
		}
	}
	o.Phones = phones
	if o.Emails == nil {
		for _, e := range carddata.Emails(d) {
			o.Emails = append(o.Emails, Entry{Value: e.Value})
		}
	}
	o.Emails = cleanEntries(o.Emails, 4, func(v string) bool { return strings.Contains(v, "@") && !strings.ContainsAny(v, " <>\"") })
	if o.Websites == nil {
		if w := carddata.Str(d, "website"); w != "" {
			o.Websites = []Entry{{Value: w}}
		}
	}
	o.Websites = cleanEntries(o.Websites, 4, func(v string) bool { return httpURL(v) != "" })
	if o.Address == "" {
		if addrs := carddata.Addresses(d); len(addrs) > 0 {
			a := addrs[0]
			street := strings.TrimSpace(strings.Join(nonEmpty(a.StreetNumber, a.Street), " "))
			city := strings.TrimSpace(strings.Join(nonEmpty(a.Zip, a.City), " "))
			o.Address = strings.Join(nonEmpty(street, city, a.Country), ", ")
		}
	}
	o.Address = cut(o.Address, 200)
	if o.Socials == nil {
		for _, c := range carddata.Channels(d) {
			o.Socials = append(o.Socials, Social{Name: c.Name, URL: carddata.ChannelURL(c)})
		}
	}
	socials := o.Socials[:0:0]
	for _, s := range o.Socials {
		s.Name, s.URL = cut(s.Name, 40), httpURL(s.URL)
		if s.URL != "" && len(socials) < 10 {
			socials = append(socials, s)
		}
	}
	o.Socials = socials

	if o.CardLabel = cut(o.CardLabel, 60); o.CardLabel == "" {
		o.CardLabel = "Ma carte de visite"
	}
	o.CTAText = cut(o.CTAText, 80)
	o.CTAURL = httpURL(o.CTAURL)
	o.BookingLabel = cut(o.BookingLabel, 40)
	if o.BookingURL = httpURL(o.BookingURL); o.BookingURL != "" && o.BookingLabel == "" {
		o.BookingLabel = "Prendre rendez-vous"
	}
	if o.Disclaimer != nil {
		v := strings.TrimSpace(*o.Disclaimer)
		if r := []rune(v); len(r) > 800 {
			v = string(r[:800])
		}
		o.Disclaimer = &v
	}
	o.Preamble = cut(o.Preamble, 800)
	o.Postamble = cut(o.Postamble, 800)
	o.DisplayName = cut(o.DisplayName, 120)
	o.JobText = cut(o.JobText, 120)
	o.CompanyText = cut(o.CompanyText, 120)
	o.DepartmentText = cut(o.DepartmentText, 120)
	o.PhotoSource = oneOf(o.PhotoSource, []string{"", "card", "signature"}, "")
	o.LogoSource = oneOf(o.LogoSource, []string{"", "card", "signature", "org"}, "")
	o.ButtonPosition = oneOf(o.ButtonPosition, []string{"", "text", "media"}, "text")
	if !carddata.ValidHexColor(o.BorderColor) {
		o.BorderColor = ""
	} else {
		o.BorderColor = strings.ToLower(o.BorderColor)
	}
	o.BorderRadius = clamp(o.BorderRadius, 0, 24, 0)
	o.Padding = clamp(o.Padding, 0, 32, 0)
	o.BorderWidth = clamp(o.BorderWidth, 0, 6, 0)
	if len(o.BlockOrder) > 0 {
		seen := map[string]bool{}
		order := o.BlockOrder[:0:0]
		for _, b := range o.BlockOrder {
			if blockOrderAllowed[b] && !seen[b] {
				seen[b] = true
				order = append(order, b)
			}
		}
		o.BlockOrder = order
	}
}

func cleanEntries(in []Entry, n int, ok func(string) bool) []Entry {
	out := in[:0:0]
	for _, e := range in {
		e.Label, e.Value = cut(e.Label, 24), cut(e.Value, 200)
		if e.Value != "" && ok(e.Value) && len(out) < n {
			out = append(out, e)
		}
	}
	return out
}

func esc(s string) string { return html.EscapeString(s) }

// emailStyleBlock is pasted with the signature fragment; it tames iOS data detectors and
// Outlook dark-mode rewriting when clients keep a <style> tag on paste.
func emailStyleBlock(cardBG, text string) string {
	return `<style type="text/css">` +
		`:root{color-scheme:light only;supported-color-schemes:light;}` +
		`a[x-apple-data-detectors],a[x-apple-data-detectors-type="telephone"],a[x-apple-data-detectors-type="url"],a[x-apple-data-detectors-type="email"]{color:inherit!important;text-decoration:none!important;font-size:inherit!important;font-family:inherit!important;font-weight:inherit!important;line-height:inherit!important;}` +
		fmt.Sprintf(`[data-ogsc] .wc-sig-t,[data-ogsc] .wc-sig-a{color:%s!important;-webkit-text-fill-color:%s!important;}`, text, text) +
		fmt.Sprintf(`[data-ogsb] .wc-sig-bg,[data-ogsb] .wc-sig-bg td{background-color:%s!important;}`, cardBG) +
		`</style>`
}

func (r renderer) textSpan(s, color string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	c := color
	if c == "" {
		c = r.text
	}
	return fmt.Sprintf(`<span class="wc-sig-t" style="color:%s;-webkit-text-fill-color:%s;">%s</span>`, c, c, esc(s))
}

func safeHref(raw string) string {
	l := strings.ToLower(strings.TrimSpace(raw))
	if strings.HasPrefix(l, "https://") || strings.HasPrefix(l, "http://") || strings.HasPrefix(l, "mailto:") || strings.HasPrefix(l, "tel:") {
		return strings.TrimSpace(raw)
	}
	return ""
}

func httpURL(s string) string {
	h := safeHref(s)
	if h == "" || !strings.HasPrefix(strings.ToLower(h), "http") || strings.ContainsAny(h, " \"<>") {
		return ""
	}
	if strings.Contains(strings.ToLower(h), ".svg") {
		return ""
	}
	return h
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

func telHref(v string) string {
	return "tel:" + strings.Map(func(c rune) rune {
		if (c >= '0' && c <= '9') || c == '+' {
			return c
		}
		return -1
	}, v)
}

// mix blends a towards b (t = 0 → a, 1 → b).
func mix(a, b string, t float64) string {
	ca, cb := parseHex(a), parseHex(b)
	m := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return fmt.Sprintf("#%02x%02x%02x", m(ca.R, cb.R), m(ca.G, cb.G), m(ca.B, cb.B))
}

func darkBg(bg string) bool { return bg != "" && logos.DarkBackground(bg) }

type renderer struct {
	o              Options
	d              carddata.Data
	a              Assets
	font           string
	gap            int
	muted          string
	text           string
	align          string // "" or "center"
	buttonsInMedia bool
	exportFormat   string
}

func (r renderer) mobile() bool { return r.exportFormat == "mobile" }

func (r renderer) on(f string) bool { return r.o.Show[f] }

func (r renderer) link(href, label, color string, bold bool) string {
	h := safeHref(href)
	if h == "" {
		return r.textSpan(label, color)
	}
	w := ""
	if bold {
		w = "font-weight:bold;"
	}
	return fmt.Sprintf(
		`<a href="%s" target="_blank" x-apple-data-detectors="false" style="color:%s;text-decoration:none;%s%s"><span class="wc-sig-a" style="color:%s;-webkit-text-fill-color:%s;text-decoration:none;%s%s">%s</span></a>`,
		esc(h), color, w, r.contactWrapCSS(), color, color, w, r.contactWrapCSS(), esc(label),
	)
}

// img always writes width and height attributes (Outlook ignores CSS sizes)
// and keeps the natural aspect ratio when it is known.
func (r renderer) img(src Image, w int, radius int, alt string) string {
	s := httpURL(src.URL)
	if s == "" || w <= 0 {
		return ""
	}
	h := w
	if src.W > 0 && src.H > 0 {
		h = int(math.Round(float64(w) * float64(src.H) / float64(src.W)))
	}
	rad := ""
	if radius > 0 {
		rad = fmt.Sprintf("border-radius:%dpx;", radius)
	}
	return fmt.Sprintf(`<img src="%s" alt="%s" width="%d" height="%d" border="0" style="display:block;border:0;outline:none;text-decoration:none;width:%dpx;height:%dpx;max-width:%dpx;%s">`,
		esc(s), esc(alt), w, h, w, h, w, rad)
}

func (r renderer) name() string {
	if n := strings.TrimSpace(r.o.DisplayName); n != "" {
		return n
	}
	n := strings.Join(nonEmpty(carddata.Str(r.d, "prefix"), carddata.Str(r.d, "firstname"), carddata.Str(r.d, "lastname")), " ")
	if n == "" {
		n = carddata.Str(r.d, "company")
	}
	return n
}

func (r renderer) photoImage() Image {
	if r.o.PhotoSource == "signature" && r.a.SigPhoto.URL != "" {
		return r.a.SigPhoto
	}
	// Same as before the per-signature options: the card photo is rendered square.
	return Image{URL: r.a.Photo.URL}
}

func (r renderer) photo() string {
	if r.o.PhotoPos == "none" {
		return ""
	}
	im := r.photoImage()
	if im.URL == "" {
		return ""
	}
	s := r.o.PhotoSize
	rad := map[string]int{"round": s / 2, "rounded": s / 6, "square": 0}[r.o.PhotoShape]
	return r.img(im, s, rad, r.name())
}

// logo picks the variant for the signature background and never adds a plate
// or tint behind it.
func (r renderer) logo() string {
	if r.o.LogoPos == "none" {
		return ""
	}
	var im Image
	if r.o.LogoSource == "signature" && r.a.SigLogo.URL != "" {
		im = r.a.SigLogo
	} else {
		switch r.o.LogoTone {
		case "light":
			im = r.a.Logo
		case "dark":
			im = r.a.LogoDark
		default:
			bg := r.o.Background
			if bg == "" {
				bg = "#ffffff"
			}
			if logos.Pick(r.a.Logo.URL, r.a.LogoDark.URL, bg) == r.a.LogoDark.URL && r.a.LogoDark.URL != "" {
				im = r.a.LogoDark
			} else {
				im = r.a.Logo
			}
		}
		if im.URL == "" {
			im = r.a.Logo
			if im.URL == "" {
				im = r.a.LogoDark
			}
		}
	}
	w := r.o.LogoWidth
	if r.o.Layout == "compact" {
		w = min(w, 96)
	}
	return r.img(im, w, 0, carddata.Str(r.d, "company"))
}

func (r renderer) job() string {
	var parts []string
	if r.on("job") {
		if j := strings.TrimSpace(r.o.JobText); j != "" {
			parts = append(parts, j)
		} else {
			parts = append(parts, carddata.Str(r.d, "job"))
		}
	}
	if r.on("department") {
		if d := strings.TrimSpace(r.o.DepartmentText); d != "" {
			parts = append(parts, d)
		} else {
			parts = append(parts, carddata.Str(r.d, "department"))
		}
	}
	return strings.Join(nonEmpty(parts...), ", ")
}

func (r renderer) company() string {
	if !r.on("company") {
		return ""
	}
	c := strings.TrimSpace(r.o.CompanyText)
	if c == "" {
		c = carddata.Str(r.d, "company")
	}
	if c != r.name() {
		return c
	}
	return ""
}

func (r renderer) alignCSS() string {
	if r.align != "" {
		return "text-align:" + r.align + ";"
	}
	return ""
}

func (r renderer) line(content, style string) string {
	if content == "" {
		return ""
	}
	return fmt.Sprintf(`<tr><td style="padding:0;%s%s">%s</td></tr>`, r.alignCSS(), style, content)
}

func (r renderer) spacer(h int) string {
	return fmt.Sprintf(`<tr><td height="%d" style="height:%dpx;font-size:0;line-height:0;mso-line-height-rule:exactly;">&nbsp;</td></tr>`, h, h)
}

func (r renderer) table(rows string) string {
	al := ""
	if r.align == "center" {
		al = ` align="center"`
	}
	return fmt.Sprintf(`<table role="presentation" cellpadding="0" cellspacing="0" border="0"%s style="border-collapse:collapse;mso-table-lspace:0pt;mso-table-rspace:0pt;">%s</table>`, al, rows)
}

// identity: name, title and company with a clear typographic hierarchy.
func (r renderer) identity() string {
	o := r.o
	var b strings.Builder
	nameSize := o.NameSize
	if o.Layout == "executive" {
		nameSize += 2
	}
	b.WriteString(r.line(r.textSpan(r.name(), r.text), fmt.Sprintf("%sfont-weight:bold;color:%s;letter-spacing:-0.01em;%s", r.sizeLine(nameSize, nameSize+6), r.text, r.nameWrapCSS())))
	job, company := r.job(), r.company()
	if o.Layout == "executive" {
		if t := strings.Join(nonEmpty(job, company), "  ·  "); t != "" {
			b.WriteString(r.line(r.textSpan(strings.ToUpper(t), r.muted), fmt.Sprintf("padding-top:4px;%sletter-spacing:0.08em;color:%s;%s", r.sizeLine(o.TextSize-2, o.TextSize+4), r.muted, r.nameWrapCSS())))
		}
		b.WriteString(fmt.Sprintf(`<tr><td style="padding:%dpx 0 0 0;%s">%s</td></tr>`, r.gap+2, r.alignCSS(),
			fmt.Sprintf(`<table role="presentation" cellpadding="0" cellspacing="0" border="0"%s><tr><td width="32" height="2" bgcolor="%s" style="width:32px;height:2px;background-color:%s;font-size:0;line-height:0;">&nbsp;</td></tr></table>`, r.alignAttr(), o.Accent, o.Accent)))
		return b.String()
	}
	if job != "" {
		b.WriteString(r.line(r.textSpan(job, r.muted), fmt.Sprintf("padding-top:2px;%scolor:%s;%s", r.sizeLine(o.TextSize, o.TextSize+6), r.muted, r.nameWrapCSS())))
	}
	if company != "" {
		b.WriteString(r.line(r.textSpan(company, o.Accent), fmt.Sprintf("%sfont-weight:bold;color:%s;%s", r.sizeLine(o.TextSize, o.TextSize+6), o.Accent, r.nameWrapCSS())))
	}
	return b.String()
}

func (r renderer) alignAttr() string {
	if r.align == "center" {
		return ` align="center"`
	}
	return ""
}

type contact struct {
	icon, label, html string
	iconSlot          int
}

func (r renderer) contacts() []contact {
	var out []contact
	slot := 0
	if r.on("phones") {
		for _, p := range r.o.Phones {
			out = append(out, contact{phoneIcon[p.Kind], p.Label, r.link(telHref(p.Value), p.Value, r.text, false), slot})
			slot++
		}
	}
	if r.on("emails") {
		for _, e := range r.o.Emails {
			out = append(out, contact{"email", e.Label, r.link("mailto:"+e.Value, e.Value, r.text, false), slot})
			slot++
		}
	}
	if r.on("websites") {
		for _, w := range r.o.Websites {
			label := w.Label
			if label == "" {
				label = displayURL(w.Value)
			}
			out = append(out, contact{"web", "", r.link(w.Value, label, r.o.Accent, false), slot})
			slot++
		}
	}
	if r.on("address") && r.o.Address != "" {
		out = append(out, contact{"address", "", r.textSpan(r.o.Address, r.text), slot})
	}
	return out
}

func (r renderer) icon(name string, size int, slot int) string {
	if r.o.IconStyle == "none" || r.a.IconBase == "" {
		return ""
	}
	src := r.a.IconBase + IconPath(r.o.IconStyle, name, r.o.Accent)
	if r.mobile() {
		src += fmt.Sprintf("&slot=%d", slot)
	}
	return fmt.Sprintf(`<img src="%s" alt="" width="%d" height="%d" border="0" style="display:inline-block;border:0;outline:none;width:%dpx;height:%dpx;vertical-align:middle;line-height:%dpx;">`, esc(src), size, size, size, size, size)
}

// contactCell renders one contact: icon (or label when icons are off) + value.
func (r renderer) contactCell(c contact) string {
	o := r.o
	ts := o.TextSize
	lh := max(ts+6, o.IconSize+4)
	var b strings.Builder
	b.WriteString(`<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="border-collapse:collapse;"><tr>`)
	if ic := r.icon(c.icon, o.IconSize, c.iconSlot); ic != "" {
		fmt.Fprintf(&b, `<td width="%d" valign="middle" style="width:%dpx;padding:0 8px 0 0;">%s</td>`, o.IconSize, o.IconSize, ic)
	}
	label := ""
	if c.label != "" && (o.IconStyle == "none" || r.on("labels")) {
		label = fmt.Sprintf(`<span class="wc-sig-t" style="color:%s;-webkit-text-fill-color:%s;">%s</span>&nbsp;&nbsp;`, r.muted, r.muted, esc(c.label))
	}
	if r.mobile() {
		fmt.Fprintf(&b, `<td valign="middle" style="font-size:%dpx;%scolor:%s;-webkit-text-fill-color:%s;%s">%s%s</td>`, ts, r.lineHeightStyle(ts), r.text, r.text, r.contactWrapCSS(), label, c.html)
	} else {
		fmt.Fprintf(&b, `<td valign="middle" style="font-size:%dpx;line-height:%dpx;color:%s;%s">%s%s</td>`, ts, lh, r.text, nowrapContact, label, c.html)
	}
	b.WriteString(`</tr></table>`)
	return b.String()
}

// contactRows: one contact per line, optionally in `cols` columns.
func (r renderer) contactRows(cols int) string {
	cs := r.contacts()
	if len(cs) == 0 {
		return ""
	}
	var b strings.Builder
	for i := 0; i < len(cs); i += cols {
		b.WriteString(`<tr>`)
		for j := 0; j < cols; j++ {
			pad := "padding:0 0 4px 0;"
			if j < cols-1 {
				pad = "padding:0 24px 4px 0;"
			}
			cell := "&nbsp;"
			if i+j < len(cs) {
				cell = r.contactCell(cs[i+j])
			}
			fmt.Fprintf(&b, `<td valign="top" style="%s">%s</td>`, pad, cell)
		}
		b.WriteString(`</tr>`)
	}
	return fmt.Sprintf(`<table role="presentation" cellpadding="0" cellspacing="0" border="0"%s style="border-collapse:collapse;">%s</table>`, r.alignAttr(), b.String())
}

// contactInline: contacts side by side, wrapped every `per` items.
func (r renderer) contactInline(per int) string {
	cs := r.contacts()
	if len(cs) == 0 {
		return ""
	}
	var b strings.Builder
	for i := 0; i < len(cs); i += per {
		b.WriteString(`<table role="presentation" cellpadding="0" cellspacing="0" border="0"` + r.alignAttr() + ` style="border-collapse:collapse;"><tr>`)
		for j := i; j < min(i+per, len(cs)); j++ {
			sep := ""
			if j > i {
				sep = fmt.Sprintf(`<td style="padding:0 10px;%scolor:%s;-webkit-text-fill-color:%s;">|</td>`, r.sizeLine(r.o.TextSize, r.o.TextSize+6), r.o.DividerColor, r.o.DividerColor)
			}
			fmt.Fprintf(&b, `%s<td valign="middle" style="padding:0 0 4px 0;">%s</td>`, sep, r.contactCell(cs[j]))
		}
		b.WriteString(`</tr></table>`)
	}
	return b.String()
}

func (r renderer) socials() string {
	if !r.on("socials") || len(r.o.Socials) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<table role="presentation" cellpadding="0" cellspacing="0" border="0"%s style="border-collapse:collapse;"><tr>`, r.alignAttr())
	for i, s := range r.o.Socials {
		if r.o.IconStyle == "none" || r.a.IconBase == "" {
			sep := ""
			if i > 0 {
				sep = fmt.Sprintf(`<td style="padding:0 8px;color:%s;-webkit-text-fill-color:%s;font-size:%dpx;">·</td>`, r.o.DividerColor, r.o.DividerColor, r.o.TextSize)
			}
			fmt.Fprintf(&b, `%s<td style="font-size:%dpx;line-height:%dpx;color:%s;">%s</td>`, sep, r.o.TextSize-1, r.o.TextSize+6, r.o.Accent, r.link(s.URL, s.Name, r.o.Accent, true))
			continue
		}
		z := r.o.SocialSize
		src := r.a.IconBase + IconPath(r.o.IconStyle, SocialIcon(s.Name), r.o.Accent)
		fmt.Fprintf(&b, `<td style="padding:0 8px 0 0;"><a href="%s" target="_blank" title="%s" style="text-decoration:none;"><img src="%s" alt="%s" width="%d" height="%d" border="0" style="display:block;border:0;width:%dpx;height:%dpx;"></a></td>`,
			esc(s.URL), esc(s.Name), esc(src), esc(s.Name), z, z, z, z)
	}
	b.WriteString(`</tr></table>`)
	return b.String()
}

func (r renderer) buttonColors(primary bool) (bg, fg, border string) {
	bg, fg, border = r.o.Accent, "#ffffff", r.o.Accent
	if !darkBg(bg) {
		fg = "#111827"
	}
	if !primary {
		bg, fg = "", r.o.Accent
	}
	return bg, fg, border
}

func (r renderer) buttonLabelInner(label, fg string) string {
	return fmt.Sprintf(
		`<span class="wc-sig-a" style="color:%s;-webkit-text-fill-color:%s;text-decoration:none;%sfont-weight:bold;font-family:%s;%s">%s</span>`,
		fg, fg, r.sizeLine(r.o.TextSize-1, 16), r.font, r.contactWrapCSS(), esc(label),
	)
}

// button is a "bulletproof" table button: the colour lives on the cell, so it
// shows in Outlook and when images are blocked.
func (r renderer) button(label, href string, primary bool) string {
	h := httpURL(href)
	if h == "" || label == "" {
		return ""
	}
	bg, fg, border := r.buttonColors(primary)
	bgAttr, bgCSS := "", ""
	if bg != "" {
		bgAttr, bgCSS = fmt.Sprintf(` bgcolor="%s"`, bg), "background-color:"+bg+";"
	}
	// Keep the default card CTA markup unchanged; only the booking button uses a nested icon/label table.
	return fmt.Sprintf(`<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="border-collapse:separate;"><tr><td align="center"%s style="%sborder:1px solid %s;border-radius:4px;padding:6px 14px;mso-padding-alt:6px 14px;%s"><a href="%s" target="_blank" x-apple-data-detectors="false" style="color:%s;text-decoration:none;font-size:%dpx;line-height:16px;font-weight:bold;font-family:%s;display:inline-block;%s"><span class="wc-sig-a" style="color:%s;-webkit-text-fill-color:%s;text-decoration:none;font-size:%dpx;line-height:16px;font-weight:bold;font-family:%s;%s">%s</span></a></td></tr></table>`,
		bgAttr, bgCSS, border, r.contactWrapCSS(), esc(h), fg, r.o.TextSize-1, r.font, r.contactWrapCSS(), fg, fg, r.o.TextSize-1, r.font, r.contactWrapCSS(), esc(label))
}

// bookingButton adds a calendar icon beside the label (two table cells) for narrow media columns.
func (r renderer) bookingButton(label, href string, primary bool) string {
	h := httpURL(href)
	if h == "" || label == "" {
		return ""
	}
	label, showIcon := prepareBookingLabel(label)
	if r.mobile() && r.a.IconBase != "" {
		showIcon = true
	}
	if label == "" {
		return ""
	}
	bg, fg, border := r.buttonColors(primary)
	bgAttr, bgCSS := "", ""
	if bg != "" {
		bgAttr, bgCSS = fmt.Sprintf(` bgcolor="%s"`, bg), "background-color:"+bg+";"
	}
	labelCell := fmt.Sprintf(
		`<td valign="middle" style="%s%sfont-weight:bold;font-family:%s;mso-line-height-rule:exactly;">%s</td>`,
		r.contactWrapCSS(), r.sizeLine(r.o.TextSize-1, 16), r.font, r.buttonLabelInner(label, fg),
	)
	var inner string
	if showIcon {
		iconHex := fg
		if primary && bg != "" {
			iconHex = "#ffffff"
		}
		iconStyle := r.o.IconStyle
		if iconStyle == "none" || iconStyle == "outline" {
			iconStyle = "filled"
		}
		iconSrc := r.a.IconBase + IconPath(iconStyle, "calendar", iconHex)
		iconCell := fmt.Sprintf(
			`<td valign="middle" style="padding:0 6px 0 0;line-height:0;font-size:0;mso-line-height-rule:exactly;"><img src="%s" alt="" width="16" height="16" border="0" style="display:block;width:16px;height:16px;border:0;"></td>`,
			esc(iconSrc),
		)
		inner = `<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="border-collapse:collapse;mso-table-lspace:0pt;mso-table-rspace:0pt;"><tr>` + iconCell + labelCell + `</tr></table>`
	} else {
		inner = `<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="border-collapse:collapse;"><tr>` + labelCell + `</tr></table>`
	}
	return fmt.Sprintf(
		`<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="border-collapse:separate;"><tr><td align="center"%s style="%sborder:1px solid %s;border-radius:4px;padding:6px 12px;mso-padding-alt:6px 12px;%s%s"><a href="%s" target="_blank" x-apple-data-detectors="false" style="color:%s;text-decoration:none;font-weight:bold;font-family:%s;display:block;">%s</a></td></tr></table>`,
		bgAttr, bgCSS, border, r.bookingMinWidth(), r.contactWrapCSS(), esc(h), fg, r.font, inner,
	)
}

func (r renderer) actionButtonCells() []string {
	var cells []string
	if r.on("card") {
		if b := r.button(r.o.CardLabel, r.a.CardURL, true); b != "" {
			cells = append(cells, b)
		}
	}
	if b := r.bookingButton(r.o.BookingLabel, r.o.BookingURL, len(cells) == 0); b != "" {
		cells = append(cells, b)
	}
	return cells
}

func (r renderer) actionLinks() []string {
	var links []string
	if r.on("vcard") && httpURL(r.a.VCardURL) != "" {
		links = append(links, r.link(r.a.VCardURL, "vCard", r.o.Accent, true))
	}
	if r.on("wallet") {
		if httpURL(r.a.AppleURL) != "" {
			links = append(links, r.link(r.a.AppleURL, "Apple Wallet", r.o.Accent, true))
		}
		if httpURL(r.a.GoogleURL) != "" {
			links = append(links, r.link(r.a.GoogleURL, "Google Wallet", r.o.Accent, true))
		}
	}
	return links
}

// actionButtonsStack lays CTA buttons vertically for a narrow media column.
func (r renderer) actionButtonsStack() string {
	cells := r.actionButtonCells()
	if len(cells) == 0 {
		return ""
	}
	var rows []string
	pad := r.gap
	if pad < 6 {
		pad = 6
	}
	for i, c := range cells {
		bottom := pad
		if i == len(cells)-1 {
			bottom = 0
		}
		rows = append(rows, fmt.Sprintf(`<tr><td align="left" style="padding:0 0 %dpx 0;">%s</td></tr>`, bottom, c))
	}
	return `<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="border-collapse:collapse;">` + strings.Join(rows, "") + `</table>`
}

func (r renderer) actionLinksRow() string {
	links := r.actionLinks()
	if len(links) == 0 {
		return ""
	}
	return fmt.Sprintf(`<table role="presentation" cellpadding="0" cellspacing="0" border="0"%s style="border-collapse:collapse;"><tr><td valign="middle" style="font-size:%dpx;line-height:16px;color:%s;">%s</td></tr></table>`,
		r.alignAttr(), r.o.TextSize-2, r.text, strings.Join(links, fmt.Sprintf(` <span class="wc-sig-t" style="color:%s;-webkit-text-fill-color:%s;">&nbsp;|&nbsp;</span> `, r.o.DividerColor, r.o.DividerColor)))
}

func (r renderer) contentActions() string {
	if r.buttonsInMedia {
		return r.actionLinksRow()
	}
	return r.actions()
}

func (r renderer) actions() string {
	cells := r.actionButtonCells()
	links := r.actionLinks()
	if len(cells) == 0 && len(links) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<table role="presentation" cellpadding="0" cellspacing="0" border="0"%s style="border-collapse:collapse;"><tr>`, r.alignAttr())
	for _, c := range cells {
		fmt.Fprintf(&b, `<td valign="middle" style="padding:0 8px 0 0;">%s</td>`, c)
	}
	if len(links) > 0 {
		fmt.Fprintf(&b, `<td valign="middle" style="font-size:%dpx;line-height:16px;color:%s;">%s</td>`, r.o.TextSize-2, r.text, strings.Join(links, fmt.Sprintf(` <span class="wc-sig-t" style="color:%s;-webkit-text-fill-color:%s;">&nbsp;|&nbsp;</span> `, r.o.DividerColor, r.o.DividerColor)))
	}
	b.WriteString(`</tr></table>`)
	return b.String()
}

// cta: an image banner (when enabled) or a text line, linked to the CTA URL.
func (r renderer) cta() string {
	if r.o.Banner {
		href := r.o.CTAURL
		if href == "" {
			href = r.a.CardURL
		}
		if img := r.img(r.a.Banner, 480, 4, r.o.CTAText); img != "" {
			if h := httpURL(href); h != "" {
				img = `<a href="` + esc(h) + `" target="_blank" style="text-decoration:none;">` + img + `</a>`
			}
			return img
		}
	}
	if r.o.CTAText == "" {
		return ""
	}
	label := r.textSpan(r.o.CTAText, r.o.Accent) + `<span class="wc-sig-t" style="color:` + r.o.Accent + `;-webkit-text-fill-color:` + r.o.Accent + `;">&nbsp;&rarr;</span>`
	if r.o.CTAURL != "" {
		label = fmt.Sprintf(`<a href="%s" target="_blank" x-apple-data-detectors="false" style="color:%s;text-decoration:none;font-weight:bold;"><span class="wc-sig-a" style="color:%s;-webkit-text-fill-color:%s;text-decoration:none;font-weight:bold;">%s</span></a>`, esc(r.o.CTAURL), r.o.Accent, r.o.Accent, r.o.Accent, label)
	}
	return fmt.Sprintf(`<p style="margin:0;font-size:%dpx;line-height:%dpx;color:%s;%s">%s</p>`, r.o.TextSize, r.o.TextSize+6, r.o.Accent, r.alignCSS(), label)
}

func (r renderer) qr() string {
	if !r.on("qr") || httpURL(r.a.QRURL) == "" {
		return ""
	}
	return r.img(Image{URL: r.a.QRURL}, 76, 0, "QR code")
}

func (r renderer) borderCSS(side string) string {
	if r.o.Divider == "none" {
		return ""
	}
	return fmt.Sprintf("border-%s:1px %s %s;", side, r.o.Divider, r.o.DividerColor)
}

// mainColWidths reserves explicit pixel widths for the photo/logo, contact and QR columns.
func (r renderer) mainColWidths(hasLeft, hasRight bool) (left, mid, right int) {
	inner := emailTableWidth - 24
	mid = inner
	if hasLeft {
		left = max(r.o.PhotoSize, r.o.LogoWidth) + 16
		if left < 72 {
			left = 72
		}
		mid -= left
	}
	if hasRight {
		right = 92
		mid -= right
	}
	if mid < 300 {
		mid = 300
	}
	return left, mid, right
}

// rule is a horizontal divider; `width` 0 spans the column.
func (r renderer) rule(width int) string {
	if r.o.Divider == "none" {
		return r.spacer(r.gap)
	}
	w, wCSS := `width="100%"`, ""
	if width > 0 {
		w, wCSS = fmt.Sprintf(`width="%d"`, width), fmt.Sprintf("width:%dpx;", width)
	}
	return fmt.Sprintf(`<tr><td style="padding:%dpx 0;%s"><table role="presentation" %s cellpadding="0" cellspacing="0" border="0"%s style="border-collapse:collapse;%s"><tr><td style="%sfont-size:0;line-height:0;height:1px;">&nbsp;</td></tr></table></td></tr>`,
		r.gap+2, r.alignCSS(), w, r.alignAttr(), wCSS, r.borderCSS("top"))
}

type part struct {
	html string
	row  bool // already a <tr>…</tr> sequence
	rule bool
}

func rows(h string) part            { return part{html: h, row: true} }
func cell(h string) part            { return part{html: h} }
func (r renderer) ruleP(w int) part { return part{html: r.rule(w), row: true, rule: true} }

// block stacks parts in one column with the layout's vertical rhythm.
func (r renderer) block(parts ...part) string {
	var out []string
	prevRule := true
	for _, p := range parts {
		if p.html == "" {
			continue
		}
		if !p.row && !prevRule && len(out) > 0 {
			out = append(out, r.spacer(r.gap))
		}
		if p.row {
			out = append(out, p.html)
		} else {
			out = append(out, fmt.Sprintf(`<tr><td style="padding:0;%s">%s</td></tr>`, r.alignCSS(), p.html))
		}
		prevRule = p.rule
	}
	if len(out) == 0 {
		return ""
	}
	return r.table(strings.Join(out, ""))
}

func (r renderer) defaultBlockOrder() []string {
	if len(r.o.BlockOrder) > 0 {
		return r.o.BlockOrder
	}
	return []string{"identity", "contacts", "socials", "actions"}
}

func (r renderer) blockByOrder(m map[string]part) string {
	var seq []part
	for _, k := range r.defaultBlockOrder() {
		if p, ok := m[k]; ok && p.html != "" {
			seq = append(seq, p)
		}
	}
	if len(seq) == 0 {
		return ""
	}
	return r.block(seq...)
}

// content is the text column of each layout.
func (r renderer) content() string {
	switch r.o.Layout {
	case "split":
		left := r.block(rows(r.identity()), cell(r.socials()))
		right := r.block(cell(r.contactRows(1)), cell(r.contentActions()))
		if right == "" {
			return left
		}
		return fmt.Sprintf(`<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="border-collapse:collapse;"><tr><td valign="top" style="padding:0 %dpx 0 0;">%s</td><td valign="top" style="padding:0 0 0 %dpx;%s">%s</td></tr></table>`,
			r.gap*3, left, r.gap*3, r.borderCSS("left"), right)
	case "modern":
		m := map[string]part{"contacts": cell(r.contactRows(1)), "socials": cell(r.socials()), "actions": cell(r.contentActions())}
		return r.block(append([]part{rows(r.identity()), r.ruleP(0)}, r.partsByOrder(m, true)...)...)
	case "executive":
		return r.blockByOrder(map[string]part{"identity": rows(r.identity()), "contacts": cell(r.contactRows(1)), "socials": cell(r.socials()), "actions": cell(r.contentActions())})
	case "compact":
		meta := strings.Join(nonEmpty(r.job(), r.company()), ", ")
		head := fmt.Sprintf(`<span class="wc-sig-t" style="font-size:%dpx;font-weight:bold;color:%s;-webkit-text-fill-color:%s;">%s</span>`, r.o.NameSize-2, r.text, r.text, esc(r.name()))
		if meta != "" {
			head += fmt.Sprintf(`<span class="wc-sig-t" style="color:%s;-webkit-text-fill-color:%s;">&nbsp;&nbsp;|&nbsp;&nbsp;</span>`, r.o.DividerColor, r.o.DividerColor)
			head += r.textSpan(meta, r.muted)
		}
		return r.block(rows(r.line(head, fmt.Sprintf("font-size:%dpx;line-height:%dpx;", r.o.TextSize, r.o.NameSize+4))), cell(r.contactInline(3)), cell(r.socials()), cell(r.contentActions()))
	case "centered":
		return r.block(rows(r.identity()), r.ruleP(48), cell(r.contactInline(2)), cell(r.socials()), cell(r.contentActions()))
	}
	return r.blockByOrder(map[string]part{"identity": rows(r.identity()), "contacts": cell(r.contactRows(1)), "socials": cell(r.socials()), "actions": cell(r.contentActions())})
}

func (r renderer) partsByOrder(m map[string]part, skipIdentity bool) []part {
	var seq []part
	for _, k := range r.defaultBlockOrder() {
		if skipIdentity && k == "identity" {
			continue
		}
		if p, ok := m[k]; ok && p.html != "" {
			seq = append(seq, p)
		}
	}
	return seq
}

func stackImgs(gap int, imgs ...string) string {
	var cells []string
	for _, i := range imgs {
		if i != "" {
			if len(cells) > 0 {
				cells = append(cells, fmt.Sprintf(`<tr><td height="%d" style="height:%dpx;font-size:0;line-height:0;">&nbsp;</td></tr>`, gap, gap))
			}
			cells = append(cells, `<tr><td>`+i+`</td></tr>`)
		}
	}
	if len(cells) == 0 {
		return ""
	}
	return `<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="border-collapse:collapse;">` + strings.Join(cells, "") + `</table>`
}

func rowImgs(align string, imgs ...string) string {
	var cells []string
	for _, i := range imgs {
		if i != "" {
			cells = append(cells, `<td valign="middle" style="padding:0 16px 0 0;">`+i+`</td>`)
		}
	}
	if len(cells) == 0 {
		return ""
	}
	if align == "center" {
		for k := range cells {
			cells[k] = strings.Replace(cells[k], "padding:0 16px 0 0;", "padding:0 8px;", 1)
		}
		return `<table role="presentation" cellpadding="0" cellspacing="0" border="0" align="center" style="border-collapse:collapse;"><tr>` + strings.Join(cells, "") + `</tr></table>`
	}
	return `<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="border-collapse:collapse;"><tr>` + strings.Join(cells, "") + `</tr></table>`
}

// Render returns the signature HTML fragment.
func Render(d carddata.Data, a Assets, o Options) string {
	o.normalize(d)
	if o.ExportFormat == "mobile" {
		prepareMobileOptions(&o)
	}
	r := renderer{o: o, d: d, a: a, font: Fonts[o.Font], gap: map[string]int{"compact": 4, "normal": 8, "airy": 12}[o.Spacing], text: o.Text, exportFormat: o.ExportFormat}
	if o.Layout == "centered" {
		r.align = "center"
	}
	bgDark := darkBg(o.Background)
	if bgDark && darkBg(o.Text) {
		r.text = "#f8fafc"
	}
	if bgDark && darkBg(o.Accent) {
		// A dark accent would be unreadable as text on a dark background.
		r.o.Accent = mix(o.Accent, "#ffffff", 0.45)
	}
	if bgDark {
		r.muted = mix(r.text, o.Background, 0.35)
	} else {
		r.muted = mix(r.text, "#ffffff", 0.38)
	}
	pad := r.gap * 2
	if o.Padding > 0 {
		pad = o.Padding
	}

	photo, logo := r.photo(), r.logo()
	var left, right, top, bottom []string
	place := func(img, pos string) {
		if img == "" {
			return
		}
		switch pos {
		case "left":
			left = append(left, img)
		case "right":
			right = append(right, img)
		case "top":
			top = append(top, img)
		case "bottom":
			bottom = append(bottom, img)
		}
	}
	pp, lp := o.PhotoPos, o.LogoPos
	if o.SwapPhotoLogo && pp != "none" && lp != "none" {
		if pp == lp {
			place(logo, lp)
			place(photo, pp)
		} else {
			place(photo, lp)
			place(logo, pp)
		}
	} else {
		place(photo, pp)
		place(logo, lp)
	}
	if qr := r.qr(); qr != "" && !r.mobile() {
		if o.Layout == "centered" {
			bottom = append(bottom, qr)
		} else {
			right = append(right, qr)
		}
	}
	if r.mobile() {
		for _, blk := range left {
			top = append(top, blk)
		}
		for _, blk := range right {
			top = append(top, blk)
		}
		left, right = nil, nil
		r.buttonsInMedia = false
	}
	if o.ButtonPosition == "media" && (len(left) > 0 || len(right) > 0) {
		if blk := r.actionButtonsStack(); blk != "" {
			if len(left) > 0 {
				left = append(left, blk)
			} else {
				right = append(right, blk)
			}
			r.buttonsInMedia = true
		}
	}

	cardBG := o.Background
	hadCustomBG := cardBG != ""
	if cardBG == "" {
		cardBG = emailDefaultCardBG
	}
	radius := 0
	if hadCustomBG {
		radius = 8
	}
	msoWrap := false
	if o.BorderRadius > 0 {
		radius = o.BorderRadius
		if !r.mobile() {
			msoWrap = true
		}
	}
	tw := emailTableWidth
	innerTW := emailTableWidth - 24
	tableWidthCSS := fmt.Sprintf("width:%dpx;", tw)
	outerWidthAttr := fmt.Sprintf(`width="%d"`, tw)
	if r.mobile() {
		tw = mobileMaxWidth
		innerTW = mobileMaxWidth - 24
		tableWidthCSS = fmt.Sprintf("width:100%%;max-width:%dpx;", mobileMaxWidth)
		outerWidthAttr = `width="100%"`
		msoWrap = false
	}
	var b strings.Builder
	borderShellCSS := ""
	if !r.mobile() {
		b.WriteString(emailStyleBlock(cardBG, r.text))
	}
	if msoWrap {
		b.WriteString(fmt.Sprintf(`<!--[if mso]><table role="presentation" cellpadding="0" cellspacing="0" border="0" width="%d"><tr><td style="background:%s;"><![endif]-->`, tw, cardBG))
	}
	bgAttr := fmt.Sprintf(` bgcolor="%s"`, cardBG)
	bgCSS := "background-color:" + cardBG + ";"
	tableCollapse := "border-collapse:collapse;mso-table-lspace:0pt;mso-table-rspace:0pt;"
	if radius > 0 && !r.mobile() {
		bgCSS += fmt.Sprintf("border-radius:%dpx;overflow:hidden;", radius)
		tableCollapse = "border-collapse:separate;border-spacing:0;mso-table-lspace:0pt;mso-table-rspace:0pt;"
	}
	if o.BorderWidth > 0 && o.BorderColor != "" {
		if r.mobile() {
			borderShellCSS = fmt.Sprintf("border:%dpx solid %s;", o.BorderWidth, o.BorderColor)
		} else {
			bgCSS += fmt.Sprintf("border:%dpx solid %s;", o.BorderWidth, o.BorderColor)
		}
	}
	lineH := r.o.TextSize + 6
	lineHAttr := fmt.Sprintf("line-height:%dpx;", lineH)
	if r.mobile() {
		lineHAttr = "line-height:1.45;"
	}
	fmt.Fprintf(&b, `<table role="presentation" class="wc-sig-bg" cellpadding="0" cellspacing="0" border="0" %s%s style="%s%sfont-family:%s;font-size:%dpx;%scolor:%s;%s">`,
		outerWidthAttr, bgAttr, tableCollapse, tableWidthCSS, r.font, o.TextSize, lineHAttr, r.text, bgCSS)
	outerPad := fmt.Sprintf("padding:%dpx %dpx;", pad+4, pad+8)
	if radius > 0 {
		fmt.Fprintf(&b, `<tr><td style="%scolor:%s;">`, outerPad, r.text)
	} else {
		fmt.Fprintf(&b, `<tr><td bgcolor="%s" style="%sbackground-color:%s;color:%s;">`, cardBG, outerPad, cardBG, r.text)
	}

	var rows []string
	if o.Layout == "centered" {
		// Centred designs stack the logo above the photo instead of side by side.
		for k := len(top) - 1; k >= 0; k-- {
			rows = append(rows, fmt.Sprintf(`<tr><td style="padding:0 0 %dpx 0;%s">%s</td></tr>`, pad, r.alignCSS(), rowImgs(r.align, top[k])))
		}
	} else if s := rowImgs(r.align, top...); s != "" {
		rows = append(rows, fmt.Sprintf(`<tr><td style="padding:0 0 %dpx 0;%s">%s</td></tr>`, pad, r.alignCSS(), s))
	}
	var main strings.Builder
	hasLeft, hasRight := len(left) > 0, len(right) > 0
	leftW, midW, rightW := r.mainColWidths(hasLeft, hasRight)
	if r.mobile() {
		main.WriteString(`<table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="border-collapse:collapse;` + strings.TrimSuffix(tableWidthCSS, ";") + `;"><tr>`)
	} else {
		main.WriteString(`<table role="presentation" cellpadding="0" cellspacing="0" border="0" width="` + fmt.Sprint(emailTableWidth-24) + `" style="border-collapse:collapse;width:` + fmt.Sprint(emailTableWidth-24) + `px;"><tr>`)
	}
	ruleOnContent := o.Layout == "corporate" || o.Layout == "executive" || o.Layout == "compact"
	if s := stackImgs(pad, left...); s != "" {
		border := ""
		if ruleOnContent {
			border = r.borderCSS("right")
		}
		fmt.Fprintf(&main, `<td valign="top" width="%d" style="width:%dpx;padding:0 %dpx 0 0;%s">%s</td>`, leftW, leftW, pad+2, border, s)
		fmt.Fprintf(&main, `<td valign="top" width="%d" style="width:%dpx;padding:0 0 0 %dpx;%s">%s</td>`, midW, midW, map[bool]int{true: pad + 2, false: 0}[border != ""], r.alignCSS(), r.content())
	} else {
		w := midW
		if !hasRight {
			w = innerTW
		}
		fmt.Fprintf(&main, `<td valign="top" width="%d" style="width:%dpx;padding:0;%s">%s</td>`, w, w, r.alignCSS(), r.content())
	}
	if s := stackImgs(pad, right...); s != "" {
		border := ""
		if ruleOnContent && len(left) == 0 {
			border = r.borderCSS("left")
		}
		fmt.Fprintf(&main, `<td valign="top" width="%d" style="width:%dpx;padding:0 0 0 %dpx;%s"><table role="presentation" cellpadding="0" cellspacing="0" border="0" style="border-collapse:collapse;"><tr><td style="padding:0 0 0 %dpx;">%s</td></tr></table></td>`,
			rightW, rightW, pad+2, border, map[bool]int{true: pad + 2, false: 0}[border != ""], s)
	}
	main.WriteString(`</tr></table>`)
	rows = append(rows, `<tr><td style="padding:0;">`+main.String()+`</td></tr>`)
	if s := rowImgs(r.align, bottom...); s != "" {
		rows = append(rows, fmt.Sprintf(`<tr><td style="padding:%dpx 0 0 0;%s">%s</td></tr>`, pad, r.alignCSS(), s))
	}
	if c := r.cta(); c != "" {
		rows = append(rows, fmt.Sprintf(`<tr><td style="padding:%dpx 0 0 0;%s">%s</td></tr>`, pad, r.alignCSS(), c))
	}
	legalMuted := mix(r.muted, map[bool]string{true: o.Background, false: "#ffffff"}[bgDark], 0.15)
	if o.Disclaimer != nil && *o.Disclaimer != "" {
		rows = append(rows, r.cardLegalRow(cardBG, *o.Disclaimer, legalMuted, pad, false))
	}
	if strings.TrimSpace(o.Postamble) != "" {
		rows = append(rows, r.cardLegalRow(cardBG, o.Postamble, legalMuted, pad, true))
	}
	var innerRows []string
	if s := strings.TrimSpace(o.Preamble); s != "" {
		innerRows = append(innerRows, r.cardPreambleRow(cardBG, s))
	}
	innerRows = append(innerRows, rows...)
	innerHTML := strings.Join(innerRows, "")
	if radius > 0 || r.mobile() {
		innerRows = finishCardRows(innerRows, cardBG, r.text, radius)
		innerHTML = strings.Join(innerRows, "")
	}
	if r.mobile() {
		fmt.Fprintf(&b, `<table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%%" style="border-collapse:collapse;width:100%%;">%s</table>`, innerHTML)
	} else {
		fmt.Fprintf(&b, `<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="border-collapse:collapse;">%s</table>`, innerHTML)
	}
	b.WriteString(`</td></tr></table>`)
	frag := b.String()
	if msoWrap {
		frag += `<!--[if mso]></td></tr></table><![endif]-->`
	}
	if r.mobile() {
		return r.wrapMobileExport(frag, cardBG, radius, borderShellCSS)
	}
	return frag
}

func plainTextToHTML(s string) string {
	return strings.ReplaceAll(esc(strings.TrimSpace(s)), "\n", "<br>")
}

// cardPreambleRow places the sign-off inside the signature card (explicit colours for iOS dark mode).
func (r renderer) cardPreambleRow(cardBG, text string) string {
	body := plainTextToHTML(text)
	if body == "" {
		return ""
	}
	return fmt.Sprintf(
		`<tr><td bgcolor="%s" style="background-color:%s;padding:0 0 12px 0;font-size:%dpx;%scolor:%s;-webkit-text-fill-color:%s;%s"><span class="wc-sig-t" style="color:%s;-webkit-text-fill-color:%s;">%s</span></td></tr>`,
		cardBG, cardBG, r.o.TextSize, r.lineHeightStyle(r.o.TextSize), r.text, r.text, r.alignCSS(), r.text, r.text, body,
	)
}

func (r renderer) cardLegalRow(cardBG, text, color string, pad int, afterDisclaimer bool) string {
	body := plainTextToHTML(text)
	if body == "" {
		return ""
	}
	top := pad
	if afterDisclaimer {
		top = pad / 2
		if top < 4 {
			top = 4
		}
	}
	size := 10
	if r.mobile() {
		size = 11
	}
	return fmt.Sprintf(
		`<tr><td bgcolor="%s" style="background-color:%s;padding:%dpx 0 0 0;font-size:%dpx;%scolor:%s;-webkit-text-fill-color:%s;%s"><span class="wc-sig-t" style="color:%s;-webkit-text-fill-color:%s;">%s</span></td></tr>`,
		cardBG, cardBG, top, size, r.lineHeightStyle(size), color, color, r.alignCSS(), color, color, body,
	)
}

// Document wraps the fragment in a standalone HTML page (preview and .html
// download). dark previews the signature in a dark-mode mail client.
func Document(fragment string, dark bool) string {
	bg := "#ffffff"
	if dark {
		bg = "#1f1f1f"
	}
	return `<!DOCTYPE html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="color-scheme" content="light only"><meta name="supported-color-schemes" content="light only"><title>Signature</title></head><body style="margin:0;padding:20px;background-color:` + bg + `;color-scheme:light only;">` + fragment + `</body></html>`
}

// CopyPage is a minimal selectable HTML shell for the public signature URL (e.g. iOS
// Mail copy). It embeds the same fragment as the in-app copy API, with no instructions
// or decorative chrome around the signature block.
func CopyPage(fragment string) string {
	return `<!DOCTYPE html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="color-scheme" content="light only"><meta name="supported-color-schemes" content="light only"></head><body style="margin:0;padding:0;color-scheme:light only;-webkit-user-select:text;user-select:text;">` + fragment + `</body></html>`
}
