package signature

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// hardenForIOS makes the standard export survive the rewrite Mail iOS applies when a
// signature is pasted in Settings > Mail > Signature: iOS drops <style> blocks and
// white-space, replaces the typography of every text run by its body font (about
// 22.7px) and keeps px line-heights, so adjacent lines overlap.
//
// The visual result in browsers and mail clients is unchanged:
//   - every px line-height becomes the unitless ratio that gives the same px for the
//     element's own font-size (mso-line-height-alt keeps the exact px for Outlook);
//   - text spans carry their font-size inline;
//   - -webkit-text-size-adjust is pinned inline on text-bearing elements;
//   - spacer cells no longer hold a text node iOS could re-type (Outlook keeps &nbsp;
//     through a conditional comment).
func hardenForIOS(html string) string {
	var out strings.Builder
	out.Grow(len(html) + len(html)/4)
	type frame struct {
		tag string
		fs  float64 // effective font-size in px (-1 unknown)
		lh  float64 // effective line-height in px (-1 unknown)
	}
	stack := []frame{{tag: "", fs: -1, lh: -1}}
	pos := 0
	for pos < len(html) {
		lt := strings.IndexByte(html[pos:], '<')
		if lt < 0 {
			out.WriteString(html[pos:])
			break
		}
		out.WriteString(html[pos : pos+lt])
		pos += lt
		switch {
		case strings.HasPrefix(html[pos:], "<!--"):
			end := strings.Index(html[pos:], "-->")
			if end < 0 {
				out.WriteString(html[pos:])
				return out.String()
			}
			out.WriteString(html[pos : pos+end+3])
			pos += end + 3
			continue
		case strings.HasPrefix(html[pos:], "<style"):
			end := strings.Index(html[pos:], "</style>")
			if end < 0 {
				out.WriteString(html[pos:])
				return out.String()
			}
			out.WriteString(html[pos : pos+end+8])
			pos += end + 8
			continue
		}
		gt := strings.IndexByte(html[pos:], '>')
		if gt < 0 {
			out.WriteString(html[pos:])
			break
		}
		tag := html[pos : pos+gt+1]
		pos += gt + 1
		m := reTagName.FindStringSubmatch(tag)
		if m == nil {
			out.WriteString(tag)
			continue
		}
		closing, name := m[1] == "/", strings.ToLower(m[2])
		if closing {
			for i := len(stack) - 1; i > 0; i-- {
				if stack[i].tag == name {
					stack = stack[:i]
					break
				}
			}
			out.WriteString(tag)
			continue
		}
		parent := stack[len(stack)-1]
		fs, lh := parent.fs, parent.lh
		newTag := tag
		if sm := reStyleAttr.FindStringSubmatchIndex(tag); sm != nil {
			style := tag[sm[2]:sm[3]]
			ownFS, hasFS := cssPx(reFontSize, style)
			ownLH, hasLH := cssPx(reLineHeightPx, style)
			zeroLH := reLineHeightZero.MatchString(style)
			if hasFS {
				fs = ownFS
			}
			if hasLH {
				lh = ownLH
			} else if zeroLH {
				lh = 0
			}
			isText := name == "span" && (strings.Contains(tag, `class="wc-sig-t"`) || strings.Contains(tag, `class="wc-sig-a"`))
			add := ""
			switch {
			case name == "img":
				// Images keep their own px line-height: it only drives vertical-align.
			case hasLH && ownLH > 0 && fs > 0:
				style = reLineHeightPx.ReplaceAllString(style, "line-height:"+ratio(ownLH, fs)+";mso-line-height-alt:"+px(ownLH)+"px;")
			case !hasLH && !zeroLH && lh > 0 && fs > 0 && (hasFS && ownFS != parent.fs):
				add += "line-height:" + ratio(lh, fs) + ";mso-line-height-alt:" + px(lh) + "px;"
			}
			if isText && !hasFS && fs > 0 {
				add += "font-size:" + px(fs) + "px;"
			}
			if name != "img" && name != "br" {
				style = strings.TrimSuffix(style, ";")
				if style != "" {
					style += ";"
				}
				style += add + "-webkit-text-size-adjust:100%;text-size-adjust:100%;"
			}
			newTag = tag[:sm[2]] + style + tag[sm[3]:]
		} else if name == "td" || name == "th" || name == "span" || name == "a" || name == "p" {
			// no style attribute: nothing to rewrite
			newTag = tag
		}
		out.WriteString(newTag)
		if reVoid[name] || strings.HasSuffix(tag, "/>") {
			continue
		}
		stack = append(stack, frame{tag: name, fs: fs, lh: lh})
		if name == "td" && strings.Contains(newTag, "font-size:0;") && strings.HasPrefix(html[pos:], "&nbsp;</td>") {
			out.WriteString("<!--[if gte mso 9]>&nbsp;<![endif]-->")
			pos += len("&nbsp;")
		}
	}
	return out.String()
}

var (
	reTagName        = regexp.MustCompile(`^<(/?)([a-zA-Z][a-zA-Z0-9]*)`)
	reStyleAttr      = regexp.MustCompile(`\sstyle="([^"]*)"`)
	reFontSize       = regexp.MustCompile(`(?:^|;)font-size:(\d+(?:\.\d+)?)px`)
	reLineHeightPx   = regexp.MustCompile(`line-height:(\d+(?:\.\d+)?)px;?`)
	reLineHeightZero = regexp.MustCompile(`(?:^|;)line-height:0(?:;|$)`)
	reVoid           = map[string]bool{"img": true, "br": true, "hr": true, "meta": true, "input": true, "link": true}
)

func cssPx(re *regexp.Regexp, style string) (float64, bool) {
	m := re.FindStringSubmatch(style)
	if m == nil {
		return 0, false
	}
	v, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

func px(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// ratio returns line/size with enough digits (rounded up) so that size*ratio is at
// least the original px value once the engine snaps it to its layout unit.
func ratio(line, size float64) string {
	r := line / size
	s := strconv.FormatFloat(r, 'f', 7, 64)
	if v, _ := strconv.ParseFloat(s, 64); v*size < line {
		s = strconv.FormatFloat(r+1e-7, 'f', 7, 64)
	}
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "" {
		return fmt.Sprint(0)
	}
	return s
}
