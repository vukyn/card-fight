package engine

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

// elf is a from_graveyard card; atk tells two copies apart.
func elf(atk int) Card {
	c := graveCard("dark_elf")
	c.ATK = atk
	return c
}

// TestSummonSelfMovesActivatedCopy: with two copies at graveyard indexes 0 and 2 and another
// card at 1, activating index 2 moves index 2. Index 0 stays, unmarked, and can activate too.
func TestSummonSelfMovesActivatedCopy(t *testing.T) {
	var errs []error
	f := &hookFake{onActivate: func(api EffectAPI, _ PlayerID, _ Card) {
		errs = append(errs, api.SummonSelf(0, StanceDefense))
	}}
	g := activateDuel(t, f)
	g.discard[human] = []Card{elf(1), {ID: "a", Name: "A"}, elf(2)}
	mustApply(t, g, human, "activate:grave:2")
	if len(errs) != 1 || errs[0] != nil {
		t.Fatalf("errors %v", errs)
	}
	u := g.fields[human][0]
	if u == nil || u.Card.ID != "dark_elf" || u.Card.ATK != 2 || u.Stance != StanceDefense {
		t.Fatalf("slot 0 %+v, want the activated copy (ATK 2) in defense", u)
	}
	if got := g.discard[human]; len(got) != 2 || got[0].ATK != 1 || got[1].ID != "a" {
		t.Fatalf("discard %v, want [dark_elf(1), a]", ids(got))
	}
	if len(g.graveUsed[human]) != 0 {
		t.Fatalf("graveUsed %v, want none: the taken card's mark goes", g.graveUsed[human])
	}
	if got := activateIDs(g, human); !reflect.DeepEqual(got, []string{"activate:grave:0"}) {
		t.Fatalf("activate ids %v, want the other copy still activatable", got)
	}
	mustApply(t, g, human, "activate:grave:0")
	if u := g.fields[human][1]; u != nil {
		t.Fatalf("slot 1 %+v: the fake only summons into slot 0", u)
	}
	if len(errs) != 2 || errs[1] == nil {
		t.Fatalf("errors %v, want the second summon into the now full slot 0 refused", errs)
	}
}

// TestSummonSelfFromChoiceAfterGraveShift: an activation offers two decisions; answering the
// first takes an earlier graveyard card, so the activated card moves down one index before the
// second answer. summon_self in that answer still moves the activated copy, not the card now
// sitting at the old index.
func TestSummonSelfFromChoiceAfterGraveShift(t *testing.T) {
	var errs []error
	f := &hookFake{
		options: []ChoiceOption{{ID: "go", Label: "Go", LabelEN: "Go"}},
		onActivate: func(api EffectAPI, _ PlayerID, _ Card) {
			api.Offer("take", false)
			api.Offer("self", false)
		},
		onChoice: func(api EffectAPI, _ PlayerID, _ Card, _ string) {
			switch api.Step() {
			case "take":
				errs = append(errs, api.SummonCard(ZoneGrave, "squire", 1, StanceAttack))
			case "self":
				errs = append(errs, api.SummonSelf(0, StanceDefense))
			}
		},
	}
	g := activateDuel(t, f)
	g.discard[human] = []Card{{ID: "squire", Name: "Squire"}, elf(2), elf(1)}
	mustApply(t, g, human, "activate:grave:1")
	mustApply(t, g, human, "choose:go")
	if !g.graveUsed[human][0] || len(g.graveUsed[human]) != 1 {
		t.Fatalf("graveUsed %v, want the activated card's mark moved to 0", g.graveUsed[human])
	}
	mustApply(t, g, human, "choose:go")
	if len(errs) != 2 || errs[0] != nil || errs[1] != nil {
		t.Fatalf("errors %v", errs)
	}
	if u := g.fields[human][0]; u == nil || u.Card.ATK != 2 {
		t.Fatalf("slot 0 %+v, want the activated copy (ATK 2)", u)
	}
	if got := g.discard[human]; len(got) != 1 || got[0].ATK != 1 {
		t.Fatalf("discard %v, want only the other copy", ids(got))
	}
	if len(g.graveUsed[human]) != 0 {
		t.Fatalf("graveUsed %v, want none", g.graveUsed[human])
	}
}

// TestSummonSelfOnlyFromGraveyard: every hook but a from_graveyard on_activate and the on_choice
// of a decision it offered gets an error, and nothing moves.
func TestSummonSelfOnlyFromGraveyard(t *testing.T) {
	g := setup(t)
	g.discard[human] = []Card{elf(1)}
	src := &graveSource{owner: human, idx: 0, card: elf(1)}
	for name, api := range map[string]effectAPI{
		"destroyed":    {g: g, hook: hookDestroyed, owner: human, slot: -1, trigger: "destroyed"},
		"graveyard":    {g: g, hook: hookGraveyard, owner: human, slot: -1, trigger: "graveyard"},
		"kill":         {g: g, hook: hookKill, owner: human, slot: -1, trigger: "kill"},
		"turn_end":     {g: g, hook: hookTurnEnd, owner: human, slot: -1, trigger: TriggerTurnEnd},
		"per_turn":     {g: g, hook: hookActivate, owner: human, slot: -1, trigger: TriggerPerTurn},
		"other choice": {g: g, hook: hookChoice, owner: human, slot: -1, trigger: "destroyed"},
		"options":      {g: g, hook: hookOptions, owner: human, slot: -1, trigger: TriggerFromGraveyard, grave: src},
		"field":        {g: g, hook: hookField, owner: human, slot: -1, trigger: TriggerOnField},
		"gate":         {g: g, hook: hookGate, owner: human, slot: -1, trigger: TriggerPerTurn},
		"attack":       {g: g, hook: hookAttack, owner: human, slot: -1, trigger: TriggerAttack},
	} {
		t.Run(name, func(t *testing.T) {
			if err := api.SummonSelf(0, StanceDefense); !errors.Is(err, ErrBadSummon) {
				t.Fatalf("err %v, want ErrBadSummon", err)
			}
			if occupied(g, human) != 0 || len(g.discard[human]) != 1 {
				t.Fatal("something moved")
			}
		})
	}
}

