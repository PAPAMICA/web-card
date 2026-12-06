// Package carddata owns the editable card model stored in contact_cards.data.
//
// The JSON keeps the historical flat json_data keys (numbers_mobile, email, venue2…)
// in sync so that legacy consumers keep working, and adds structured lists
// (phones, emails, addresses, links) used by the editor, the renderers and the
// vCard builder.
package carddata

type Phone struct {
	Type  string `json:"type"`
	Value string `json:"value"`
	Label string `json:"label,omitempty"`
}

type Email struct {
	Type  string `json:"type"`
	Value string `json:"value"`
	Label string `json:"label,omitempty"`
}

type Address struct {
	Type         string `json:"type"`
	Label        string `json:"label,omitempty"`
	Venue        string `json:"venue,omitempty"`
	Street       string `json:"street,omitempty"`
	StreetNumber string `json:"street_number,omitempty"`
	POBox        string `json:"pobox,omitempty"`
	Ext          string `json:"ext,omitempty"`
	Zip          string `json:"zip,omitempty"`
	City         string `json:"city,omitempty"`
	State        string `json:"state,omitempty"`
	Country      string `json:"country,omitempty"`
}

func (a Address) Empty() bool {
	return a.Venue == "" && a.Street == "" && a.StreetNumber == "" && a.POBox == "" && a.Ext == "" &&
		a.Zip == "" && a.City == "" && a.State == "" && a.Country == ""
}

type Link struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

type Channel struct {
	InputPrefixLabel string `json:"input_prefix_label"`
	Link             string `json:"link"`
	Label            string `json:"label"`
	Name             string `json:"name"`
}

var PhoneTypes = []string{"mobile", "work", "home", "fax", "other"}
var EmailTypes = []string{"work", "home", "other"}
var AddressTypes = []string{"work", "home", "other"}

func oneOf(v string, list []string, def string) string {
	for _, x := range list {
		if v == x {
			return v
		}
	}
	return def
}

// Themes accepted for cards. "legacy" is the historical Classic renderer.
var Themes = []string{"legacy", "modern", "minimal", "bold", "elegant", "aurora"}

func ValidTheme(t string) bool {
	for _, x := range Themes {
		if x == t {
			return true
		}
	}
	return false
}

var Fonts = []string{"system", "inter", "source-serif", "jetbrains", "poppins", "playfair"}

func ValidFont(f string) bool {
	for _, x := range Fonts {
		if x == f {
			return true
		}
	}
	return false
}
