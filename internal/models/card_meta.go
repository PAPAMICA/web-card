package models

type CardProfile string

const (
	ProfilePersonal      CardProfile = "personal"
	ProfileProfessional  CardProfile = "professional"
)

type OrgBrand struct {
	LogoURL       string `json:"logo_url,omitempty"`
	Color1        string `json:"color1,omitempty"`
	Color2        string `json:"color2,omitempty"`
	FontFamily    string `json:"font_family,omitempty"`
	LegalFooter   string `json:"legal_footer,omitempty"`
	SignatureHTML string `json:"signature_html,omitempty"`
	CardTheme     string `json:"card_theme,omitempty"`
}