package effects

import (
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

const battleMageText = "deal 2 damage to the opponent; this monster cannot attack that turn."

// mageGame searches seeds for a game, seat 0 first with startHP life points, in which seat 0
// summons the Battle Mage in slot 0 in stance (turn 1), seat 1 passes (turn 2), and the game
// stops in seat 0's turn 3, Main 1. With summonOnly it stops right after the summon (turn 1).
func mageGame(t *testing.T, r *Runner, pool map[string]engine.Card, startHP int, stance string, summonOnly bool) *engine.Game {
	t.Helper()
	d0 := append([]engine.Card{pool["battle_mage"]}, cardsOf(ogre, 9)...)
	d1 := cardsOf(ogre, 10)
	return elfGame(t, r, d0, d1, startHP, func(p *play) {
		i := slices.IndexFunc(p.g.View(0).Me.Hand, func(c engine.Card) bool { return c.ID == "battle_mage" })
		if i < 0 {
			return
		}
		p.do(0, "summon:"+itoa(i)+":0:"+stance)
		if summonOnly {
			return
		}
		p.do(0, "end_turn")
		p.do(1, "end_turn")
	}, func(g *engine.Game) bool { return true })
}

func hasAttack(g *engine.Game) bool {
	return slices.ContainsFunc(actionIDs(g.LegalActions(0)), func(id string) bool { return strings.HasPrefix(id, "attack:") })
}

func TestBattleMageTextMatchesData(t *testing.T) {
	pool, r := loadReal(t)
	c := pool["battle_mage"]
	want := []engine.Effect{{Trigger: "per_turn", Text: battleMageText}}
	if !slices.Equal(c.Effects, want) || !r.Handles("battle_mage") {
		t.Fatalf("battle_mage effects %+v handled %v", c.Effects, r.Handles("battle_mage"))
	}
}

func TestBattleMageDeals2AndCannotAttack(t *testing.T) {
	pool, r := loadReal(t)
	g := mageGame(t, r, pool, 30, "attack", false)
	before := g.View(0).Opponent.HP
	evs, err := applySkip(g, 0, "activate:field:0")
	if err != nil {
		t.Fatal(err)
	}
	if got := g.View(0).Opponent.HP; got != before-2 {
		t.Fatalf("opponent HP %d -> %d, want -2", before, got)
	}
	var hit *engine.Event
	for i := range evs {
		if evs[i].Type == engine.EvDamage {
			hit = &evs[i]
		}
	}
	if hit == nil || hit.Player != 1 || hit.Amount != 2 || hit.Card == nil || hit.Card.ID != "battle_mage" {
		t.Fatalf("damage event %+v", hit)
	}
	if _, err := applySkip(g, 0, "to_battle"); err != nil {
		t.Fatal(err)
	}
	if hasAttack(g) {
		t.Fatalf("attack legal in battle after activation: %v", actionIDs(g.LegalActions(0)))
	}
}

// TestBattleMageAttackLegalWithoutActivation is the control for the test above: the same
// game, same phase, without the activation does offer an attack.
func TestBattleMageAttackLegalWithoutActivation(t *testing.T) {
	pool, r := loadReal(t)
	g := mageGame(t, r, pool, 30, "attack", false)
	if _, err := applySkip(g, 0, "to_battle"); err != nil {
		t.Fatal(err)
	}
	if !hasAttack(g) {
		t.Fatalf("no attack without activation: %v", actionIDs(g.LegalActions(0)))
	}
}

func TestBattleMageGateAfterAttack(t *testing.T) {
	pool, r := loadReal(t)
	g := mageGame(t, r, pool, 30, "attack", false)
	if !legalHas(g, "activate:field:0") {
		t.Fatal("activate missing before the Mage attacked")
	}
	if _, err := applySkip(g, 0, "to_battle"); err != nil {
		t.Fatal(err)
	}
	if !hasAttack(g) {
		t.Fatalf("no attack to test with: %v", actionIDs(g.LegalActions(0)))
	}
	if _, err := applySkip(g, 0, "attack:0:direct"); err != nil {
		t.Fatal(err)
	}
	if _, err := applySkip(g, 0, "end_battle"); err != nil {
		t.Fatal(err)
	}
	if legalHas(g, "activate:field:0") {
		t.Fatalf("activate legal after the Mage attacked: %v", actionIDs(g.LegalActions(0)))
	}
}

func TestBattleMageDefenseStanceAndTurn1(t *testing.T) {
	pool, r := loadReal(t)
	g := mageGame(t, r, pool, 30, "defense", false)
	if !legalHas(g, "activate:field:0") {
		t.Fatal("activate missing for a Mage in defense")
	}
	before := g.View(0).Opponent.HP
	if _, err := applySkip(g, 0, "activate:field:0"); err != nil {
		t.Fatal(err)
	}
	if g.View(0).Opponent.HP != before-2 {
		t.Fatalf("defense Mage dealt %d", before-g.View(0).Opponent.HP)
	}
	// The turn it is summoned (turn 1), even in attack.
	g = mageGame(t, r, pool, 30, "attack", true)
	if !legalHas(g, "activate:field:0") {
		t.Fatal("activate missing on the turn the Mage was summoned")
	}
	before = g.View(0).Opponent.HP
	if _, err := applySkip(g, 0, "activate:field:0"); err != nil {
		t.Fatal(err)
	}
	if g.View(0).Opponent.HP != before-2 {
		t.Fatalf("turn 1 Mage dealt %d", before-g.View(0).Opponent.HP)
	}
}

func TestBattleMageLethal(t *testing.T) {
	pool, r := loadReal(t)
	g := mageGame(t, r, pool, 2, "attack", false)
	if _, err := applySkip(g, 0, "activate:field:0"); err != nil {
		t.Fatal(err)
	}
	if winner, over := g.Winner(); !over || winner != 0 {
		t.Fatalf("winner %d over %v, want seat 0 to win", winner, over)
	}
	if hp := g.View(0).Opponent.HP; hp != 0 {
		t.Fatalf("opponent HP %d, want 0", hp)
	}
}
