package carddata

// Default returns the data of a card created from the user space.
func Default() Data {
	return Data{
		"show_directions": true,
		"showPreview":     float64(0),
		"sharing":         true,
		"leads_enabled":   true,
		"seo_index":       false,
		"show_qr":         true,
		"show_wallet":     true,
		"avatar_extra":    map[string]interface{}{"zoom": float64(100), "background": "#ffffff"},
		"welcome_extra":   map[string]interface{}{"zoom": float64(50), "background": "#ffffff"},
		"phones":          []Phone{},
		"emails":          []Email{},
		"addresses":       []Address{},
		"links":           []Link{},
		"code":            map[string]interface{}{"channels": []Channel{}},
	}
}

// DisplayName is the name shown in lists and page titles.
func DisplayName(d Data) string {
	n := Str(d, "firstname")
	if l := Str(d, "lastname"); l != "" {
		if n != "" {
			n += " "
		}
		n += l
	}
	if n == "" {
		n = Str(d, "company")
	}
	return n
}
