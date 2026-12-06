package webhook

import (
	"net"
	"testing"
	"time"
)

func TestForbiddenAddresses(t *testing.T) {
	for _, s := range []string{
		"127.0.0.1", "10.1.2.3", "172.16.0.1", "192.168.1.1", "169.254.169.254", "100.65.1.2",
		"0.0.0.0", "::1", "fe80::1", "fd00::1", "::ffff:127.0.0.1", "64:ff9b::a00:1", "224.0.0.1",
	} {
		if !ipForbidden(net.ParseIP(s)) {
			t.Fatalf("%s must be forbidden", s)
		}
	}
	if ipForbidden(net.ParseIP("93.184.216.34")) {
		t.Fatal("public address rejected")
	}
}

func TestValidateWebhookURL(t *testing.T) {
	old := Resolver
	defer func() { Resolver = old }()
	Resolver = func(host string) ([]net.IP, error) {
		if host == "rebind.example" {
			return []net.IP{net.ParseIP("93.184.216.34"), net.ParseIP("10.0.0.1")}, nil
		}
		return []net.IP{net.ParseIP("93.184.216.34")}, nil
	}
	for _, bad := range []string{
		"http://hooks.example/x", "https://user:pw@hooks.example/x", "https://127.0.0.1/x",
		"https://localhost/x", "https://rebind.example/x", "https://hooks.example:22/x", "ftp://hooks.example",
		"https://[::1]/x", "https://metadata.google.internal/x",
	} {
		if _, err := ValidateWebhookURL(bad); err == nil {
			t.Fatalf("%s accepted", bad)
		}
	}
	if _, err := ValidateWebhookURL("https://hooks.example/webcard"); err != nil {
		t.Fatal(err)
	}
}

func TestSignVerify(t *testing.T) {
	b := []byte(`{"event":"lead.created"}`)
	now := time.Unix(1_800_000_000, 0)
	ts := "1800000000"
	sig := Sign(ts, b, "secret")
	if !Verify(ts, b, "secret", sig, now) || Verify(ts, b, "other", sig, now) {
		t.Fatal("signature mismatch")
	}
	if Verify("1800000001", b, "secret", sig, now) {
		t.Fatal("signature must cover the timestamp")
	}
	if Verify(ts, b, "secret", sig, now.Add(MaxSkew+time.Second)) {
		t.Fatal("old timestamp must be rejected")
	}
}
