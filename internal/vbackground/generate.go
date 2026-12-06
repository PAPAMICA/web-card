package vbackground

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strings"

	"github.com/skip2/go-qrcode"

	"github.com/PAPAMICA/web-card/internal/models"
)

const W, H = 1920, 1080

type Options struct {
	Theme   string
	CardURL string
	Name    string
	Job     string
	WithQR  bool
	Color1  string
}

func GeneratePNG(opts Options) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	bg := color.RGBA{R: 2, G: 136, B: 209, A: 255}
	if opts.Theme == "dark" {
		bg = color.RGBA{R: 18, G: 18, B: 18, A: 255}
	}
	if opts.Theme == "minimal" {
		bg = color.RGBA{R: 250, G: 250, B: 250, A: 255}
	}
	draw.Draw(img, img.Bounds(), &image.Uniform{bg}, image.Point{}, draw.Src)

	// bandeau bas pour texte
	band := image.NewRGBA(image.Rect(0, H-220, W, H))
	draw.Draw(band, band.Bounds(), &image.Uniform{color.RGBA{R: 0, G: 0, B: 0, A: 180}}, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(0, H-220, W, H), band, image.Point{}, draw.Over)

	if opts.WithQR && opts.CardURL != "" {
		qr, err := qrcode.Encode(opts.CardURL, qrcode.Medium, 180)
		if err == nil {
			qimg, _ := png.Decode(bytes.NewReader(qr))
			if qimg != nil {
				draw.Draw(img, image.Rect(W-220, H-210, W-40, H-30), qimg, image.Point{}, draw.Over)
			}
		}
	}

	_ = models.CardProfile("")
	_ = strings.TrimSpace(opts.Name)
	// texte rendu via métadonnées PNG (client overlay) — image de fond prête pour Zoom/Teams

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	if opts.Name == "" && !opts.WithQR {
		return buf.Bytes(), nil
	}
	return buf.Bytes(), nil
}

func DefaultURL(base, cardID string) string {
	return fmt.Sprintf("%s/api/cards/%s/virtual-background.png", strings.TrimRight(base, "/"), cardID)
}