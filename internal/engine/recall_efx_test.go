package engine

import (
	"slices"
	"testing"
)

// EFX-060 / EFX-073: recall to hand or deck and the attacked trap's attacker / draw keys.

func recallGame(t *testing.T) *Game {
	t.Helper()
	g := setup(t)
	g.setField(0, &Unit{Card: Card{ID: "mover", Name: "Mover", ATK: 2, DEF: 2}, Stance: StanceAttack, SummonedTurn: 1})
	g.hands[0] = []Card{{ID: "h1", Name: "H1"}, {ID: "h2", Name: "H2"}}
	g.decks[0] = []Card{{ID: "d1", Name: "D1"}, {ID: "d2", Name: "D2"}, {ID: "d3", Name: "D3"}}
	return g
}

func logFrom(g *Game, from int) []Event { return slices.Clone(g.log[from:]) }

func TestRecallToHandRandomIdx(t *testing.T) {
	g := recallGame(t)
	n := len(g.log)
	g.recall(0, 0, RecallHand)
	evs := logFrom(g, n)
	if g.fields[0][0] != nil || len(g.hands[0]) != 3 || len(g.decks[0]) != 3 {
		t.Fatalf("field %v hand %d deck %d", g.fields[0][0], len(g.hands[0]), len(g.decks[0]))
	}
	r := eventsOf(evs, EvReturn)
	if len(r) != 1 || r[0].HandIdx == nil || g.hands[0][*r[0].HandIdx].ID != "mover" || r[0].Detail != "" {
		t.Fatalf("return %+v", r)
	}
}

func TestRecallToDeckShuffles(t *testing.T) {
	g := recallGame(t)
	n := len(g.log)
	g.recall(0, 0, RecallDeck)
	evs := logFrom(g, n)
	if g.fields[0][0] != nil || len(g.decks[0]) != 4 || len(g.hands[0]) != 2 {
		t.Fatalf("field %v hand %d deck %d", g.fields[0][0], len(g.hands[0]), len(g.decks[0]))
	}
	if countID(g.decks[0], "mover") != 1 {
		t.Fatal("mover not in the deck")
	}
	if got := typesOf(evs); len(got) != 2 || got[0] != "return(deck)" || got[1] != "shuffle" {
		t.Fatalf("events %v", got)
	}
	if evs[0].HandIdx != nil {
		t.Fatal("a deck return must carry no hand_idx")
	}
}

func TestRecallTokenVanishes(t *testing.T) {
	for _, to := range []RecallTo{RecallHand, RecallDeck} {
		g := recallGame(t)
		g.fields[0][0].Card.Token = true
		n := len(g.log)
		g.recall(0, 0, to)
		evs := logFrom(g, n)
		if g.fields[0][0] != nil || len(g.hands[0]) != 2 || len(g.decks[0]) != 3 || len(g.discard[0]) != 0 {
			t.Fatalf("%s: hand %d deck %d discard %d", to, len(g.hands[0]), len(g.decks[0]), len(g.discard[0]))
		}
		if got := typesOf(evs); len(got) != 1 || got[0] != "return(token)" {
			t.Fatalf("%s: events %v", to, got)
		}
	}
}

func TestRecallDetachesEquips(t *testing.T) {
	g := recallGame(t)
	g.spells[0][0] = &SpellSlot{Card: swordCard(), EquipTo: 0}
	g.recall(0, 0, RecallDeck)
	if g.spells[0][0] != nil || len(g.discard[0]) != 1 || g.discard[0][0].ID != swordCard().ID {
		t.Fatalf("equip %v discard %v", g.spells[0][0], g.discard[0])
	}
}

func TestRecallIgnoresUndyingAndWards(t *testing.T) {
	g := recallGame(t)
	g.fields[0][0].Card.Undying = 3
	g.spells[0][0] = &SpellSlot{Card: Card{ID: "ward", Name: "Ward", Type: CardTypeSpell, Spell: SpellEquip, Equip: EquipStats{ImmuneEffectDestroy: true}}, EquipTo: 0}
	g.setWard(0, WardDestroy)
	n := len(g.log)
	g.recall(0, 0, RecallHand)
	if g.fields[0][0] != nil || len(g.hands[0]) != 3 {
		t.Fatal("a protected unit stayed")
	}
	if len(eventsOf(logFrom(g, n), EvProtect)) != 0 || len(eventsOf(logFrom(g, n), EvWard)) != 0 {
		t.Fatal("a protection fired")
	}
}

