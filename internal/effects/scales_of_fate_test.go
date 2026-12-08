package effects

import (
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-081: a step the opponent decides (ctx.offer{ decider = "opponent" }, Lua API v67) ships
// Scales of Fate (MYT 112).

func TestScalesOfFateData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	c, m := pool["scales_of_fate"], meta["scales_of_fate"]
	if c.Name != "Scales of Fate" || m.NameVI != "Cán Cân Định Mệnh" || m.Series.Code != "MYT" || m.No != 112 || m.Rarity != "epic" ||
		c.Faction != "" || !r.Handles("scales_of_fate") || !c.IsSpell() || c.Spell != engine.SpellInstant {
		t.Fatalf("identity %+v meta %+v", c, m)
	}
	want := []engine.Effect{{Trigger: engine.TriggerCast, Text: "Only while your opponent has more monsters than you: your opponent picks their own monsters to return to their deck until they have as many as you."}}
	if !slices.Equal(c.Effects, want) {
		t.Fatalf("effects %+v", c.Effects)
	}
}

// scalesBoard: seat 0 holds Scales of Fate and summons one monster; seat 1 summons three.
// Returns the game at seat 0's turn 7 (1 monster against 3).
func scalesBoard(t *testing.T) *engine.Game {
	t.Helper()
	g := spellDuel(t, shipped(t, "scales_of_fate"), nil)
	mustApply(t, g, 0, "end_turn")
	for turn, slot := 2, 0; turn <= 6; turn++ {
		p := g.Current()
		switch {
		case p == 1:
			mustApply(t, g, 1, "summon:0:"+string(rune('0'+slot))+":attack")
			slot++
		case turn == 3:
			if !legalHasPrefix(g, "cast:") {
				t.Fatalf("cast not listed with 0 monsters against 1: %v", actionIDs(g.LegalActions(0)))
			}
			mustApply(t, g, 0, "summon:"+string(rune('0'+handOf(g, 0, "pad")))+":0:attack")
			if legalHasPrefix(g, "cast:") {
				t.Fatalf("cast listed with 1 monster against 1: %v", actionIDs(g.LegalActions(0)))
			}
		}
		mustApply(t, g, p, "end_turn")
	}
	if g.Current() != 0 || len(units(g.View(0).Me.Field)) != 1 || len(units(g.View(0).Opponent.Field)) != 3 {
		t.Fatalf("board: current %d, me %d, opponent %d", g.Current(), len(units(g.View(0).Me.Field)), len(units(g.View(0).Opponent.Field)))
	}
	return g
}

func units(f []*engine.Unit) []*engine.Unit {
	var out []*engine.Unit
	for _, u := range f {
		if u != nil {
			out = append(out, u)
		}
	}
	return out
}

func TestScalesOfFateOpponentRecallsUntilEven(t *testing.T) {
	g := scalesBoard(t)
	deck := g.View(1).Me.DeckCount
	playHand(t, g, 0, "scales_of_fate", "cast:%d")
	for step := 0; step < 2; step++ {
		d := g.View(1).Decision
		if d == nil || d.Decider != 1 || !d.ByOpponent || d.Card.ID != "scales_of_fate" {
			t.Fatalf("step %d: decision %+v", step, d)
		}
		if ids := actionIDs(g.LegalActions(0)); len(ids) != 0 {
			t.Fatalf("caster may act during the opponent's step: %v", ids)
		}
		ids := actionIDs(g.LegalActions(1))
		if len(ids) != 3-step || slices.Contains(ids, "choose:skip") {
			t.Fatalf("step %d: options %v, want one per monster and no skip", step, ids)
		}
		mustApply(t, g, 1, ids[0])
	}
	v := g.View(1)
	if v.Decision != nil || len(units(v.Me.Field)) != 1 || len(units(v.Opponent.Field)) != 1 || v.Me.DeckCount != deck+2 {
		t.Fatalf("after: decision %+v, opponent field %d, caster field %d, deck %d -> %d", v.Decision,
			len(units(v.Me.Field)), len(units(v.Opponent.Field)), deck, v.Me.DeckCount)
	}
	if len(v.Me.Discard) != 0 {
		t.Fatalf("recalled monsters reached the graveyard: %+v", v.Me.Discard)
	}
}
