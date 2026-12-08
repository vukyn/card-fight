package server

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

func TestTagsRoute(t *testing.T) {
	ts := cardsServer(t, t.TempDir(), nil)
	resp, err := ts.Client().Get(ts.URL + "/api/tags")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	want := `[{"id":"offering","label":"Lễ vật","label_en":"Offering"},{"id":"kaiju","label":"Cự Thú","label_en":"Kaiju"},{"id":"oath","label":"Lời thề","label_en":"Oath"}]`
	if resp.StatusCode != 200 || string(body) != want+"\n" && string(body) != want {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
}

func TestTagsRouteGated(t *testing.T) {
	_, ts, c := authServer(t)
	resp, err := c.Get(ts.URL + "/api/tags")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestAPICardsCarryTags(t *testing.T) {
	pool := map[string]engine.Card{
		"cake":  {ID: "cake", Name: "Cake", Tags: []string{"offering"}},
		"slime": {ID: "slime", Name: "Slime", ATK: 1, DEF: 3},
	}
	s := New(Config{RunsDir: t.TempDir(), Meta: map[string]cards.CardMeta{
		"cake":  bas(1, "common", cards.Printing{Style: "normal"}),
		"slime": bas(2, "common", cards.Printing{Style: "normal"}),
	}}, pool, map[string]cards.Deck{}, &fakeLauncher{})
	ts := serve(t, s)
	t.Cleanup(s.Close)
	resp, err := ts.Client().Get(ts.URL + "/api/cards")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	for _, c := range out {
		tags, has := c["tags"]
		switch c["id"] {
		case "cake":
			if list, _ := tags.([]any); len(list) != 1 || list[0] != "offering" {
				t.Errorf("cake tags %v", tags)
			}
		case "slime":
			if has {
				t.Errorf("slime carries tags %v", tags)
			}
		}
	}
}
