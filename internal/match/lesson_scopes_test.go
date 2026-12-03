package match

import (
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

func cardsOf(factions ...string) []engine.Card {
	out := make([]engine.Card, len(factions))
	for i, f := range factions {
		out[i] = engine.Card{ID: "c", Faction: f}
	}
	return out
}

func TestMainFaction(t *testing.T) {
	cases := []struct {
		name string
		deck []engine.Card
		want string
	}{
		{"most cards", cardsOf("goblin", "knight", "knight", ""), "knight"},
		{"faction-less cards do not count", cardsOf("", "", "", "dragon"), "dragon"},
		{"tie by engine.Factions order", cardsOf("knight", "dragon"), "dragon"},
		{"no faction", cardsOf("", ""), "mixed"},
		{"empty deck", nil, "mixed"},
	}
	for _, c := range cases {
		if got := MainFaction(c.deck); got != c.want {
			t.Errorf("%s: MainFaction = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestLessonScopesFiles(t *testing.T) {
	g, as, vs := LessonScopes{AsDeck: "lac_hong_water", VsFaction: "knight"}.Files()
	if g != "general" || as != "as-lac_hong_water" || vs != "vs-knight" {
		t.Fatalf("Files = %q %q %q", g, as, vs)
	}
	g, as, vs = LessonScopes{}.Files()
	if g != "general" || as != "" || vs != "" {
		t.Fatalf("zero scopes: Files = %q %q %q, want general only", g, as, vs)
	}
	// A key that is not a safe file stem is dropped, never used as a path.
	_, as, vs = LessonScopes{AsDeck: "../x", VsFaction: "my:deck"}.Files()
	if as != "" || vs != "" {
		t.Fatalf("unsafe keys: Files = %q %q, want none", as, vs)
	}
}

func TestMatchLessonScopes(t *testing.T) {
	m := newTestMatch(t, true)
	if got := m.LessonScopes(); got != (LessonScopes{}) {
		t.Fatalf("default scopes = %+v, want zero", got)
	}
	m.SetLessonScopes(LessonScopes{AsDeck: "knight", VsFaction: "dragon"})
	if got := m.LessonScopes(); got.AsDeck != "knight" || got.VsFaction != "dragon" {
		t.Fatalf("scopes = %+v", got)
	}
}
