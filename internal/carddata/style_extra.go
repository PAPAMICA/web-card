package carddata

import (
	"encoding/json"
	"math"

	"github.com/PAPAMICA/web-card/internal/models"
)

const (
	defaultWelcomeExtraBg   = "#ffffff"
	defaultAvatarExtraBg    = "#ffffff"
	defaultWelcomeExtraZoom = float64(50)
	defaultAvatarExtraZoom  = float64(100)
)

// NormalizeStyleExtras rewrites welcome_extra and avatar_extra backgrounds as #rrggbb
// and clamps zoom values. Safe on read paths and at legacy conversion time.
func NormalizeStyleExtras(d Data) {
	if d == nil {
		return
	}
	if m, ok := d["welcome_extra"].(map[string]interface{}); ok {
		d["welcome_extra"] = normalizeStyleExtraMap(m, defaultWelcomeExtraBg, defaultWelcomeExtraZoom)
	}
	if m, ok := d["avatar_extra"].(map[string]interface{}); ok {
		d["avatar_extra"] = normalizeStyleExtraMap(m, defaultAvatarExtraBg, defaultAvatarExtraZoom)
	}
}

func normalizeStyleExtraMap(m map[string]interface{}, defaultBg string, defaultZoom float64) map[string]interface{} {
	clean := map[string]interface{}{}
	if bg, ok := m["background"].(string); ok {
		clean["background"] = models.NormalizeWalletColor(bg, defaultBg)
	} else if len(m) > 0 {
		clean["background"] = defaultBg
	}
	if z, ok := extraZoom(m["zoom"]); ok {
		clean["zoom"] = clampExtraZoom(z)
	} else if len(clean) > 0 {
		clean["zoom"] = defaultZoom
	}
	if len(clean) == 0 {
		return clean
	}
	if _, ok := clean["background"]; !ok {
		clean["background"] = defaultBg
	}
	if _, ok := clean["zoom"]; !ok {
		clean["zoom"] = defaultZoom
	}
	return clean
}

func sanitizeStyleExtra(in map[string]interface{}, defaultBg string, defaultZoom float64) map[string]interface{} {
	clean := map[string]interface{}{}
	if bg, ok := in["background"].(string); ok {
		clean["background"] = models.NormalizeWalletColor(bg, defaultBg)
	}
	if z, ok := extraZoom(in["zoom"]); ok {
		clean["zoom"] = clampExtraZoom(z)
	}
	if len(clean) == 0 {
		return clean
	}
	if _, ok := clean["background"]; !ok {
		clean["background"] = defaultBg
	}
	if _, ok := clean["zoom"]; !ok {
		clean["zoom"] = defaultZoom
	}
	return clean
}

func extraZoom(v interface{}) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case json.Number:
		f, err := x.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

func clampExtraZoom(z float64) float64 {
	if z < 10 {
		return 10
	}
	if z > 200 {
		return 200
	}
	return math.Round(z)
}
