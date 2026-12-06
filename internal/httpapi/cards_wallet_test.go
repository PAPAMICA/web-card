package httpapi

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/PAPAMICA/web-card/internal/models"
)

func TestUpdateCardNormalizesLegacyWalletColors(t *testing.T) {
	e := newEnv(t)
	e.importLegacy()
	_, admin := e.user("contact@genevois-informatique.com", true)
	ctx := context.Background()
	c, err := e.st.GetCardByPublicID(ctx, legacyID)
	must(t, err)

	var view map[string]interface{}
	rec := e.do("GET", "/api/cards/"+c.ID.String(), nil, withCookie(admin))
	expect(t, rec, 200, "get card")
	decode(t, rec, &view)

	wallet := view["wallet"].(map[string]interface{})
	wallet["foreground_color"] = "white"
	wallet["label_color"] = "rgb(10, 20, 30)"
	payload := map[string]interface{}{
		"label": view["label"], "theme": view["theme"], "color_mode": view["color_mode"],
		"color1": view["color1"], "color2": view["color2"], "font_family": view["font_family"],
		"profile": view["profile"], "data": view["data"], "wallet": wallet,
		"slug": "", "video_url": "",
	}
	expect(t, e.do("PUT", "/api/cards/"+c.ID.String(), payload, withCookie(admin)), 200, "save legacy wallet colors")

	updated, err := e.st.GetCard(ctx, c.ID)
	must(t, err)
	var ws models.WalletPassStyle
	must(t, json.Unmarshal(updated.Wallet, &ws))
	if ws.ForegroundColor != "#ffffff" || ws.LabelColor != "#0a141e" {
		t.Fatalf("stored wallet: %+v", ws)
	}
}

func TestUpdateCardRejectsInvalidWalletBackground(t *testing.T) {
	e := newEnv(t)
	e.importLegacy()
	_, admin := e.user("contact@genevois-informatique.com", true)
	ctx := context.Background()
	c, err := e.st.GetCardByPublicID(ctx, legacyID)
	must(t, err)

	rec := e.do("PUT", "/api/cards/"+c.ID.String(), map[string]interface{}{
		"wallet": map[string]interface{}{
			"theme":            "classic",
			"background_color": "not-valid",
			"foreground_color": "#ffffff",
			"label_color":      "#cccccc",
		},
	}, withCookie(admin))
	if rec.Code != 400 {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
	var errBody map[string]string
	decode(t, rec, &errBody)
	if errBody["error"] != "couleur Wallet (fond) invalide" {
		t.Fatalf("error body: %v", errBody)
	}
}
