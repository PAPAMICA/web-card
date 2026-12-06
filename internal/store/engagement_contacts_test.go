package store

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/testutil"
)

func TestContactSummaryMemberScope(t *testing.T) {
	ctx := context.Background()
	pool := testutil.MigratedDB(t)
	st := New(pool)

	owner, _, err := st.EnsureUser(ctx, "owner-scope@example.com", "Owner")
	if err != nil {
		t.Fatal(err)
	}
	member, _, err := st.EnsureUser(ctx, "member-scope@example.com", "Member")
	if err != nil {
		t.Fatal(err)
	}
	org, err := st.CreateOrganization(ctx, "Scope Org")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddOrgMember(ctx, org.ID, owner.ID, models.RoleOwner); err != nil {
		t.Fatal(err)
	}
	if err := st.AddOrgMember(ctx, org.ID, member.ID, models.RoleMember); err != nil {
		t.Fatal(err)
	}

	cardA, err := st.CreateCard(ctx, NewCard{OrgID: org.ID, PublicID: uuid.NewString(), Data: json.RawMessage(`{}`), OwnerID: &owner.ID})
	if err != nil {
		t.Fatal(err)
	}
	cardB, err := st.CreateCard(ctx, NewCard{OrgID: org.ID, PublicID: uuid.NewString(), Data: json.RawMessage(`{}`), OwnerID: &member.ID})
	if err != nil {
		t.Fatal(err)
	}

	payload := map[string]interface{}{"email": "x@y.z"}
	if _, err := st.CreateLead(ctx, org.ID, cardA.ID, payload, "c", "v1", "fr"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateLead(ctx, org.ID, cardB.ID, payload, "c", "v1", "fr"); err != nil {
		t.Fatal(err)
	}

	ownerSum, err := st.ContactSummary(ctx, org.ID, owner.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if ownerSum.Total != 2 || ownerSum.Unseen != 2 {
		t.Fatalf("owner summary: %+v", ownerSum)
	}

	memberScope := []uuid.UUID{uuid.Nil, cardB.ID}
	memberSum, err := st.ContactSummary(ctx, org.ID, member.ID, memberScope)
	if err != nil {
		t.Fatal(err)
	}
	if memberSum.Total != 1 || memberSum.Unseen != 1 {
		t.Fatalf("member summary: %+v", memberSum)
	}

	if err := st.MarkContactsSeen(ctx, org.ID, member.ID); err != nil {
		t.Fatal(err)
	}
	memberSum, err = st.ContactSummary(ctx, org.ID, member.ID, memberScope)
	if err != nil {
		t.Fatal(err)
	}
	if memberSum.Unseen != 0 {
		t.Fatalf("expected no unseen after mark seen: %+v", memberSum)
	}
}
