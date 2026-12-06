package share

import (
	"fmt"
	"net/url"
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
	web := CardURL(baseURL, publicID, slug)
	subj := url.QueryEscape("Ma carte de visite")
	body := url.QueryEscape(web)
	return Links{
		Web:      web,
		Email:    fmt.Sprintf("mailto:?subject=%s&body=%s", subj, body),
		SMS:      fmt.Sprintf("sms:?body=%s", body),
		WhatsApp: fmt.Sprintf("https://wa.me/?text=%s", body),
		Embed:    EmbedURL(baseURL, publicID, slug),
		SlugURL:  web,
	}
}
