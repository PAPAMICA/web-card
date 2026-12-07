package signature

import (
	"net/url"
	"strconv"
	"strings"
)

// SignatureImageKinds are the stable public asset names used in exported signatures.
var SignatureImageKinds = []string{"avatar", "logo", "logo-dark", "banner", "sig-photo", "sig-logo"}

// PublicAssetPath returns a cache-busted stable path for card images
// (e.g. /{publicID}/avatar.png?v=123).
func PublicAssetPath(publicID, kind string, version int64) string {
	if publicID == "" || version <= 0 {
		return ""
	}
	switch kind {
	case "avatar", "logo", "logo-dark", "banner", "sig-photo", "sig-logo":
		return "/" + publicID + "/" + kind + ".png?v=" + strconv.FormatInt(version, 10)
	default:
		return ""
	}
}

// AbsoluteHTTPS joins publicBase (https://web-card.fr) with a path or returns u when it
// is already an absolute https URL on that host. data:, blob:, relative paths, SVG and
// other hosts are rejected for exported signature images.
func AbsoluteHTTPS(publicBase, u string) string {
	u = strings.TrimSpace(u)
	if u == "" {
		return ""
	}
	base := strings.TrimRight(strings.TrimSpace(publicBase), "/")
	if strings.HasPrefix(strings.ToLower(u), "data:") || strings.HasPrefix(strings.ToLower(u), "blob:") {
		return ""
	}
	if strings.Contains(strings.ToLower(u), ".svg") {
		return ""
	}
	if strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") {
		return exportableURL(base, u)
	}
	if !strings.HasPrefix(u, "/") {
		return ""
	}
	return exportableURL(base, base+u)
}

func exportableURL(base, abs string) string {
	pu, err := url.Parse(abs)
	if err != nil || pu.Host == "" || (pu.Scheme != "https" && pu.Scheme != "http") {
		return ""
	}
	bu, err := url.Parse(base)
	if err != nil || bu.Host == "" {
		if pu.Scheme == "https" {
			return abs
		}
		return ""
	}
	if !strings.EqualFold(pu.Host, bu.Host) {
		return ""
	}
	if bu.Scheme == "https" && pu.Scheme == "http" {
		pu.Scheme = "https"
		return pu.String()
	}
	return abs
}
