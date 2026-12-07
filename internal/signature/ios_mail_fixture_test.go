package signature

import (
	"os"
	"strings"
	"testing"
)

func TestIOSMailReceivedFixtureDocumentsRewrite(t *testing.T) {
	raw, err := os.ReadFile("testdata/ios-mail-received.html")
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, need := range []string{
		`face="UICTFontTextStyleBody"`,
		"font-size: 22.666666px",
		"line-height: 14px",
		`width="600"`,
		"transform: scale(",
		"apple-mail-supports-explicit-dark-mode",
	} {
		if !strings.Contains(s, need) {
			t.Fatalf("fixture must keep the iOS Mail rewrite artifact %q", need)
		}
	}
	for _, leak := range []string{"Asseline", "genevois-informatique", "papamica", "606cbb88"} {
		if strings.Contains(strings.ToLower(s), strings.ToLower(leak)) {
			t.Fatalf("fixture is not anonymized: found %q", leak)
		}
	}
}
