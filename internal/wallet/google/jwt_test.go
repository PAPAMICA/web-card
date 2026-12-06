package google_test

import (
	"crypto/rand"
	"crypto/rsa"
	"testing"

	"github.com/golang-jwt/jwt/v5"

	googlewallet "github.com/PAPAMICA/web-card/internal/wallet/google"
)

func TestJWTClaimsAndSign(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	claims := googlewallet.ClaimsForTest("wallet@test.iam.gserviceaccount.com", "3388000000022", "11111111-2222-3333-4444-555555555555", "https://example.fr/u/")
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	signed, err := tok.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	if len(signed) < 50 {
		t.Fatal("jwt vide")
	}
	parsed, err := jwt.Parse(signed, func(token *jwt.Token) (interface{}, error) {
		return &key.PublicKey, nil
	})
	if err != nil || !parsed.Valid {
		t.Fatalf("parse jwt: %v", err)
	}
}

func TestRGBToHexViaSaveURLStructure(t *testing.T) {
	claims := googlewallet.ClaimsForTest("a@b.c", "1", "2", "https://x")
	if claims["typ"] != "savetowallet" {
		t.Fatalf("typ invalide")
	}
}
