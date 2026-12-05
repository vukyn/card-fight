package effects

import (
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestNullifyData pins Nullify / Hư Không Hoá (EFX-055 card 9).
func TestNullifyData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	c, m := pool["nullify"], meta["nullify"]
	if c.Name != "Nullify" || m.NameVI != "Hư Không Hoá" || m.No != 66 || m.Rarity != "epic" || c.Faction != "" || !c.IsTrap() {
		t.Errorf("identity: %q %q no %d %q %q trap %v", c.Name, m.NameVI, m.No, m.Rarity, c.Faction, c.IsTrap())
	}
	want := []engine.Effect{{Trigger: cards.TriggerOppEffect, Text: "negate that effect, then your opponent draws 1 card."}}
	if !slices.Equal(c.Effects, want) || m.Effects == nil || m.Effects.Script != "nullify.lua" {
		t.Errorf("effects %+v meta %+v", c.Effects, m.Effects)
	}
	var styles []string
	for _, p := range m.Printings {
		styles = append(styles, p.Style)
		if p.Image != "nullify.webp" {
			t.Errorf("printing %s image %q", p.Style, p.Image)
		}
	}
	if !slices.Equal(styles, []string{"normal", "foil", "fullart"}) {
		t.Errorf("printings %v", styles)
	}
	limits, err := cards.LoadLimits("../../data/limits.yaml", pool)
	if err != nil {
		t.Fatal(err)
	}
	if n, ok := limits["nullify"]; !ok || n != 2 {
		t.Errorf("nullify limit %v %v, want 2", n, ok)
	}
}

// answerNullify has seat answer its open chain window by firing its Nullify.
func answerNullify(t *testing.T, g *engine.Game, seat engine.PlayerID) []engine.Event {
	t.Helper()
	d := g.View(seat).Decision
	if d == nil || d.Window != "chain" || len(d.Options) != 2 || d.Options[0].Label != "Nullify" {
		t.Fatalf("no Nullify chain window for seat %d: %+v", seat, d)
	}
	return mustApply(t, g, seat, "choose:"+d.Options[0].ID)
}

func drawsOf(evs []engine.Event, p engine.PlayerID) int {
	n := 0
	for _, e := range evs {
		if e.Type == engine.EvDraw && e.Player == p {
			n++
		}
	}
	return n
}

// TestNullifyNegatesMonsterEffect: a monster's Mỗi lượt is negated and its controller draws 1.
func TestNullifyNegatesMonsterEffect(t *testing.T) {
	g := spellDuel(t, shipped(t, "battle_mage"), shipped(t, "nullify"))
	playHand(t, g, 0, "battle_mage", "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "nullify", "set:%d")
	mustApply(t, g, 1, "end_turn")
	hp, deck := g.View(1).Me.HP, g.View(0).Me.DeckCount
	mustApply(t, g, 0, "activate:field:0")
	evs := answerNullify(t, g, 1)
	negated(t, evs, 0)
	if drawsOf(evs, 0) != 1 || drawsOf(evs, 1) != 0 || g.View(0).Me.DeckCount != deck-1 {
		t.Fatalf("draws: seat 0 %d seat 1 %d, deck %d -> %d", drawsOf(evs, 0), drawsOf(evs, 1), deck, g.View(0).Me.DeckCount)
	}
	if g.View(1).Me.HP != hp {
		t.Fatalf("P1 HP %d -> %d, the damage was not negated", hp, g.View(1).Me.HP)
	}
	if !slices.ContainsFunc(g.View(1).Me.Discard, func(c engine.Card) bool { return c.ID == "nullify" }) {
		t.Fatal("the fired Nullify is not in its owner's graveyard")
	}
}

// TestNullifyNegatesSpell: a spell's effect opens the window too (no gate on the card type).
func TestNullifyNegatesSpell(t *testing.T) {
	g := spellDuel(t, shipped(t, "fortune_reading"), shipped(t, "nullify"))
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "nullify", "set:%d")
	mustApply(t, g, 1, "end_turn")
	playHand(t, g, 0, "fortune_reading", "cast:%d")
	evs := answerNullify(t, g, 1)
	negated(t, evs, 0)
	if drawsOf(evs, 0) != 1 || drawsOf(evs, 1) != 0 {
		t.Fatalf("draws: seat 0 %d seat 1 %d", drawsOf(evs, 0), drawsOf(evs, 1))
	}
	if d := g.View(0).Decision; d != nil {
		t.Fatalf("the negated spell still opened a decision: %+v", d)
	}
	if !slices.ContainsFunc(g.View(0).Me.Discard, func(c engine.Card) bool { return c.ID == "fortune_reading" }) {
		t.Fatal("the negated spell did not reach the graveyard")
	}
}

