package httpapi

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestReadJSONObjectEmptyAndMalformed(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		var v struct {
			X *string `json:"x"`
		}
		r := http.Request{Body: io.NopCloser(strings.NewReader(""))}
		if err := readJSONObject(&r, &v); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("malformed", func(t *testing.T) {
		var v struct{}
		r := http.Request{Body: io.NopCloser(strings.NewReader(`{`))}
		if err := readJSONObject(&r, &v); err == nil {
			t.Fatal("expected error")
		}
	})
}
