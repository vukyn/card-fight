package server

import (
	"io"
	"net/http"
	"testing"
)

func TestFactionsRoute(t *testing.T) {
	ts := cardsServer(t, t.TempDir(), nil)
	resp, err := ts.Client().Get(ts.URL + "/api/factions")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	want := `[{"id":"dragon","label":"Rồng","color":"faction.dragon"},{"id":"goblin","label":"Goblin","color":"faction.goblin"},{"id":"forest","label":"Rừng","color":"faction.forest"},{"id":"knight","label":"Hiệp sĩ","color":"faction.knight"},{"id":"lac_hong","label":"Lạc Hồng","color":"faction.lac_hong"}]`
	if resp.StatusCode != 200 || string(body) != want+"\n" && string(body) != want {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
}

func TestFactionsRouteGated(t *testing.T) {
	_, ts, c := authServer(t)
	resp, err := c.Get(ts.URL + "/api/factions")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d", resp.StatusCode)
	}
}
