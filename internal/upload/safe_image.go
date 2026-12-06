// Package upload validates user images by decoding and re-encoding them, so no
// original bytes (SVG, HTML, polyglots, EXIF) are ever stored or served.
package upload

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	DefaultMaxBytes = 5 << 20
	maxImageDim     = 6000
	maxPixels       = 24_000_000
)

var allowedMIME = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/gif":  true,
	"image/webp": true,
}

func PublicURL(publicID, filename string) string {
	return fmt.Sprintf("/%s/assets/%s", publicID, filename)
}

// RemoveStoredCardFile deletes a card image file only when it lies under uploadDir/cards/.
func RemoveStoredCardFile(uploadDir, storedPath string) {
	if storedPath == "" || uploadDir == "" {
		return
	}
	abs, err := filepath.Abs(storedPath)
	if err != nil {
		return
	}
	root, err := filepath.Abs(filepath.Join(uploadDir, "cards"))
	if err != nil {
		return
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil || strings.HasPrefix(rel, "..") {
		return
	}
	_ = os.Remove(abs)
}

// SaveSafeImage decodes the upload, resizes it to maxDim and writes baseName.jpg
// (opaque images) or baseName.png (images with transparency) into destDir.
func SaveSafeImage(r io.Reader, destDir, baseName string, maxDim int, maxBytes int64) (string, error) {
	data, err := readUploadImage(r, maxBytes)
	if err != nil {
		return "", err
	}
	return encodeSafeImage(data, destDir, baseName, maxDim, false)
}

// SaveSafeAvatarImage center-crops non-square uploads to 1:1 before resize (safety net).
func SaveSafeAvatarImage(r io.Reader, destDir, baseName string, maxDim int, maxBytes int64) (string, error) {
	data, err := readUploadImage(r, maxBytes)
	if err != nil {
		return "", err
	}
	return encodeSafeImage(data, destDir, baseName, maxDim, true)
}

func readUploadImage(r io.Reader, maxBytes int64) ([]byte, error) {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxBytes
	}
	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("fichier trop volumineux (max %d Mo)", maxBytes>>20)
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("fichier vide")
	}
	if !allowedMIME[http.DetectContentType(data)] {
		return nil, fmt.Errorf("format non autorisé (JPEG, PNG, GIF ou WebP)")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("image non décodable")
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxImageDim || cfg.Height > maxImageDim || cfg.Width*cfg.Height > maxPixels {
		return nil, fmt.Errorf("dimensions de l'image trop grandes")
	}
	return data, nil
}

func encodeSafeImage(data []byte, destDir, baseName string, maxDim int, square bool) (string, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("image non décodable")
	}
	if square {
		img = centerSquareCrop(img)
	}
	return writeSafeImage(img, destDir, baseName, maxDim)
}

func centerSquareCrop(img image.Image) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w == h {
		return img
	}
	side := w
	if h < w {
		side = h
	}
	x0 := b.Min.X + (w-side)/2
	y0 := b.Min.Y + (h-side)/2
	dst := image.NewRGBA(image.Rect(0, 0, side, side))
	draw.Draw(dst, dst.Bounds(), img, image.Point{x0, y0}, draw.Src)
	return dst
}

func writeSafeImage(img image.Image, destDir, baseName string, maxDim int) (string, error) {
	img = resize(img, maxDim)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", err
	}
	ext := ".jpg"
	if hasAlpha(img) {
		ext = ".png"
	}
	for _, old := range []string{".jpg", ".png", ".gif", ".webp"} {
		_ = os.Remove(filepath.Join(destDir, baseName+old))
	}
	finalPath := filepath.Join(destDir, baseName+ext)
	tmp, err := os.CreateTemp(destDir, ".upload-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	if ext == ".png" {
		err = png.Encode(tmp, img)
	} else {
		err = jpeg.Encode(tmp, flatten(img), &jpeg.Options{Quality: 88})
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", err
	}
	if err := os.Rename(tmp.Name(), finalPath); err != nil {
		return "", err
	}
	_ = os.Chmod(finalPath, 0o644)
	return finalPath, nil
}

func resize(img image.Image, maxDim int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if maxDim <= 0 || (w <= maxDim && h <= maxDim) {
		return img
	}
	if w > h {
		h = h * maxDim / w
		w = maxDim
	} else {
		w = w * maxDim / h
		h = maxDim
	}
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, xdraw.Over, nil)
	return dst
}

func hasAlpha(img image.Image) bool {
	if o, ok := img.(interface{ Opaque() bool }); ok {
		return !o.Opaque()
	}
	return true
}

func flatten(img image.Image) image.Image {
	dst := image.NewRGBA(img.Bounds())
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), img, img.Bounds().Min, draw.Over)
	return dst
}
