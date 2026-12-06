package store

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/testutil"
)

func TestIdentifierTakenAliasesAndLegacy(t *testing.T) {
	ctx := context.Background()
	st := storeFromTest(t)
	org, err := st.CreateOrganization(ctx, "Alias Org")
	if err != nil {
		t.Fatal(err)
	}
	pub := uuid.NewString()
	c, err := st.CreateCard(ctx, NewCard{OrgID: org.ID, PublicID: pub, Data: []byte(`{}`)})
	if err != nil {
		t.Fatal(err)
	}
	taken, err := st.IdentifierTaken(ctx, "old-slug", c.ID)
	if err != nil || taken {
		t.Fatalf("empty alias should be free: %v %v", taken, err)
	}
	if err := st.AddIdentifierAlias(ctx, c.ID, aliasKindSlug, "old-slug"); err != nil {
		t.Fatal(err)
	}
	taken, err = st.IdentifierTaken(ctx, "old-slug", uuid.New())
	if err != nil || !taken {
		t.Fatalf("alias should be taken: %v %v", taken, err)
	}
}

func storeFromTest(t *testing.T) *Store {
	t.Helper()
	return New(testutil.MigratedDB(t))
}
