package engine

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// perTurnCard is a 3/3 card with the per_turn trigger.
func perTurnCard(id string) Card {
	return Card{ID: id, Name: id, ATK: 3, DEF: 3, Effects: []Effect{{Trigger: "per_turn"}}}
}

// graveCard is a 2/2 card with the from_graveyard trigger.
func graveCard(id string) Card {
	return Card{ID: id, Name: id, ATK: 2, DEF: 2, Effects: []Effect{{Trigger: "from_graveyard"}}}
}

// activations records every OnActivate call as "<owner>:<card id>".
func activations(calls *[]string) *hookFake {
	return &hookFake{onActivate: func(_ EffectAPI, owner PlayerID, c Card) {
		*calls = append(*calls, string(rune('0'+owner))+":"+c.ID)
	}}
}

// activateIDs lists p's legal activate action ids, in order.
func activateIDs(g *Game, p PlayerID) []string {
	var out []string
	for _, a := range g.LegalActions(p) {
		if a.Type == ActActivate {
			out = append(out, a.ID)
		}
	}
	return out
}

// activateDuel: seat 0 is in Main 1 of turn 3 with effects e; both decks stay full.
func activateDuel(t *testing.T, e Effects) *Game {
	t.Helper()
	g := setup(t)
	g.effects = e
	return g
}

func legalByID(g *Game, p PlayerID, id string) (Action, bool) {
	for _, a := range g.LegalActions(p) {
		if a.ID == id {
			return a, true
		}
	}
	return Action{}, false
}

func TestActivateFieldOncePerTurn(t *testing.T) {
	var calls []string
	g := activateDuel(t, activations(&calls))
	g.setField(0, unit(1, 1, StanceAttack, 1), &Unit{Card: perTurnCard("owl"), Stance: StanceDefense, SummonedTurn: 1})
	if got := activateIDs(g, 0); !reflect.DeepEqual(got, []string{"activate:field:1"}) {
		t.Fatalf("activate ids %v", got)
	}
	a, _ := legalByID(g, 0, "activate:field:1")
	if a.FieldIdx != 1 || a.GraveIdx != -1 || a.HandIdx != -1 || a.AttackerIdx != -1 || a.TargetIdx != -1 {
		t.Fatalf("action %+v", a)
	}
	mustApply(t, g, 0, "activate:field:1")
	if !reflect.DeepEqual(calls, []string{"0:owl"}) || !g.fields[0][1].Activated {
		t.Fatalf("calls %v unit %+v", calls, g.fields[0][1])
	}
	if got := activateIDs(g, 0); len(got) != 0 {
		t.Fatalf("listed again this turn: %v", got)
	}
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "end_battle")
	if got := activateIDs(g, 0); len(got) != 0 {
		t.Fatalf("listed again in Main 2: %v", got)
	}
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn")
	if g.current != 0 || g.phase != PhaseMain1 {
		t.Fatalf("current %d phase %s", g.current, g.phase)
	}
	if got := activateIDs(g, 0); !reflect.DeepEqual(got, []string{"activate:field:1"}) {
		t.Fatalf("next own turn: %v", got)
	}
}

func TestActivateListOrder(t *testing.T) {
	g := activateDuel(t, activations(new([]string)))
	g.hands[0] = []Card{{ID: "c", Name: "C", ATK: 1, DEF: 1}}
	g.setField(0, &Unit{Card: perTurnCard("owl"), Stance: StanceAttack, SummonedTurn: 1}, nil, &Unit{Card: perTurnCard("owl"), Stance: StanceAttack, SummonedTurn: 1})
	g.discard[0] = []Card{graveCard("ghost"), graveCard("ghost")}
	var ids []string
	for _, a := range g.LegalActions(0) {
		ids = append(ids, a.ID)
	}
	want := []string{
		"summon:0:1:attack", "summon:0:1:defense", "stance:0", "stance:2",
		"activate:field:0", "activate:field:2", "activate:grave:0", "activate:grave:1",
		"to_battle", "end_turn",
	}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("ids %v\nwant %v", ids, want)
	}
}

