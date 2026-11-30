package effects

import (
	"reflect"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestKnightsChallengeData pins Knight's Challenge / Lời Thách Đấu (EFX-035).
func TestKnightsChallengeData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	c, m := pool["knights_challenge"], meta["knights_challenge"]
	if c.Name != "Knight's Challenge" || m.NameVI != "Lời Thách Đấu" || m.No != 51 || m.Rarity != "rare" || c.Faction != "knight" || !c.IsTrap() {
		t.Errorf("identity: %q %q no %d %q %q trap %v", c.Name, m.NameVI, m.No, m.Rarity, c.Faction, c.IsTrap())
	}
	want := []engine.Effect{{Trigger: cards.TriggerAttacked, Text: "choose 1 of your other Knight monsters as the new target of that attack (even when the opponent attacks directly)."}}
	if !slices.Equal(c.Effects, want) || m.Effects == nil || m.Effects.Script != "knights_challenge.lua" {
		t.Errorf("effects %+v meta %+v", c.Effects, m.Effects)
	}
}

// TestKnightsChallengeScript: the gate needs another own knight (tokens and other factions never
// count, the attacked monster neither), and on_trigger offers every such slot.
func TestKnightsChallengeScript(t *testing.T) {
	pool, r := loadReal(t)
	trap := pool["knights_challenge"]
	field := []engine.FieldUnit{
		{Slot: 0, ID: "cavalier", Name: "Cavalier", Faction: "knight"},
		{Slot: 1, ID: "squire", Name: "Squire", Faction: "knight"},
		{Slot: 2, ID: "slime", Name: "Slime"},
	}
	onSquire := engine.AttackInfo{Attacker: engine.AttackSide{Slot: 0, ID: "x", Name: "X", ATK: 5}, Target: &engine.AttackSide{Slot: 1, ID: "squire", Name: "Squire", Faction: "knight"}}
	direct := engine.AttackInfo{Attacker: onSquire.Attacker}
	api := func(units ...engine.FieldUnit) *recAPI { return &recAPI{ownField: units} }

	if !r.CanTrigger(api(field...), 1, trap, onSquire) {
		t.Fatal("closed with Cavalier beside the attacked Squire")
	}
	if got := r.OnTrigger(api(field...), 1, trap, onSquire); !reflect.DeepEqual(got.Redirect, []int{0}) || got.AttackerATK != 0 {
		t.Fatalf("on an attack on Squire: %+v, want redirect to Cavalier only", got)
	}
	if got := r.OnTrigger(api(field...), 1, trap, direct); !reflect.DeepEqual(got.Redirect, []int{0, 1}) {
		t.Fatalf("on a direct attack: %+v, want both knights", got)
	}
	if r.CanTrigger(api(field[1], field[2]), 1, trap, onSquire) {
		t.Fatal("open with only the attacked knight and a non-knight")
	}
	if r.CanTrigger(api(engine.FieldUnit{Slot: 0, ID: "squire_token", Name: "Squire"}), 1, trap, direct) {
		t.Fatal("open beside a faction-less unit")
	}
}

// TestKnightsChallengeRedirectsInGame: seat 1 sets the trap and a Squire (turn 2); on turn 3 an
// attack on the Squire opens nothing (no other knight); seat 1 adds a Cavalier (turn 4); on turn 5
// Bulwark attacks the Squire again, seat 1 fires, and Cavalier, the only candidate, takes it.
func TestKnightsChallengeRedirectsInGame(t *testing.T) {
	g := spellDuel(t, shipped(t, "bulwark"), shipped(t, "knights_challenge", "squire", "cavalier"))
	playHand(t, g, 0, "bulwark", "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "knights_challenge", "set:%d")
	playHand(t, g, 1, "squire", "summon:%d:1:defense")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "attack:0:1")
	if d := g.View(1).Decision; d != nil {
		t.Fatalf("the trap opened with no other knight: %+v", d)
	}
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "cavalier", "summon:%d:2:defense")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "attack:0:1")
	d := g.View(1).Decision
	if d == nil || d.Window != "trap" || len(d.Options) != 2 || d.Options[0].Label != "Knight's Challenge" {
		t.Fatalf("no trap window: %+v", d)
	}
	evs := mustApply(t, g, 1, "choose:"+d.Options[0].ID)
	var target string
	for _, e := range evs {
		if e.Type == engine.EvAttack && e.Target != nil {
			target = e.Target.Name
		}
	}
	if target != "Cavalier" {
		t.Fatalf("the attack hit %q, want Cavalier", target)
	}
	if u := g.View(1).Me.Field[1]; u == nil || u.Card.ID != "squire" {
		t.Fatalf("the Squire was touched: %+v", u)
	}
}
