package effects

import (
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestSealingRuneData pins Sealing Rune / Bùa Phong Ấn (RUL-018).
func TestSealingRuneData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	c, m := pool["sealing_rune"], meta["sealing_rune"]
	if c.Name != "Sealing Rune" || m.NameVI != "Bùa Phong Ấn" || m.No != 63 || m.Rarity != "rare" || c.Faction != "" || !c.IsTrap() {
		t.Errorf("identity: %q %q no %d %q %q trap %v", c.Name, m.NameVI, m.No, m.Rarity, c.Faction, c.IsTrap())
	}
	want := []engine.Effect{{Trigger: cards.TriggerOppEffect, Text: "nếu đó là hiệu ứng của một quái, vô hiệu hiệu ứng đó."}}
	if !slices.Equal(c.Effects, want) || m.Effects == nil || m.Effects.Script != "sealing_rune.lua" {
		t.Errorf("effects %+v meta %+v", c.Effects, m.Effects)
	}
	var styles []string
	for _, p := range m.Printings {
		styles = append(styles, p.Style)
		if p.Image != "sealing_rune.webp" {
			t.Errorf("printing %s image %q", p.Style, p.Image)
		}
	}
	if !slices.Equal(styles, []string{"normal", "foil", "fullart"}) {
		t.Errorf("printings %v", styles)
	}
}

// runeWindow checks seat 1 faces the chain window and answers it by firing the rune.
func runeWindow(t *testing.T, g *engine.Game, seat engine.PlayerID) []engine.Event {
	t.Helper()
	d := g.View(seat).Decision
	if d == nil || d.Window != "chain" || len(d.Options) != 2 || d.Options[0].Label != "Sealing Rune" {
		t.Fatalf("no chain window: %+v", d)
	}
	return mustApply(t, g, seat, "choose:"+d.Options[0].ID)
}

func negated(t *testing.T, evs []engine.Event, player engine.PlayerID) {
	t.Helper()
	var n []engine.Event
	for _, e := range evs {
		if e.Type == engine.EvNegate {
			n = append(n, e)
		}
	}
	if len(n) != 1 || n[0].Player != player || n[0].Link != 1 {
		t.Fatalf("negate events %+v", n)
	}
}

func noChainWindow(t *testing.T, g *engine.Game) {
	t.Helper()
	for _, s := range []engine.PlayerID{0, 1} {
		if d := g.View(s).Decision; d != nil && d.Window == "chain" {
			t.Fatalf("seat %d has a chain window: %+v", s, d)
		}
	}
}

