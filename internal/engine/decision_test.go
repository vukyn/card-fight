package engine

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const (
	human PlayerID = 0
	agent PlayerID = 1
)

// slimeFake mirrors slime.lua: a destroyed slime offers its owner a token in any free slot,
// in either stance, or a skip. options, when set, replaces the computed option list.
type slimeFake struct {
	handleAll bool // Handles every card id, tokens included
	offers    int  // Offer calls per destroyed slime (default 1)
	options   []ChoiceOption

	destroyed []string
	choices   []string
}

func (f *slimeFake) Handles(cardID string) bool {
	return f.handleAll || cardID == "slime"
}

func (f *slimeFake) OnDestroyed(api EffectAPI, owner PlayerID, card Card) {
	f.destroyed = append(f.destroyed, card.ID)
	if card.ID != "slime" {
		return
	}
	for range max(f.offers, 1) {
		api.Offer("", false)
	}
}

func (f *slimeFake) OnKill(EffectAPI, PlayerID, Card)             {}
func (f *slimeFake) OnAttack(EffectAPI, PlayerID, Card) AttackMod { return AttackMod{} }
func (f *slimeFake) OnCast(EffectAPI, PlayerID, Card)             {}
func (f *slimeFake) OnTurnEnd(EffectAPI, PlayerID, Card)          {}
func (f *slimeFake) OnActivate(EffectAPI, PlayerID, Card, string) {}

func (f *slimeFake) OnGraveyard(EffectAPI, PlayerID, Card) {}

