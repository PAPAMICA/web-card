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

func TestStoreCards(t *testing.T) {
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
	org, err := st.CreateOrganization(ctx, "Test-"+uuid.NewString()[:8])
	if err != nil {
		t.Fatal(err)
	}
	raw := []byte(`{"firstname":"Test"}`)
	card, err := st.CreateCard(ctx, org.ID, uuid.New().String(), models.ThemeLegacy, "#000", "#111", raw, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := st.GetCardByPublicID(ctx, card.PublicID)
	if err != nil || got.ID != card.ID {
		t.Fatalf("lecture fiche: %v", err)
	}
	_ = time.Now()
}