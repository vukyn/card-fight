package effects

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// equipTargets lists the slots seat 0 may equip with its first hand card of this id.
func equipTargets(t *testing.T, g *engine.Game, id string) []string {
	t.Helper()
	prefix := fmt.Sprintf("cast:%d:", handOf(g, 0, id))
	var slots []string
	for _, a := range actionIDs(g.LegalActions(0)) {
		if s, ok := strings.CutPrefix(a, prefix); ok {
			slots = append(slots, s)
		}
	}
	return slots
}

// TestFactionEquipsTarget: Dragon Scale Armor and Goblin Axe list cast:<h>:<s> only for own
// units of their faction, never for a token or a unit of another faction.
func TestFactionEquipsTarget(t *testing.T) {
	g := spellDuel(t,
		shipped(t, "slime", "goblin_scout", "dragon_egg", "goblin_axe", "dragon_scale_armor"),
		[]engine.Card{ogre})
	playHand(t, g, 0, "slime", "summon:%d:0:attack")
	if a, s := equipTargets(t, g, "goblin_axe"), equipTargets(t, g, "dragon_scale_armor"); len(a)+len(s) != 0 {
		t.Fatalf("targets beside a faction-less Slime: axe %v armor %v", a, s)
	}
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "ogre", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")

	// The Slime dies on the Ogre and leaves a token in slot 0; a Goblin joins it in slot 1.
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "attack:0:0")
	mustApply(t, g, 0, "choose:defense:0")
	if u := g.View(0).Me.Field[0]; u == nil || !u.Card.Token {
		t.Fatalf("slot 0 %+v, want the Slime token", u)
	}
	mustApply(t, g, 0, "end_battle")
	playHand(t, g, 0, "goblin_scout", "summon:%d:1:attack")
	if a, s := equipTargets(t, g, "goblin_axe"), equipTargets(t, g, "dragon_scale_armor"); !slices.Equal(a, []string{"1"}) || len(s) != 0 {
		t.Fatalf("axe %v armor %v, want the axe on slot 1 only and no armor target", a, s)
	}
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn")

	playHand(t, g, 0, "dragon_egg", "summon:%d:2:defense")
	if a, s := equipTargets(t, g, "goblin_axe"), equipTargets(t, g, "dragon_scale_armor"); !slices.Equal(a, []string{"1"}) || !slices.Equal(s, []string{"2"}) {
		t.Fatalf("axe %v armor %v, want the axe on slot 1 and the armor on slot 2", a, s)
	}
	playHand(t, g, 0, "goblin_axe", "cast:%d:1")
	playHand(t, g, 0, "dragon_scale_armor", "cast:%d:2")
	v := g.View(0)
	if got := unitATK(v.Me.Field[1]); got != 4 {
		t.Fatalf("Goblin Scout with the axe: ATK %d, want 4", got)
	}
	if u := v.Me.Field[2]; u == nil || u.UndyingBonus != 1 {
		t.Fatalf("Dragon Egg with the armor: %+v, want undying bonus 1", u)
	}
}
