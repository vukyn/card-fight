package cards

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

func TestCostSacrificeWeightParsed(t *testing.T) {
	for _, c := range []struct {
		name, yml string
		want      engine.MatchWeight
	}{
		{"faction", "{ faction: lac_hong, weight: 2 }", engine.MatchWeight{Match: engine.Presence{Faction: "lac_hong"}, Weight: 2}},
		{"name", "{ name: \" Slime \", weight: 3 }", engine.MatchWeight{Match: engine.Presence{Name: "Slime"}, Weight: 3}},
		{"contains", "{ contains: Goblin, weight: 2 }", engine.MatchWeight{Match: engine.Presence{Contains: "Goblin"}, Weight: 2}},
	} {
		t.Run(c.name, func(t *testing.T) {
			pool, _, err := poolFrom(t, slimeWith("    cost: { sacrifice: 2, sacrifice_weight: "+c.yml+" }\n"))
			if err != nil {
				t.Fatal(err)
			}
			got := pool["slime"].Cost
			if got.Sacrifice != 2 || got.SacrificeWeight == nil || *got.SacrificeWeight != c.want {
				t.Fatalf("cost=%+v weight=%+v", got, got.SacrificeWeight)
			}
		})
	}
}

func TestCostSacrificeWeightInvalid(t *testing.T) {
	for _, c := range []struct{ name, yml, msg string }{
		{"no sacrifice", "    cost: { hp: 2, sacrifice_weight: { faction: lac_hong, weight: 2 } }\n", "sacrifice_weight"},
		{"sacrifice 1", "    cost: { sacrifice: 1, sacrifice_weight: { faction: lac_hong, weight: 2 } }\n", "sacrifice_weight"},
		{"with sacrifice_match", "    cost: { sacrifice: 2, sacrifice_match: { name: A }, sacrifice_weight: { faction: lac_hong, weight: 2 } }\n", "sacrifice_weight"},
		{"with sacrifice_all", "    cost: { sacrifice_all: [{ name: A }, { name: B }], sacrifice_weight: { faction: lac_hong, weight: 2 } }\n", "sacrifice_weight"},
		{"weight 1", "    cost: { sacrifice: 2, sacrifice_weight: { faction: lac_hong, weight: 1 } }\n", "weight"},
		{"weight 4", "    cost: { sacrifice: 2, sacrifice_weight: { faction: lac_hong, weight: 4 } }\n", "weight"},
		{"no weight", "    cost: { sacrifice: 2, sacrifice_weight: { faction: lac_hong } }\n", "weight"},
		{"no match", "    cost: { sacrifice: 2, sacrifice_weight: { weight: 2 } }\n", "exactly one"},
		{"two keys", "    cost: { sacrifice: 2, sacrifice_weight: { name: A, faction: lac_hong, weight: 2 } }\n", "exactly one"},
		{"bad faction", "    cost: { sacrifice: 2, sacrifice_weight: { faction: nope, weight: 2 } }\n", "faction"},
		{"empty name", "    cost: { sacrifice: 2, sacrifice_weight: { name: \" \", weight: 2 } }\n", "characters"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, _, err := poolFrom(t, slimeWith(c.yml))
			wantErr(t, err, "slime")
			if !strings.Contains(err.Error(), c.msg) {
				t.Fatalf("err = %v, want it to mention %q", err, c.msg)
			}
		})
	}
}

func TestCostSacrificeWeightUnknownKey(t *testing.T) {
	_, _, err := poolFrom(t, slimeWith("    cost: { sacrifice: 2, sacrifice_weight: { faction: lac_hong, weight: 2, bogus: 1 } }\n"))
	wantErr(t, err, "bogus")
}
