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
	PublicID       uuid.UUID       `json:"public_id"`
	Slug           *string         `json:"slug,omitempty"`
	Theme          CardTheme       `json:"theme"`
	ColorMode      string          `json:"color_mode"`
	Color1         string          `json:"color1"`
	Color2         string          `json:"color2"`
	Data           json.RawMessage `json:"data"`
	Wallet         json.RawMessage `json:"wallet"`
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