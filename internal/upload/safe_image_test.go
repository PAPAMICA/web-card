package upload

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveSafeImageRejectsNonImages(t *testing.T) {
	for name, body := range map[string]string{
		"text": "not an image",
		"svg":  `<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"></svg>`,
		"html": `<!DOCTYPE html><script>alert(1)</script>`,
	} {
		if _, err := SaveSafeImage(bytes.NewReader([]byte(body)), t.TempDir(), "avatar", 100, 0); err == nil {
			t.Fatalf("%s accepted", name)
		}
	}
}

func TestSaveSafeImageRejectsHugeDimensions(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, maxImageDim+1, 2))); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveSafeImage(bytes.NewReader(buf.Bytes()), t.TempDir(), "x", 100, 0); err == nil {
		t.Fatal("expected dimension error")
	}
}

func TestSaveSafeImageSizeLimit(t *testing.T) {
	if _, err := SaveSafeImage(bytes.NewReader(make([]byte, 2048)), t.TempDir(), "x", 100, 1024); err == nil {
		t.Fatal("expected size error")
	}
}

func TestSaveSafeAvatarImageCenterCrops(t *testing.T) {
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 400, 200))
	for x := 0; x < 400; x++ {
		for y := 0; y < 200; y++ {
			img.Set(x, y, color.RGBA{10, 20, 200, 255})
		}
	}
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path, err := SaveSafeAvatarImage(bytes.NewReader(buf.Bytes()), dir, "avatar", 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || cfg.Width != 100 || cfg.Height != 100 {
		t.Fatalf("expected 100x100 square avatar, got %+v %v", cfg, err)
	}
}

func TestSaveSafeImageReencodes(t *testing.T) {
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 400, 200))
	for x := 0; x < 400; x++ {
		for y := 0; y < 200; y++ {
			img.Set(x, y, color.RGBA{10, 20, 200, 255})
		}
	}
	_ = png.Encode(&buf, img)
	// Trailing payload must not survive re-encoding.
	buf.WriteString("<script>alert(1)</script>")
	dir := t.TempDir()
	path, err := SaveSafeImage(bytes.NewReader(buf.Bytes()), dir, "avatar", 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Ext(path) != ".jpg" {
		t.Fatalf("opaque image should become jpg: %s", path)
	}
	b, _ := os.ReadFile(path)
	if bytes.Contains(b, []byte("<script>")) {
		t.Fatal("payload kept")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || cfg.Width != 100 || cfg.Height != 50 {
		t.Fatalf("resize: %+v %v", cfg, err)
	}
}
