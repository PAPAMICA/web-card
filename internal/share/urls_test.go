package share

import "testing"

func TestCanonicalURLs(t *testing.T) {
	base := "https://web-card.fr"
	id := "11111111-1111-1111-1111-111111111111"
	if got := CardURL(base, id, ""); got != base+"/"+id+"/" {
		t.Fatalf("uuid url: %s", got)
	}
	if got := CardURL(base, id, "ada-lovelace"); got != base+"/card/ada-lovelace" {
		t.Fatalf("slug url: %s", got)
	}
	if got := PermanentURL(base, id); got != base+"/"+id+"/" {
		t.Fatalf("permanent: %s", got)
	}
	if got := EmbedURL(base, id, "ada-lovelace"); got != base+"/card/ada-lovelace/embed" {
		t.Fatalf("embed slug: %s", got)
	}
	if got := EmbedURL(base, id, ""); got != base+"/"+id+"/embed" {
		t.Fatalf("embed uuid: %s", got)
	}
	if got := VCardURL(base, id, "ada-lovelace"); got != base+"/card/ada-lovelace/vcard.vcf" {
		t.Fatalf("vcard slug: %s", got)
	}
}
