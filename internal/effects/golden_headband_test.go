package effects

import (
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// TestGoldenHeadbandInGame (EFX-068): the shipped Golden Headband goes on the opponent's monster,
// takes 2 ATK and locks its attacks only while Tang Sanzang stands on the caster's field. Leaving
// to the caster's graveyard is pinned in internal/engine (TestOppEquipLeavesToCasterGraveyard).
func TestGoldenHeadbandInGame(t *testing.T) {
	g := spellDuel(t, shipped(t, "golden_headband", "tang_sanzang"), []engine.Card{ogre})
	if got := actionIDs(g.LegalActions(0)); legalHasPrefix(g, "cast:") {
		t.Fatalf("headband castable with no opponent monster: %v", got)
	}
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "ogre", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")

	playHand(t, g, 0, "golden_headband", "cast:%d:0")
	v := g.View(0)
	if z := v.Me.Spells[0]; z == nil || z.Card.ID != "golden_headband" || !z.EquipOpp || z.EquipTo != 0 {
		t.Fatalf("zone %+v", z)
	}
	if u := v.Opponent.Field[0]; u.Card.ATK+u.ATKBonus+u.ATKAura != 3 || u.AttackLocked {
		t.Fatalf("ogre view %+v", u)
	}
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "to_battle")
	if ids := attackIDs(g, 1); len(ids) == 0 {
		t.Fatal("no Tang Sanzang: the Ogre should still attack")
	}
	mustApply(t, g, 1, "end_turn")

	playHand(t, g, 0, "tang_sanzang", "summon:%d:1:defense")
	if u := g.View(1).Me.Field[0]; !u.AttackLocked || u.AttackLockWhile == nil || u.AttackLockWhile.Name != "Tang Sanzang" {
		t.Fatalf("ogre view with Tang %+v", u)
	}
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "to_battle")
	if ids := attackIDs(g, 1); len(ids) != 0 {
		t.Fatalf("Tang on the field: the Ogre attacks %v", ids)
	}
}
