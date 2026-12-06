package httpapi

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/store"
)

func (e *env) seedOrgCard(t testingT, ownerEmail string, orgName string) (orgID, cardID, userID uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	owner, _ := e.user(ownerEmail, false)
	org, err := e.st.CreateOrganization(ctx, orgName)
	mustT(t, err)
	mustT(t, e.st.AddOrgMember(ctx, org.ID, owner.ID, models.RoleOwner))
	card, err := e.st.CreateCard(ctx, store.NewCard{OrgID: org.ID, PublicID: uuid.NewString(), Data: json.RawMessage(`{"firstname":"Test"}`), OwnerID: &owner.ID, Theme: "modern"})
	mustT(t, err)
	return org.ID, card.ID, owner.ID
}

type testingT interface {
	Helper()
	Fatal(...interface{})
}

func mustT(t testingT, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestAdminDesignCloneMoveApply(t *testing.T) {
	e := newEnv(t)
	_, adminC := e.user("admin@test", true)
	orgA, cardA, ownerA := e.seedOrgCard(t, "a@test", "Org A")
	orgB, cardB, _ := e.seedOrgCard(t, "b@test", "Org B")
	_, memberC := e.user("member@test", false)

	orgID := orgA
	d, err := e.st.CreateDesign(context.Background(), store.Design{
		OwnerUserID:    ownerA,
		OrganizationID: &orgID,
		Name:           "Corporate",
		Theme:          "modern",
		ColorMode:      "light",
		Color1:         "#112233",
		Color2:         "#445566",
		FontFamily:     "system",
	})
	mustT(t, err)
	mustT(t, e.st.ApplyDesign(context.Background(), cardA, d))

	// Non super-admin forbidden
	expect(t, e.do("POST", "/api/admin/designs/"+d.ID.String()+"/clone", map[string]string{"target_org_id": orgB.String()}, withCookie(memberC)), 403, "member clone")

	var cloned adminDesignView
	rec := e.do("POST", "/api/admin/designs/"+d.ID.String()+"/clone", map[string]string{"target_org_id": orgB.String()}, withCookie(adminC))
	expect(t, rec, 201, "clone")
	decode(t, rec, &cloned)
	if cloned.OrganizationID != orgB.String() || cloned.Name != "Corporate" {
		t.Fatalf("clone org/name: %+v", cloned)
	}
	if cloned.ID == d.ID {
		t.Fatal("clone should have new id")
	}

	// Move to org B: card A keeps a copy in org A
	rec = e.do("POST", "/api/admin/designs/"+d.ID.String()+"/move", map[string]string{"target_org_id": orgB.String()}, withCookie(adminC))
	expect(t, rec, 200, "move")
	var moved adminDesignView
	decode(t, rec, &moved)
	if moved.OrganizationID != orgB.String() {
		t.Fatalf("moved org: %+v", moved)
	}
	cardAfter, err := e.st.GetCard(context.Background(), cardA)
	mustT(t, err)
	if cardAfter.DesignID == nil || *cardAfter.DesignID == d.ID {
		t.Fatalf("source card should reference leftover copy, got %v", cardAfter.DesignID)
	}
	leftover, err := e.st.GetDesign(context.Background(), *cardAfter.DesignID)
	mustT(t, err)
	if leftover.OrganizationID == nil || *leftover.OrganizationID != orgA {
		t.Fatalf("leftover org: %+v", leftover.OrganizationID)
	}

	// Bulk apply across orgs (design now in B, cardB same org, cardA different)
	rec = e.do("POST", "/api/admin/designs/"+d.ID.String()+"/apply", map[string]interface{}{
		"card_ids": []string{cardA.String(), cardB.String()},
	}, withCookie(adminC))
	expect(t, rec, 200, "apply")
	var applyRes struct {
		Applied int `json:"applied"`
	}
	decode(t, rec, &applyRes)
	if applyRes.Applied != 2 {
		t.Fatalf("applied count %d", applyRes.Applied)
	}
	cardA2, _ := e.st.GetCard(context.Background(), cardA)
	cardB2, _ := e.st.GetCard(context.Background(), cardB)
	if cardA2.Theme != "modern" || cardB2.Theme != "modern" {
		t.Fatal("theme not applied")
	}
	if cardA2.DesignID == nil || cardB2.DesignID == nil || *cardA2.DesignID == *cardB2.DesignID {
		t.Fatal("cross-org apply should use per-org design copies")
	}

	expect(t, e.do("GET", "/api/admin/designs?org_id="+orgB.String(), nil, withCookie(memberC)), 403, "member list")
	listRec := e.do("GET", "/api/admin/designs?org_id="+orgB.String(), nil, withCookie(adminC))
	expect(t, listRec, 200, "list")
	var list []adminDesignView
	decode(t, listRec, &list)
	if len(list) == 0 {
		t.Fatal("expected designs in org B")
	}
}
