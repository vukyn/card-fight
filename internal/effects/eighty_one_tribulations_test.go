package effects

import (
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// CRD-039 (reworked from EFX-069): Eighty-One Tribulations gains 1 Nạn at its owner's Đầu lượt and
// 1 per own Tây Du monster destroyed; at 3 and 6 it draws 1, at 9 it draws 2 and retires.

func TestEightyOneTribulationsData(t *testing.T) {
	pool, _ := loadReal(t)
	c := pool["eighty_one_tribulations"]
	if c.Spell != engine.SpellContinuous || c.Faction != "tay_du" || c.Continuous.Turns != 0 || !c.HasTrigger(cards.TriggerTurnStart) || !c.HasTrigger(cards.TriggerAllyDestroyed) || len(c.Effects) != 2 {
		t.Fatalf("card %+v", c)
	}
	for _, e := range c.Effects {
		if !e.Draws {
			t.Errorf("effect %s without draws: true", e.Trigger)
		}
	}
}

// tribulationSteps: the calls and the draws of one step from each count, at both hooks.
var tribulationSteps = []struct {
	name   string
	before int
	calls  []string
	draws  int
}{
	{"one Nạn", 0, []string{"add:tribulation", "counter:tribulation"}, 0},
	{"the third draws 1", 2, []string{"add:tribulation", "counter:tribulation"}, 1},
	{"the fourth draws nothing", 3, []string{"add:tribulation", "counter:tribulation"}, 0},
	{"the sixth draws 1", 5, []string{"add:tribulation", "counter:tribulation"}, 1},
	{"the ninth draws 2 and retires", 8, []string{"add:tribulation", "counter:tribulation", "retire"}, 2},
}

func drawnBy(api *zoneAPI) int {
	n := 0
	for _, d := range api.recAPI.calls {
		n += d[1]
	}
	return n
}

func TestEightyOneTribulationsTurnStart(t *testing.T) {
	pool, r := loadReal(t)
	c := pool["eighty_one_tribulations"]
	for _, tc := range tribulationSteps {
		api := newZoneAPI(0)
		api.counts["tribulation"] = tc.before
		r.OnZoneTurnStart(api, 0, c, 0)
		if !slices.Equal(api.calls, tc.calls) || drawnBy(api) != tc.draws {
			t.Errorf("%s: calls %v, drawn %d", tc.name, api.calls, drawnBy(api))
		}
	}
}

func TestEightyOneTribulationsScript(t *testing.T) {
	pool, r := loadReal(t)
	c := pool["eighty_one_tribulations"]
	for _, f := range []string{"lac_hong", ""} {
		api := newZoneAPI(0)
		api.counts["tribulation"] = 2
		r.OnAllyDestroyed(api, 0, c, 0, engine.AttackSide{Slot: 1, ID: "x", Name: "X", Faction: f})
		if len(api.calls) != 0 || drawnBy(api) != 0 {
			t.Errorf("faction %q counted: calls %v", f, api.calls)
		}
	}
	for _, tc := range tribulationSteps {
		api := newZoneAPI(0)
		api.counts["tribulation"] = tc.before
		r.OnAllyDestroyed(api, 0, c, 0, engine.AttackSide{Slot: 1, ID: "x", Name: "X", Faction: "tay_du"})
		if !slices.Equal(api.calls, tc.calls) || drawnBy(api) != tc.draws {
			t.Errorf("%s: calls %v, drawn %d", tc.name, api.calls, drawnBy(api))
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
