package httpapi

import (
	"encoding/json"
	"testing"

	"github.com/PAPAMICA/web-card/internal/models"
)

func TestValidateCardColorsWelcomeBg(t *testing.T) {
	data, _ := json.Marshal(map[string]interface{}{
		"welcome_extra": map[string]string{"background": "not-a-color"},
	})
	err := validateCardColors(models.ThemeLegacy, "#012345", "#abcdef", data)
	if err == nil {
		t.Fatal("expected error")
	}
}