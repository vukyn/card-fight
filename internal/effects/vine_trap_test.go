package effects

import (
	"reflect"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestVineTrapData pins Vine Trap / Bẫy Dây Leo (EFX-034).
func TestVineTrapData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	c, m := pool["vine_trap"], meta["vine_trap"]
	if c.Name != "Vine Trap" || m.NameVI != "Bẫy Dây Leo" || m.No != 54 || m.Rarity != "rare" || c.Faction != "forest" || !c.IsTrap() {
		t.Errorf("identity: %q %q no %d %q %q trap %v", c.Name, m.NameVI, m.No, m.Rarity, c.Faction, c.IsTrap())
	}
	want := []engine.Effect{{Trigger: cards.TriggerAttacked, Text: "cancel that attack; the attacking monster switches to defense stance."}}
	if !slices.Equal(c.Effects, want) || m.Effects == nil || m.Effects.Script != "vine_trap.lua" {
		t.Errorf("effects %+v meta %+v", c.Effects, m.Effects)
	}
}

// TestVineTrapScript: no gate, so every attack opens the window, and on_trigger cancels the attack
// and sends the attacker to defense.
func TestVineTrapScript(t *testing.T) {
	pool, r := loadReal(t)
	trap := pool["vine_trap"]
	attacker := engine.AttackSide{Slot: 0, ID: "x", Name: "X", ATK: 5}
	onMonster := engine.AttackInfo{Attacker: attacker, Target: &engine.AttackSide{Slot: 1, ID: "y", Name: "Y"}}
	direct := engine.AttackInfo{Attacker: attacker}
	for _, ev := range []engine.AttackInfo{onMonster, direct} {
		if !r.CanTrigger(&recAPI{}, 1, trap, ev) {
			t.Fatalf("closed on %+v", ev)
		}
		want := engine.TrapResult{Cancel: true, AttackerStance: engine.StanceDefense}
		if got := r.OnTrigger(&recAPI{}, 1, trap, ev); !reflect.DeepEqual(got, want) {
			t.Fatalf("on_trigger %+v, want %+v", got, want)
		}
	}
}

// vineDuel is seat 0 with attacker summoned in attack (turn 1) and seat 1 with Vine Trap set and,
// unless defender is empty, defender summoned in defense (turn 2); it stops at seat 0's battle
// phase of turn 3.
func vineDuel(t *testing.T, attacker, defender string) *engine.Game {
	t.Helper()
	d1 := []string{"vine_trap"}
	if defender != "" {
		d1 = append(d1, defender)
	}
	g := spellDuel(t, shipped(t, attacker), shipped(t, d1...))
	playHand(t, g, 0, attacker, "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "vine_trap", "set:%d")
	if defender != "" {
		playHand(t, g, 1, defender, "summon:%d:1:defense")
	}
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "to_battle")
	return g
}

// fireVine declares attack id for seat 0 and fires Vine Trap for seat 1; it returns the answer's
// events.
func fireVine(t *testing.T, g *engine.Game, id string) []engine.Event {
	t.Helper()
	mustApply(t, g, 0, id)
	d := g.View(1).Decision
	if d == nil || d.Window != "trap" || len(d.Options) != 2 || d.Options[0].Label != "Vine Trap" {
		t.Fatalf("no trap window: %+v", d)
	}
	return mustApply(t, g, 1, "choose:"+d.Options[0].ID)
}

func countType(evs []engine.Event, typ engine.EventType) int {
	n := 0
	for _, e := range evs {
		if e.Type == typ {
			n++
		}
	}
	return n
}

func TestVineTrapCancelsInGame(t *testing.T) {
	g := vineDuel(t, "bulwark", "squire")
	hp := g.View(1).Me.HP
	evs := fireVine(t, g, "attack:0:1")
	if countType(evs, engine.EvAttackCancel) != 1 || countType(evs, engine.EvAttack) != 0 {
		t.Fatalf("events %+v", evs)
	}
	if u := g.View(0).Me.Field[0]; u == nil || u.Stance != engine.StanceDefense {
		t.Fatalf("the attacker %+v, want it in defense", u)
	}
	v := g.View(1).Me
	if u := v.Field[1]; u == nil || u.Card.ID != "squire" || v.HP != hp {
		t.Fatalf("the defender %+v hp %d (was %d)", u, v.HP, hp)
	}
	if !slices.ContainsFunc(v.Discard, func(c engine.Card) bool { return c.ID == "vine_trap" }) {
		t.Fatalf("discard %+v", v.Discard)
	}
}

func TestVineTrapOnDirectAttack(t *testing.T) {
	g := vineDuel(t, "bulwark", "")
	hp := g.View(1).Me.HP
	evs := fireVine(t, g, "attack:0:direct")
	if countType(evs, engine.EvAttackCancel) != 1 || g.View(1).Me.HP != hp {
		t.Fatalf("events %+v hp %d (was %d)", evs, g.View(1).Me.HP, hp)
	}
}

// TestVineTrapSquireGetsNoGood: the cancelled attack counts as made (owner option A), so the
// Squire's Cuối lượt gives no Thiện that turn.
func TestVineTrapSquireGetsNoGood(t *testing.T) {
	g := vineDuel(t, "squire", "bulwark")
	fireVine(t, g, "attack:0:1")
	evs := mustApply(t, g, 0, "end_turn")
	if n := countType(evs, engine.EvCounter); n != 0 {
		t.Fatalf("%d counter events at the end of the turn, want none: %+v", n, evs)
	}
}
