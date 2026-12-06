package upload

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveSafeImageRejectsNonImage(t *testing.T) {
	dir := t.TempDir()
	_, err := SaveSafeImage(bytes.NewReader([]byte("not an image")), dir, "avatar", 100)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestSaveSafeImageRejectsHugeDimensions(t *testing.T) {
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, maxImageDim+1, 10))
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	_, err := SaveSafeImage(bytes.NewReader(buf.Bytes()), t.TempDir(), "x", 100)
	if err == nil {
		t.Fatal("expected dimension error")
	}
}

func TestSaveSafeImagePNG(t *testing.T) {
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path, err := SaveSafeImage(bytes.NewReader(buf.Bytes()), dir, "welcome", 100)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Ext(path) != ".png" {
		t.Fatalf("ext %s", path)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}