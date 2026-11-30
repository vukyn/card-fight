package effects

import (
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

func TestGoblinDrummerData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	c, ok := pool["goblin_drummer"]
	if !ok {
		t.Fatal("goblin_drummer is not in the pool")
	}
	m := meta["goblin_drummer"]
	if c.Name != "Goblin Drummer" || m.NameVI != "Goblin Đánh Trống" || m.No != 55 || m.Rarity != "common" || c.Faction != "goblin" ||
		c.ATK != 1 || c.DEF != 2 || c.Cost != (engine.Cost{}) || !r.Handles("goblin_drummer") {
		t.Fatalf("card %+v meta %+v", c, m)
	}
	want := []engine.Effect{{Trigger: cards.TriggerTurnStart, Text: "Deal 1 damage to the opponent."}}
	if len(c.Effects) != 1 || c.Effects[0] != want[0] {
		t.Fatalf("effects %+v, want %+v", c.Effects, want)
	}
}

// drummerDamage sums the damage events the Drummer dealt, by the seat that took it.
func drummerDamage(evs []engine.Event) map[engine.PlayerID]int {
	out := map[engine.PlayerID]int{}
	for _, e := range evs {
		if e.Type == engine.EvDamage && e.Card != nil && e.Card.ID == "goblin_drummer" {
			out[e.Player] += e.Amount
		}
	}
	return out
}

// TestGoblinDrummerInGame: seat 0 summons it in turn 1. Nothing happens in seat 1's turn 2; at the
// start of turn 3, after seat 0's draw and before Main 1, seat 1 takes 1 damage.
func TestGoblinDrummerInGame(t *testing.T) {
	g := spellDuel(t, shipped(t, "goblin_drummer"), nil)
	playHand(t, g, 0, "goblin_drummer", "summon:%d:0:attack")
	hp1 := g.View(1).Me.HP

	evs := mustApply(t, g, 0, "end_turn")
	if got := drummerDamage(evs); len(got) != 0 {
		t.Fatalf("turn 2 start: damage %v", got)
	}
	evs = mustApply(t, g, 1, "end_turn")
	dealt := drummerDamage(evs)
	if len(dealt) != 1 || dealt[1] != 1 || g.View(1).Me.HP != hp1-1 {
		t.Fatalf("turn 3 start: damage events %v, seat 1 HP %d (was %d)", dealt, g.View(1).Me.HP, hp1)
	}
	var order []string
	for _, e := range evs {
		switch {
		case e.Type == engine.EvDraw && e.Player == 0:
			order = append(order, "draw")
		case e.Type == engine.EvEffect && e.Detail == cards.TriggerTurnStart:
			order = append(order, "effect")
		case e.Type == engine.EvDamage:
			order = append(order, "damage")
		case e.Type == engine.EvPhaseStart && e.Detail == string(engine.PhaseMain1):
			order = append(order, "main1")
		}
	}
	if want := []string{"draw", "effect", "damage", "main1"}; !equalStrs(order, want) {
		t.Fatalf("order %v, want %v", order, want)
	}
}

func equalStrs(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
