package upload

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"golang.org/x/image/draw"
)

const maxImageDim = 4096

var allowedMIME = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/gif":  ".gif",
}

// SaveSafeImage reads the file, detects type, decodes, re-encodes, and writes dest with a safe extension.
func SaveSafeImage(r io.Reader, destDir, baseName string, maxDim int) (finalPath string, err error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) > MaxBytes {
		return "", fmt.Errorf("fichier trop volumineux")
	}
	if len(data) == 0 {
		return "", fmt.Errorf("fichier vide")
	}
	contentType := http.DetectContentType(data)
	ext, ok := allowedMIME[contentType]
	if !ok {
		return "", fmt.Errorf("type de fichier non autorisé")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("image non décodable")
	}
	if cfg.Width > maxImageDim || cfg.Height > maxImageDim {
		return "", fmt.Errorf("dimensions image trop grandes")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("image non décodable")
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", err
	}
	finalPath = filepath.Join(destDir, baseName+ext)
	out, err := os.Create(finalPath)
	if err != nil {
		return "", err
	}
	defer out.Close()
	if err := encodeReSized(out, img, maxDim, contentType); err != nil {
		_ = os.Remove(finalPath)
		return "", err
	}
	return finalPath, nil
}

func encodeReSized(w io.Writer, img image.Image, maxDim int, contentType string) error {
	b := img.Bounds()
	wi, hi := b.Dx(), b.Dy()
	if wi > maxDim || hi > maxDim {
		if wi > hi {
			hi = hi * maxDim / wi
			wi = maxDim
		} else {
			wi = wi * maxDim / hi
			hi = maxDim
		}
		dst := image.NewRGBA(image.Rect(0, 0, wi, hi))
		draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Over, nil)
		img = dst
	}
	if contentType == "image/png" || contentType == "image/gif" {
		return encodePNG(w, img)
	}
	return encodeJPEG(w, img)
}