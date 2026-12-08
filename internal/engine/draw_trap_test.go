package engine

import (
	"reflect"
	"slices"
	"testing"
)

// EFX-086: an opp_draw_effect trap answers only a link whose effect line carries Effect.Draws.

// drawTrapFake is a hookFake that also runs opp_draw_effect traps: canDraw gates them (nil = open)
// and res is what they return. calls records "draw_chain:<id>" per answer.
type drawTrapFake struct {
	*hookFake
	canDraw func(LinkInfo) bool
	res     ChainTrapResult
	calls   *[]string
}

func (f *drawTrapFake) CanTriggerDrawChain(_ EffectAPI, _ PlayerID, _ Card, ev LinkInfo) bool {
	return f.canDraw == nil || f.canDraw(ev)
}

func (f *drawTrapFake) OnTriggerDrawChain(_ EffectAPI, _ PlayerID, c Card, _ LinkInfo) ChainTrapResult {
	*f.calls = append(*f.calls, "draw_chain:"+c.ID)
	return f.res
}

// wellTrap is a trap with an opp_draw_effect effect.
func wellTrap(id string) Card {
	return Card{ID: id, Name: "Well " + id, Type: CardTypeTrap, Effects: []Effect{{Trigger: TriggerOppDrawEffect, Text: "x"}}}
}

// seerCard is a per_turn monster whose line carries draws when labelled.
func seerCard(id string, labelled bool) Card {
	return Card{ID: id, Name: id, ATK: 1, DEF: 1, Effects: []Effect{{Trigger: TriggerPerTurn, Text: "draw 1 card.", Draws: labelled}}}
}

// drawTrapGame: seat 0 has the per_turn seer in slot 0, whose activation draws 1 for its owner;
// seat 1 has the Well set in zone 0 (turn 1). Seat 0's deck holds deck cards named d0, d1, ...
func drawTrapGame(t *testing.T, labelled bool, deck int, res ChainTrapResult) (*Game, *drawTrapFake, *[]string) {
	t.Helper()
	var calls []string
	g := setup(t)
	hf := &hookFake{onActivate: func(api EffectAPI, owner PlayerID, c Card) {
		calls = append(calls, "activate:"+c.ID)
		api.Draw(owner, 1)
	}}
	f := &drawTrapFake{hookFake: hf, res: res, calls: &calls}
	g.effects = f
	g.setField(0, &Unit{Card: seerCard("seer", labelled), Stance: StanceDefense, SummonedTurn: 1})
	setChainTrap(g, 1, 0, wellTrap("well"))
	g.decks[0] = nil
	for i := range deck {
		g.decks[0] = append(g.decks[0], Card{ID: "d" + string(rune('0'+i)), Name: "D"})
	}
	return g, f, &calls
}

// TestDrawTrapMillsBeforeTheDraw: the opponent's labelled draw opens the Well's window; the Well's
// link resolves first and mills the top 3, so the draw below reads the new top.
func TestDrawTrapMillsBeforeTheDraw(t *testing.T) {
	g, _, calls := drawTrapGame(t, true, 5, ChainTrapResult{OppMill: 3})
	var all []Event
	all = append(all, mustApply(t, g, 0, "activate:field:0")...)
	d := g.decision
	if d == nil || d.Window != chainWindow || d.Decider != 1 || len(d.Options) != 2 || d.Options[0].ID != "trap:0" {
		t.Fatalf("no Well window: %+v", d)
	}
	all = append(all, mustApply(t, g, 1, "choose:trap:0")...)
	if want := []string{"draw_chain:well", "activate:seer"}; !reflect.DeepEqual(*calls, want) {
		t.Fatalf("calls %v, want %v", *calls, want)
	}
	if want := []string{"opp_draw_effect:well", "per_turn:seer"}; !reflect.DeepEqual(effectsOf(all), want) {
		t.Fatalf("effects %v, want %v", effectsOf(all), want)
	}
	if got := ids(g.discard[0]); !reflect.DeepEqual(got, []string{"d0", "d1", "d2"}) {
		t.Fatalf("seat 0 graveyard %v, want the top 3 milled in order", got)
	}
	if got := ids(g.hands[0]); !reflect.DeepEqual(got, []string{"d3"}) {
		t.Fatalf("seat 0 hand %v, want the card under the milled ones", got)
	}
	lastMill := -1
	firstDraw := -1
	for i, e := range all {
		if e.Type == EvMill && e.Player == 0 {
			lastMill = i
		}
		if e.Type == EvDraw && firstDraw < 0 {
			firstDraw = i
		}
	}
	if len(eventsOf(all, EvMill)) != 3 || firstDraw < lastMill {
		t.Fatalf("mill %d events, last at %d, draw at %d", len(eventsOf(all, EvMill)), lastMill, firstDraw)
	}
	if g.spells[1][0] != nil || !slices.ContainsFunc(g.discard[1], func(c Card) bool { return c.ID == "well" }) {
		t.Fatalf("the Well is not spent: %+v %v", g.spells[1][0], g.discard[1])
	}
	// The trap's link reads as opp_draw_effect in the chain event.
	chain := eventsOf(all, EvChain)
	if len(chain) != 2 || chain[1].Trigger != TriggerOppDrawEffect {
		t.Fatalf("chain events %+v", chain)
	}
}

