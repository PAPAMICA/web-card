package signature

import "strings"

var bookingCalendarPrefixes = []string{"📅", "🗓️", "🗓", "📆", "🗒️"}

// prepareBookingLabel returns the visible label and whether to render the PNG calendar icon.
// A leading calendar emoji in a stored label suppresses the icon to avoid duplicates.
func prepareBookingLabel(label string) (display string, showIcon bool) {
	label = strings.TrimSpace(label)
	for _, p := range bookingCalendarPrefixes {
		if strings.HasPrefix(label, p) {
			return strings.TrimSpace(label[len(p):]), false
		}
	}
	return label, true
}
