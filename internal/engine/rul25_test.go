package engine

import "testing"

// revealChainFake is the reveal fake whose pick also raises a monster trigger, which the other
// side's face-down chain trap answers (RUL-025).
type revealChainFake struct {
	*revealFake
	g *Game
}

func (f *revealChainFake) Handles(id string) bool { return id == "seal" || f.revealFake.Handles(id) }

func (f *revealChainFake) OnChoice(api EffectAPI, p PlayerID, c Card, trigger, id string) {
	f.revealFake.OnChoice(api, p, c, trigger, id)
	f.g.raise(&link{kind: linkTrigger, controller: 0, card: Card{ID: "trig", Name: "Trig", ATK: 1, DEF: 1}, trigger: "destroyed", slot: -1, zone: -1, resolve: func(*Game) {}})
}

func (f *revealChainFake) CanTriggerChain(_ EffectAPI, _ PlayerID, _ Card, ev LinkInfo) bool {
	return ev.Card.ID == "trig"
}

func (f *revealChainFake) OnTriggerChain(EffectAPI, PlayerID, Card, LinkInfo) ChainTrapResult {
	return ChainTrapResult{}
}

// A chain window opened right after the pick that closed the reveal's decision no longer keeps
// the revealed cards on the table: the deck shuffles in the same answer, before the window.
func TestRevealEndsBeforeChainWindowAfterPick(t *testing.T) {
	g := revealGame(t)
	setChainTrap(g, 1, 0, chainTrap("seal"))
	f := &revealChainFake{revealFake: newRevealFake(), g: g}
	g.effects = f
	g.hands[0] = append(g.hands[0], fortune())
	mustApply(t, g, 0, "cast:0")
	if g.decision == nil || g.decision.Window == chainWindow {
		t.Fatalf("decision %+v, want the reveal pick", g.decision)
	}
	evs := mustChoose(t, g, "top:1")
	if g.decision == nil || g.decision.Window != chainWindow || g.decision.Decider != 1 {
		t.Fatalf("decision %+v, want player 1's chain window", g.decision)
	}
	if n := countEvents(evs, EvShuffle); n != 1 {
		t.Fatalf("%d shuffles in the pick's answer, want 1: %+v", n, evs)
	}
	if g.reveal != nil || g.View(1).Opponent.Revealed != nil {
		t.Fatal("reveal still shown while the chain window is open")
	}
	evs = mustApply(t, g, 1, "choose:skip")
	if n := countEvents(evs, EvShuffle); n != 0 {
		t.Fatalf("%d more shuffles after the window, want 0", n)
	}
}

// An offer an answer holds aside still counts for the reveal: a queued pick of the revealing card
// keeps the reveal while another decision's answer runs.
func TestRevealKeptWhileItsOfferIsHeld(t *testing.T) {
	g := revealGame(t)
	g.effects = newRevealFake()
	r := &activeReveal{owner: 0, source: "fortune"}
	g.reveal = r
	g.held = [][]offer{{{owner: 0, card: fortune(), step: "pick"}}}
	g.endRevealIfDone()
	if g.reveal != r {
		t.Fatal("reveal ended while its offer was held aside")
	}
	g.restoreHeld()
	if g.held != nil || len(g.offers) != 1 {
		t.Fatalf("held %v offers %v", g.held, g.offers)
	}
}

// A window answer resumes the paused action, whose tail already holds the hand_empty check: the
// check runs once per action, not again after the answer.
func TestHandEmptyCheckOncePerWindowAnswer(t *testing.T) {
	g, _ := summonTrapGame(t, true, "")
	g.hands[0] = []Card{pup()}
	mustApply(t, g, 0, "summon:0:0:attack")
	if g.decision == nil || g.decision.Window != trapWindow {
		t.Fatalf("decision %+v, want the summon trap window", g.decision)
	}
	before := g.handEmptyChecks
	mustApply(t, g, 1, "choose:skip")
	if got := g.handEmptyChecks - before; got != 1 {
		t.Fatalf("hand_empty checks after the answer: %d, want 1", got)
	}
}
