package share

import (
	"fmt"
	"net/url"
	"strings"
)

type Links struct {
	Web      string `json:"web"`
	Email    string `json:"email"`
	SMS      string `json:"sms"`
	WhatsApp string `json:"whatsapp"`
	Embed    string `json:"embed"`
	SlugURL  string `json:"slug_url,omitempty"`
}

func Build(baseURL, publicID, slug string) Links {
	base := strings.TrimRight(baseURL, "/")
	web := fmt.Sprintf("%s/%s/", base, publicID)
	if slug != "" {
		web = fmt.Sprintf("%s/card/%s", base, slug)
	}
	subj := url.QueryEscape("Ma carte de visite")
	body := url.QueryEscape(web)
	embedBase := strings.TrimSuffix(web, "/")
	if strings.Contains(embedBase, "/card/") {
		embedBase += "/embed"
	} else {
		embedBase += "/embed"
	}
	return Links{
		Web:      web,
		Email:    fmt.Sprintf("mailto:?subject=%s&body=%s", subj, body),
		SMS:      fmt.Sprintf("sms:?body=%s", body),
		WhatsApp: fmt.Sprintf("https://wa.me/?text=%s", body),
		Embed:    embedBase,
		SlugURL:  web,
	}
}
