package effects

import (
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

const (
	knightAttackText  = "the attacked monster gets −1 ATK / −1 DEF for that battle."
	knightPerTurnText = "pay 3 HP: it can attack 1 more time."
)

var (
	wall = engine.Card{ID: "wall", Name: "Wall", ATK: 6, DEF: 4}
	tank = engine.Card{ID: "tank", Name: "Tank", ATK: 3, DEF: 12}
)

// knightGame searches seeds for a game, seat 0 first with startHP life points, in which seat 0
// summons an Ogre (turn 1), seat 1 summons target in defense (turn 2), and seat 0 summons the
// Dark Knight in slot 0 sacrificing the Ogre (turn 3); it stops in seat 0's Main 1.
func knightGame(t *testing.T, r *Runner, pool map[string]engine.Card, startHP int, target engine.Card) *engine.Game {
	t.Helper()
	d0 := append([]engine.Card{pool["dark_knight"]}, cardsOf(ogre, 9)...)
	d1 := cardsOf(target, 10)
	rules := engine.DefaultRuleset()
	rules.StartHand = 5
	rules.StartHP = startHP
	rules.DeckMin, rules.DeckMax = len(d0), len(d0)
	rules.MaxHand = 10
	for seed := int64(1); seed < 20000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{d0, d1}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		p := &play{g: g}
		p.summon(0, "ogre", 0)
		p.do(0, "end_turn")
		i := slices.IndexFunc(g.View(1).Me.Hand, func(c engine.Card) bool { return c.ID == target.ID })
		if i < 0 {
			continue
		}
		p.do(1, "summon:"+itoa(i)+":0:defense")
		p.do(1, "end_turn")
		k := slices.IndexFunc(g.View(0).Me.Hand, func(c engine.Card) bool { return c.ID == "dark_knight" })
		if k < 0 {
			continue
		}
		p.do(0, "summon:"+itoa(k)+":0:attack:0")
		if p.err == nil {
			return g
		}
	}
	t.Fatal("no seed plays the scenario")
	return nil
}

func TestDarkKnightTexts(t *testing.T) {
	pool, r := loadReal(t)
	c := pool["dark_knight"]
	want := []engine.Effect{
		{Trigger: "attack", Text: knightAttackText},
		{Trigger: "per_turn", Text: knightPerTurnText},
	}
	if !slices.Equal(c.Effects, want) || !r.Handles("dark_knight") {
		t.Fatalf("dark_knight effects %+v handled %v", c.Effects, r.Handles("dark_knight"))
	}
	if c.Cost != (engine.Cost{Sacrifice: 1}) {
		t.Fatalf("dark_knight cost %+v, want Hiến tế 1", c.Cost)
	}
}

func TestDarkKnightWeakensTarget(t *testing.T) {
	pool, r := loadReal(t)
	g := knightGame(t, r, pool, 30, wall)
	applySkip(g, 0, "to_battle")
	evs, err := applySkip(g, 0, "attack:0:0")
	if err != nil {
		t.Fatal(err)
	}
	var mod string
	for _, e := range evs {
		if e.Type == engine.EvEffect && e.Detail == engine.TriggerAttack { // RUL-018 OC4: the mod rides on effect(attack)
			mod = e.Mod
		}
	}
	if mod != "-1/-1" || g.View(0).Opponent.Field[0] != nil {
		t.Fatalf("mod %q, target still there %v", mod, g.View(0).Opponent.Field[0] != nil)
	}
	// A survivor gets its stats back after the battle.
	g = knightGame(t, r, pool, 30, tank)
	applySkip(g, 0, "to_battle")
	if _, err := applySkip(g, 0, "attack:0:0"); err != nil {
		t.Fatal(err)
	}
	u := g.View(0).Opponent.Field[0]
	if u == nil || u.Card.ATK != 3 || u.Card.DEF != 12 {
		t.Fatalf("survivor %+v, want 3/12", u)
	}
}

func TestDarkKnightGate(t *testing.T) {
	pool, r := loadReal(t)
	if g := knightGame(t, r, pool, 3, wall); legalHas(g, "activate:field:0") {
		t.Fatal("activate listed at HP 3")
	}
	if g := knightGame(t, r, pool, 4, wall); !legalHas(g, "activate:field:0") {
		t.Fatal("activate missing at HP 4")
	}
}

func TestDarkKnightExtraAttack(t *testing.T) {
	pool, r := loadReal(t)
	g := knightGame(t, r, pool, 30, tank)
	before := g.View(0).Me.HP
	evs, err := applySkip(g, 0, "activate:field:0")
	if err != nil {
		t.Fatal(err)
	}
	if g.View(0).Me.HP != before-3 || !slices.Contains(typesOfEvents(evs, engine.EvCost), string(engine.EvCost)) {
		t.Fatalf("hp %d -> %d, events %v", before, g.View(0).Me.HP, typesOfEvents(evs, engine.EvCost))
	}
	applySkip(g, 0, "to_battle")
	for i := range 2 {
		if _, err := applySkip(g, 0, "attack:0:0"); err != nil {
			t.Fatalf("attack %d: %v", i+1, err)
		}
	}
	for _, id := range actionIDs(g.LegalActions(0)) {
		if len(id) > 7 && id[:7] == "attack:" {
			t.Fatalf("third attack legal: %s", id)
		}
	}
}

func TestDarkKnightOncePerTurn(t *testing.T) {
	pool, r := loadReal(t)
	g := knightGame(t, r, pool, 30, tank)
	if _, err := applySkip(g, 0, "activate:field:0"); err != nil {
		t.Fatal(err)
	}
	if legalHas(g, "activate:field:0") {
		t.Fatal("second activation legal in the same turn")
	}
}
