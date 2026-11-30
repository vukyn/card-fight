package effects

import (
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-055 cards 3 and 4: Guardian Veil and Warding Charm.

// TestWardCardsTextMatchesData pins both cards: a rare faction-less trap with two effects (the
// same text for Khi bị tấn công and Khi đối thủ kích hoạt hiệu ứng) and no limit.
func TestWardCardsTextMatchesData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	_, r := loadReal(t)
	limits, err := cards.LoadLimits("../../data/limits.yaml", pool)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, name, vi, text, textEN string
		no                         int
	}{
		{"guardian_veil", "Guardian Veil", "Màn Chắn Thiêng", "Lượt này, quái của bạn không bị phá huỷ.", "This turn, your monsters cannot be destroyed.", 64},
		{"warding_charm", "Warding Charm", "Bùa Hộ Thân", "Lượt này, bạn không nhận sát thương.", "This turn, you take no damage.", 65},
	} {
		c, m := pool[tc.id], meta[tc.id]
		if c.Name != tc.name || m.NameVI != tc.vi || m.No != tc.no || m.Rarity != "rare" || c.Faction != "" || !c.IsTrap() || !r.Handles(tc.id) {
			t.Errorf("%s identity: %q %q no %d %q %q trap %v", tc.id, c.Name, m.NameVI, m.No, m.Rarity, c.Faction, c.IsTrap())
		}
		want := []engine.Effect{{Trigger: cards.TriggerAttacked, Text: tc.text}, {Trigger: cards.TriggerOppEffect, Text: tc.text}}
		if !slices.Equal(c.Effects, want) || m.Effects == nil || m.Effects.Script != tc.id+".lua" {
			t.Errorf("%s effects %+v meta %+v", tc.id, c.Effects, m.Effects)
		}
		if len(m.Loc.Effects) != 2 || m.Loc.Effects[0].EN != tc.textEN || m.Loc.Effects[1].EN != tc.textEN {
			t.Errorf("%s text_en %+v", tc.id, m.Loc.Effects)
		}
		if _, ok := limits[tc.id]; ok {
			t.Errorf("%s has a limit", tc.id)
		}
		for _, st := range []string{"normal", "foil", "fullart"} {
			if !slices.ContainsFunc(m.Printings, func(p cards.Printing) bool { return p.Style == st && p.Image == tc.id+".webp" }) {
				t.Errorf("%s lacks printing %s: %+v", tc.id, st, m.Printings)
			}
		}
	}
}

// wardWindow answers seat's open window (attack trap or chain) by firing the one trap in it.
func wardWindow(t *testing.T, g *engine.Game, seat engine.PlayerID, window, label string) []engine.Event {
	t.Helper()
	d := g.View(seat).Decision
	if d == nil || d.Window != window || len(d.Options) != 2 || d.Options[0].Label != label {
		t.Fatalf("no %s window for %s: %+v", window, label, d)
	}
	return mustApply(t, g, seat, "choose:"+d.Options[0].ID)
}

func wardEvents(evs []engine.Event) []engine.Event {
	return slices.DeleteFunc(slices.Clone(evs), func(e engine.Event) bool { return e.Type != engine.EvWard })
}

