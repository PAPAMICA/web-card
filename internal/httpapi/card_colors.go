package httpapi

import (
	"encoding/json"
	"fmt"

	"github.com/PAPAMICA/web-card/internal/models"
)

func validateCardColors(theme models.CardTheme, color1, color2 string, data json.RawMessage) error {
	if !validHexColor(color1) {
		return fmt.Errorf("color1 invalide")
	}
	if !validHexColor(color2) {
		return fmt.Errorf("color2 invalide")
	}
	if len(data) == 0 {
		return nil
	}
	var raw map[string]interface{}
	if json.Unmarshal(data, &raw) != nil {
		return nil
	}
	if extra, ok := raw["welcome_extra"].(map[string]interface{}); ok {
		if bg, ok := extra["background"].(string); ok && bg != "" && !validHexColor(bg) {
			return fmt.Errorf("welcome_extra.background invalide")
		}
	}
	if extra, ok := raw["avatar_extra"].(map[string]interface{}); ok {
		if bg, ok := extra["background"].(string); ok && bg != "" && !validHexColor(bg) {
			return fmt.Errorf("avatar_extra.background invalide")
		}
	}
	return nil
}