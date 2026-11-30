package effects

import (
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestGoblinTrapData pins Goblin Trap / Bẫy Goblin (EFX-033).
func TestGoblinTrapData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	c, m := pool["goblin_trap"], meta["goblin_trap"]
	if c.Name != "Goblin Trap" || m.NameVI != "Bẫy Goblin" || m.No != 49 || m.Rarity != "rare" || c.Faction != "goblin" || !c.IsTrap() {
		t.Errorf("identity: %q %q no %d %q %q trap %v", c.Name, m.NameVI, m.No, m.Rarity, c.Faction, c.IsTrap())
	}
	want := []engine.Effect{{Trigger: cards.TriggerOppSummon, Text: "that monster returns to its owner's hand. If you have a Goblin monster on the field, destroy it instead of returning it."}}
	if !slices.Equal(c.Effects, want) || m.Effects == nil || m.Effects.Script != "goblin_trap.lua" {
		t.Errorf("effects %+v meta %+v", c.Effects, m.Effects)
	}
}

// goblinTrapDuel: seat 0 ends turn 1; seat 1 sets Goblin Trap on turn 2 (with a Goblin Scout
// summoned beside it when goblin is true) and ends; seat 0 then normally summons Sprout on
// turn 3, which opens the window. It returns the game with the window open.
func goblinTrapDuel(t *testing.T, goblin bool) *engine.Game {
	t.Helper()
	d1 := shipped(t, "goblin_trap")
	if goblin {
		d1 = shipped(t, "goblin_trap", "goblin_scout")
	}
	g := spellDuel(t, shipped(t, "sprout"), d1)
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "goblin_trap", "set:%d")
	if goblin {
		playHand(t, g, 1, "goblin_scout", "summon:%d:0:defense")
	}
	mustApply(t, g, 1, "end_turn")
	playHand(t, g, 0, "sprout", "summon:%d:1:attack")
	d := g.View(1).Decision
	if d == nil || d.Window != "trap" || d.Trigger != cards.TriggerOppSummon || len(d.Options) != 2 || d.Options[0].Label != "Goblin Trap" {
		t.Fatalf("no summon window: %+v", d)
	}
	return g
}

func TestGoblinTrapReturnsToHand(t *testing.T) {
	g := goblinTrapDuel(t, false)
	mustApply(t, g, 1, "choose:"+g.View(1).Decision.Options[0].ID)
	v := g.View(0)
	if v.Me.Field[1] != nil || !slices.ContainsFunc(v.Me.Hand, func(c engine.Card) bool { return c.ID == "sprout" }) {
		t.Fatalf("field %+v, want Sprout back in hand", v.Me.Field[1])
	}
	if slices.ContainsFunc(v.Me.Discard, func(c engine.Card) bool { return c.ID == "sprout" }) {
		t.Fatal("a returned monster reached the graveyard")
	}
	if !slices.ContainsFunc(g.View(1).Me.Discard, func(c engine.Card) bool { return c.ID == "goblin_trap" }) {
		t.Fatal("the fired trap is not in its owner's graveyard")
	}
}

func TestGoblinTrapDestroysBesideAGoblin(t *testing.T) {
	g := goblinTrapDuel(t, true)
	mustApply(t, g, 1, "choose:"+g.View(1).Decision.Options[0].ID)
	v := g.View(0)
	if v.Me.Field[1] != nil || !slices.ContainsFunc(v.Me.Discard, func(c engine.Card) bool { return c.ID == "sprout" }) {
		t.Fatalf("field %+v discard %v, want Sprout destroyed", v.Me.Field[1], v.Me.Discard)
	}
	if slices.ContainsFunc(v.Me.Hand, func(c engine.Card) bool { return c.ID == "sprout" }) {
		t.Fatal("a destroyed monster went back to the hand")
	}
}

func TestGoblinTrapSkipKeepsMonster(t *testing.T) {
	g := goblinTrapDuel(t, false)
	mustApply(t, g, 1, "choose:skip")
	if u := g.View(0).Me.Field[1]; u == nil || u.Card.ID != "sprout" {
		t.Fatalf("slot 1 %+v, want Sprout", u)
	}
}
