package legacyjson

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseTemplateJSON(t *testing.T) {
	p := filepath.Join("..", "..", "legacy", "json_data.js")
	data, c1, c2, err := ParseFile(p)
	if err != nil {
		b, _ := os.ReadFile(p)
		body, errB := jsObjectToJSON(string(b))
		if errB != nil {
			t.Fatal(errB)
		}
		t.Log(body)
		t.Fatal(err)
	}
	if c1 == "" || c2 == "" {
		t.Fatalf("couleurs attendues, got %q %q", c1, c2)
	}
	if data.Email == "" && data.Firstname == "" {
		t.Log("template avec placeholders — ok")
	}
}