// TestDrawTrapNotOffered: no window on an unlabelled line, on the Well owner's own labelled line,
// with the gate closed, or with a Well set this turn.
func TestDrawTrapNotOffered(t *testing.T) {
	cases := map[string]func(*Game, *drawTrapFake){
		"unlabelled": func(g *Game, _ *drawTrapFake) {
			g.fields[0][0].Card = seerCard("seer", false)
		},
		"own line": func(g *Game, _ *drawTrapFake) {
			g.spells[0][0], g.spells[1][0] = g.spells[1][0], nil
		},
		"gate closed": func(_ *Game, f *drawTrapFake) {
			f.canDraw = func(LinkInfo) bool { return false }
		},
		"set this turn": func(g *Game, _ *drawTrapFake) {
			g.spells[1][0].SetTurn = g.turn
		},
	}
	for name, prepare := range cases {
		t.Run(name, func(t *testing.T) {
			g, f, calls := drawTrapGame(t, true, 5, ChainTrapResult{OppMill: 3})
			prepare(g, f)
			evs := mustApply(t, g, 0, "activate:field:0")
			if g.decision != nil || len(eventsOf(evs, EvMill)) != 0 || !reflect.DeepEqual(*calls, []string{"activate:seer"}) {
				t.Fatalf("decision %+v calls %v events %v", g.decision, *calls, typesOf(evs))
			}
		})
	}
}

// TestDrawTrapShortDeck: fewer than 3 cards mills what remains (milling never loses); the draw below
// then meets an empty deck, which loses by the effect-draw rule (RUL-032).
func TestDrawTrapShortDeck(t *testing.T) {
	g, _, _ := drawTrapGame(t, true, 2, ChainTrapResult{OppMill: 3})
	mustApply(t, g, 0, "activate:field:0")
	evs := mustApply(t, g, 1, "choose:trap:0")
	if len(eventsOf(evs, EvMill)) != 2 || len(g.discard[0]) != 2 || len(g.decks[0]) != 0 {
		t.Fatalf("mill %d graveyard %v deck %v", len(eventsOf(evs, EvMill)), ids(g.discard[0]), ids(g.decks[0]))
	}
	if w, over := g.Winner(); !over || w != 1 {
		t.Fatalf("winner %v over %v, want seat 0 decked out by its own draw", w, over)
	}
}

// TestDrawTrapNotOnTheDrawPhase: the turn's normal draw is no link, so no window opens.
func TestDrawTrapNotOnTheDrawPhase(t *testing.T) {
	g, _, calls := drawTrapGame(t, true, 5, ChainTrapResult{OppMill: 3})
	g.decks[1] = []Card{{ID: "e0"}, {ID: "e1"}}
	mustApply(t, g, 0, "end_turn")
	evs := mustApply(t, g, 1, "end_turn")
	if g.decision != nil || len(eventsOf(evs, EvMill)) != 0 || len(*calls) != 0 || g.current != 0 {
		t.Fatalf("decision %+v calls %v current %d events %v", g.decision, *calls, g.current, typesOf(evs))
	}
	if len(g.hands[0]) != 1 || len(g.decks[0]) != 4 {
		t.Fatalf("hand %v deck %d, want the normal draw", ids(g.hands[0]), len(g.decks[0]))
	}
}