// TestSummonSelfArgsValidated: a full slot, an out-of-range slot and a bad stance are errors,
// and nothing moves.
func TestSummonSelfArgsValidated(t *testing.T) {
	for name, tc := range map[string]struct {
		slot   int
		stance Stance
	}{
		"full slot":  {1, StanceDefense},
		"slot -1":    {-1, StanceDefense},
		"slot range": {99, StanceDefense},
		"bad stance": {0, Stance("sideways")},
	} {
		t.Run(name, func(t *testing.T) {
			g := setup(t)
			g.setField(human, nil, unit(1, 1, StanceAttack, 1))
			g.discard[human] = []Card{elf(1)}
			api := effectAPI{g: g, hook: hookActivate, owner: human, slot: -1, trigger: TriggerFromGraveyard, grave: &graveSource{owner: human, idx: 0, card: elf(1)}}
			if err := api.SummonSelf(tc.slot, tc.stance); !errors.Is(err, ErrBadSummon) {
				t.Fatalf("err %v, want ErrBadSummon", err)
			}
			if occupied(g, human) != 1 || len(g.discard[human]) != 1 {
				t.Fatal("something moved")
			}
		})
	}
}

// TestSummonSelfCardGone: once the activated card itself has left the graveyard, summon_self is
// an error and moves nothing, not even another copy.
func TestSummonSelfCardGone(t *testing.T) {
	var errs []error
	f := &hookFake{
		options: []ChoiceOption{{ID: "go", Label: "Go", LabelEN: "Go"}},
		onActivate: func(api EffectAPI, _ PlayerID, _ Card) {
			api.Offer("take", false)
			api.Offer("self", false)
		},
		onChoice: func(api EffectAPI, _ PlayerID, _ Card, _ string) {
			switch api.Step() {
			case "take": // takes the oldest copy: the activated card itself
				errs = append(errs, api.SummonCard(ZoneGrave, "dark_elf", 1, StanceAttack))
			case "self":
				errs = append(errs, api.SummonSelf(0, StanceDefense))
			}
		},
	}
	g := activateDuel(t, f)
	g.discard[human] = []Card{elf(1), elf(2)}
	mustApply(t, g, human, "activate:grave:0")
	mustApply(t, g, human, "choose:go")
	before := len(g.log)
	mustApply(t, g, human, "choose:go")
	if len(errs) != 2 || errs[0] != nil || !errors.Is(errs[1], ErrBadSummon) {
		t.Fatalf("errors %v, want the second refused", errs)
	}
	if g.fields[human][0] != nil || len(g.discard[human]) != 1 || g.discard[human][0].ATK != 2 {
		t.Fatalf("slot 0 %+v, discard %v: something moved", g.fields[human][0], ids(g.discard[human]))
	}
	if slices.ContainsFunc(g.log[before:], func(e Event) bool { return e.Type == EvSummon }) {
		t.Fatal("a summon event after the refusal")
	}

	// Empty graveyard while the source still points at index 0: refused too.
	g = setup(t)
	api := effectAPI{g: g, hook: hookActivate, owner: human, slot: -1, trigger: TriggerFromGraveyard, grave: &graveSource{owner: human, idx: 0, card: elf(1)}}
	if err := api.SummonSelf(0, StanceDefense); !errors.Is(err, ErrBadSummon) {
		t.Fatalf("err %v on an empty graveyard", err)
	}
	// Another card at the remembered index: refused, nothing moves.
	g.discard[human] = []Card{{ID: "a", Name: "A"}}
	if err := api.SummonSelf(0, StanceDefense); !errors.Is(err, ErrBadSummon) || occupied(g, human) != 0 {
		t.Fatalf("err %v, field %d: took another card", err, occupied(g, human))
	}
}

// TestSummonSelfEventFromGrave: the summon event says from "grave" and the stance; nothing is
// shuffled; the unit follows the Triệu hồi ĐB rules (no turn summon, may attack, no stance change).
func TestSummonSelfEventFromGrave(t *testing.T) {
	f := &hookFake{onActivate: func(api EffectAPI, _ PlayerID, _ Card) {
		if err := api.SummonSelf(2, StanceDefense); err != nil {
			t.Error(err)
		}
	}}
	g := activateDuel(t, f)
	g.discard[human] = []Card{elf(1)}
	deck := slices.Clone(g.decks[human])
	evs := mustApply(t, g, human, "activate:grave:0")
	var summons []Event
	for _, e := range evs {
		if e.Type == EvShuffle {
			t.Fatal("a shuffle event")
		}
		if e.Type == EvSummon {
			summons = append(summons, e)
		}
	}
	if len(summons) != 1 {
		t.Fatalf("summon events %v", typesOf(evs))
	}
	e := summons[0]
	if e.From != "grave" || e.Detail != string(StanceDefense) || e.Slot == nil || *e.Slot != 2 || e.Card == nil || e.Card.ID != "dark_elf" || e.Player != human {
		t.Fatalf("summon event %+v", e)
	}
	if !slices.Equal(ids(g.decks[human]), ids(deck)) {
		t.Fatal("the deck changed")
	}
	u := g.fields[human][2]
	if u == nil || u.SummonedTurn != g.turn || !u.StanceChanged || g.summoned {
		t.Fatalf("unit %+v, summoned %v: want Triệu hồi ĐB rules", u, g.summoned)
	}
}