// TestGuardianVeilInAttackWindow: the attacked monster survives a battle it would lose; the HP
// damage still applies.
func TestGuardianVeilInAttackWindow(t *testing.T) {
	g := spellDuel(t, shipped(t, "squire"), shipped(t, "guardian_veil", "sprout"))
	playHand(t, g, 0, "squire", "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "guardian_veil", "set:%d")
	playHand(t, g, 1, "sprout", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "to_battle")
	hp := g.View(1).Me.HP
	mustApply(t, g, 0, "attack:0:0")
	evs := wardWindow(t, g, 1, "trap", "Guardian Veil")
	if u := g.View(1).Me.Field[0]; u == nil || u.Card.ID != "sprout" {
		t.Fatalf("the attacked monster did not survive: %+v", u)
	}
	if got := g.View(1).Me.HP; got != hp-1 {
		t.Fatalf("HP %d -> %d, want the battle damage 1 to apply", hp, got)
	}
	if w := wardEvents(evs); len(w) != 1 || w[0].Player != 1 || w[0].Detail != "turn" {
		t.Fatalf("ward events %+v", w)
	}
	if slices.ContainsFunc(g.View(1).Me.Discard, func(c engine.Card) bool { return c.ID == "sprout" }) {
		t.Fatal("sprout reached the graveyard")
	}
}

// TestGuardianVeilAgainstCataclysm: fired in the chain window answering Cataclysm, the owner's
// monsters survive and the opponent's die.
func TestGuardianVeilAgainstCataclysm(t *testing.T) {
	g := spellDuel(t, shipped(t, "cataclysm"), shipped(t, "guardian_veil"))
	playHand(t, g, 0, "pad", "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "guardian_veil", "set:%d")
	playHand(t, g, 1, "pad", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")
	playHand(t, g, 0, "cataclysm", "cast:%d")
	wardWindow(t, g, 1, "chain", "Guardian Veil")
	if g.View(1).Me.Field[0] == nil {
		t.Fatal("the veil owner's monster was destroyed")
	}
	if g.View(0).Me.Field[0] != nil {
		t.Fatalf("the opponent's monster survived: %+v", g.View(0).Me.Field[0])
	}
}

// TestWardingCharmAgainstBattleMage: fired in the chain window answering a Battle Mage
// activation (opp_effect), the 2 damage is prevented and the Mage's cost stays paid.
func TestWardingCharmAgainstBattleMage(t *testing.T) {
	g := spellDuel(t, shipped(t, "battle_mage"), shipped(t, "warding_charm"))
	playHand(t, g, 0, "battle_mage", "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "warding_charm", "set:%d")
	mustApply(t, g, 1, "end_turn")
	hp := g.View(1).Me.HP
	mustApply(t, g, 0, "activate:field:0")
	evs := wardWindow(t, g, 1, "chain", "Warding Charm")
	if got := g.View(1).Me.HP; got != hp {
		t.Fatalf("HP %d -> %d, the damage was not prevented", hp, got)
	}
	if w := wardEvents(evs); len(w) != 1 || w[0].Player != 1 || w[0].Detail != "damage" || w[0].Amount != 2 {
		t.Fatalf("ward events %+v", w)
	}
	if u := g.View(0).Me.Field[0]; u == nil || !u.Attacked {
		t.Fatalf("the Mage %+v: its cost was not kept", u)
	}
}

// TestWardingCharmInAttackWindow: a direct attack's damage is prevented, and so is a second
// attack the same turn.
func TestWardingCharmInAttackWindow(t *testing.T) {
	g := spellDuel(t, shipped(t, "squire"), shipped(t, "warding_charm"))
	playHand(t, g, 0, "squire", "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "warding_charm", "set:%d")
	mustApply(t, g, 1, "end_turn")
	playHand(t, g, 0, "pad", "summon:%d:1:attack")
	mustApply(t, g, 0, "to_battle")
	hp := g.View(1).Me.HP
	mustApply(t, g, 0, "attack:0:direct")
	wardWindow(t, g, 1, "trap", "Warding Charm")
	if got := g.View(1).Me.HP; got != hp {
		t.Fatalf("HP %d -> %d after the first attack", hp, got)
	}
	mustApply(t, g, 0, "attack:1:direct")
	if got := g.View(1).Me.HP; got != hp {
		t.Fatalf("HP %d -> %d after the second attack", hp, got)
	}
}

// TestWardExpiresWithTheTurn: a ward fired in the opponent's turn 3 no longer protects in the
// owner's next turn (turn 4, reached by a real end_turn).
func TestWardExpiresWithTheTurn(t *testing.T) {
	// Guardian Veil: the sprout survives turn 3's lost battle, then dies attacking in turn 4.
	g := spellDuel(t, shipped(t, "squire"), shipped(t, "guardian_veil", "sprout"))
	playHand(t, g, 0, "squire", "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "guardian_veil", "set:%d")
	playHand(t, g, 1, "sprout", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "attack:0:0")
	wardWindow(t, g, 1, "trap", "Guardian Veil")
	mustApply(t, g, 0, "end_turn")
	if g.View(1).Me.Field[0] == nil {
		t.Fatal("sprout lost in turn 3")
	}
	mustApply(t, g, 1, "to_battle")
	mustApply(t, g, 1, "attack:0:0")
	if g.View(1).Me.Field[0] != nil {
		t.Fatal("the ward still protects in the owner's next turn")
	}

	// Warding Charm: a direct hit in turn 3 is prevented, the same hit in turn 5 is not.
	g = spellDuel(t, shipped(t, "squire"), shipped(t, "warding_charm", "sprout"))
	playHand(t, g, 0, "squire", "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "warding_charm", "set:%d")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "to_battle")
	hp := g.View(1).Me.HP
	mustApply(t, g, 0, "attack:0:direct")
	wardWindow(t, g, 1, "trap", "Warding Charm")
	if g.View(1).Me.HP != hp {
		t.Fatal("charm did not prevent the damage")
	}
	mustApply(t, g, 0, "end_turn")
	// Seat 1 passes turn 4; the same hit in turn 5 lands.
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "attack:0:direct")
	if got := g.View(1).Me.HP; got != hp-3 {
		t.Fatalf("HP %d -> %d, want the turn 5 hit of 3 to land", hp, got)
	}
}
