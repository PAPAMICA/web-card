package share

import "testing"

func TestBuildSlugURL(t *testing.T) {
	links := Build("https://app.example.com", "11111111-1111-1111-1111-111111111111", "mickael")
	if links.Web != "https://app.example.com/card/mickael" {
		t.Fatalf("web %s", links.Web)
	}
	if links.Embed != "https://app.example.com/card/mickael/embed" {
		t.Fatalf("embed %s", links.Embed)
	}
}