func TestRecallNoBiPha(t *testing.T) {
	g := recallGame(t)
	g.effects = newCastFake("mover")
	g.fields[0][0].Card.Effects = []Effect{{Trigger: "destroyed", Text: "x"}, {Trigger: "graveyard", Text: "y"}}
	n := len(g.log)
	g.recall(0, 0, RecallDeck)
	for _, e := range logFrom(g, n) {
		if e.Type == EvEffect || e.Type == EvDestroy {
			t.Fatalf("unexpected %s", e.Type)
		}
	}
	if len(g.discard[0]) != 0 || len(g.triggers) != 0 {
		t.Fatal("a trigger was queued or the card was discarded")
	}
}

func TestRecallAfterGameOverNoop(t *testing.T) {
	g := recallGame(t)
	g.over = true
	n := len(g.log)
	g.recall(0, 0, RecallDeck)
	if g.fields[0][0] == nil || len(g.log) != n || len(g.decks[0]) != 3 {
		t.Fatal("recall acted after game over")
	}
}

func TestRecallAPIOnlyInChoice(t *testing.T) {
	cases := []struct {
		name string
		api  effectAPI
		slot int
		to   RecallTo
		ok   bool
	}{
		{"choice cast", effectAPI{hook: hookChoice, trigger: TriggerCast}, 0, RecallHand, true},
		{"choice per_turn", effectAPI{hook: hookChoice, trigger: TriggerPerTurn}, 0, RecallDeck, true},
		{"choice other trigger", effectAPI{hook: hookChoice, trigger: "destroyed"}, 0, RecallHand, false},
		{"activate", effectAPI{hook: hookActivate, trigger: TriggerPerTurn}, 0, RecallHand, false},
		{"cast", effectAPI{hook: hookCast, trigger: TriggerCast}, 0, RecallHand, false},
		{"trap", effectAPI{hook: hookTrap, trigger: TriggerAttacked}, 0, RecallHand, false},
		{"empty slot", effectAPI{hook: hookChoice, trigger: TriggerCast}, 1, RecallHand, false},
		{"out of range", effectAPI{hook: hookChoice, trigger: TriggerCast}, 9, RecallHand, false},
		{"negative", effectAPI{hook: hookChoice, trigger: TriggerCast}, -1, RecallHand, false},
		{"bad to", effectAPI{hook: hookChoice, trigger: TriggerCast}, 0, "grave", false},
	}
	for _, c := range cases {
		g := recallGame(t)
		c.api.g, c.api.owner, c.api.slot = g, 0, -1
		err := c.api.Recall(0, c.slot, c.to)
		if c.ok != (err == nil) {
			t.Fatalf("%s: err %v", c.name, err)
		}
		if !c.ok && (g.fields[0][0] == nil || len(g.hands[0]) != 2) {
			t.Fatalf("%s: moved on error", c.name)
		}
		if c.ok && g.fields[0][0] != nil {
			t.Fatalf("%s: did not move", c.name)
		}
	}
	// either side's unit, and a bad player
	g := recallGame(t)
	g.setField(1, &Unit{Card: Card{ID: "foe", Name: "Foe"}, Stance: StanceAttack})
	api := effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerCast}
	if err := api.Recall(1, 0, RecallHand); err != nil || g.fields[1][0] != nil || len(g.hands[1]) == 0 {
		t.Fatalf("opponent recall: %v", err)
	}
	if err := api.Recall(2, 0, RecallHand); err == nil {
		t.Fatal("bad player accepted")
	}
}

// trapRecallGame is trapGame where the trap recalls the attacker to "to" and draws "draw".
func trapRecallGame(t *testing.T, to RecallTo, draw int) (*Game, *trapFake) {
	t.Helper()
	g, f := trapGame(t, true, 0)
	f.attackerTo, f.draw = to, draw
	g.hands[0] = []Card{{ID: "h1", Name: "H1"}}
	g.decks[0] = []Card{{ID: "d1", Name: "D1"}, {ID: "d2", Name: "D2"}}
	g.decks[1] = []Card{{ID: "o1", Name: "O1"}, {ID: "o2", Name: "O2"}, {ID: "o3", Name: "O3"}}
	return g, f
}

func TestTrapRecallAttacker(t *testing.T) {
	for _, to := range []RecallTo{RecallHand, RecallDeck} {
		g, _ := trapRecallGame(t, to, 0)
		hp := g.hp
		apply(t, g, 0, "attack:0:1")
		evs := apply(t, g, 1, "choose:trap:0")
		if g.fields[0][0] != nil || g.hp != hp || g.pendingAttack != nil {
			t.Fatalf("%s: attacker still there or damage dealt", to)
		}
		if len(eventsOf(evs, EvAttack)) != 0 || len(eventsOf(evs, EvDamage)) != 0 || len(eventsOf(evs, EvDestroy)) != 0 {
			t.Fatalf("%s: the attack went on: %s", to, cancelTypes(evs))
		}
		r := eventsOf(evs, EvReturn)
		if len(r) != 1 {
			t.Fatalf("%s: returns %+v", to, r)
		}
		if to == RecallHand && (countID(g.hands[0], "striker") != 1 || len(g.decks[0]) != 2) {
			t.Fatal("hand recall")
		}
		if to == RecallDeck && (countID(g.decks[0], "striker") != 1 || len(g.hands[0]) != 1 || r[0].Detail != "deck") {
			t.Fatal("deck recall")
		}
	}
}

