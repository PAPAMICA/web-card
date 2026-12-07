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
	RoleMember OrgRole = "member"
)

func ValidOrgRole(r OrgRole) bool {
	return r == RoleOwner || r == RoleEditor || r == RoleMember
}

type CardTheme = string

const (
	ThemeLegacy CardTheme = "legacy"
)

const (
	SourceApp          = "app"
	SourceLegacyImport = "legacy_import"
	SourceCSVImport    = "csv_import"
)

type User struct {
	ID               uuid.UUID  `json:"id"`
	Email            string     `json:"email"`
	DisplayName      string     `json:"display_name"`
	IsSuperAdmin     bool       `json:"is_super_admin"`
	Locale           string     `json:"locale"`
	NotifyLeadEmails bool       `json:"notify_lead_emails"`
	DisabledAt       *time.Time `json:"disabled_at,omitempty"`
	LastLoginAt      *time.Time `json:"last_login_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

type Organization struct {
	ID         uuid.UUID  `json:"id"`
	Name       string     `json:"name"`
	DisabledAt *time.Time `json:"disabled_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	Role       OrgRole    `json:"role,omitempty"`
	CardCount  int        `json:"card_count"`
	Members    int        `json:"member_count"`
}

type OrgMember struct {
	UserID      uuid.UUID  `json:"user_id"`
	Email       string     `json:"email"`
	DisplayName string     `json:"display_name"`
	Role        OrgRole    `json:"role"`
	JoinedAt    time.Time  `json:"joined_at"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
}

type ContactCard struct {
	ID               uuid.UUID       `json:"id"`
	OrganizationID   uuid.UUID       `json:"organization_id"`
	PublicID         string          `json:"public_id"`
	OriginalVcard    *string         `json:"-"`
	HasOriginal      bool            `json:"has_original_vcard"`
	VcardPristine    bool            `json:"vcard_pristine"`
	Slug             *string         `json:"slug,omitempty"`
	Label            string          `json:"label"`
	Source           string          `json:"source"`
	Theme            CardTheme       `json:"theme"`
	ColorMode        string          `json:"color_mode"`
	Color1           string          `json:"color1"`
	Color2           string          `json:"color2"`
	AccentColor      string          `json:"accent_color"`
	QRStyle          json.RawMessage `json:"qr_style"`
	DesignID         *uuid.UUID      `json:"design_id,omitempty"`
	DesignName       string          `json:"design_name,omitempty"`
	LogoDarkPath     *string         `json:"-"`
	VbgOptions       json.RawMessage `json:"vbg_options"`
	Data             json.RawMessage `json:"data"`
	Wallet           json.RawMessage `json:"wallet"`
	Profile          CardProfile     `json:"profile"`
	OwnerUserID      *uuid.UUID      `json:"owner_user_id,omitempty"`
	FontFamily       string          `json:"font_family"`
	VideoURL         *string         `json:"video_url,omitempty"`
	AvatarPath       *string         `json:"-"`
	WelcomePath      *string         `json:"-"`
	LogoPath         *string         `json:"-"`
	LogoMode         string          `json:"logo_mode"`
	SignatureOptions json.RawMessage `json:"signature_options"`
	SigPhotoPath     *string         `json:"-"`
	SigLogoPath      *string         `json:"-"`
	BannerPath       *string         `json:"-"`
	ViewCount        int64           `json:"view_count"`
	DownloadCount    int64           `json:"download_count"`
	DisabledAt       *time.Time      `json:"disabled_at,omitempty"`
	DeletedAt        *time.Time      `json:"deleted_at,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`

	OrganizationName string     `json:"organization_name,omitempty"`
	OrgDisabledAt    *time.Time `json:"-"`
	OwnerEmail       string     `json:"owner_email,omitempty"`

	LegacyConvertedAt *time.Time `json:"legacy_converted_at,omitempty"`
	LegacyConvertedTo *uuid.UUID `json:"legacy_converted_to,omitempty"`
	LegacyFromID      *uuid.UUID `json:"legacy_from_id,omitempty"`
	PublicURLID       string     `json:"public_url_id,omitempty"`
}

// PublicPathID is the identifier used in public URLs (/id/...). Converted v2 cards
// keep the historical legacy public id for QR codes and printed links.
func (c *ContactCard) PublicPathID() string {
	if c.PublicURLID != "" {
		return c.PublicURLID
	}
	return c.PublicID
}

func (c *ContactCard) IsLegacyConverted() bool {
	return c.LegacyConvertedTo != nil
}

func (c *ContactCard) IsLegacy() bool { return c.Source == SourceLegacyImport }

// Live reports whether the card is publicly reachable.
func (c *ContactCard) Live() bool {
	return c.DisabledAt == nil && c.DeletedAt == nil && c.OrgDisabledAt == nil
}

// CardData mirrors the legacy json_data fields still read by the Classic renderer
// and the Wallet builders. The full editable model lives in internal/carddata.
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
	Venue2         string                 `json:"venue2,omitempty"`
	Street2        string                 `json:"street2,omitempty"`
	StreetNumber2  string                 `json:"street_number2,omitempty"`
	City2          string                 `json:"city2,omitempty"`
	State2         string                 `json:"state2,omitempty"`
	Zip2           string                 `json:"zip2,omitempty"`
	Country2       string                 `json:"country2,omitempty"`
	Venue3         string                 `json:"venue3,omitempty"`
	Street3        string                 `json:"street3,omitempty"`
	StreetNumber3  string                 `json:"street_number3,omitempty"`
	City3          string                 `json:"city3,omitempty"`
	State3         string                 `json:"state3,omitempty"`
	Zip3           string                 `json:"zip3,omitempty"`
	Country3       string                 `json:"country3,omitempty"`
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
