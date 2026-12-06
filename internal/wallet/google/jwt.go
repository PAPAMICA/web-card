package google

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/PAPAMICA/web-card/internal/config"
	"github.com/PAPAMICA/web-card/internal/models"
)

type ServiceAccount struct {
	ClientEmail string `json:"client_email"`
	PrivateKey  string `json:"private_key"`
}

func LoadSA(path string) (*ServiceAccount, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var sa ServiceAccount
	if err := json.Unmarshal(b, &sa); err != nil {
		return nil, err
	}
	if sa.ClientEmail == "" || sa.PrivateKey == "" {
		return nil, fmt.Errorf("compte de service invalide")
	}
	return &sa, nil
}

type ObjectInput struct {
	IssuerID   string
	Card       *models.ContactCard
	CardData   models.CardData
	Style      models.WalletPassStyle
	WebCardURL string
	LogoURL    string
}

func SaveURL(cfg config.Config, in ObjectInput) (string, error) {
	if !cfg.GoogleWalletEnabled() {
		return "", fmt.Errorf("google wallet non configuré")
	}
	sa, err := LoadSA(cfg.GoogleWalletSAKeyPath)
	if err != nil {
		return "", err
	}
	classID := fmt.Sprintf("%s.webcard_generic", in.IssuerID)
	objID := fmt.Sprintf("%s.%s", in.IssuerID, in.Card.PublicID)
	name := strings.TrimSpace(in.CardData.Firstname + " " + in.CardData.Lastname)
	if name == "" {
		name = in.CardData.Company
	}
	class := map[string]interface{}{
		"id":                 classID,
		"issuerName":         "WebCard",
		"reviewStatus":       "UNDER_REVIEW",
		"hexBackgroundColor": rgbToHex(in.Style.BackgroundColor),
		"logo": map[string]interface{}{
			"sourceUri": map[string]string{"uri": coalesce(in.LogoURL, "https://web-card.fr")},
		},
	}
	obj := map[string]interface{}{
		"id":                 objID,
		"classId":            classID,
		"state":              "ACTIVE",
		"hexBackgroundColor": rgbToHex(in.Style.BackgroundColor),
		"cardTitle":          localized(name),
		"header":             localized(coalesce(in.CardData.Company, name)),
		"subheader":          localized(in.CardData.Job),
		"barcode": map[string]interface{}{
			"type":  "QR_CODE",
			"value": in.WebCardURL,
		},
		"textModulesData": textModules(in.CardData, in.WebCardURL),
	}
	if in.LogoURL != "" {
		obj["logo"] = map[string]interface{}{
			"sourceUri": map[string]string{"uri": in.LogoURL},
		}
	}
	claims := jwt.MapClaims{
		"iss": sa.ClientEmail,
		"aud": "google",
		"typ": "savetowallet",
		"iat": time.Now().Unix(),
		"payload": map[string]interface{}{
			"genericClasses": []map[string]interface{}{class},
			"genericObjects": []map[string]interface{}{obj},
		},
	}
	key, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(sa.PrivateKey))
	if err != nil {
		return "", err
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	signed, err := tok.SignedString(key)
	if err != nil {
		return "", err
	}
	return "https://pay.google.com/gp/v/save/" + signed, nil
}

func localized(value string) map[string]interface{} {
	return map[string]interface{}{
		"defaultValue": map[string]interface{}{
			"language": "fr",
			"value":    value,
		},
	}
}

func textModules(d models.CardData, url string) []map[string]interface{} {
	add := func(id, header, body string) map[string]interface{} {
		if strings.TrimSpace(body) == "" {
			return nil
		}
		return map[string]interface{}{
			"id":     id,
			"header": header,
			"body":   body,
		}
	}
	var mods []map[string]interface{}
	for _, m := range []map[string]interface{}{
		add("email", "Email", d.Email),
		add("mobile", "Mobile", d.NumbersMobile),
		add("web", "Carte web", url),
	} {
		if m != nil {
			mods = append(mods, m)
		}
	}
	return mods
}

func coalesce(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

func rgbToHex(rgb string) string {
	rgb = strings.TrimSpace(rgb)
	if strings.HasPrefix(rgb, "#") {
		return strings.TrimPrefix(rgb, "#")
	}
	var r, g, b int
	if _, err := fmt.Sscanf(rgb, "rgb(%d, %d, %d)", &r, &g, &b); err != nil {
		return "0288d1"
	}
	return fmt.Sprintf("%02x%02x%02x", r, g, b)
}

// ClaimsForTest exposes JWT claims construction for unit tests.
func ClaimsForTest(email string, issuerID, publicID, webURL string) jwt.MapClaims {
	return jwt.MapClaims{
		"iss": email,
		"aud": "google",
		"typ": "savetowallet",
		"payload": map[string]interface{}{
			"genericObjects": []map[string]interface{}{
				{"id": issuerID + "." + publicID, "barcode": map[string]string{"value": webURL}},
			},
		},
	}
}
