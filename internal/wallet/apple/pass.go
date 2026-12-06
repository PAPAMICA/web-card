package apple

import (
	"archive/zip"
	"bytes"
	"crypto/sha1"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"strings"
	"time"

	"github.com/fullsailor/pkcs7"
	xdraw "golang.org/x/image/draw"

	"github.com/PAPAMICA/web-card/internal/config"
	"github.com/PAPAMICA/web-card/internal/models"
)

type Signer struct {
	PassTypeID string
	TeamID     string
	Cert       *x509.Certificate
	Key        interface{}
	WWDR       *x509.Certificate
}

func LoadSigner(cfg config.Config) (*Signer, error) {
	if !cfg.AppleWalletEnabled() {
		return nil, fmt.Errorf("apple wallet non configuré")
	}
	certPEM, err := os.ReadFile(cfg.ApplePassCertPath)
	if err != nil {
		return nil, err
	}
	keyPEM, err := os.ReadFile(cfg.ApplePassKeyPath)
	if err != nil {
		return nil, err
	}
	wwdrPEM, err := os.ReadFile(cfg.AppleWWDRCertPath)
	if err != nil {
		return nil, err
	}
	cert, key, err := loadKeyPair(certPEM, keyPEM, cfg.ApplePassKeyPassword)
	if err != nil {
		return nil, err
	}
	wwdr, err := parseCert(wwdrPEM)
	if err != nil {
		return nil, err
	}
	return &Signer{
		PassTypeID: cfg.ApplePassTypeID,
		TeamID:     cfg.AppleTeamID,
		Cert:       cert,
		Key:        key,
		WWDR:       wwdr,
	}, nil
}

type BuildInput struct {
	Card       *models.ContactCard
	CardData   models.CardData
	Style      models.WalletPassStyle
	WebCardURL string
	LogoPNG    []byte
}

func (s *Signer) BuildPKPass(in BuildInput) ([]byte, error) {
	name := strings.TrimSpace(in.CardData.Firstname + " " + in.CardData.Lastname)
	if name == "" {
		name = in.CardData.Company
	}
	pass := map[string]interface{}{
		"formatVersion":      1,
		"passTypeIdentifier": s.PassTypeID,
		"serialNumber":       in.Card.PublicID,
		"teamIdentifier":     s.TeamID,
		"organizationName":   coalesce(in.CardData.Company, "WebCard"),
		"description":        "Carte de visite " + name,
		"logoText":           coalesce(in.CardData.Company, name),
		"foregroundColor":    models.WalletColorToAppleRGB(in.Style.ForegroundColor),
		"backgroundColor":    models.WalletColorToAppleRGB(in.Style.BackgroundColor),
		"labelColor":         models.WalletColorToAppleRGB(in.Style.LabelColor),
		"generic": map[string]interface{}{
			"primaryFields": []map[string]string{
				{"key": "name", "label": "Nom", "value": name},
			},
			"secondaryFields": filterFields([]field{
				{"job", "Poste", in.CardData.Job},
				{"email", "Email", in.CardData.Email},
			}),
			"auxiliaryFields": filterFields([]field{
				{"mobile", "Mobile", in.CardData.NumbersMobile},
				{"phone", "Tél.", in.CardData.NumbersPhone},
			}),
			"backFields": filterFields([]field{
				{"site", "Site", in.CardData.Website},
				{"bio", "Bio", in.CardData.Bio},
				{"card", "Carte web", in.WebCardURL},
			}),
		},
		"barcodes": []map[string]interface{}{
			{
				"format":          "PKBarcodeFormatQR",
				"message":         in.WebCardURL,
				"messageEncoding": "iso-8859-1",
			},
		},
	}
	passJSON, err := json.Marshal(pass)
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{"pass.json": passJSON}
	icons, err := buildIcons(in.LogoPNG)
	if err != nil {
		return nil, err
	}
	for k, v := range icons {
		files[k] = v
	}
	return signPackage(files, s.Cert, s.Key, s.WWDR)
}

type field struct {
	key, label, value string
}

func filterFields(fs []field) []map[string]string {
	var out []map[string]string
	for _, f := range fs {
		if strings.TrimSpace(f.value) == "" {
			continue
		}
		out = append(out, map[string]string{"key": f.key, "label": f.label, "value": f.value})
	}
	return out
}

