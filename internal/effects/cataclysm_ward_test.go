package effects

import (
	"fmt"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-055 cards 7 and 8.

func TestCataclysmWardData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	c, w := pool["cataclysm"], pool["arcane_ward"]
	mc, mw := meta["cataclysm"], meta["arcane_ward"]
	if c.Name != "Cataclysm" || mc.NameVI != "Đại Thảm Hoạ" || mc.No != 57 || mc.Rarity != "epic" || c.Faction != "" ||
		c.Spell != engine.SpellInstant || !r.Handles("cataclysm") ||
		len(c.Effects) != 1 || c.Effects[0] != (engine.Effect{Trigger: cards.TriggerCast, Text: "Destroy all monsters on the field."}) {
		t.Fatalf("cataclysm %+v meta %+v", c, mc)
	}
	if w.Name != "Arcane Ward" || mw.NameVI != "Khiên Phép" || mw.No != 58 || mw.Rarity != "rare" || w.Faction != "" ||
		w.Spell != engine.SpellEquip || w.Equip != (engine.EquipStats{ImmuneEffectDestroy: true}) ||
		w.Text != "The equipped monster cannot be destroyed by effects." {
		t.Fatalf("arcane_ward %+v meta %+v", w, mw)
	}
	limits, err := cards.LoadLimits("../../data/limits.yaml", pool)
	if err != nil {
		t.Fatal(err)
	}
	if n, ok := limits["cataclysm"]; !ok || n != 1 {
		t.Fatalf("cataclysm limit %v %v, want 1", n, ok)
	}
}

func castable(g *engine.Game, p engine.PlayerID, id string) bool {
	h := handOf(g, p, id)
	return slices.ContainsFunc(g.LegalActions(p), func(a engine.Action) bool { return a.ID == fmt.Sprintf("cast:%d", h) })
}

// Seat 0 summons a pad (warded when ward), seat 1 summons a pad, then seat 0 is in Main 1 of turn 3.
func cataclysmBoard(t *testing.T, ward bool) *engine.Game {
	t.Helper()
	g := spellDuel(t, shipped(t, "cataclysm", "arcane_ward"), nil)
	playHand(t, g, 0, "pad", "summon:%d:0:attack")
	if ward {
		playHand(t, g, 0, "arcane_ward", "cast:%d:0")
	}
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "pad", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")
	return g
}

func TestCataclysmDestroysBothSides(t *testing.T) {
	g := cataclysmBoard(t, false)
	evs := playHand(t, g, 0, "cataclysm", "cast:%d")
	destroyed := 0
	for _, e := range evs {
		if e.Type == engine.EvDestroy && e.Card != nil && e.Card.ID == "pad" {
			destroyed++
		}
	}
	if destroyed != 2 || g.View(0).Me.Field[0] != nil || g.View(1).Me.Field[0] != nil {
		t.Fatalf("destroyed %d, fields %+v / %+v", destroyed, g.View(0).Me.Field, g.View(1).Me.Field)
	}
}

// TestCataclysmStoneGolemFindsEmptyField (RUL-018 OC1, owner choice A 2026-11-29): Cataclysm
// destroys every monster before any Bị phá runs, so a Stone Golem on a full field finds it empty
// and places 2 Rubble (inline it found one free slot and placed 1). Since WEB-023 the owner
// picks each Rubble's slot: the first step offers all three slots, which is the empty field.
func TestCataclysmStoneGolemFindsEmptyField(t *testing.T) {
	g := spellDuel(t, shipped(t, "cataclysm"), shipped(t, "stone_golem"))
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "stone_golem", "summon:%d:0:attack")
	for _, slot := range []int{1, 2} {
		mustApply(t, g, 1, "end_turn")
		mustApply(t, g, 0, "end_turn")
		playHand(t, g, 1, "pad", fmt.Sprintf("summon:%%d:%d:attack", slot))
	}
	mustApply(t, g, 1, "end_turn")
	for s, u := range g.View(1).Me.Field {
		if u == nil {
			t.Fatalf("slot %d empty before Cataclysm: %+v", s, g.View(1).Me.Field)
		}
	}
	playHand(t, g, 0, "cataclysm", "cast:%d")
	if d := g.View(1).Decision; d == nil || d.Window != "place" || d.Card.ID != "rubble_token" || len(d.Options) != 3 {
		t.Fatalf("first Rubble step = %+v, want a place step over all 3 slots", d)
	}
	answerPlace(t, g, 1, 0, engine.StanceDefense)
	answerPlace(t, g, 1, 1, engine.StanceDefense)
	f := g.View(1).Me.Field
	for s, want := range []bool{true, true, false} {
		u := f[s]
		if got := u != nil; got != want {
			t.Fatalf("slot %d holds %v, want rubble %v: %+v", s, got, want, f)
		}
		if u != nil && (u.Card.ID != "rubble_token" || u.Stance != engine.StanceDefense) {
			t.Fatalf("slot %d: %+v, want rubble_token in defense", s, u)
		}
	}
}

func TestArcaneWardSurvivesCataclysm(t *testing.T) {
	g := cataclysmBoard(t, true)
	if !g.View(1).Opponent.Field[0].EffectImmune {
		t.Fatal("the warded unit is not effect_immune in the opponent's view")
	}
	evs := playHand(t, g, 0, "cataclysm", "cast:%d")
	if g.View(0).Me.Field[0] == nil || g.View(1).Me.Field[0] != nil {
		t.Fatalf("fields %+v / %+v: the warded pad stays, the other goes", g.View(0).Me.Field, g.View(1).Me.Field)
	}
	if !slices.ContainsFunc(evs, func(e engine.Event) bool { return e.Type == engine.EvWard && e.Player == 0 }) {
		t.Fatal("no ward event")
	}
}

func TestCataclysmGate(t *testing.T) {
	g := spellDuel(t, shipped(t, "cataclysm", "arcane_ward"), nil)
	if castable(g, 0, "cataclysm") {
		t.Fatal("castable with no monster on the field")
	}
	playHand(t, g, 0, "pad", "summon:%d:0:attack")
	if !castable(g, 0, "cataclysm") {
		t.Fatal("not castable with a monster on the field")
	}
	playHand(t, g, 0, "arcane_ward", "cast:%d:0")
	if castable(g, 0, "cataclysm") {
		t.Fatal("castable with only a warded monster on the field")
	}
}
