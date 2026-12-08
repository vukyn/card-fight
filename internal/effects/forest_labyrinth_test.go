package effects

import (
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

const forestLabyrinthText = "Lasts up to 3 turns. While this card is on the field, the opponent's monsters cannot attack. Each of your End phases: lose 3 HP."

func TestForestLabyrinthData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	c, ok := pool["forest_labyrinth"]
	if !ok {
		t.Fatal("forest_labyrinth is not in the pool")
	}
	m := meta["forest_labyrinth"]
	if c.Name != "Forest Labyrinth" || m.NameVI != "Mê Cung Rừng Rậm" || m.No != 38 || m.Rarity != "epic" || c.Faction != "forest" ||
		!c.IsSpell() || c.Spell != engine.SpellContinuous || c.Text != forestLabyrinthText {
		t.Fatalf("card %+v meta %+v", c, m)
	}
	if c.Continuous != (engine.ContinuousStats{Turns: 3, UpkeepHP: 3, LockOpponentAttacks: true}) || len(c.Effects) != 0 || r.Handles("forest_labyrinth") {
		t.Fatalf("continuous %+v effects %+v handled %v", c.Continuous, c.Effects, r.Handles("forest_labyrinth"))
	}
}

func TestForestLabyrinthLimit(t *testing.T) {
	pool, _, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	limits, err := cards.LoadLimits("../../data/limits.yaml", pool)
	if err != nil {
		t.Fatal(err)
	}
	if got := limits.Max("forest_labyrinth"); got != 1 {
		t.Fatalf("forest_labyrinth limit %d, want 1", got)
	}
}

// TestGustLiftsForestLabyrinth: seat 1, locked in turn 4, casts the shipped Gust on the Labyrinth;
// the lock goes at once and to_battle lists an attack (RUL-017).
func TestGustLiftsForestLabyrinth(t *testing.T) {
	g := spellDuel(t, shipped(t, "forest_labyrinth"), append([]engine.Card{ogre}, shipped(t, "gust")...))
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "ogre", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")
	playHand(t, g, 0, "forest_labyrinth", "cast:%d")
	mustApply(t, g, 0, "end_turn")
	if !g.View(1).Me.AttacksLocked {
		t.Fatal("turn 4: not locked before Gust")
	}

	playHand(t, g, 1, "gust", "cast:%d")
	mustApply(t, g, 1, "choose:p0:0")
	if v := g.View(1); v.Me.AttacksLocked || v.Opponent.Spells[0] != nil {
		t.Fatalf("after Gust: locked %v zone %+v", v.Me.AttacksLocked, v.Opponent.Spells[0])
	}
	mustApply(t, g, 1, "to_battle")
	if ids := attackIDs(g, 1); len(ids) == 0 {
		t.Fatal("turn 4: no attack after Gust destroyed the Labyrinth")
	}
}

// TestForestLabyrinthInGame: seat 0 casts it in turn 3; seat 1's Ogre cannot attack in turn 4;
// seat 0 pays 3 HP at the End of turns 3 and 5.
func TestForestLabyrinthInGame(t *testing.T) {
	g := spellDuel(t, shipped(t, "forest_labyrinth"), []engine.Card{ogre})
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "ogre", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")

	hp := g.View(0).Me.HP
	playHand(t, g, 0, "forest_labyrinth", "cast:%d")
	mustApply(t, g, 0, "end_turn")
	if got := g.View(0).Me.HP; got != hp-3 {
		t.Fatalf("hp %d after the first End, want %d", got, hp-3)
	}
	mustApply(t, g, 1, "to_battle")
	if ids := attackIDs(g, 1); len(ids) != 0 || !g.View(1).Me.AttacksLocked {
		t.Fatalf("turn 4: attacks %v under the lock", ids)
	}
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "end_turn")
	v := g.View(0)
	if v.Me.HP != hp-6 || v.Me.Spells[0] == nil || v.Me.Spells[0].TurnsLeft != 1 {
		t.Fatalf("after turn 5: hp %d zone %+v", v.Me.HP, v.Me.Spells[0])
	}
}
