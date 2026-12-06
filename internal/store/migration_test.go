package store_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/auth"
	"github.com/PAPAMICA/web-card/internal/carddata"
	"github.com/PAPAMICA/web-card/internal/db"
	"github.com/PAPAMICA/web-card/internal/importlegacy"
	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/store"
	"github.com/PAPAMICA/web-card/internal/testutil"
)

const (
	legacyID   = "ee4238e6e-b453-4425-ke74-ca60271302f9"
	legacyID2  = "k74238e6e-b453-4425-ke74-ca602713b1f7"
	templateID = "template"
	uuidCard   = "550e8400-e29b-41d4-a716-446655440000"
)

// seedCurrentMain applies migrations 001–005 (schema of main @71a830c) and inserts
// data the way the current production does, including cards imported by
// `webcard import-legacy`.
func seedCurrentMain(t *testing.T) (*store.Store, map[string]string) {
	t.Helper()
	pool := testutil.EmptyDB(t)
	ctx := context.Background()
	if err := db.Migrate(ctx, pool, testutil.Migrations(t, "005_security_public_id_vcard.sql")); err != nil {
		t.Fatalf("migrations 001-005: %v", err)
	}
	vcfDir := t.TempDir()
	vcfPath := filepath.Join(vcfDir, "original.vcf")
	orig, err := os.ReadFile(filepath.Join(testutil.RepoRoot(), "internal", "testdata", "legacy", legacyID, "vcard.vcf"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(vcfPath, orig, 0o644); err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{"vcf": vcfPath}
	q := func(sql string, args ...interface{}) string {
		var id string
		if err := pool.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		return id
	}
	ids["admin"] = q(`INSERT INTO users (email, is_super_admin) VALUES ('admin@example.com', true) RETURNING id`)
	ids["owner"] = q(`INSERT INTO users (email, display_name) VALUES ('owner@example.com', 'Owner') RETURNING id`)
	ids["editor"] = q(`INSERT INTO users (email) VALUES ('editor@example.com') RETURNING id`)
	ids["org"] = q(`INSERT INTO organizations (name, plan_id) VALUES ('Importé', 'free') RETURNING id`)
	ids["org2"] = q(`INSERT INTO organizations (name, plan_id, brand) VALUES ('ACME', 'business', '{"color1":"#112233","card_theme":"modern"}') RETURNING id`)
	for _, m := range [][]string{{ids["org"], ids["owner"], "owner"}, {ids["org2"], ids["owner"], "owner"}, {ids["org2"], ids["editor"], "editor"}} {
		if _, err := pool.Exec(ctx, `INSERT INTO organization_members (organization_id, user_id, role) VALUES ($1, $2, $3)`, m[0], m[1], m[2]); err != nil {
			t.Fatal(err)
		}
	}
	legacyData := `{"firstname":"Jean","lastname":"Dupont","numbers_mobile":"+33 6 11 22 33 44","email":"jean@example.com","company":"Dupont SARL","venue":"Siège","street":"rue de la Paix","street_number":"1","zip":"75002","city":"Paris","country":"France","bio":"Bonjour","avatar":"/` + legacyID + `/assets/avatar.png","code":{"channels":[{"name":"LinkedIn","link":"https://linkedin.com/in/jd","label":"","input_prefix_label":"URL"}]}}`
	ids["legacy"] = q(`INSERT INTO contact_cards (organization_id, public_id, theme, color1, color2, data, original_vcard_path, vcard_pristine, wallet)
		VALUES ($1, $2, 'legacy', '#0288d1', '#64b5f6', $3, $4, true, '{"theme":"classic"}') RETURNING id`, ids["org"], legacyID, legacyData, vcfPath)
	ids["legacy2"] = q(`INSERT INTO contact_cards (organization_id, public_id, theme, data, vcard_pristine) VALUES ($1, $2, 'legacy', '{"firstname":"Zoé"}', false) RETURNING id`, ids["org"], legacyID2)
	ids["template"] = q(`INSERT INTO contact_cards (organization_id, public_id, theme, data) VALUES ($1, 'template', 'legacy', '{"firstname":"Modèle"}') RETURNING id`, ids["org"])
	ids["app"] = q(`INSERT INTO contact_cards (organization_id, public_id, theme, data, owner_user_id, slug, profile, font_family)
		VALUES ($1, $2, 'bold', '{"firstname":"Alice","email":"alice@acme.test"}', $3, 'alice', 'personal', 'inter') RETURNING id`, ids["org2"], uuidCard, ids["editor"])
	ids["lead"] = q(`INSERT INTO lead_submissions (organization_id, card_id, payload, consent_text) VALUES ($1, $2, '{"email":"lead@x.test","name":"Lead"}', 'J''accepte') RETURNING id`, ids["org2"], ids["app"])
	q(`INSERT INTO org_contacts (organization_id, lead_id, data) VALUES ($1, $2, '{"email":"lead@x.test","name":"Lead"}') RETURNING id`, ids["org2"], ids["lead"])
	q(`INSERT INTO analytics_events (organization_id, card_id, event_type) VALUES ($1, $2, 'card.view') RETURNING id`, ids["org2"], ids["app"])
	ids["invite_token"] = "pending-invitation-token"
	q(`INSERT INTO invitations (organization_id, email, role, token_hash, expires_at, created_by) VALUES ($1, 'new@example.com', 'editor', $2, now() + interval '3 days', $3) RETURNING id`,
		ids["org2"], auth.HashToken(ids["invite_token"]), ids["admin"])
	q(`INSERT INTO sessions (user_id, token_hash, expires_at) VALUES ($1, 'old-session', now() + interval '1 day') RETURNING id`, ids["owner"])
	q(`INSERT INTO org_webhooks (organization_id, url, secret) VALUES ($1, 'https://hooks.example/x', 'enc') RETURNING id`, ids["org2"])

	if err := db.Migrate(ctx, pool, testutil.Migrations(t, "")); err != nil {
		t.Fatalf("migration 006 on current-main data: %v", err)
	}
	// Running the migrator again is a no-op.
	if err := db.Migrate(ctx, pool, testutil.Migrations(t, "")); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	return store.New(pool), ids
}

func TestMigrationKeepsCurrentMainData(t *testing.T) {
	st, ids := seedCurrentMain(t)
	ctx := context.Background()

	for _, pid := range []string{legacyID, legacyID2, templateID} {
		c, err := st.GetCardByPublicID(ctx, pid)
		if err != nil {
			t.Fatalf("%s: %v", pid, err)
		}
		if c.Source != models.SourceLegacyImport || c.Theme != "legacy" || !c.Live() {
			t.Fatalf("%s: source=%s theme=%s live=%v", pid, c.Source, c.Theme, c.Live())
		}
	}
	legacy, _ := st.GetCardByPublicID(ctx, legacyID)
	if !legacy.VcardPristine || legacy.OriginalVcard == nil || *legacy.OriginalVcard != ids["vcf"] {
		t.Fatalf("legacy vCard state lost: %+v", legacy)
	}
	d := carddata.Parse(legacy.Data)
	if carddata.Str(d, "firstname") != "Jean" || carddata.Str(d, "street") != "rue de la Paix" {
		t.Fatalf("legacy data altered: %s", legacy.Data)
	}
	app, err := st.GetCardBySlug(ctx, "alice")
	if err != nil || app.Source != models.SourceApp || app.Theme != "bold" || app.FontFamily != "inter" || app.Profile != "personal" {
		t.Fatalf("app card: %+v %v", app, err)
	}

	// The legacy owner/editor enum values keep working, and 'member' is new.
	ownerID := mustUUID(t, ids["owner"])
	editorID := mustUUID(t, ids["editor"])
	org2 := mustUUID(t, ids["org2"])
	if role, ok, err := st.UserOrgRole(ctx, org2, editorID); err != nil || !ok || role != models.RoleEditor {
		t.Fatalf("editor role: %v %v %v", role, ok, err)
	}
	cards, err := st.ListCardsForUser(ctx, ownerID)
	if err != nil || len(cards) != 4 {
		t.Fatalf("owner should see 4 cards, got %d (%v)", len(cards), err)
	}

	// Existing sessions survive.
	if u, err := st.GetSessionUser(ctx, "old-session"); err != nil || u.ID != ownerID {
		t.Fatalf("session: %v", err)
	}

	// Leads are linked to their card by the backfill.
	contacts, err := st.ListContacts(ctx, org2, nil, nil, "")
	if err != nil || len(contacts) != 1 || contacts[0].CardID == nil || contacts[0].CardID.String() != ids["app"] {
		t.Fatalf("contacts backfill: %+v %v", contacts, err)
	}

	// A pending invitation created before the upgrade can still be accepted.
	u, orgID, err := st.AcceptInvitation(ctx, auth.HashToken(ids["invite_token"]))
	if err != nil || u.Email != "new@example.com" || orgID != org2 {
		t.Fatalf("accept old invitation: %v", err)
	}
	if _, err := st.CreateInvitation(ctx, org2, "member@example.com", models.RoleMember, auth.HashToken("x"), time.Now().Add(time.Hour), ownerID); err != nil {
		t.Fatalf("member invitation: %v", err)
	}

	// Brand JSON written by the previous version is still readable.
	b, err := st.GetOrgBrand(ctx, org2)
	if err != nil || b.Color1 != "#112233" || b.CardTheme != "modern" {
		t.Fatalf("brand: %+v %v", b, err)
	}

	// Webhook rows are preserved.
	if u, _, err := st.GetOrgWebhook(ctx, org2); err != nil || u != "https://hooks.example/x" {
		t.Fatalf("webhook: %v %v", u, err)
	}
}

func TestImportLegacyIsCompatibleAndIdempotent(t *testing.T) {
	st, _ := seedCurrentMain(t)
	ctx := context.Background()
	uploads := t.TempDir()
	dir := filepath.Join(testutil.RepoRoot(), "internal", "testdata", "legacy")

	rep, err := importlegacy.Run(ctx, st, importlegacy.Options{Dir: dir, UploadDir: uploads, OrgName: "Importé"})
	if err != nil || len(rep.Errors) > 0 {
		t.Fatalf("import: %+v %v", rep, err)
	}
	if len(rep.Imported) != 3 {
		t.Fatalf("expected 3 imported cards, got %v", rep.Imported)
	}
	c, err := st.GetCardByPublicID(ctx, legacyID)
	if err != nil {
		t.Fatal(err)
	}
	if c.OriginalVcard == nil || !strings.HasPrefix(*c.OriginalVcard, uploads) {
		t.Fatalf("original vcard not copied: %v", c.OriginalVcard)
	}
	// Re-import must not duplicate cards.
	if _, err := importlegacy.Run(ctx, st, importlegacy.Options{Dir: dir, UploadDir: uploads, OrgName: "Importé"}); err != nil {
		t.Fatal(err)
	}
	all, err := st.ListLegacyCards(ctx)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	for _, x := range all {
		seen[x.PublicID]++
	}
	for id, n := range seen {
		if n != 1 {
			t.Fatalf("%s present %d times", id, n)
		}
	}

	// After an edit in the user space, a re-import keeps the user's data.
	var d map[string]interface{}
	_ = json.Unmarshal(c.Data, &d)
	d["firstname"] = "Édité"
	raw, _ := json.Marshal(d)
	if err := st.UpdateCard(ctx, c.ID, store.CardUpdate{Label: c.Label, Theme: c.Theme, ColorMode: c.ColorMode, Color1: c.Color1, Color2: c.Color2,
		Data: raw, Wallet: c.Wallet, Slug: c.Slug, Profile: c.Profile, FontFamily: c.FontFamily}); err != nil {
		t.Fatal(err)
	}
	if _, err := importlegacy.Run(ctx, st, importlegacy.Options{Dir: dir, UploadDir: uploads, OrgName: "Importé"}); err != nil {
		t.Fatal(err)
	}
	c2, _ := st.GetCardByPublicID(ctx, legacyID)
	if carddata.Str(carddata.Parse(c2.Data), "firstname") != "Édité" {
		t.Fatal("re-import overwrote user edits")
	}
}

func mustUUID(t *testing.T, s string) uuid.UUID {
	t.Helper()
	id, err := uuid.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return id
}
