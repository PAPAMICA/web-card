package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/PAPAMICA/web-card/internal/models"
)

func (s *Server) handlePublicCardCSS(w http.ResponseWriter, r *http.Request) {
	card, ok := s.resolvePublicCard(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	var d models.CardData
	_ = json.Unmarshal(card.Data, &d)

	c1 := card.Color1
	c2 := card.Color2
	if c1 == "" || !validHexColor(c1) {
		c1 = "#0288d1"
	}
	if c2 == "" || !validHexColor(c2) {
		c2 = "#64b5f6"
	}
	welcomeBg := "#ffffff"
	welcomeSize := 100
	if d.WelcomeExtra != nil {
		if v, ok := d.WelcomeExtra["background"].(string); ok && v != "" {
			welcomeBg = v
		}
		if z, ok := d.WelcomeExtra["zoom"].(float64); ok {
			welcomeSize = int(z * 2)
		}
	}
	avatar := ResolvePublicAssetURL(card, d.Avatar, "avatar")
	fabText := "#ffffff"
	if isColorLight(c2) {
		fabText = "#111111"
	}

	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	fmt.Fprintf(w, `.wc-classic-scope {
  --wc-color1: %s;
  --wc-color2: %s;
  --wc-welcome-bg: %s;
  --wc-welcome-size: %dpx;
  --wc-avatar: url("%s");
  --wc-fab-text: %s;
}
`, cssEscape(c1), cssEscape(c2), cssEscape(welcomeBg), welcomeSize, cssEscape(avatar), cssEscape(fabText))
}

func ResolvePublicAssetURL(card *models.ContactCard, path string, kind string) string {
	if kind == "welcome" && card.WelcomePath != nil && *card.WelcomePath != "" {
		if path == "" || strings.HasPrefix(path, "img/") {
			return fmt.Sprintf("/%s/assets/%s", card.PublicID, fileBase(*card.WelcomePath))
		}
	}
	if kind != "welcome" && card.AvatarPath != nil && *card.AvatarPath != "" {
		if path == "" || strings.Contains(path, "logo") || strings.HasPrefix(path, "img/") {
			return fmt.Sprintf("/%s/assets/%s", card.PublicID, fileBase(*card.AvatarPath))
		}
	}
	if strings.HasPrefix(path, "/") {
		return path
	}
	if path != "" && !strings.Contains(path, "://") {
		return fmt.Sprintf("/%s/assets/%s", card.PublicID, fileBase(path))
	}
	return "/" + strings.TrimPrefix(path, "./")
}

func fileBase(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[i+1:]
	}
	return p
}

func cssEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s)
}

func isColorLight(hex string) bool {
	hex = strings.TrimPrefix(hex, "#")
	if len(hex) != 6 {
		return false
	}
	var r, g, b int
	_, _ = fmt.Sscanf(hex, "%02x%02x%02x", &r, &g, &b)
	lum := 0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)
	return lum > 160
}
