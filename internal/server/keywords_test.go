package server

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

func TestKeywordsEndpoint(t *testing.T) {
	ts := cardsServer(t, t.TempDir(), nil)
	resp, err := ts.Client().Get(ts.URL + "/api/keywords")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 || len(out) != 35 || out[0]["label"] != "Bị phá" || out[1]["label"] != "Xuống mộ" {
		t.Fatalf("status=%d out=%v", resp.StatusCode, out)
	}
	for _, k := range out {
		if _, has := k["live"]; has {
			t.Fatalf("live must not be serialised: %v", k)
		}
		// in_text is sent only for an in-text term (special_summon, normal_summon, recall), omitted elsewhere.
		if inText, has := k["in_text"]; has != (k["id"] == "special_summon" || k["id"] == "normal_summon" || k["id"] == "recall") || (has && inText != true) {
			t.Fatalf("in_text on %v", k)
		}
	}
}

func TestKeywordsEndpointConditions(t *testing.T) {
	ts := cardsServer(t, t.TempDir(), nil)
	resp, err := ts.Client().Get(ts.URL + "/api/keywords")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	for _, k := range out {
		conds, has := k["conditions"]
		if (k["id"] == "self_destruct") != has {
			t.Fatalf("%v: conditions = %v", k["id"], conds)
		}
		if has && len(conds.([]any)) != 5 {
			t.Fatalf("conditions = %v", conds)
		}
	}
}

func TestCardsEndpointTrigger(t *testing.T) {
	pool := map[string]engine.Card{
		"goblin_scout": {ID: "goblin_scout", Name: "Goblin Scout", ATK: 12, DEF: 1, Effects: []engine.Effect{{Trigger: "graveyard"}}},
		"plain":        {ID: "plain", Name: "Plain", ATK: 1, DEF: 1},
	}
	s := New(Config{RunsDir: t.TempDir()}, pool, map[string]cards.Deck{}, &fakeLauncher{})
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
		switch c["id"] {
		case "goblin_scout":
			if !reflect.DeepEqual(c["effects"], []any{map[string]any{"trigger": "graveyard", "text": ""}}) {
				t.Fatalf("goblin_scout = %v", c)
			}
		case "plain":
			if _, has := c["effects"]; has {
				t.Fatalf("plain has trigger: %v", c)
			}
		}
	}
}

func TestKeywordsRouteServesEnglish(t *testing.T) {
	ts := cardsServer(t, t.TempDir(), nil)
	resp, err := ts.Client().Get(ts.URL + "/api/keywords")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 || out[0]["label_en"] != "Destroyed" {
		t.Fatalf("out = %v", out)
	}
	for _, keyword := range out {
		for _, key := range []string{"label_en", "explain_en"} {
			if value, ok := keyword[key].(string); !ok || value == "" {
				t.Errorf("keyword %v has no %s", keyword["id"], key)
			}
		}
		if conditions, ok := keyword["conditions"].([]any); ok {
			for _, condition := range conditions {
				if value, _ := condition.(map[string]any)["label_en"].(string); value == "" {
					t.Errorf("condition %v has no label_en", condition)
				}
			}
		}
	}
}
