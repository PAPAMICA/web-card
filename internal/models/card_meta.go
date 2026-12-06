package models

type CardProfile string

const (
	ProfilePersonal     CardProfile = "personal"
	ProfileProfessional CardProfile = "professional"
)

const (
	LogoModeOrg  = "org"
	LogoModeNone = "none"
)

// OrgBrand is the organisation template applied to member cards.
type OrgBrand struct {
	Theme       string `json:"theme,omitempty"`
	Color1      string `json:"color1,omitempty"`
	Color2      string `json:"color2,omitempty"`
	FontFamily  string `json:"font_family,omitempty"`
	Company     string `json:"company,omitempty"`
	Website     string `json:"website,omitempty"`
	LogoURL     string `json:"logo_url,omitempty"`
	LogoDarkURL string `json:"logo_dark_url,omitempty"`
	LegalFooter string `json:"legal_footer,omitempty"`
	// Locks force the corresponding fields on every member card.
	LockTheme   bool `json:"lock_theme,omitempty"`
	LockColors  bool `json:"lock_colors,omitempty"`
	LockFont    bool `json:"lock_font,omitempty"`
	LockCompany bool `json:"lock_company,omitempty"`
	LockLogo    bool `json:"lock_logo,omitempty"`

	// Legacy fields kept for compatibility with brand JSON written by earlier versions.
	CardTheme     string `json:"card_theme,omitempty"`
	SignatureHTML string `json:"signature_html,omitempty"`
}
