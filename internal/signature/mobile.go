package signature

import (
	"fmt"
	"regexp"
	"strings"
)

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
		`body,table,td,div,p,span,a,img{-webkit-text-size-adjust:100%!important;text-size-adjust:100%!important;}` +
		`.wc-sig-ios{box-sizing:border-box;}` +
		`</style>`
}

var styleAttrRe = regexp.MustCompile(`style="[^"]*"`)

// injectTextSizeAdjust adds inline text-size-adjust on every style="..." so the
// property survives iOS Mail signature paste, which often strips <style> blocks.
func injectTextSizeAdjust(html string) string {
	return styleAttrRe.ReplaceAllStringFunc(html, func(attr string) string {
		if strings.Contains(attr, "text-size-adjust") {
			return attr
		}
		return strings.TrimSuffix(attr, `"`) + `-webkit-text-size-adjust:100%;text-size-adjust:100%;"`
	})
}

func (r renderer) wrapMobileExport(frag, cardBG string, radius int, borderCSS string) string {
	radiusCSS := ""
	if radius > 0 {
		radiusCSS = fmt.Sprintf("border-radius:%dpx;overflow:hidden;", radius)
	}
	shell := fmt.Sprintf(
		`<div class="wc-sig-ios" style="max-width:%dpx;width:100%%;background-color:%s;%s%s-webkit-text-size-adjust:100%%;text-size-adjust:100%%;padding:0;">%s</div>`,
		mobileMaxWidth, cardBG, radiusCSS, borderCSS, frag,
	)
	return injectTextSizeAdjust(emailStyleBlock(cardBG, r.text) + emailMobileExtraStyles() + shell)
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

// sizeLine returns font-size + line-height. Desktop keeps the historical px
// line-height; mobile uses a relative line-height so iOS text inflation cannot
// make adjacent lines overlap.
func (r renderer) sizeLine(pxSize, desktopLine int) string {
	if r.mobile() {
		return fmt.Sprintf("font-size:%dpx;%s", pxSize, r.lineHeightStyle(pxSize))
	}
	return fmt.Sprintf("font-size:%dpx;line-height:%dpx;", pxSize, desktopLine)
}

func (r renderer) bookingMinWidth() string {
	if r.mobile() {
		return ""
	}
	return "min-width:148px;"
}

// contactWrapCSS keeps historical nowrap on desktop contacts and links.
// Mobile allows wrapping: iOS Mail injects UICTFontTextStyleBody at ~22.7px,
// which would overflow a 380px shell if text cannot break.
func (r renderer) contactWrapCSS() string {
	if r.mobile() {
		return "white-space:normal;word-break:break-word;"
	}
	return nowrapContact
}

func (r renderer) nameWrapCSS() string {
	if r.mobile() {
		return "white-space:normal;word-break:break-word;"
	}
	return "white-space:nowrap;"
}
