package httpapi

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/store"
)

func TestLeadNotificationMailEscapesAndI18n(t *testing.T) {
	e := newEnv(t)
	srv := New(e.cfg, e.st, nil)
	at := time.Date(2026, 3, 15, 14, 30, 0, 0, time.UTC)
	m := srv.leadNotificationMail("en", `Card "A"`, map[string]interface{}{
		"name":    "<script>alert(1)</script>",
		"email":   "visitor@example.com",
		"message": "Hello & welcome",
	}, at)
	html := m.HTML()
	if strings.Contains(html, "<script>") {
		t.Fatalf("unescaped script in HTML: %s", html)
	}
	if !strings.Contains(html, "View my contacts") {
		t.Fatalf("expected English button, got: %s", html)
	}
	if !strings.Contains(html, "Received on") {
		t.Fatalf("expected English date line: %s", html)
	}

	mFr := srv.leadNotificationMail("fr", "Ma carte", map[string]interface{}{"name": "Jean"}, at)
	if !strings.Contains(mFr.HTML(), "Voir mes contacts") {
		t.Fatal("expected French button")
	}
}

func TestContactSummaryAndSeen(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	u, c := e.user("owner@example.com", false)
	org, _ := e.st.CreateOrganization(ctx, "ACME")
	must(t, e.st.AddOrgMember(ctx, org.ID, u.ID, models.RoleOwner))
	card, err := e.st.CreateCard(ctx, store.NewCard{
		OrgID: org.ID, PublicID: uuid.NewString(),
		Data:    json.RawMessage(`{"firstname":"Owner","leads_enabled":true}`),
		OwnerID: &u.ID,
	})
	must(t, err)

	fields := map[string]string{"name": "Prospect", "email": "prospect@example.com"}
	expect(t, e.do("POST", "/api/public/cards/"+card.PublicID+"/leads", map[string]interface{}{
		"fields": fields, "consent": true, "consent_version": consentVersion,
	}), 201, "create lead")

	var sum struct {
		Total  int `json:"total"`
		Unseen int `json:"unseen"`
	}
	decode(t, e.do("GET", "/api/orgs/"+org.ID.String()+"/contacts/summary", nil, withCookie(c)), &sum)
	if sum.Total != 1 || sum.Unseen != 1 {
		t.Fatalf("summary before seen: %+v", sum)
	}

	expect(t, e.do("GET", "/api/orgs/"+org.ID.String()+"/contacts", nil, withCookie(c)), 200, "list contacts")

	decode(t, e.do("GET", "/api/orgs/"+org.ID.String()+"/contacts/summary", nil, withCookie(c)), &sum)
	if sum.Total != 1 || sum.Unseen != 0 {
		t.Fatalf("summary after seen: %+v", sum)
	}
}

func TestUpdateMeNotifyLeadEmails(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	u, c := e.user("notify@example.com", false)
	falseVal := false
	expect(t, e.do("PUT", "/api/me", map[string]interface{}{
		"display_name": u.DisplayName, "locale": "fr", "notify_lead_emails": falseVal,
	}, withCookie(c)), 200, "update me")

	got, err := e.st.GetUserByID(ctx, u.ID)
	must(t, err)
	if got.NotifyLeadEmails {
		t.Fatal("expected notify_lead_emails false")
	}

	var me struct {
		User models.User `json:"user"`
	}
	decode(t, e.do("GET", "/api/me", nil, withCookie(c)), &me)
	if me.User.NotifyLeadEmails {
		t.Fatal("expected /me to return notify_lead_emails false")
	}
}
