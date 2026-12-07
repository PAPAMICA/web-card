package signature

import "fmt"

// mobileMaxWidth is the fluid width cap for iOS Mail paste (Settings → Mail → Signature).
const mobileMaxWidth = 380

func prepareMobileOptions(o *Options) {
	if o.Show == nil {
		o.Show = map[string]bool{}
	}
	o.Show["qr"] = false
	if o.PhotoPos == "left" || o.PhotoPos == "right" {
		o.PhotoPos = "top"
	}
	if o.LogoPos == "left" || o.LogoPos == "right" {
		o.LogoPos = "top"
	}
	if o.ButtonPosition == "media" {
		o.ButtonPosition = "text"
	}
	if o.TextSize > 13 {
		o.TextSize = 13
	}
	if o.NameSize > 17 {
		o.NameSize = 17
	}
	if o.IconSize > 16 {
		o.IconSize = 16
	}
}

func emailMobileExtraStyles() string {
	return `<style type="text/css">` +
		`body,table,td,div,p,span,a{-webkit-text-size-adjust:100%!important;text-size-adjust:100%!important;}` +
		`.wc-sig-ios{box-sizing:border-box;}` +
		`</style>`
}

func (r renderer) wrapMobileExport(frag, cardBG string, radius int, borderCSS string) string {
	radiusCSS := ""
	if radius > 0 {
		radiusCSS = fmt.Sprintf("border-radius:%dpx;overflow:hidden;", radius)
	}
	shell := fmt.Sprintf(
		`<div class="wc-sig-ios" style="max-width:%dpx;width:100%%;background-color:%s;%s%s-webkit-text-size-adjust:100%%;padding:0;">%s</div>`,
		mobileMaxWidth, cardBG, radiusCSS, borderCSS, frag,
	)
	return emailStyleBlock(cardBG, r.text) + emailMobileExtraStyles() + shell
}

func (r renderer) lineHeightStyle(pxSize int) string {
	if r.mobile() {
		return "line-height:1.45;"
	}
	lh := pxSize + 6
	if pxSize <= 11 {
		lh = 14
	}
	return fmt.Sprintf("line-height:%dpx;", lh)
}
