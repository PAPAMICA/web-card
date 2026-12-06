package httpapi

import (
	"net/http"
	"testing"
)

func TestCardIdentifierChangeRedirectAndAlias(t *testing.T) {
	e := newEnv(t)
	_, card, as := e.ownedCard("id@example.com", `{"firstname":"Ada","lastname":"Lovelace"}`)
	oldUUID := card.PublicID

	rec := e.do("PATCH", "/api/cards/"+card.ID.String()+"/identifiers", map[string]interface{}{"public_path_id": "alice-demo", "slug": "alice-demo"}, as)
	expect(t, rec, 200, "patch ids")
	var updated cardView
	decode(t, rec, &updated)
	if updated.PublicPathID != "alice-demo" {
		t.Fatalf("public_path_id=%q", updated.PublicPathID)
	}

	rec = e.do("GET", "/"+oldUUID+"/", nil)
	expect(t, rec, http.StatusMovedPermanently, "old uuid redirect")
	if rec.Header().Get("Location") != "/alice-demo/" {
		t.Fatalf("location=%q", rec.Header().Get("Location"))
	}

	rec = e.do("GET", "/card/alice-demo/", nil)
	expect(t, rec, 200, "slug page")

	expect(t, e.do("PATCH", "/api/cards/"+card.ID.String()+"/identifiers", map[string]interface{}{"public_path_id": "alice-v2", "slug": "alice-v2"}, as), 200, "second patch")
	rec = e.do("GET", "/alice-demo/", nil)
	expect(t, rec, http.StatusMovedPermanently, "chained redirect")
	if rec.Header().Get("Location") != "/alice-v2/" {
		t.Fatalf("chained loc=%s", rec.Header().Get("Location"))
	}

	rec = e.do("GET", "/api/cards/identifiers/check?kind=public_id&value=alice-demo&exclude_card_id="+card.ID.String(), nil, as)
	expect(t, rec, 200, "check taken")
	var chk map[string]interface{}
	decode(t, rec, &chk)
	if chk["available"] == true {
		t.Fatal("alias should block reuse")
	}

	_, card2, as2 := e.ownedCard("other@example.com", `{"firstname":"Bob","lastname":"Martin"}`)
	rec = e.do("PATCH", "/api/cards/"+card2.ID.String()+"/identifiers", map[string]interface{}{"public_path_id": "alice-demo"}, as2)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected conflict, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestCardIdentifierCheckReserved(t *testing.T) {
	e := newEnv(t)
	_, _, as := e.ownedCard("chk@example.com", `{}`)
	rec := e.do("GET", "/api/cards/identifiers/check?kind=public_id&value=api", nil, as)
	expect(t, rec, 200, "check")
	var chk map[string]interface{}
	decode(t, rec, &chk)
	if chk["available"] == true {
		t.Fatal("reserved should not be available")
	}
}
