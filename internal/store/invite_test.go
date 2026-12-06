package store_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/db"
	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/store"
)

func TestInvitationRoleInvalid(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL non défini")
	}
	ctx := context.Background()
	pool, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	files, _ := db.LoadMigrationsFromDir("../../migrations")
	if err := db.Migrate(ctx, pool, files); err != nil {
		t.Fatal(err)
	}
	st := store.New(pool)
	org, err := st.CreateOrganization(ctx, "inv-"+uuid.NewString()[:6])
	if err != nil {
		t.Fatal(err)
	}
	adminEmail := "admin-" + uuid.NewString() + "@test"
	admin, err := st.CreateUser(ctx, adminEmail, adminEmail)
	if err != nil {
		t.Fatal(err)
	}
	err = st.CreateInvitation(ctx, org.ID, "x@test", models.OrgRole("hacker"), "hash", time.Now().Add(time.Hour), admin.ID)
	if err == nil {
		t.Fatal("expected role error")
	}
}