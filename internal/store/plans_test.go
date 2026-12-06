package store_test

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/db"
	"github.com/PAPAMICA/web-card/internal/store"
)

func TestOrgQuota(t *testing.T) {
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
	files, err := db.LoadMigrationsFromDir("../../migrations")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, pool, files); err != nil {
		t.Fatal(err)
	}
	st := store.New(pool)
	org, err := st.CreateOrganization(ctx, "quota-"+uuid.NewString()[:6])
	if err != nil {
		t.Fatal(err)
	}
	q, err := st.OrgQuota(ctx, org.ID)
	if err != nil {
		t.Fatal(err)
	}
	if q.MaxCards < 1 || !q.CanCreate {
		t.Fatalf("quota inattendu: %+v", q)
	}
}