func TestActivateGraveStays(t *testing.T) {
	var calls []string
	g := activateDuel(t, activations(&calls))
	ghost := graveCard("ghost")
	g.discard[0] = []Card{ghost}
	a, ok := legalByID(g, 0, "activate:grave:0")
	if !ok || a.GraveIdx != 0 || a.FieldIdx != -1 || a.HandIdx != -1 {
		t.Fatalf("action %+v listed %v", a, ok)
	}
	evs := mustApply(t, g, 0, "activate:grave:0")
	if !reflect.DeepEqual(calls, []string{"0:ghost"}) {
		t.Fatalf("calls %v", calls)
	}
	if len(g.discard[0]) != 1 || !reflect.DeepEqual(g.discard[0][0], ghost) {
		t.Fatalf("discard %+v", g.discard[0])
	}
	if evs[0].Type != EvActivate || evs[0].Detail != "grave:0" || evs[0].Slot != nil || evs[0].Player != 0 || evs[0].Card.ID != "ghost" {
		t.Fatalf("activate event %+v", evs[0])
	}
	if got := activateIDs(g, 0); len(got) != 0 {
		t.Fatalf("listed again this turn: %v", got)
	}
}

func TestTwoGraveCopiesIndependent(t *testing.T) {
	var calls []string
	g := activateDuel(t, activations(&calls))
	g.discard[0] = []Card{graveCard("ghost"), {ID: "plain", Name: "Plain", ATK: 1, DEF: 1}, graveCard("ghost")}
	if got := activateIDs(g, 0); !reflect.DeepEqual(got, []string{"activate:grave:0", "activate:grave:2"}) {
		t.Fatalf("ids %v", got)
	}
	mustApply(t, g, 0, "activate:grave:0")
	if got := activateIDs(g, 0); !reflect.DeepEqual(got, []string{"activate:grave:2"}) {
		t.Fatalf("after grave:0: %v", got)
	}
	mustApply(t, g, 0, "activate:grave:2")
	if got := activateIDs(g, 0); len(got) != 0 || len(calls) != 2 {
		t.Fatalf("after both: %v calls %v", got, calls)
	}
	// The used set is per player and resets at that player's turn start.
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn")
	if got := activateIDs(g, 0); !reflect.DeepEqual(got, []string{"activate:grave:0", "activate:grave:2"}) {
		t.Fatalf("next own turn: %v", got)
	}
}

