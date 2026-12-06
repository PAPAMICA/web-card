package signature

import (
	"regexp"
	"strings"
	"testing"
)

var (
	reStyleColor  = regexp.MustCompile(`(?i)color:\s*#[0-9a-f]{3,8}`)
	reEmailCell   = regexp.MustCompile(`mailto:[^<]+`)
	reTelCell     = regexp.MustCompile(`tel:[^<]+`)
	reLinkSpan    = regexp.MustCompile(`<a href="[^"]+"[^>]*><span class="wc-sig-a" style="[^"]*color:#`)
	reNowrap      = regexp.MustCompile(`white-space:\s*nowrap`)
	reIconVersion = regexp.MustCompile(`/sig-icons/[^"]+\.png\?v=` + IconCacheVersion)
)

// assertExportedEmailHTML checks markup invariants for mail clients (colors, nowrap, iOS links).
func assertExportedEmailHTML(t *testing.T, html string) {
	t.Helper()
	if !strings.Contains(html, "x-apple-data-detectors") {
		t.Fatal("missing x-apple-data-detectors overrides on explicit links")
	}
	if !strings.Contains(html, ":root{color-scheme:light only") {
		t.Fatal("missing light-only color-scheme in style block")
	}
	if !strings.Contains(html, `[data-ogsc]`) || !strings.Contains(html, `[data-ogsb]`) {
		t.Fatal("missing Outlook dark-mode safe selectors")
	}
	if !strings.Contains(html, "bgcolor=") && !strings.Contains(html, "background-color:") {
		t.Fatal("missing explicit signature background")
	}
	for _, tag := range reEmailCell.FindAllString(html, -1) {
		ctx := html
		if i := strings.Index(html, tag); i >= 0 {
			ctx = html[max(0, i-400):min(len(html), i+400)]
		}
		if !reLinkSpan.MatchString(ctx) || !reNowrap.MatchString(ctx) {
			t.Fatalf("mailto link must use colored span + nowrap near %q", tag)
		}
	}
	for _, tag := range reTelCell.FindAllString(html, -1) {
		ctx := html
		if i := strings.Index(html, tag); i >= 0 {
			ctx = html[max(0, i-400):min(len(html), i+400)]
		}
		if !reLinkSpan.MatchString(ctx) || !reNowrap.MatchString(ctx) {
			t.Fatalf("tel link must use colored span + nowrap near %q", tag)
		}
	}
	if strings.Contains(html, "ada@example.com") {
		idx := strings.Index(html, "ada@example.com")
		chunk := html[max(0, idx-300):]
		if !strings.Contains(chunk, "white-space:nowrap") {
			t.Fatal("email display cell must be nowrap")
		}
	}
	for _, line := range strings.Split(html, "\n") {
		if !strings.Contains(line, "<td") {
			continue
		}
		if strings.Contains(line, "<img") || strings.Contains(line, "line-height:0") || strings.Contains(line, "font-size:0") {
			continue
		}
		plain := regexp.MustCompile(`>[A-Za-zÀ-ÿ0-9][^<]{2,}<`).FindString(line)
		if plain == "" {
			continue
		}
		if strings.Contains(line, `class="wc-sig-t"`) || strings.Contains(line, `class="wc-sig-a"`) {
			continue
		}
		if !reStyleColor.MatchString(line) {
			t.Fatalf("td with visible text must declare color: %s", line)
		}
	}
}

func TestAllLayoutsExportedEmailHTML(t *testing.T) {
	o := Options{Show: all(), Background: "#f3f4f6"}
	for _, l := range Layouts {
		t.Run(l, func(t *testing.T) {
			out := Render(sample(), assets, o)
			assertExportedEmailHTML(t, out)
			if !reIconVersion.MatchString(out) {
				t.Fatal("icon URLs must be cache-busted")
			}
			if !strings.Contains(out, `max-width:420px`) {
				t.Fatal("missing mobile-safe max width")
			}
		})
	}
}

func TestExplicitColorsOnCustomBackground(t *testing.T) {
	out := Render(sample(), assets, Options{Layout: "corporate", Show: all(), Background: "#e5e7eb", Text: "#111827"})
	assertExportedEmailHTML(t, out)
	if !strings.Contains(out, `bgcolor="#e5e7eb"`) {
		t.Fatal("custom background must set bgcolor")
	}
}
