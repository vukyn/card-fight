package effects

import (
	"reflect"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

const goblinKingText = `+1 ATK for each other Goblin monster on your field.`

// TestGoblinKingTextMatchesBehaviour is the anti-drift guard: "Trên sân", +1 per Goblin on
// your own field, the King itself left out.
func TestGoblinKingTextMatchesBehaviour(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	k := pool["goblin_king"]
	if !slices.Equal(k.Effects, []engine.Effect{{Trigger: "on_field", Text: goblinKingText}}) || !r.Handles("goblin_king") {
		t.Fatalf("goblin_king effects %+v handled %v", k.Effects, r.Handles("goblin_king"))
	}
	api := &recAPI{count: 3}
	if got := r.OnField(api, 0, k); !reflect.DeepEqual(got, engine.FieldBonus{Self: 3}) || l.text() != "" {
		t.Fatalf("OnField = %+v, log %q", got, l.text())
	}
	if want := []string{"faction=goblin|true"}; !reflect.DeepEqual(api.countArgs, want) {
		t.Fatalf("count args %v, want %v", api.countArgs, want)
	}
}

// TestGoblinKingInGame: seat 0 summons a Goblin Warrior, then a Goblin Queen sacrificing it
// (Hiến tế 1 "Goblin"), then the King (Hiện diện met); the King's view carries atk_aura 1 and
// it fights at 9.
func TestGoblinKingInGame(t *testing.T) {
	pool, r := loadReal(t)
	deck := make([]engine.Card, engine.DefaultRuleset().DeckSize)
	for i := range deck {
		deck[i] = []engine.Card{pool["goblin_queen"], pool["goblin_king"], pool["goblin_warrior"]}[i%3]
	}
	idx := func(hand []engine.Card, id string) int {
		return slices.IndexFunc(hand, func(c engine.Card) bool { return c.ID == id })
	}
	// The seed search below relies on the three-card deal, so pin it.
	rules := engine.DefaultRuleset()
	rules.StartHand = 3
	for seed := int64(1); seed < 500; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{deck, deckOf(ogre)}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g) // the toss winner goes first; hands are dealt
		hand := g.View(0).Me.Hand
		if g.Current() != 0 || idx(hand, "goblin_warrior") < 0 || idx(hand, "goblin_queen") < 0 {
			continue
		}
		mustApply(t, g, 0, "summon:"+itoa(idx(hand, "goblin_warrior"))+":0:attack")
		mustApply(t, g, 0, "end_turn")
		mustApply(t, g, 1, "end_turn")
		mustApply(t, g, 0, "summon:"+itoa(idx(g.View(0).Me.Hand, "goblin_queen"))+":0:attack:0")
		mustApply(t, g, 0, "end_turn")
		mustApply(t, g, 1, "end_turn")
		if idx(g.View(0).Me.Hand, "goblin_king") < 0 {
			continue
		}
		mustApply(t, g, 0, "summon:"+itoa(idx(g.View(0).Me.Hand, "goblin_king"))+":1:attack")
		u := g.View(0).Me.Field[1]
		if u == nil || u.Card.ID != "goblin_king" || u.ATKAura != 1 || u.ATKBonus != 0 {
			t.Fatalf("king %+v", u)
		}
		if q := g.View(1).Opponent.Field[0]; q.Card.ID != "goblin_queen" || q.ATKAura != 0 {
			t.Fatalf("queen %+v", q)
		}
		return
	}
	t.Fatal("no seed with seat 0 first holding a warrior and a queen, then a king")
}

func itoa(i int) string { return string(rune('0' + i)) }
