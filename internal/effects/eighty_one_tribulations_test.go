package effects

import (
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-069: Eighty-One Tribulations counts its owner's destroyed Tây Du monsters; at 9 it draws 3
// and retires to the graveyard.

func TestEightyOneTribulationsData(t *testing.T) {
	pool, _ := loadReal(t)
	c := pool["eighty_one_tribulations"]
	if c.Spell != engine.SpellContinuous || c.Faction != "tay_du" || c.Continuous.Turns != 0 || !c.HasTrigger(cards.TriggerAllyDestroyed) || len(c.Effects) != 1 {
		t.Fatalf("card %+v", c)
	}
}

func TestEightyOneTribulationsScript(t *testing.T) {
	pool, r := loadReal(t)
	c := pool["eighty_one_tribulations"]
	cases := []struct {
		name    string
		faction string
		before  int
		calls   []string
		draws   int
	}{
		{"another faction counts nothing", "lac_hong", 3, nil, 0},
		{"a token counts nothing", "", 3, nil, 0},
		{"a Tây Du monster adds one", "tay_du", 3, []string{"add:tribulation", "counter:tribulation"}, 0},
		{"the ninth draws 3 and retires", "tay_du", 8, []string{"add:tribulation", "counter:tribulation", "retire"}, 3},
	}
	for _, tc := range cases {
		api := newZoneAPI(0)
		api.counts["tribulation"] = tc.before
		r.OnAllyDestroyed(api, 0, c, 0, engine.AttackSide{Slot: 1, ID: "x", Name: "X", Faction: tc.faction})
		drawn := 0
		for _, d := range api.recAPI.calls {
			drawn += d[1]
		}
		if !slices.Equal(api.calls, tc.calls) || drawn != tc.draws {
			t.Errorf("%s: calls %v, drawn %d", tc.name, api.calls, drawn)
		}
	}
}

// In a game: Cataclysm destroys a Tây Du monster of the spell's owner, and the spell gains a Nạn.
func TestEightyOneTribulationsCountsInGame(t *testing.T) {
	pool, r := loadReal(t)
	monk := engine.Card{ID: "monk", Name: "Monk", ATK: 1, DEF: 1, Faction: "tay_du"}
	d0 := append([]engine.Card{pool["eighty_one_tribulations"], pool["cataclysm"], monk}, cardsOf(ogre, 7)...)
	g := elfGame(t, r, d0, cardsOf(ogre, 10), 30, func(p *play) {
		needHand(p, "eighty_one_tribulations", "cataclysm", "monk")
		p.cast(0, "eighty_one_tribulations")
		p.summon(0, "monk", 0)
		p.cast(0, "cataclysm")
	}, always)
	var got int
	for _, s := range g.View(0).Me.Spells {
		if s != nil && s.Card.ID == "eighty_one_tribulations" {
			for _, cv := range s.CounterView {
				if cv.Kind == "tribulation" {
					got = cv.Count
				}
			}
		}
	}
	if got != 1 {
		t.Fatalf("tribulation count %d, want 1; spells %+v", got, g.View(0).Me.Spells)
	}
}