func TestSealingRuneNegatesPerTurn(t *testing.T) {
	g := spellDuel(t, shipped(t, "battle_mage"), shipped(t, "sealing_rune"))
	playHand(t, g, 0, "battle_mage", "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "sealing_rune", "set:%d")
	mustApply(t, g, 1, "end_turn")
	hp := g.View(1).Me.HP
	mustApply(t, g, 0, "activate:field:0")
	evs := runeWindow(t, g, 1)
	negated(t, evs, 0)
	if g.View(1).Me.HP != hp {
		t.Fatalf("P1 HP %d -> %d, the damage was not negated", hp, g.View(1).Me.HP)
	}
	if u := g.View(0).Me.Field[0]; u == nil || !u.Attacked {
		t.Fatalf("the Mage %+v: its cost (end_attacks) was not kept", u)
	}
	if !slices.ContainsFunc(g.View(1).Me.Discard, func(c engine.Card) bool { return c.ID == "sealing_rune" }) {
		t.Fatal("the fired rune is not in its owner's graveyard")
	}
}

func TestSealingRuneNegatesFromGraveyard(t *testing.T) {
	g := spellDuel(t, shipped(t, "dark_elf"), shipped(t, "sealing_rune", "fire_dragonkin"))
	playHand(t, g, 0, "dark_elf", "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "sealing_rune", "set:%d")
	playHand(t, g, 1, "fire_dragonkin", "summon:%d:0:attack")
	mustApply(t, g, 1, "to_battle")
	mustApply(t, g, 1, "attack:0:0")
	mustApply(t, g, 1, "end_turn")
	if !slices.ContainsFunc(g.View(0).Me.Discard, func(c engine.Card) bool { return c.ID == "dark_elf" }) {
		t.Fatalf("Dark Elf is not in the graveyard: %+v", g.View(0).Me.Discard)
	}
	hp := g.View(0).Me.HP
	mustApply(t, g, 0, "activate:grave:0")
	negated(t, runeWindow(t, g, 1), 0)
	if g.View(0).Me.HP != hp-3 {
		t.Fatalf("P0 HP %d -> %d, want the 3 HP cost paid", hp, g.View(0).Me.HP)
	}
	v := g.View(0).Me
	if v.Field[0] != nil || !slices.ContainsFunc(v.Discard, func(c engine.Card) bool { return c.ID == "dark_elf" }) {
		t.Fatalf("field %+v: the negated Dark Elf must stay in the graveyard", v.Field[0])
	}
	if legalHas(g, "activate:grave:0") {
		t.Fatal("activate:grave legal again this turn")
	}
}

func TestSealingRuneNegatesDestroyed(t *testing.T) {
	g := spellDuel(t, shipped(t, "thornbush"), shipped(t, "sealing_rune", "fire_dragonkin"))
	playHand(t, g, 0, "thornbush", "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "sealing_rune", "set:%d")
	playHand(t, g, 1, "fire_dragonkin", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")
	hp0, hp1 := g.View(0).Me.HP, g.View(1).Me.HP
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "attack:0:0")
	negated(t, runeWindow(t, g, 1), 0)
	if g.View(1).Me.HP != hp1 {
		t.Fatalf("P1 HP %d -> %d: Thornbush's damage was not negated", hp1, g.View(1).Me.HP)
	}
	if g.View(0).Me.HP != hp0-5 {
		t.Fatalf("P0 HP %d -> %d, want the 5 of battle damage", hp0, g.View(0).Me.HP)
	}
	if !slices.ContainsFunc(g.View(0).Me.Discard, func(c engine.Card) bool { return c.ID == "thornbush" }) {
		t.Fatalf("Thornbush not in the graveyard: %+v", g.View(0).Me.Discard)
	}
}

func TestSealingRuneNegatesKill(t *testing.T) {
	g := spellDuel(t, shipped(t, "fire_dragonkin"), shipped(t, "sealing_rune", "bulwark"))
	playHand(t, g, 0, "fire_dragonkin", "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "sealing_rune", "set:%d")
	playHand(t, g, 1, "bulwark", "summon:%d:0:defense")
	mustApply(t, g, 1, "end_turn")
	hp := g.View(1).Me.HP
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "attack:0:0")
	negated(t, runeWindow(t, g, 1), 0)
	// 5 ATK against 3 DEF: the battle itself costs 2 HP, the Tiêu diệt damage of 2 is negated.
	if got := g.View(1).Me.HP; got != hp-2 {
		t.Fatalf("P1 HP %d -> %d, want only the 2 of battle damage", hp, got)
	}
}

func TestSealingRuneIgnoresSpellTrapAndOwn(t *testing.T) {
	// A spell: seat 0 casts Fortune Reading; the rune of seat 1 has no window.
	g := spellDuel(t, shipped(t, "fortune_reading"), shipped(t, "sealing_rune"))
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "sealing_rune", "set:%d")
	mustApply(t, g, 1, "end_turn")
	playHand(t, g, 0, "fortune_reading", "cast:%d")
	noChainWindow(t, g)
	if slices.ContainsFunc(g.View(1).Me.Discard, func(c engine.Card) bool { return c.ID == "sealing_rune" }) {
		t.Fatal("the rune fired on a spell")
	}

	// A trap: seat 0's Vine Trap answers seat 1's attack; seat 1's rune has no window on it.
	g = spellDuel(t, shipped(t, "vine_trap"), shipped(t, "sealing_rune", "bulwark"))
	playHand(t, g, 0, "vine_trap", "set:%d")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "sealing_rune", "set:%d")
	playHand(t, g, 1, "bulwark", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "to_battle")
	mustApply(t, g, 1, "attack:0:direct")
	d := g.View(0).Decision
	if d == nil || d.Window != "trap" {
		t.Fatalf("no Vine Trap window: %+v", d)
	}
	evs := mustApply(t, g, 0, "choose:"+d.Options[0].ID)
	noChainWindow(t, g)
	if countType(evs, engine.EvAttackCancel) != 1 {
		t.Fatalf("Vine Trap did not resolve: %+v", evs)
	}

	// Its own monster: seat 1 activates Battle Mage with its own rune set; nobody answers.
	g = spellDuel(t, shipped(t, "bulwark"), shipped(t, "sealing_rune", "battle_mage"))
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "sealing_rune", "set:%d")
	playHand(t, g, 1, "battle_mage", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "end_turn")
	hp := g.View(0).Me.HP
	mustApply(t, g, 1, "activate:field:0")
	noChainWindow(t, g)
	if g.View(0).Me.HP != hp-2 {
		t.Fatalf("P0 HP %d -> %d, want the Mage's 2", hp, g.View(0).Me.HP)
	}
}

// TestSealingRuneNotInSetTurn: a trap set this turn cannot answer, even to the opponent's
// Bị phá fired by an attack of the turn.
func TestSealingRuneNotInSetTurn(t *testing.T) {
	g := spellDuel(t, shipped(t, "thornbush"), shipped(t, "sealing_rune", "fire_dragonkin"))
	playHand(t, g, 0, "thornbush", "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "sealing_rune", "set:%d")
	playHand(t, g, 1, "fire_dragonkin", "summon:%d:0:attack")
	hp := g.View(1).Me.HP
	mustApply(t, g, 1, "to_battle")
	mustApply(t, g, 1, "attack:0:0")
	noChainWindow(t, g)
	if g.View(1).Me.HP != hp-2 {
		t.Fatalf("P1 HP %d -> %d, want Thornbush's 2 (the rune was set this turn)", hp, g.View(1).Me.HP)
	}
}
