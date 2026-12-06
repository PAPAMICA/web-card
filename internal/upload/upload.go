package upload

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/draw"
)

const (
	MaxBytes = 5 << 20
)

var allowed = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

func PublicURL(publicID, filename string) string {
	return fmt.Sprintf("/%s/assets/%s", publicID, filename)
}

func SaveCardImage(r io.Reader, contentType, destPath string, maxDim int) error {
	if _, ok := allowed[contentType]; !ok {
		// sniff
		buf := make([]byte, 512)
		n, _ := r.Read(buf)
		contentType = http.DetectContentType(buf[:n])
		r = io.MultiReader(strings.NewReader(string(buf[:n])), r)
		if _, ok := allowed[contentType]; !ok {
			return fmt.Errorf("type de fichier non autorisé")
		}
	}
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return err
	}
	tmp := destPath + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	limited := io.LimitReader(r, MaxBytes+1)
	n, err := io.Copy(f, limited)
	_ = f.Close()
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if n > MaxBytes {
		_ = os.Remove(tmp)
		return fmt.Errorf("fichier trop volumineux")
	}
	if err := resizeImageFile(tmp, destPath, maxDim); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	_ = os.Remove(tmp)
	return nil
}

func resizeImageFile(src, dest string, maxDim int) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	img, _, err := image.Decode(in)
	if err != nil {
		// not an image we decode — store raw
		return os.Rename(src, dest)
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= maxDim && h <= maxDim {
		return os.Rename(src, dest)
	}
	if w > h {
		h = h * maxDim / w
		w = maxDim
	} else {
		w = w * maxDim / h
		h = maxDim
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Over, nil)
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()
	return encodeJPEG(out, dst)
}