func TestTrapDrawAfterRecall(t *testing.T) {
	g, _ := trapRecallGame(t, RecallDeck, 1)
	apply(t, g, 0, "attack:0:1")
	evs := apply(t, g, 1, "choose:trap:0")
	if len(g.hands[1]) != 1 || g.hands[1][0].ID != "o1" {
		t.Fatalf("owner hand %v", g.hands[1])
	}
	got := typesOf(evs, EvReturn, EvShuffle, EvDraw)
	if len(got) != 3 || got[0] != "return(deck)" || got[1] != "shuffle" || got[2] != "draw" {
		t.Fatalf("order %v", got)
	}
}

func TestTrapDrawAlone(t *testing.T) {
	g, _ := trapRecallGame(t, "", 2)
	apply(t, g, 0, "attack:0:1")
	apply(t, g, 1, "choose:trap:0")
	if len(g.hands[1]) != 2 || g.fields[0][0] == nil {
		t.Fatalf("hand %d, attacker %v", len(g.hands[1]), g.fields[0][0])
	}
}

func TestTrapDrawClampedToTwo(t *testing.T) {
	g, _ := trapRecallGame(t, "", 5)
	apply(t, g, 0, "attack:0:1")
	apply(t, g, 1, "choose:trap:0")
	if len(g.hands[1]) != 2 {
		t.Fatalf("hand %d, want 2", len(g.hands[1]))
	}
}

// TestTrapRecallInvalidCombos: the engine guard behind the Lua side. AttackerTo with a cancel, a
// redirect, a modifier, a destroy or a ward voids the whole result, draw included.
func TestTrapRecallInvalidCombos(t *testing.T) {
	for name, set := range map[string]func(f *trapFake){
		"cancel":       func(f *trapFake) { f.cancel = true },
		"redirect":     func(f *trapFake) { f.redirect = []int{0} },
		"attacker_atk": func(f *trapFake) { f.mod = -1 },
		"target_def":   func(f *trapFake) { f.targetDEF = 2 },
		"destroy":      func(f *trapFake) { f.destroyAttacker = true },
		"ward":         func(f *trapFake) { f.ward = WardDamage },
	} {
		g, f := trapRecallGame(t, RecallHand, 1)
		set(f)
		apply(t, g, 0, "attack:0:1")
		evs := apply(t, g, 1, "choose:trap:0")
		if len(eventsOf(evs, EvReturn)) != 0 || countID(g.hands[0], "striker") != 0 || len(g.hands[1]) != 0 || len(g.decks[1]) != 3 {
			t.Fatalf("%s: an invalid result still acted: hand0 %v hand1 %v", name, g.hands[0], g.hands[1])
		}
	}
}

func TestTrapRecallAttackerGone(t *testing.T) {
	g, _ := trapRecallGame(t, RecallHand, 1)
	apply(t, g, 0, "attack:0:1")
	g.fields[0][0] = nil // gone before the answer
	evs := apply(t, g, 1, "choose:trap:0")
	if len(eventsOf(evs, EvReturn)) != 0 || countID(g.hands[0], "striker") != 0 || len(g.decks[0]) != 2 {
		t.Fatal("recalled a unit that left")
	}
	if len(g.hands[1]) != 1 {
		t.Fatalf("the draw still applies: hand %d", len(g.hands[1]))
	}
}

func TestNegatedTrapNoRecallNoDraw(t *testing.T) {
	g, tf := trapGame(t, true, 0)
	tf.attackerTo, tf.draw = RecallDeck, 1
	g.decks[1] = []Card{{ID: "o1", Name: "O1"}}
	tf.handled["seal"] = true
	g.effects = &windowChainFake{trapFake: tf, negate: true}
	g.setField(1)
	setChainTrap(g, 0, 0, chainTrap("seal"))
	mustApply(t, g, 0, "attack:0:direct")
	mustApply(t, g, 1, "choose:trap:0")
	mustApply(t, g, 0, "choose:trap:0")
	if g.fields[0][0] == nil || len(g.hands[1]) != 0 || countID(g.decks[0], "striker") != 0 {
		t.Fatal("a negated trap recalled or drew")
	}
}
