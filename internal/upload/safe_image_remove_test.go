package upload

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveStoredCardFile(t *testing.T) {
	root := t.TempDir()
	cardDir := filepath.Join(root, "cards", "abc")
	must(t, os.MkdirAll(cardDir, 0o755))
	file := filepath.Join(cardDir, "avatar.jpg")
	must(t, os.WriteFile(file, []byte("x"), 0o644))
	brand := filepath.Join(root, "brand", "x.png")
	must(t, os.MkdirAll(filepath.Dir(brand), 0o755))
	must(t, os.WriteFile(brand, []byte("b"), 0o644))

	RemoveStoredCardFile(root, file)
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("card file should be removed")
	}
	RemoveStoredCardFile(root, brand)
	if _, err := os.Stat(brand); err != nil {
		t.Fatal("brand path must not be deleted")
	}
	RemoveStoredCardFile(root, "/etc/passwd")
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
