package effects

import (
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestPromiseTextMatchesData pins Promise / Lời Hẹn Ước (EFX-064).
func TestPromiseTextMatchesData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	c, m := pool["promise"], meta["promise"]
	if c.Name != "Promise" || m.NameVI != "Lời Hẹn Ước" || m.No != 10 || m.Rarity != "rare" || c.Faction != "lac_hong" || !c.IsTrap() {
		t.Errorf("identity: %q %q no %d %q %q trap %v", c.Name, m.NameVI, m.No, m.Rarity, c.Faction, c.IsTrap())
	}
	want := []engine.Effect{{Trigger: cards.TriggerAllyBattleDestroyed, Text: "the monster that destroyed it is destroyed too."}}
	if !slices.Equal(c.Effects, want) || m.Effects == nil || m.Effects.Script != "promise.lua" {
		t.Errorf("effects %+v meta %+v", c.Effects, m.Effects)
	}
}

func TestPromiseScript(t *testing.T) {
	pool, r := loadReal(t)
	trap := pool["promise"]
	ev := engine.BattleDestroyInfo{}
	if !r.CanTriggerBattleDestroyed(&recAPI{}, 1, trap, ev) {
		t.Fatal("gate closed")
	}
	if got := r.OnTriggerBattleDestroyed(&recAPI{}, 1, trap, ev); !got.DestroyKiller {
		t.Fatalf("result %+v", got)
	}
}

// promiseDuel: seat 0 summons squire (3/2) in attack in turn 1 (warded when ward); seat 1 sets Promise
// and summons sprout (2/2) in defense in turn 2; it stops at seat 0's battle phase of turn 3.
func promiseDuel(t *testing.T, ward bool) *engine.Game {
	t.Helper()
	d0 := []string{"squire"}
	if ward {
		d0 = append(d0, "arcane_ward")
	}
	g := spellDuel(t, shipped(t, d0...), shipped(t, "promise", "sprout"))
	playHand(t, g, 0, "squire", "summon:%d:0:attack")
	if ward {
		playHand(t, g, 0, "arcane_ward", "cast:%d:0")
	}
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "promise", "set:%d")
	playHand(t, g, 1, "sprout", "summon:%d:1:defense")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "to_battle")
	return g
}

func promiseWindow(t *testing.T, g *engine.Game, seat engine.PlayerID) *engine.Decision {
	t.Helper()
	d := g.View(seat).Decision
	if d == nil || d.Window != "trap" || d.Trigger != cards.TriggerAllyBattleDestroyed || len(d.Options) != 2 || d.Options[0].Label != "Promise" {
		t.Fatalf("no Promise window for seat %d: %+v", seat, d)
	}
	return d
}

func TestPromiseDestroysKiller(t *testing.T) {
	g := promiseDuel(t, false)
	mustApply(t, g, 0, "attack:0:1")
	d := promiseWindow(t, g, 1)
	mustApply(t, g, 1, "choose:"+d.Options[0].ID)
	if u := g.View(0).Me.Field[0]; u != nil {
		t.Fatalf("killer still on the field: %+v", u)
	}
	if u := g.View(1).Me.Field[1]; u != nil {
		t.Fatalf("victim still on the field: %+v", u)
	}
	if !slices.ContainsFunc(g.View(0).Me.Discard, func(c engine.Card) bool { return c.ID == "squire" }) {
		t.Fatalf("killer not in the graveyard: %+v", g.View(0).Me.Discard)
	}
	if !slices.ContainsFunc(g.View(1).Me.Discard, func(c engine.Card) bool { return c.ID == "promise" }) {
		t.Fatalf("trap not in the graveyard: %+v", g.View(1).Me.Discard)
	}
}

// TestPromiseInOwnTurn: the attacker's own monster dies in its own attack, so the attacker's owner
// answers in its own turn.
func TestPromiseInOwnTurn(t *testing.T) {
	g := spellDuel(t, shipped(t, "promise", "sprout"), shipped(t, "squire"))
	playHand(t, g, 0, "promise", "set:%d")
	playHand(t, g, 0, "sprout", "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "squire", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "attack:0:0")
	d := promiseWindow(t, g, 0)
	if g.View(1).Decision == nil || g.View(1).Decision.Options != nil && len(g.View(1).Decision.Options) != 0 {
		t.Fatalf("opponent sees options: %+v", g.View(1).Decision)
	}
	mustApply(t, g, 0, "choose:"+d.Options[0].ID)
	if u := g.View(1).Me.Field[0]; u != nil {
		t.Fatalf("killer still on the field: %+v", u)
	}
}

func TestPromiseWardedKiller(t *testing.T) {
	g := promiseDuel(t, true)
	mustApply(t, g, 0, "attack:0:1")
	d := promiseWindow(t, g, 1)
	evs := mustApply(t, g, 1, "choose:"+d.Options[0].ID)
	if countType(evs, engine.EvWard) != 1 {
		t.Fatalf("no ward event: %+v", evs)
	}
	if u := g.View(0).Me.Field[0]; u == nil || u.Card.ID != "squire" {
		t.Fatalf("warded killer gone: %+v", u)
	}
}
