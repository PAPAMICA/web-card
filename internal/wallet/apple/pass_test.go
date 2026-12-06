package apple_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"testing"
	"time"

	"github.com/PAPAMICA/web-card/internal/wallet/apple"
)

func TestManifestSHA1(t *testing.T) {
	m, err := apple.ManifestSHA1(map[string][]byte{"pass.json": []byte(`{"a":1}`)})
	if err != nil {
		t.Fatal(err)
	}
	if len(m["pass.json"]) != 40 {
		t.Fatalf("sha1 hex attendu, got %q", m["pass.json"])
	}
}

func TestSignPackageWithTestCerts(t *testing.T) {
	passCert, passKey := mustCert(t, "Pass", true)
	wwdr, _ := mustCert(t, "WWDR", false)
	files := map[string][]byte{"pass.json": []byte(`{"formatVersion":1}`)}
	pkpass, err := apple.SignPackageForTest(files, passCert, passKey, wwdr)
	if err != nil {
		t.Fatal(err)
	}
	if len(pkpass) < 100 {
		t.Fatalf("pkpass trop court: %d", len(pkpass))
	}
}

func mustCert(t *testing.T, cn string, leaf bool) (*x509.Certificate, *rsa.PrivateKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: cn},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}
	if leaf {
		tmpl.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageCodeSigning}
	} else {
		tmpl.IsCA = true
		tmpl.KeyUsage |= x509.KeyUsageCertSign
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return cert, key
}