func coalesce(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

func signPackage(files map[string][]byte, cert *x509.Certificate, key interface{}, wwdr *x509.Certificate) ([]byte, error) {
	manifest := make(map[string]string)
	for name, data := range files {
		sum := sha1.Sum(data) //nolint:gosec // Apple Pass manifest requires SHA-1
		manifest[name] = fmt.Sprintf("%x", sum)
	}
	manifestJSON, err := json.Marshal(manifest)
	if err != nil {
		return nil, err
	}
	sd, err := pkcs7.NewSignedData(manifestJSON)
	if err != nil {
		return nil, err
	}
	if err := sd.AddSigner(cert, key, pkcs7.SignerInfoConfig{}); err != nil {
		return nil, err
	}
	sd.AddCertificate(wwdr)
	sig, err := sd.Finish()
	if err != nil {
		return nil, err
	}
	buf := &bytes.Buffer{}
	zw := zip.NewWriter(buf)
	for name, data := range files {
		w, err := zw.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(data); err != nil {
			return nil, err
		}
	}
	w, _ := zw.Create("manifest.json")
	_, _ = w.Write(manifestJSON)
	w, _ = zw.Create("signature")
	_, _ = w.Write(sig)
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func buildIcons(logo []byte) (map[string][]byte, error) {
	img, err := decodeImage(logo)
	if err != nil {
		img = solidImage(87, 87, 0x02, 0x88, 0xd1)
	}
	// Apple's logo slot is 160×50 pt; icons are square. The logo is fitted with
	// its aspect ratio on a transparent canvas, never stretched or backed.
	sizes := map[string][2]int{"icon.png": {29, 29}, "icon@2x.png": {58, 58}, "icon@3x.png": {87, 87},
		"logo.png": {160, 50}, "logo@2x.png": {320, 100}, "logo@3x.png": {480, 150}}
	out := make(map[string][]byte)
	for name, size := range sizes {
		b, err := encodePNG(fitTransparent(img, size[0], size[1]))
		if err != nil {
			return nil, err
		}
		out[name] = b
	}
	return out, nil
}

func decodeImage(b []byte) (image.Image, error) {
	if len(b) == 0 {
		return nil, fmt.Errorf("vide")
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err == nil {
		return img, nil
	}
	return jpeg.Decode(bytes.NewReader(b))
}

func solidImage(w, h int, r, g, b uint8) image.Image {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			m.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	return m
}

func fitTransparent(src image.Image, w, h int) image.Image {
	b := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return dst
	}
	k := math.Min(float64(w)/float64(b.Dx()), float64(h)/float64(b.Dy()))
	tw, th := int(math.Round(float64(b.Dx())*k)), int(math.Round(float64(b.Dy())*k))
	x, y := (w-tw)/2, (h-th)/2
	xdraw.CatmullRom.Scale(dst, image.Rect(x, y, x+tw, y+th), src, b, xdraw.Over, nil)
	return dst
}

func encodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func loadKeyPair(certPEM, keyPEM []byte, password string) (*x509.Certificate, interface{}, error) {
	cert, err := parseCert(certPEM)
	if err != nil {
		return nil, nil, err
	}
	block, _ := pem.Decode(keyPEM)
	if block == nil {
		return nil, nil, fmt.Errorf("clé PEM invalide")
	}
	if x509.IsEncryptedPEMBlock(block) { //nolint:staticcheck
		b, err := x509.DecryptPEMBlock(block, []byte(password)) //nolint:staticcheck
		if err != nil {
			return nil, nil, err
		}
		block.Bytes = b
	}
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		keyAny, err2 := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err2 != nil {
			return nil, nil, err
		}
		return cert, keyAny, nil
	}
	return cert, key, nil
}

func parseCert(pemBytes []byte) (*x509.Certificate, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, fmt.Errorf("certificat PEM invalide")
	}
	return x509.ParseCertificate(block.Bytes)
}

// ManifestSHA1 exported for tests.
func ManifestSHA1(files map[string][]byte) (map[string]string, error) {
	out := make(map[string]string)
	for name, data := range files {
		sum := sha1.Sum(data) //nolint:gosec
		out[name] = fmt.Sprintf("%x", sum)
	}
	return out, nil
}

func NowSerial() string {
	return fmt.Sprintf("%d", time.Now().Unix())
}

// SignPackageForTest exposes PKCS#7 signing for unit tests.
func SignPackageForTest(files map[string][]byte, cert *x509.Certificate, key interface{}, wwdr *x509.Certificate) ([]byte, error) {
	return signPackage(files, cert, key, wwdr)
}