func TestActivateTiming(t *testing.T) {
	ready := func(t *testing.T) *Game {
		g := activateDuel(t, activations(new([]string)))
		g.setField(0, &Unit{Card: perTurnCard("owl"), Stance: StanceAttack, SummonedTurn: 1})
		g.discard[0] = []Card{graveCard("ghost")}
		return g
	}
	t.Run("main2", func(t *testing.T) {
		g := ready(t)
		g.forcePhase(PhaseMain2)
		if got := activateIDs(g, 0); len(got) != 2 {
			t.Fatalf("ids %v", got)
		}
	})
	t.Run("battle", func(t *testing.T) {
		g := ready(t)
		g.forcePhase(PhaseBattle)
		if got := activateIDs(g, 0); len(got) != 0 {
			t.Fatalf("ids %v", got)
		}
	})
	t.Run("end", func(t *testing.T) {
		g := ready(t)
		g.hands[0] = make([]Card, g.rules.MaxHand+1)
		for i := range g.hands[0] {
			g.hands[0][i] = Card{ID: "c", Name: "C"}
		}
		mustApply(t, g, 0, "end_turn")
		if g.phase != PhaseEnd || g.Actor() != 0 {
			t.Fatalf("phase %s actor %d", g.phase, g.Actor())
		}
		if got := activateIDs(g, 0); len(got) != 0 {
			t.Fatalf("ids %v", got)
		}
	})
	t.Run("opponent turn", func(t *testing.T) {
		g := ready(t)
		g.current = 1
		g.setField(1, &Unit{Card: perTurnCard("owl"), Stance: StanceAttack, SummonedTurn: 1})
		if got := activateIDs(g, 1); !reflect.DeepEqual(got, []string{"activate:field:0"}) {
			t.Fatalf("turn player ids %v", got)
		}
		if _, err := g.Apply(0, "activate:grave:0"); err == nil {
			t.Fatal("seat 0 activated on the opponent's turn")
		}
		// Seat 0 deciding on the opponent's turn may still only answer.
		g.decision = &Decision{Decider: 0, Card: graveCard("ghost"), Options: []ChoiceOption{{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}}
		for _, a := range g.LegalActions(0) {
			if a.Type != ActChoose {
				t.Fatalf("seat 0 got %s while deciding", a.ID)
			}
		}
	})
	t.Run("decision open", func(t *testing.T) {
		g := ready(t)
		g.decision = &Decision{Decider: 0, Card: graveCard("ghost"), Options: []ChoiceOption{{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}}
		if got := activateIDs(g, 0); len(got) != 0 {
			t.Fatalf("ids %v", got)
		}
	})
	t.Run("decision queued", func(t *testing.T) {
		g := ready(t)
		g.QueueOfferForTest(0, graveCard("ghost"))
		if got := activateIDs(g, 0); len(got) != 0 {
			t.Fatalf("ids %v", got)
		}
	})
	t.Run("no effect", func(t *testing.T) {
		g := ready(t)
		g.effects = nil
		if got := activateIDs(g, 0); len(got) != 0 {
			t.Fatalf("ids %v", got)
		}
	})
}

func TestSummonedThisTurnMayActivate(t *testing.T) {
	var calls []string
	g := activateDuel(t, activations(&calls))
	g.hands[0] = []Card{perTurnCard("owl")}
	mustApply(t, g, 0, "summon:0:0:attack")
	if got := activateIDs(g, 0); !reflect.DeepEqual(got, []string{"activate:field:0"}) {
		t.Fatalf("ids %v", got)
	}
	mustApply(t, g, 0, "activate:field:0")
	if !reflect.DeepEqual(calls, []string{"0:owl"}) {
		t.Fatalf("calls %v", calls)
	}
}

func TestResummonedUnitMayActivate(t *testing.T) {
	var calls []string
	g := activateDuel(t, activations(&calls))
	g.setField(0, &Unit{Card: perTurnCard("owl"), Stance: StanceAttack, SummonedTurn: 1})
	g.hands[0] = []Card{perTurnCard("owl")}
	mustApply(t, g, 0, "activate:field:0")
	g.fields[0][0] = nil // the activated unit left the field
	mustApply(t, g, 0, "summon:0:0:defense")
	if got := activateIDs(g, 0); !reflect.DeepEqual(got, []string{"activate:field:0"}) {
		t.Fatalf("ids %v", got)
	}
	mustApply(t, g, 0, "activate:field:0")
	if len(calls) != 2 {
		t.Fatalf("calls %v", calls)
	}
}

func TestActivateEventOrder(t *testing.T) {
	drawer := &hookFake{onActivate: func(api EffectAPI, owner PlayerID, _ Card) { api.Draw(owner, 1) }}
	g := activateDuel(t, drawer)
	g.setField(0, nil, &Unit{Card: perTurnCard("owl"), Stance: StanceAttack, SummonedTurn: 1})
	g.discard[0] = []Card{{ID: "plain", Name: "Plain"}, graveCard("ghost")}

	evs := mustApply(t, g, 0, "activate:field:1")
	if got, want := typesOf(evs), []string{"activate", "effect(per_turn)", "draw"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("field events %v, want %v", got, want)
	}
	if e := evs[0]; e.Player != 0 || e.Card == nil || e.Card.ID != "owl" || e.Slot == nil || *e.Slot != 1 {
		t.Fatalf("activate event %+v", e)
	}
	if e := evs[1]; e.Player != 0 || e.Card == nil || e.Card.ID != "owl" {
		t.Fatalf("effect event %+v", e)
	}

	evs = mustApply(t, g, 0, "activate:grave:1")
	if got, want := typesOf(evs), []string{"activate(grave:1)", "effect(from_graveyard)", "draw"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("grave events %v, want %v", got, want)
	}
	if len(g.hands[0]) != 2 {
		t.Fatalf("hand %d", len(g.hands[0]))
	}
}

func TestActivateOfferOpensDecision(t *testing.T) {
	var chosen []string
	f := &hookFake{
		onActivate: func(api EffectAPI, _ PlayerID, _ Card) { api.Offer("", false) },
		options:    []ChoiceOption{{ID: "go", Label: "Đi", LabelEN: "Đi"}, {ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}},
		onChoice:   func(_ EffectAPI, _ PlayerID, _ Card, id string) { chosen = append(chosen, id) },
	}
	g := activateDuel(t, f)
	g.setField(0, &Unit{Card: perTurnCard("owl"), Stance: StanceAttack, SummonedTurn: 1})
	evs := mustApply(t, g, 0, "activate:field:0")
	if got := typesOf(evs, EvActivate, EvEffect, EvDecision); !reflect.DeepEqual(got, []string{"activate", "effect(per_turn)", "decision(open)"}) {
		t.Fatalf("events %v", got)
	}
	if g.decision == nil || g.decision.Decider != 0 || g.decision.Card.ID != "owl" {
		t.Fatalf("decision %+v", g.decision)
	}
	for _, a := range g.LegalActions(0) {
		if a.Type != ActChoose {
			t.Fatalf("non-choose action %s while deciding", a.ID)
		}
	}
	mustApply(t, g, 0, "choose:go")
	if !reflect.DeepEqual(chosen, []string{"go"}) || g.decision != nil {
		t.Fatalf("chosen %v decision %+v", chosen, g.decision)
	}
	var ids []string
	for _, a := range g.LegalActions(0) {
		ids = append(ids, a.ID)
	}
	if g.phase != PhaseMain1 || !slices.Contains(ids, "to_battle") || !slices.Contains(ids, "end_turn") {
		t.Fatalf("phase %s ids %v", g.phase, ids)
	}
	if slices.ContainsFunc(ids, func(id string) bool { return strings.HasPrefix(id, "activate:") }) {
		t.Fatalf("activate listed again: %v", ids)
	}
}

func TestTokenNeverActivates(t *testing.T) {
	g := activateDuel(t, &hookFake{})
	tok := perTurnCard("owl_token")
	tok.Token = true
	g.setField(0, &Unit{Card: tok, Stance: StanceAttack, SummonedTurn: 1})
	if got := activateIDs(g, 0); len(got) != 0 {
		t.Fatalf("ids %v", got)
	}
	if _, err := g.Apply(0, "activate:field:0"); err == nil {
		t.Fatal("token activated")
	}
}

func TestActivateAddATK(t *testing.T) {
	var errs []error
	f := &hookFake{onActivate: func(api EffectAPI, _ PlayerID, _ Card) { errs = append(errs, api.AddATK(2)) }}
	g := activateDuel(t, f)
	g.setField(0, nil, &Unit{Card: perTurnCard("owl"), Stance: StanceAttack, SummonedTurn: 1})
	g.discard[0] = []Card{graveCard("ghost")}
	evs := mustApply(t, g, 0, "activate:field:1")
	if errs[0] != nil || g.fields[0][1].ATKBonus != 2 || !slices.Contains(typesOf(evs), "buff(atk)") {
		t.Fatalf("per_turn: err %v unit %+v events %v", errs[0], g.fields[0][1], typesOf(evs))
	}
	evs = mustApply(t, g, 0, "activate:grave:0")
	if errs[1] == nil || slices.Contains(typesOf(evs), "buff(atk)") {
		t.Fatalf("from_graveyard: err %v events %v", errs[1], typesOf(evs))
	}
}

// An activation is an action like any other: with an empty hand it runs the hand_empty check.
func TestActivateRunsHandEmptyCheck(t *testing.T) {
	var calls []string
	g := activateDuel(t, activations(&calls))
	card := perTurnCard("lonely")
	card.SelfDestruct = []string{SDHandEmpty}
	g.hands[0] = nil
	g.setField(0, &Unit{Card: card, Stance: StanceAttack, SummonedTurn: 1})
	evs := mustApply(t, g, 0, "activate:field:0")
	if g.fields[0][0] != nil {
		t.Fatalf("unit survived the hand_empty check: %+v", g.fields[0][0])
	}
	if !reflect.DeepEqual(selfDestructs(evs), []string{"0:lonely(hand_empty)"}) {
		t.Fatalf("self-destructs %v in %v", selfDestructs(evs), eventTypes(evs))
	}
	if !reflect.DeepEqual(calls, []string{"0:lonely"}) {
		t.Fatalf("calls %v", calls)
	}
}

// A from_graveyard card sacrificed earlier in the turn lands at a fresh graveyard index and
// may be activated in that same Main phase (current behaviour, pinned).
func TestSacrificedGraveCardActivatesSameTurn(t *testing.T) {
	var calls []string
	g := activateDuel(t, activations(&calls))
	g.hands[0] = []Card{costCard("tribute1", 1, 0)}
	g.discard[0] = []Card{graveCard("old")}
	g.setField(0, &Unit{Card: graveCard("ghost"), Stance: StanceAttack, SummonedTurn: 1})
	mustApply(t, g, 0, "summon:0:1:attack:0")
	if len(g.discard[0]) != 2 || g.discard[0][1].ID != "ghost" {
		t.Fatalf("discard %+v", g.discard[0])
	}
	if _, ok := legalByID(g, 0, "activate:grave:1"); !ok {
		t.Fatalf("fresh index not listed: %v", activateIDs(g, 0))
	}
	mustApply(t, g, 0, "activate:grave:1")
	if !reflect.DeepEqual(calls, []string{"0:ghost"}) {
		t.Fatalf("calls %v", calls)
	}
}