// bothTrapFake runs a trap that lists opp_effect and opp_draw_effect: the opp_effect gate decides.
type bothTrapFake struct {
	*drawTrapFake
	oppEffectOpen bool
}

func (f *bothTrapFake) CanTriggerChain(EffectAPI, PlayerID, Card, LinkInfo) bool {
	return f.oppEffectOpen
}
func (f *bothTrapFake) OnTriggerChain(_ EffectAPI, _ PlayerID, c Card, _ LinkInfo) ChainTrapResult {
	*f.calls = append(*f.calls, "chain:"+c.ID)
	return ChainTrapResult{}
}

// TestDrawTrapBothTriggers: a card holding both triggers is one option; it fires as opp_effect when
// that gate is open, else as opp_draw_effect.
func TestDrawTrapBothTriggers(t *testing.T) {
	for _, open := range []bool{true, false} {
		g, f, calls := drawTrapGame(t, true, 5, ChainTrapResult{OppMill: 1})
		g.effects = &bothTrapFake{drawTrapFake: f, oppEffectOpen: open}
		both := wellTrap("both")
		both.Effects = append(both.Effects, Effect{Trigger: TriggerOppEffect, Text: "y"})
		setChainTrap(g, 1, 0, both)
		mustApply(t, g, 0, "activate:field:0")
		if d := g.decision; d == nil || len(d.Options) != 2 {
			t.Fatalf("open %v: window %+v", open, d)
		}
		evs := mustApply(t, g, 1, "choose:trap:0")
		want, mills := "draw_chain:both", 1
		if open {
			want, mills = "chain:both", 0
		}
		if (*calls)[0] != want || len(eventsOf(evs, EvMill)) != mills {
			t.Fatalf("open %v: calls %v mills %d", open, *calls, len(eventsOf(evs, EvMill)))
		}
	}
}

// TestDrawTrapNotOnAnOpponentOnlyDraw: a Nullify-style trap whose result only makes its owner's
// opponent draw (opp_draw) carries no draws label (owner decision 2026-12-08: the activator must draw
// or search), so the Well of the player who draws is not offered against it. The same link with the
// label would offer it, so the test reads the label and nothing else.
func TestDrawTrapNotOnAnOpponentOnlyDraw(t *testing.T) {
	for _, labelled := range []bool{false, true} {
		g, f, calls := drawTrapGame(t, false, 5, ChainTrapResult{OppMill: 3})
		f.canTriggerChain = func(EffectAPI, PlayerID, Card, LinkInfo) bool { return true }
		f.onTriggerChain = func(_ EffectAPI, _ PlayerID, c Card, _ LinkInfo) ChainTrapResult {
			*calls = append(*calls, "chain:"+c.ID)
			return ChainTrapResult{OppDraw: 1}
		}
		nullify := Card{ID: "nullify_like", Name: "Nullify Like", Type: CardTypeTrap, Effects: []Effect{{Trigger: TriggerOppEffect, Text: "x", Draws: labelled}}}
		// The Well moves to seat 0, the side that draws from the Nullify-style result.
		g.spells[0][0], g.spells[1][0] = g.spells[1][0], nil
		setChainTrap(g, 1, 1, nullify)
		mustApply(t, g, 0, "activate:field:0")
		if d := g.decision; d == nil || d.Decider != 1 || d.Options[0].ID != "trap:1" {
			t.Fatalf("labelled %v: no window for the Nullify-style trap: %+v", labelled, d)
		}
		evs := mustApply(t, g, 1, "choose:trap:1")
		if labelled {
			if d := g.decision; d == nil || d.Decider != 0 || d.Options[0].ID != "trap:0" {
				t.Fatalf("a labelled link must offer the Well: %+v", d)
			}
			continue
		}
		if g.decision != nil || len(eventsOf(evs, EvMill)) != 0 || slices.Contains(*calls, "draw_chain:well") {
			t.Fatalf("Well offered against an opponent-only draw: decision %+v calls %v", g.decision, *calls)
		}
		if len(g.hands[0]) != 2 {
			t.Fatalf("seat 0 hand %v, want the seer's draw and the opp_draw", ids(g.hands[0]))
		}
	}
}