// TestNullifyNegatesTrap: an attacked trap's link is answered by the attacker's Nullify.
func TestNullifyNegatesTrap(t *testing.T) {
	g := spellDuel(t, shipped(t, "vine_trap"), shipped(t, "nullify", "bulwark"))
	playHand(t, g, 0, "vine_trap", "set:%d")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "nullify", "set:%d")
	playHand(t, g, 1, "bulwark", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "to_battle")
	mustApply(t, g, 1, "attack:0:direct")
	d := g.View(0).Decision
	if d == nil || d.Window != "trap" {
		t.Fatalf("no Vine Trap window: %+v", d)
	}
	mustApply(t, g, 0, "choose:"+d.Options[0].ID)
	evs := answerNullify(t, g, 1)
	negated(t, evs, 0)
	if drawsOf(evs, 0) != 1 || drawsOf(evs, 1) != 0 {
		t.Fatalf("draws: seat 0 %d seat 1 %d", drawsOf(evs, 0), drawsOf(evs, 1))
	}
	if countType(evs, engine.EvAttackCancel) != 0 {
		t.Fatalf("the negated Vine Trap still cancelled the attack: %+v", evs)
	}
}

// TestNullifyNegatedGivesNoDraw: a Nullify negated by another Nullify neither negates nor draws;
// the answering one draws for its opponent's seat.
func TestNullifyNegatedGivesNoDraw(t *testing.T) {
	g := spellDuel(t, shipped(t, "nullify", "fortune_reading"), shipped(t, "nullify"))
	playHand(t, g, 0, "nullify", "set:%d")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "nullify", "set:%d")
	mustApply(t, g, 1, "end_turn")
	playHand(t, g, 0, "fortune_reading", "cast:%d")
	first := answerNullify(t, g, 1)
	second := answerNullify(t, g, 0)
	evs := slices.Concat(first, second)
	if drawsOf(evs, 0) != 0 || drawsOf(evs, 1) != 1 {
		t.Fatalf("draws: seat 0 %d seat 1 %d, want only the answering Nullify's draw for seat 1", drawsOf(evs, 0), drawsOf(evs, 1))
	}
	var n []engine.Event
	for _, e := range evs {
		if e.Type == engine.EvNegate {
			n = append(n, e)
		}
	}
	if len(n) != 1 || n[0].Link != 2 {
		t.Fatalf("negate events %+v, want only link 2 (the first Nullify)", n)
	}
	if d := g.View(0).Decision; d == nil || d.Window == "chain" {
		t.Fatalf("the spell (link 1) must resolve and open its own step: %+v", d)
	}
}

// TestNullifyEmptyDeckLoses: a dry deck gives no draw and loses its player the game (RUL-032).
func TestNullifyEmptyDeckLoses(t *testing.T) {
	var g *engine.Game
	for size := 10; size <= 12; size++ {
		g = spellDuelDeck(t, shipped(t, "battle_mage"), shipped(t, "nullify"), size)
		playHand(t, g, 0, "battle_mage", "summon:%d:0:attack")
		mustApply(t, g, 0, "end_turn")
		playHand(t, g, 1, "nullify", "set:%d")
		mustApply(t, g, 1, "end_turn")
		if g.View(0).Me.DeckCount == 0 {
			break
		}
	}
	if g.View(0).Me.DeckCount != 0 || g.View(0).Over {
		t.Fatalf("setup: deck %d over %v", g.View(0).Me.DeckCount, g.View(0).Over)
	}
	mustApply(t, g, 0, "activate:field:0")
	evs := answerNullify(t, g, 1)
	negated(t, evs, 0)
	if w, over := g.Winner(); drawsOf(evs, 0) != 0 || !over || w != 1 {
		t.Fatalf("draws %d, winner %v over %v", drawsOf(evs, 0), w, over)
	}
}
