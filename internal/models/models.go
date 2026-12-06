package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type OrgRole string

const (
	RoleOwner  OrgRole = "owner"
	RoleEditor OrgRole = "editor"
)

type CardTheme string

const (
	ThemeLegacy CardTheme = "legacy"
	ThemeModern CardTheme = "modern"
	ThemeMinimal CardTheme = "minimal"
	ThemeBold   CardTheme = "bold"
)

type User struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	DisplayName  string    `json:"display_name"`
	IsSuperAdmin bool      `json:"is_super_admin"`
	CreatedAt    time.Time `json:"created_at"`
}

type Organization struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	PlanID    string    `json:"plan_id"`
	CreatedAt time.Time `json:"created_at"`
}

type OrganizationMember struct {
	OrganizationID uuid.UUID
	UserID         uuid.UUID
	Role           OrgRole
}

type ContactCard struct {
	ID             uuid.UUID       `json:"id"`
	OrganizationID uuid.UUID       `json:"organization_id"`
	PublicID       string          `json:"public_id"`
	OriginalVcard  *string         `json:"original_vcard_path,omitempty"`
	VcardPristine  bool            `json:"vcard_pristine"`
	Slug           *string         `json:"slug,omitempty"`
	Theme          CardTheme       `json:"theme"`
	ColorMode      string          `json:"color_mode"`
	Color1         string          `json:"color1"`
	Color2         string          `json:"color2"`
	Data           json.RawMessage `json:"data"`
	Wallet         json.RawMessage `json:"wallet"`
	Profile        CardProfile     `json:"profile"`
	OwnerUserID    *uuid.UUID      `json:"owner_user_id,omitempty"`
	FontFamily     string          `json:"font_family"`
	VideoURL       *string         `json:"video_url,omitempty"`
	AvatarPath     *string         `json:"avatar_path,omitempty"`
	WelcomePath    *string         `json:"welcome_path,omitempty"`
	ViewCount      int64           `json:"view_count"`
	DownloadCount  int64           `json:"download_count"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// CardData mirrors legacy json_data fields used by the editor and public renderer.
type CardData struct {
	ShowDirections bool                   `json:"show_directions"`
	ShowPreview    interface{}            `json:"showPreview"`
	Sharing        bool                   `json:"sharing"`
	URL            string                 `json:"url"`
	Firstname      string                 `json:"firstname"`
	Lastname       string                 `json:"lastname"`
	NumbersMobile  string                 `json:"numbers_mobile"`
	NumbersPhone   string                 `json:"numbers_phone"`
	NumbersFax     string                 `json:"numbers_fax"`
	Email          string                 `json:"email"`
	Company        string                 `json:"company"`
	Job            string                 `json:"job"`
	Venue          string                 `json:"venue"`
	Street         string                 `json:"street"`
	StreetNumber   string                 `json:"street_number"`
	State          string                 `json:"state"`
	City           string                 `json:"city"`
	Zip            string                 `json:"zip"`
	Country        string                 `json:"country"`
	Venue2         string                 `json:"venue2"`
	Street2        string                 `json:"street2"`
	StreetNumber2  string                 `json:"street_number2"`
	City2          string                 `json:"city2"`
	State2         string                 `json:"state2"`
	Zip2           string                 `json:"zip2"`
	Country2       string                 `json:"country2"`
	Venue3         string                 `json:"venue3"`
	Street3        string                 `json:"street3"`
	StreetNumber3  string                 `json:"street_number3"`
	City3          string                 `json:"city3"`
	State3         string                 `json:"state3"`
	Zip3           string                 `json:"zip3"`
	Country3       string                 `json:"country3"`
	Form           json.RawMessage        `json:"form,omitempty"`
	Website        string                 `json:"website"`
	Bio            string                 `json:"bio"`
	Avatar         string                 `json:"avatar"`
	AvatarExtra    map[string]interface{} `json:"avatar_extra"`
	WelcomeScreen  string                 `json:"welcome_screen"`
	WelcomeExtra   map[string]interface{} `json:"welcome_extra"`
	Code           struct {
		Channels []SocialChannel `json:"channels"`
	} `json:"code"`
}

type SocialChannel struct {
	InputPrefixLabel string `json:"input_prefix_label"`
	Link             string `json:"link"`
	Label            string `json:"label"`
	Name             string `json:"name"`
}

func DefaultCardData() CardData {
	d := CardData{
		ShowDirections: false,
		ShowPreview:    1,
		Sharing:        true,
		Avatar:         "img/logo.png",
		AvatarExtra:    map[string]interface{}{"zoom": 100, "background": "#ffffff"},
		WelcomeScreen:  "img/logo.png",
		WelcomeExtra:   map[string]interface{}{"zoom": 50, "background": "#ffffff"},
	}
	return d
}