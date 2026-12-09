package effects

import (
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-083: Barren Waste (MYT 118), an environment whose only rule is the larger_side lock.

func TestBarrenWasteData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	c, m := pool["barren_waste"], meta["barren_waste"]
	if c.Name != "Barren Waste" || m.NameVI != "Đồng Hoang" || m.Series.Code != "MYT" || m.No != 118 || m.Rarity != "rare" || c.Faction != "" {
		t.Fatalf("identity %+v meta %+v", c, m)
	}
	if !c.IsSpell() || c.Spell != engine.SpellEnvironment || c.Environment != (engine.EnvStats{Lock: "larger_side"}) || len(c.Effects) != 0 {
		t.Fatalf("shape %+v", c)
	}
	if c.Text != "Monsters of the side with more monsters cannot attack. At the end of each turn, if both sides have the same number of monsters, destroy this card." {
		t.Fatalf("text_en %q", c.Text)
	}
	if m.ViResolved.Text != "Quái của bên có nhiều quái hơn không được tấn công. Cuối mỗi lượt: nếu hai bên có số quái bằng nhau, phá lá này." {
		t.Fatalf("text %q", m.ViResolved.Text)
	}
	decks, err := cards.LoadDecks("../../data/decks", pool, meta, nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, d := range decks {
		if slices.ContainsFunc(d.Cards, func(x engine.Card) bool { return x.ID == "barren_waste" }) {
			t.Errorf("deck %s holds Barren Waste", name)
		}
	}
}

func wasteHasAttack(g *engine.Game, p engine.PlayerID) bool {
	for _, a := range g.LegalActions(p) {
		if strings.HasPrefix(a.ID, "attack:") {
			return true
		}
	}
	return false
}

// TestBarrenWastePlayed: cast while ahead 2-1, the caster has no attack and the card stays.
func TestBarrenWastePlayed(t *testing.T) {
	g := spellDuel(t, shipped(t, "barren_waste", "sprout", "bulwark"), shipped(t, "sprout"))
	playHand(t, g, 0, "sprout", "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "sprout", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")

	playHand(t, g, 0, "bulwark", "summon:%d:1:defense")
	playHand(t, g, 0, "barren_waste", "cast:%d")
	if v := g.View(0); v.Me.Env == nil || v.Me.Env.ID != "barren_waste" {
		t.Fatalf("env zone %+v", v.Me.Env)
	}
	mustApply(t, g, 0, "to_battle")
	if !g.View(0).Me.AttacksLocked || wasteHasAttack(g, 0) {
		t.Fatal("caster ahead 2-1 must have no attack")
	}
	mustApply(t, g, 0, "end_turn")
	if g.View(0).Me.Env == nil || g.View(1).Me.AttacksLocked {
		t.Fatal("the card stays at 2-1 and the smaller side is not locked")
	}
}

// TestBarrenWasteOpponentAheadLocked: cast while behind 0-1; the opponent, ahead, has no attack.
func TestBarrenWasteOpponentAheadLocked(t *testing.T) {
	g := spellDuel(t, shipped(t, "barren_waste"), shipped(t, "sprout"))
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "sprout", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")
	playHand(t, g, 0, "barren_waste", "cast:%d")
	mustApply(t, g, 0, "end_turn")
	if g.View(0).Me.Env == nil {
		t.Fatal("destroyed at 0-1")
	}
	mustApply(t, g, 1, "to_battle")
	if !g.View(1).Me.AttacksLocked || wasteHasAttack(g, 1) {
		t.Fatal("opponent ahead 0-1 must have no attack")
	}
}

func TestBarrenWasteDiesOnEqualTurnEnd(t *testing.T) {
	g := spellDuel(t, shipped(t, "barren_waste", "sprout"), shipped(t, "sprout"))
	playHand(t, g, 0, "sprout", "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "sprout", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")
	playHand(t, g, 0, "barren_waste", "cast:%d")
	evs := mustApply(t, g, 0, "end_turn")
	var found bool
	for _, e := range evs {
		if e.Type == engine.EvDestroy && e.Zone == engine.ZoneEnv && e.Detail == "even" && e.Card.ID == "barren_waste" {
			found = true
		}
	}
	if !found || g.View(0).Me.Env != nil || countID(g.View(0).Me.Discard, "barren_waste") != 1 {
		t.Fatalf("destroyed %v env %+v", found, g.View(0).Me.Env)
	}
}
