package signature

import "testing"

func TestPrepareBookingLabelEmojiSuppressesIcon(t *testing.T) {
	label, show := prepareBookingLabel("📅 Prendre RDV")
	if show || label != "Prendre RDV" {
		t.Fatalf("emoji prefix should hide icon and strip label, got %q show=%v", label, show)
	}
	label, show = prepareBookingLabel("Prendre RDV")
	if !show || label != "Prendre RDV" {
		t.Fatalf("plain label keeps icon, got %q show=%v", label, show)
	}
}
