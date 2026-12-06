package share

import "strings"

// CardURL is the canonical public URL for a card: custom slug when set,
// otherwise the permanent UUID path.
func CardURL(baseURL, publicID, slug string) string {
	base := strings.TrimRight(baseURL, "/")
	if slug != "" {
		return base + "/card/" + slug
	}
	return base + "/" + publicID + "/"
}

// PermanentURL is the stable UUID-based link, even when a slug is configured.
func PermanentURL(baseURL, publicID string) string {
	return strings.TrimRight(baseURL, "/") + "/" + publicID + "/"
}

// EmbedURL points at the embeddable variant of the canonical card URL.
func EmbedURL(baseURL, publicID, slug string) string {
	return strings.TrimRight(CardURL(baseURL, publicID, slug), "/") + "/embed"
}

// VCardURL is the public download path for the contact file.
func VCardURL(baseURL, publicID, slug string) string {
	return strings.TrimRight(CardURL(baseURL, publicID, slug), "/") + "/vcard.vcf"
}

func slugParam(cSlug *string) string {
	if cSlug != nil {
		return *cSlug
	}
	return ""
}

// CardURLFromSlug is a convenience when only slug pointer is available alongside publicID.
func CardURLFromSlug(baseURL, publicID string, cSlug *string) string {
	return CardURL(baseURL, publicID, slugParam(cSlug))
}
