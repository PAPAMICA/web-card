package store_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/PAPAMICA/web-card/internal/importlegacy"
	"github.com/PAPAMICA/web-card/internal/testutil"
)

// TestLegacyVCardBytesUnchangedAfterMigrations compares the on-disk vCard of an
// imported fixture card after all forward migrations (including 011); nothing is
// converted automatically.
func TestLegacyVCardBytesUnchangedAfterMigrations(t *testing.T) {
	st, _ := seedCurrentMain(t)
	ctx := context.Background()
	uploads := t.TempDir()
	dir := filepath.Join(testutil.RepoRoot(), "internal", "testdata", "legacy")
	if _, err := importlegacy.Run(ctx, st, importlegacy.Options{Dir: dir, UploadDir: uploads, OrgName: "Importé"}); err != nil {
		t.Fatal(err)
	}
	origFixture, err := os.ReadFile(filepath.Join(dir, legacyID, "vcard.vcf"))
	if err != nil {
		t.Fatal(err)
	}
	c, err := st.GetCardByPublicID(ctx, legacyID)
	if err != nil {
		t.Fatal(err)
	}
	if c.LegacyConvertedTo != nil {
		t.Fatal("legacy card was auto-converted")
	}
	onDisk, err := os.ReadFile(*c.OriginalVcard)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(onDisk, origFixture) {
		t.Fatal("legacy vCard bytes differ from fixture after migrations")
	}
}
