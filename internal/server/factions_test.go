package server

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

func TestFactionsRoute(t *testing.T) {
	ts := cardsServer(t, t.TempDir(), nil)
	resp, err := ts.Client().Get(ts.URL + "/api/factions")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	want := `[{"id":"dragon","label":"Rồng","label_en":"Dragon","color":"faction.dragon"},{"id":"goblin","label":"Goblin","label_en":"Goblin","color":"faction.goblin"},{"id":"forest","label":"Rừng","label_en":"Forest","color":"faction.forest"},{"id":"knight","label":"Hiệp sĩ","label_en":"Knight","color":"faction.knight"},{"id":"lac_hong","label":"Lạc Hồng","label_en":"Lac Hong","color":"faction.lac_hong"},{"id":"tay_du","label":"Tây Du","label_en":"Journey West","color":"faction.tay_du"},{"id":"fairy_tale","label":"Cổ Tích","label_en":"Fairy Tale","color":"faction.fairy_tale"}]`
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

func TestFactionsRouteServesEnglish(t *testing.T) {
	ts := cardsServer(t, t.TempDir(), nil)
	resp, err := ts.Client().Get(ts.URL + "/api/factions")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if len(out) != len(engine.Factions) {
		t.Fatalf("factions = %v", out)
	}
	for _, faction := range out {
		if label, ok := faction["label_en"].(string); !ok || label == "" {
			t.Errorf("faction %v has no label_en", faction["id"])
		}
	}
}