func (f *slimeFake) ChoiceOptions(api EffectAPI, owner PlayerID, card Card, _ string) []ChoiceOption {
	if f.options != nil {
		return f.options
	}
	var opts []ChoiceOption
	for _, s := range api.FreeSlots(owner) {
		opts = append(opts,
			ChoiceOption{ID: fmt.Sprintf("attack:%d", s), Label: fmt.Sprintf("Tấn công, ô %d", s+1), LabelEN: fmt.Sprintf("Attack, slot %d", s+1)},
			ChoiceOption{ID: fmt.Sprintf("defense:%d", s), Label: fmt.Sprintf("Phòng thủ, ô %d", s+1), LabelEN: fmt.Sprintf("Defense, slot %d", s+1)})
	}
	if len(opts) > 0 {
		opts = append(opts, ChoiceOption{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"})
	}
	return opts
}

func (f *slimeFake) OnChoice(api EffectAPI, owner PlayerID, card Card, _ string, id string) {
	f.choices = append(f.choices, id)
	if id == "skip" {
		return
	}
	var stance string
	var slot int
	if _, err := fmt.Sscanf(strings.Replace(id, ":", " ", 1), "%s %d", &stance, &slot); err != nil {
		return
	}
	_ = api.SummonToken(owner, slot, Stance(stance), Card{ID: "slime_token", Name: "Baby Slime", ATK: 1, DEF: 1})
}

func slimeUnit(atk, def int, st Stance) *Unit {
	return &Unit{Card: Card{ID: "slime", Name: "Slime", Effects: []Effect{{Trigger: "destroyed", Text: "slime text"}}, ATK: atk, DEF: def, Printing: "manga"}, Stance: st, SummonedTurn: 1}
}

// slimeDuel: the agent seat is the turn player in its Battle phase on turn 3; fields as given.
func slimeDuel(t *testing.T, e Effects, agentUnits []*Unit, humanUnits []*Unit) *Game {
	t.Helper()
	g := newDefault(t, 1)
	g.forceState(agent, 3)
	g.effects = e
	g.forcePhase(PhaseBattle)
	g.setField(agent, agentUnits...)
	g.setField(human, humanUnits...)
	return g
}

// humanSlimeKilled: the agent's 7/0 attacker destroys the human's attacking 2/2 Slime in slot 0
// (5 damage); the human keeps a unit in slot 1, so slots 0 and 2 are free.
func humanSlimeKilled(t *testing.T, e *slimeFake) (*Game, []Event) {
	t.Helper()
	g := slimeDuel(t, e, []*Unit{unit(7, 0, StanceAttack, 1)}, []*Unit{slimeUnit(2, 2, StanceAttack), unit(1, 1, StanceDefense, 1)})
	evts := mustApply(t, g, agent, "attack:0:0")
	return g, evts
}

func typesOf(evts []Event, keep ...EventType) []string {
	var out []string
	for _, e := range evts {
		if len(keep) == 0 || slices.Contains(keep, e.Type) {
			s := string(e.Type)
			if e.Detail != "" {
				s += "(" + e.Detail + ")"
			}
			out = append(out, s)
		}
	}
	return out
}

func TestDecisionOpensAfterAttackResolves(t *testing.T) {
	g, evts := humanSlimeKilled(t, &slimeFake{})
	if g.hp[human] != 30-5 {
		t.Fatalf("human hp %d, want damage applied before the decision", g.hp[human])
	}
	v := g.View(human)
	if v.Decision == nil || v.Decision.Decider != human || v.Decision.Card.ID != "slime" {
		t.Fatalf("decision %+v", v.Decision)
	}
	got := typesOf(evts, EvDestroy, EvDamage, EvDecision)
	want := []string{"damage", "destroy", "decision(open)"}
	if !equalStrings(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
	last := evts[len(evts)-1]
	if last.Type != EvDecision || last.Player != human || last.Card == nil || last.Card.ID != "slime" || last.Trigger != "destroyed" {
		t.Fatalf("last event %+v, want the open decision carrying its trigger", last)
	}
}

func TestDecisionBlocksTurnPlayer(t *testing.T) {
	g, _ := humanSlimeKilled(t, &slimeFake{})
	if acts := g.LegalActions(agent); len(acts) != 0 {
		t.Fatalf("turn player has %d legal actions during a decision: %v", len(acts), legalIDs(g, agent))
	}
	for _, id := range []string{"end_turn", "end_battle", "choose:skip"} {
		if _, err := g.Apply(agent, id); !errors.Is(err, ErrNotYourTurn) {
			t.Fatalf("Apply(turn player, %q) during a decision: err %v, want ErrNotYourTurn", id, err)
		}
	}
}

func TestDecisionOnlyDeciderActs(t *testing.T) {
	g, _ := humanSlimeKilled(t, &slimeFake{})
	want := []string{"choose:attack:0", "choose:defense:0", "choose:attack:2", "choose:defense:2", "choose:skip"}
	if got := legalIDs(g, human); !equalStrings(got, want) {
		t.Fatalf("decider legal %v, want %v", got, want)
	}
	for _, a := range g.LegalActions(human) {
		if a.Type != ActChoose {
			t.Fatalf("action %q type %q", a.ID, a.Type)
		}
	}
	if _, err := g.Apply(human, "choose:attack:1"); !errors.Is(err, ErrIllegalAction) {
		t.Fatalf("id outside the options: err %v", err)
	}
}

func TestEndTurnRefusedDuringDecision(t *testing.T) {
	g, _ := humanSlimeKilled(t, &slimeFake{})
	logLen := len(g.log)
	if _, err := g.Apply(agent, "end_turn"); err == nil {
		t.Fatal("end_turn accepted during a decision")
	}
	if _, err := g.Apply(human, "end_turn"); err == nil {
		t.Fatal("decider's end_turn accepted")
	}
	if g.phase != PhaseBattle || g.current != agent || g.turn != 3 || len(g.log) != logLen {
		t.Fatalf("phase %s current %d turn %d log %d->%d", g.phase, g.current, g.turn, logLen, len(g.log))
	}
}

func TestChooseSummonsToken(t *testing.T) {
	e := &slimeFake{}
	g, _ := humanSlimeKilled(t, e)
	evts := mustApply(t, g, human, "choose:defense:2")
	u := g.fields[human][2]
	if u == nil || !u.Card.Token || u.Card.ID != "slime_token" || u.Card.Name != "Baby Slime" ||
		u.Card.ATK != 1 || u.Card.DEF != 1 || u.Stance != StanceDefense {
		t.Fatalf("slot 2 %+v", u)
	}
	if g.fields[human][0] != nil {
		t.Fatal("token landed in the wrong slot")
	}
	if got, want := typesOf(evts), []string{"decision(defense:2)", "summon(defense)"}; !equalStrings(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
	if evts[1].Slot == nil || *evts[1].Slot != 2 || evts[1].Player != human {
		t.Fatalf("summon event %+v", evts[1])
	}
	if g.decision != nil || g.Actor() != agent || g.View(agent).Decision != nil {
		t.Fatalf("decision still open: %+v actor %d", g.decision, g.Actor())
	}
	if !hasPrefixID(g, agent, "end_battle") || len(g.LegalActions(human)) != 0 {
		t.Fatalf("legal after answer: agent %v human %v", legalIDs(g, agent), legalIDs(g, human))
	}
	if g.summoned {
		t.Fatal("token summon used up the turn's summon")
	}
	if !reflect.DeepEqual(e.choices, []string{"defense:2"}) {
		t.Fatalf("choices %v", e.choices)
	}
}

func TestChooseSkip(t *testing.T) {
	g, _ := humanSlimeKilled(t, &slimeFake{})
	evts := mustApply(t, g, human, "choose:skip")
	if got, want := typesOf(evts), []string{"decision(skip)"}; !equalStrings(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
	if occupied(g, human) != 1 || g.decision != nil || g.Actor() != agent {
		t.Fatalf("occupied %d decision %+v", occupied(g, human), g.decision)
	}
	mustApply(t, g, agent, "end_battle")
}

func TestNoFreeSlotNoDecision(t *testing.T) {
	g := slimeDuel(t, &slimeFake{}, []*Unit{unit(7, 0, StanceAttack, 1)}, []*Unit{unit(1, 1, StanceDefense, 1), unit(1, 1, StanceDefense, 1), unit(1, 1, StanceDefense, 1)})
	g.offers = append(g.offers, offer{owner: human, card: slimeUnit(2, 2, StanceAttack).Card})
	start := len(g.log)
	g.openNextDecision()
	if g.decision != nil || len(g.offers) != 0 || len(g.log) != start {
		t.Fatalf("decision %+v offers %d events %v", g.decision, len(g.offers), typesOf(g.log[start:]))
	}
	if g.Actor() != agent || !hasPrefixID(g, agent, "end_battle") {
		t.Fatal("turn player blocked by a dropped offer")
	}
}

func TestTieTwoSlimesQueueInOrder(t *testing.T) {
	t.Run("defender first", func(t *testing.T) {
		g := slimeDuel(t, &slimeFake{}, []*Unit{slimeUnit(2, 2, StanceAttack)}, []*Unit{slimeUnit(2, 2, StanceAttack)})
		evts := mustApply(t, g, agent, "attack:0:0")
		if got := typesOf(evts, EvDestroy, EvDecision); !equalStrings(got, []string{"destroy", "destroy", "decision(open)"}) {
			t.Fatalf("events %v", got)
		}
		if g.Actor() != human || len(g.offers) != 1 {
			t.Fatalf("first decider %d, queued %d", g.Actor(), len(g.offers))
		}
		evts = mustApply(t, g, human, "choose:attack:0")
		if got := typesOf(evts, EvDecision); !equalStrings(got, []string{"decision(attack:0)", "decision(open)"}) {
			t.Fatalf("events %v", got)
		}
		if g.Actor() != agent || g.decision.Decider != agent {
			t.Fatalf("second decision %+v", g.decision)
		}
		mustApply(t, g, agent, "choose:skip")
		if g.decision != nil || len(g.offers) != 0 {
			t.Fatal("queue not drained")
		}
	})
	t.Run("first answer fills the last slot", func(t *testing.T) {
		e := &slimeFake{offers: 2}
		g, _ := humanSlimeKilled(t, e)
		g.fields[human][2] = unit(1, 1, StanceDefense, 1) // only slot 0 stays free
		g.decision = nil
		g.offers = nil
		g.offers = append(g.offers, offer{owner: human, card: slimeUnit(2, 2, StanceAttack).Card}, offer{owner: human, card: slimeUnit(2, 2, StanceAttack).Card})
		g.openNextDecision()
		if g.decision == nil || len(g.offers) != 1 {
			t.Fatalf("decision %+v queued %d", g.decision, len(g.offers))
		}
		evts := mustApply(t, g, human, "choose:attack:0")
		if got := typesOf(evts, EvDecision); !equalStrings(got, []string{"decision(attack:0)"}) {
			t.Fatalf("second offer opened: %v", got)
		}
		if g.decision != nil || len(g.offers) != 0 || g.Actor() != agent {
			t.Fatalf("decision %+v queued %d", g.decision, len(g.offers))
		}
	})
	t.Run("a double offer queues twice", func(t *testing.T) {
		g, _ := humanSlimeKilled(t, &slimeFake{offers: 2})
		if g.decision == nil || len(g.offers) != 1 {
			t.Fatalf("decision %+v queued %d", g.decision, len(g.offers))
		}
	})
}

func TestTokenVanishesOnDestroy(t *testing.T) {
	g, _ := humanSlimeKilled(t, &slimeFake{})
	mustApply(t, g, human, "choose:attack:0")
	discardBefore := len(g.discard[human])
	g.fields[agent][0].Attacked = false
	evts := mustApply(t, g, agent, "attack:0:0")
	if g.fields[human][0] != nil {
		t.Fatal("token still on the field")
	}
	if len(g.discard[human]) != discardBefore {
		t.Fatalf("discard %v, the token must vanish", g.discard[human])
	}
	for _, c := range g.discard[human] {
		if c.Token {
			t.Fatalf("token in discard: %+v", c)
		}
	}
	var destroy *Event
	for i := range evts {
		if evts[i].Type == EvDestroy {
			destroy = &evts[i]
		}
	}
	if destroy == nil || destroy.Card == nil || !destroy.Card.Token || destroy.Card.ID != "slime_token" {
		t.Fatalf("destroy event %+v", destroy)
	}
}

func TestTokenNeverHandled(t *testing.T) {
	e := &slimeFake{handleAll: true}
	g, _ := humanSlimeKilled(t, e)
	mustApply(t, g, human, "choose:attack:0")
	e.destroyed = nil
	g.fields[agent][0].Attacked = false
	evts := mustApply(t, g, agent, "attack:0:0")
	if len(e.destroyed) != 0 {
		t.Fatalf("OnDestroyed ran for %v", e.destroyed)
	}
	if got := typesOf(evts, EvEffect, EvDecision); len(got) != 0 {
		t.Fatalf("token triggered %v", got)
	}
}

// TestTokenAttacksButKeepsStanceTheTurnItAppears: an effect-summoned token may attack in
// the turn it appears but may not change stance in it (EFX-006).
func TestTokenAttacksButKeepsStanceTheTurnItAppears(t *testing.T) {
	t.Run("summoned on the opponent's turn", func(t *testing.T) {
		g, _ := humanSlimeKilled(t, &slimeFake{})
		mustApply(t, g, human, "choose:attack:0")
		mustApply(t, g, agent, "end_turn")
		// Human's turn 4: the Draw phase reset its flags, so the token may act.
		if g.current != human || g.phase != PhaseMain1 {
			t.Fatalf("current %d phase %s", g.current, g.phase)
		}
		if !hasPrefixID(g, human, "stance:0") {
			t.Fatalf("token cannot change stance on its owner's turn: %v", legalIDs(g, human))
		}
		mustApply(t, g, human, "to_battle")
		if !hasPrefixID(g, human, "attack:0:") {
			t.Fatalf("token cannot attack on its owner's turn: %v", legalIDs(g, human))
		}
	})
	t.Run("summoned on its owner's turn", func(t *testing.T) {
		// The agent's Slime dies attacking the human's 6/0 unit; the agent takes the token.
		g := slimeDuel(t, &slimeFake{}, []*Unit{slimeUnit(2, 2, StanceAttack)}, []*Unit{unit(6, 0, StanceAttack, 1)})
		mustApply(t, g, agent, "attack:0:0")
		mustApply(t, g, agent, "choose:attack:0")
		if !hasPrefixID(g, agent, "attack:0:") {
			t.Fatalf("token cannot attack the turn it appears: %v", legalIDs(g, agent))
		}
		mustApply(t, g, agent, "end_battle")
		if hasPrefixID(g, agent, "stance:0") {
			t.Fatalf("token can change stance the turn it appears: %v", legalIDs(g, agent))
		}
		mustApply(t, g, agent, "end_turn")
		mustApply(t, g, human, "end_turn")
		if g.current != agent || !hasPrefixID(g, agent, "stance:0") {
			t.Fatalf("token cannot act on its owner's next turn: %v", legalIDs(g, agent))
		}
	})
}

func TestGameOverClearsOffers(t *testing.T) {
	e := &slimeFake{}
	g := slimeDuel(t, e, []*Unit{unit(40, 0, StanceAttack, 1)}, []*Unit{slimeUnit(2, 2, StanceAttack)})
	evts := mustApply(t, g, agent, "attack:0:0")
	if _, over := g.Winner(); !over {
		t.Fatal("game not over")
	}
	if g.decision != nil || len(g.offers) != 0 || g.View(human).Decision != nil {
		t.Fatalf("decision %+v queued %d", g.decision, len(g.offers))
	}
	if got := typesOf(evts, EvDecision); len(got) != 0 {
		t.Fatalf("decision events after game over: %v", got)
	}
	if len(g.LegalActions(human)) != 0 || g.Actor() != agent {
		t.Fatalf("legal %v actor %d", legalIDs(g, human), g.Actor())
	}

	// An offer still queued when the game ends is dropped too.
	g2 := slimeDuel(t, e, []*Unit{unit(7, 0, StanceAttack, 1)}, []*Unit{slimeUnit(2, 2, StanceAttack)})
	g2.offers = append(g2.offers, offer{owner: human, card: slimeUnit(2, 2, StanceAttack).Card})
	g2.gameOver(agent, "test")
	if len(g2.offers) != 0 {
		t.Fatalf("game over kept %d offers", len(g2.offers))
	}
	// And an offer that somehow sits in the queue after game over never opens.
	g2.offers = append(g2.offers, offer{owner: human, card: slimeUnit(2, 2, StanceAttack).Card})
	g2.openNextDecision()
	if g2.decision != nil || len(g2.offers) != 0 {
		t.Fatalf("decision %+v queued %d", g2.decision, len(g2.offers))
	}
}

func TestInvalidOptionsDropOffer(t *testing.T) {
	ok := ChoiceOption{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}
	many := make([]ChoiceOption, 17)
	for i := range many {
		many[i] = ChoiceOption{ID: fmt.Sprintf("o%d", i), Label: "x", LabelEN: "x"}
	}
	cases := map[string][]ChoiceOption{
		"duplicate ids": {ok, ok},
		"bad id char":   {{ID: "Attack:0", Label: "x", LabelEN: "x"}},
		"space in id":   {{ID: "a b", Label: "x", LabelEN: "x"}},
		"empty id":      {{ID: "", Label: "x", LabelEN: "x"}},
		"33-char id":    {{ID: strings.Repeat("a", 33), Label: "x", LabelEN: "x"}},
		"17 options":    many,
		"empty label":   {{ID: "skip", Label: "", LabelEN: ""}},
		"61-rune label": {{ID: "skip", Label: strings.Repeat("ô", 61), LabelEN: "x"}},
		"empty list":    {},
	}
	for name, opts := range cases {
		t.Run(name, func(t *testing.T) {
			g, evts := humanSlimeKilled(t, &slimeFake{options: opts})
			if g.decision != nil || len(g.offers) != 0 || g.Actor() != agent {
				t.Fatalf("decision %+v queued %d", g.decision, len(g.offers))
			}
			if got := typesOf(evts, EvDecision); len(got) != 0 {
				t.Fatalf("decision events %v", got)
			}
		})
	}
	t.Run("limits are inclusive", func(t *testing.T) {
		valid := append([]ChoiceOption{{ID: strings.Repeat("a", 32), Label: strings.Repeat("ô", 60), LabelEN: strings.Repeat("e", 60)}, {ID: "a-b_c:9", Label: "y", LabelEN: "y"}}, many[:14]...)
		g, _ := humanSlimeKilled(t, &slimeFake{options: valid})
		if g.decision == nil || len(g.decision.Options) != 16 {
			t.Fatalf("decision %+v", g.decision)
		}
	})
}

func TestDecisionPublicInBothViews(t *testing.T) {
	g, _ := humanSlimeKilled(t, &slimeFake{})
	vh, va := g.View(human), g.View(agent)
	if vh.Decision == nil || !reflect.DeepEqual(vh.Decision, va.Decision) {
		t.Fatalf("views differ: %+v vs %+v", vh.Decision, va.Decision)
	}
	if vh.Actor != human || va.Actor != human || va.Current != agent {
		t.Fatalf("actor %d/%d current %d", vh.Actor, va.Actor, va.Current)
	}
	// A view is a deep copy.
	vh.Decision.Options[0].ID = "mutated"
	vh.Decision.Card.Name = "mutated"
	if g.decision.Options[0].ID == "mutated" || g.decision.Card.Name == "mutated" {
		t.Fatal("view aliases the engine decision")
	}
	// The agent never learns how a card looks, decisions included.
	s := StripPrinting(g.View(agent))
	if s.Decision.Card.Printing != "" || g.decision.Card.Printing != "manga" {
		t.Fatalf("printing %q / %q", s.Decision.Card.Printing, g.decision.Card.Printing)
	}
	mustApply(t, g, human, "choose:attack:0")
	for _, viewer := range []PlayerID{human, agent} {
		var got []string
		for _, e := range ViewEvents(g.Log(), viewer) {
			if e.Type == EvDecision {
				if e.Card == nil || e.Card.ID != "slime" || e.Player != human {
					t.Fatalf("viewer %d decision event %+v", viewer, e)
				}
				got = append(got, e.Detail)
			}
		}
		if !equalStrings(got, []string{"open", "attack:0"}) {
			t.Fatalf("viewer %d decision events %v", viewer, got)
		}
	}
}

func TestActorIsCurrentWithoutDecision(t *testing.T) {
	g := newDefault(t, 1)
	if g.Actor() != g.Current() || g.View(0).Actor != g.Current() || g.View(0).Decision != nil {
		t.Fatalf("actor %d current %d", g.Actor(), g.Current())
	}
	g.forceState(agent, 3)
	if g.Actor() != agent {
		t.Fatalf("actor %d", g.Actor())
	}
}
