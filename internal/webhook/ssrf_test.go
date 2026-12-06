package webhook

import (
	"net"
	"testing"
)

func TestValidateWebhookRejectsUnspecified(t *testing.T) {
	if _, err := ValidateWebhookURL("https://0.0.0.0/hook"); err == nil {
		t.Fatal("expected reject 0.0.0.0")
	}
}

func TestIpForbiddenCGNAT(t *testing.T) {
	if !ipForbidden(net.ParseIP("100.65.1.2")) {
		t.Fatal("CGNAT doit être refusée")
	}
}