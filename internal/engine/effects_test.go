package engine

import (
	"reflect"
	"testing"
)

// fakeEffects draws one card for the owner of any destroyed goblin_scout.
type fakeEffects struct{ calls int }

// Handles: only goblin_scout has an effect.
func (f *fakeEffects) Handles(cardID string) bool { return cardID == "goblin_scout" }

func (f *fakeEffects) OnDestroyed(api EffectAPI, owner PlayerID, card Card) {
	f.calls++
	if card.ID == "goblin_scout" {
		api.Draw(owner, 1)
	}
}

func (f *fakeEffects) OnKill(EffectAPI, PlayerID, Card)             {}
func (f *fakeEffects) OnAttack(EffectAPI, PlayerID, Card) AttackMod { return AttackMod{} }
func (f *fakeEffects) OnCast(EffectAPI, PlayerID, Card)             {}
func (f *fakeEffects) OnTurnEnd(EffectAPI, PlayerID, Card)          {}
func (f *fakeEffects) OnActivate(EffectAPI, PlayerID, Card, string) {}

func (f *fakeEffects) OnGraveyard(EffectAPI, PlayerID, Card) {}

func (f *fakeEffects) ChoiceOptions(EffectAPI, PlayerID, Card, string) []ChoiceOption { return nil }

func (f *fakeEffects) OnChoice(EffectAPI, PlayerID, Card, string, string) {}

func goblin(atk, def int, st Stance) *Unit {
	return &Unit{Card: Card{ID: "goblin_scout", Name: "Goblin", ATK: atk, DEF: def, Effects: []Effect{{Trigger: "destroyed"}}}, Stance: st, SummonedTurn: 1}
}

// effectDuel: p0 attacks p1's slot 0; both sides have decks; effects installed when e != nil.
func effectDuel(t *testing.T, e Effects, atker, defender *Unit) *Game {
	t.Helper()
	g := setup(t)
	if e != nil {
		g.effects = e
	}
	g.forcePhase(PhaseBattle)
	g.setField(0, atker)
	g.setField(1, defender)
	return g
}

func TestEffectDrawsOnDestroyDefense(t *testing.T) {
	g := effectDuel(t, &fakeEffects{}, unit(7, 0, StanceAttack, 1), goblin(0, 3, StanceDefense))
	mustApply(t, g, 0, "attack:0:0")
	if len(g.hands[1]) != 1 || len(g.hands[0]) != 0 {
		t.Fatalf("hands %d %d", len(g.hands[0]), len(g.hands[1]))
	}
}

func TestEffectDrawsOnDestroyAttack(t *testing.T) {
	g := effectDuel(t, &fakeEffects{}, unit(7, 0, StanceAttack, 1), goblin(2, 0, StanceAttack))
	mustApply(t, g, 0, "attack:0:0")
	if len(g.hands[1]) != 1 {
		t.Fatalf("hand %d", len(g.hands[1]))
	}
}

func TestEffectDrawsWhenAttackerDies(t *testing.T) {
	g := effectDuel(t, &fakeEffects{}, goblin(2, 0, StanceAttack), unit(6, 0, StanceAttack, 1))
	mustApply(t, g, 0, "attack:0:0")
	if len(g.hands[0]) != 1 || len(g.hands[1]) != 0 {
		t.Fatalf("hands %d %d", len(g.hands[0]), len(g.hands[1]))
	}
}

func TestEffectTieBothDraw(t *testing.T) {
	g := effectDuel(t, &fakeEffects{}, goblin(4, 0, StanceAttack), goblin(4, 0, StanceAttack))
	mustApply(t, g, 0, "attack:0:0")
	if len(g.hands[0]) != 1 || len(g.hands[1]) != 1 {
		t.Fatalf("hands %d %d", len(g.hands[0]), len(g.hands[1]))
	}
	var drawers []PlayerID
	for _, e := range g.Log() {
		if e.Type == EvDraw && e.Seq > 0 {
			drawers = append(drawers, e.Player)
		}
	}
	n := len(drawers)
	if n < 2 || drawers[n-2] != 1 || drawers[n-1] != 0 {
		t.Fatalf("draw order %v, want defender (1) then attacker (0)", drawers)
	}
}

// TestEffectDrawFromEmptyDeckLoses (RUL-032): a draw by an effect from an empty deck loses the game
// for the drawing player, as the Draw phase draw does.
func TestEffectDrawFromEmptyDeckLoses(t *testing.T) {
	f := &fakeEffects{}
	g := effectDuel(t, f, unit(7, 0, StanceAttack, 1), goblin(0, 3, StanceDefense))
	g.decks[1] = nil
	mustApply(t, g, 0, "attack:0:0")
	if f.calls != 1 {
		t.Fatalf("hook calls %d, want 1", f.calls)
	}
	if len(g.hands[1]) != 0 {
		t.Fatal("drew from empty deck")
	}
	if w, over := g.Winner(); !over || w != 0 {
		t.Fatalf("winner %v over %v, want seat 0 to win", w, over)
	}
	if last := g.Log()[len(g.Log())-1]; last.Type != EvGameOver || last.Detail != "deck_out" {
		t.Fatalf("last event %+v, want game_over deck_out", last)
	}
}

func TestEffectEventBeforeDraw(t *testing.T) {
	g := effectDuel(t, &fakeEffects{}, unit(7, 0, StanceAttack, 1), goblin(0, 3, StanceDefense))
	mustApply(t, g, 0, "attack:0:0")
	log := g.Log()
	found := false
	for i, e := range log {
		if e.Type != EvEffect {
			continue
		}
		found = true
		if e.Player != 1 || e.Card == nil || e.Card.ID != "goblin_scout" || e.Detail != "destroyed" {
			t.Fatalf("effect event %+v", e)
		}
		if i+1 >= len(log) || log[i+1].Type != EvDraw || log[i+1].Player != 1 {
			t.Fatalf("event after effect: %+v", log[i+1:])
		}
	}
	if !found {
		t.Fatal("no effect event")
	}
}

func TestNoEffectsWithoutOption(t *testing.T) {
	plain := effectDuel(t, nil, unit(7, 0, StanceAttack, 1), goblin(0, 3, StanceDefense))
	mustApply(t, plain, 0, "attack:0:0")
	for _, e := range plain.Log() {
		if e.Type == EvEffect {
			t.Fatal("effect event without Effects")
		}
	}
	if len(plain.hands[1]) != 0 {
		t.Fatal("drew without Effects")
	}
	// New with no option leaves the hook off.
	g, err := New(DefaultRuleset(), [2][]Card{deckOf(30, 10, 10), deckOf(30, 10, 10)}, 1)
	if err != nil || g.effects != nil {
		t.Fatalf("err=%v effects=%v", err, g.effects)
	}
	// With the option installed, the opening log (before any destroy) is identical to the no-option one.
	g2, err := New(DefaultRuleset(), [2][]Card{deckOf(30, 10, 10), deckOf(30, 10, 10)}, 1, WithEffects(&fakeEffects{}))
	if err != nil || !reflect.DeepEqual(g.Log(), g2.Log()) {
		t.Fatal("option changed the opening log")
	}
}

func TestStripPrintingKeepsText(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{{ID: "a", Effects: []Effect{{Trigger: "kill", Text: "hello"}}, Printing: "foil"}}
	g.setField(0, &Unit{Card: Card{ID: "b", Effects: []Effect{{Trigger: "kill", Text: "field"}}, Printing: "foil"}, Stance: StanceAttack})
	v := StripPrinting(g.View(0))
	if v.Me.Hand[0].Effects[0].Text != "hello" || v.Me.Hand[0].Printing != "" || v.Me.Field[0].Card.Effects[0].Text != "field" {
		t.Fatalf("%+v", v.Me)
	}
}

func TestViewEventsHidesEffectDraw(t *testing.T) {
	g := effectDuel(t, &fakeEffects{}, unit(7, 0, StanceAttack, 1), goblin(0, 3, StanceDefense))
	mustApply(t, g, 0, "attack:0:0")
	evts := ViewEvents(g.Log(), 0) // viewer is the attacker; the draw is the defender's
	for i, e := range evts {
		if e.Type == EvEffect {
			if e.Card == nil {
				t.Fatal("effect card should be public")
			}
			if evts[i+1].Type != EvDraw || evts[i+1].Card != nil {
				t.Fatalf("opponent sees the effect draw: %+v", evts[i+1])
			}
		}
	}
}

// TestNoEffectEventForCardWithoutEffect: a destroyed card the runner does not handle
// gets no effect event and no hook call; the log equals the no-runner log.
func TestNoEffectEventForCardWithoutEffect(t *testing.T) {
	f := &fakeEffects{}
	g := effectDuel(t, f, goblin(7, 0, StanceAttack), unit(0, 3, StanceDefense, 1))
	mustApply(t, g, 0, "attack:0:0")
	plain := effectDuel(t, nil, goblin(7, 0, StanceAttack), unit(0, 3, StanceDefense, 1))
	mustApply(t, plain, 0, "attack:0:0")
	if f.calls != 0 {
		t.Fatalf("hook called %d times for a card without an effect", f.calls)
	}
	if !reflect.DeepEqual(g.Log(), plain.Log()) {
		t.Fatalf("log differs from the no-runner log:\n%+v\n%+v", g.Log(), plain.Log())
	}
}

// trigFake records which hook ran for which card id; every id is handled.
type trigFake struct{ destroyed, graveyard []string }

func (f *trigFake) Handles(string) bool { return true }

func (f *trigFake) OnDestroyed(_ EffectAPI, _ PlayerID, c Card) {
	f.destroyed = append(f.destroyed, c.ID)
}

func (f *trigFake) OnKill(EffectAPI, PlayerID, Card)             {}
func (f *trigFake) OnAttack(EffectAPI, PlayerID, Card) AttackMod { return AttackMod{} }
func (f *trigFake) OnCast(EffectAPI, PlayerID, Card)             {}
func (f *trigFake) OnTurnEnd(EffectAPI, PlayerID, Card)          {}
func (f *trigFake) OnActivate(EffectAPI, PlayerID, Card, string) {}

func (f *trigFake) OnGraveyard(_ EffectAPI, _ PlayerID, c Card) {
	f.graveyard = append(f.graveyard, c.ID)
}

func (f *trigFake) ChoiceOptions(EffectAPI, PlayerID, Card, string) []ChoiceOption { return nil }

func (f *trigFake) OnChoice(EffectAPI, PlayerID, Card, string, string) {}

func trigUnit(id, trigger string, atk, def int) *Unit {
	return &Unit{Card: Card{ID: id, Name: id, ATK: atk, DEF: def, Effects: []Effect{{Trigger: trigger}}}, Stance: StanceAttack, SummonedTurn: 1}
}

func TestBattleLossFiresDestroyedThenGraveyard(t *testing.T) {
	f := &trigFake{}
	g := effectDuel(t, f, trigUnit("a_destroyed", "destroyed", 4, 0), trigUnit("b_graveyard", "graveyard", 4, 0))
	mustApply(t, g, 0, "attack:0:0")
	if !reflect.DeepEqual(f.destroyed, []string{"a_destroyed"}) || !reflect.DeepEqual(f.graveyard, []string{"b_graveyard"}) {
		t.Fatalf("destroyed %v graveyard %v", f.destroyed, f.graveyard)
	}
	var seq []string
	for _, e := range g.Log() {
		switch e.Type {
		case EvDestroy:
			seq = append(seq, "destroy "+e.Card.ID)
		case EvEffect:
			seq = append(seq, e.Detail+" "+e.Card.ID)
		}
	}
	// A tie: both leave the field before either's effects run, the defender's first (RUL-018 OC3).
	want := []string{"destroy b_graveyard", "destroy a_destroyed", "graveyard b_graveyard", "destroyed a_destroyed"}
	if !reflect.DeepEqual(seq, want) {
		t.Fatalf("log %v, want %v", seq, want)
	}
	if len(g.discard[0]) != 1 || len(g.discard[1]) != 1 {
		t.Fatalf("discards %d %d", len(g.discard[0]), len(g.discard[1]))
	}
}

func TestDiscardFiresGraveyard(t *testing.T) {
	for _, tc := range []struct {
		trigger string
		want    []string
	}{{"graveyard", []string{"x"}}, {"destroyed", nil}} {
		f := &trigFake{}
		g := setup(t)
		g.effects = f
		hand := make([]Card, 7)
		for i := range hand {
			hand[i] = Card{ID: "filler", Name: "F"}
		}
		hand[0] = Card{ID: "x", Name: "X", Effects: []Effect{{Trigger: tc.trigger}}}
		g.hands[0] = hand
		mustApply(t, g, 0, "end_turn")
		evts := mustApply(t, g, 0, "discard:0")
		if !reflect.DeepEqual(f.graveyard, tc.want) || len(f.destroyed) != 0 {
			t.Fatalf("trigger %s: graveyard %v destroyed %v", tc.trigger, f.graveyard, f.destroyed)
		}
		if tc.want != nil && (evts[0].Type != EvDiscard || evts[1].Type != EvEffect || evts[1].Detail != "graveyard") {
			t.Fatalf("events %+v", evts)
		}
	}
}

func TestTokenFiresNothing(t *testing.T) {
	f := &trigFake{}
	tok := trigUnit("t_token", "destroyed", 0, 0)
	tok.Card.Token = true
	g := effectDuel(t, f, unit(7, 0, StanceAttack, 1), tok)
	mustApply(t, g, 0, "attack:0:0")
	if len(f.destroyed)+len(f.graveyard) != 0 {
		t.Fatalf("hooks ran: %v %v", f.destroyed, f.graveyard)
	}
	tok2 := trigUnit("t_token", "graveyard", 0, 0)
	tok2.Card.Token = true
	g = effectDuel(t, f, unit(7, 0, StanceAttack, 1), tok2)
	mustApply(t, g, 0, "attack:0:0")
	if len(f.destroyed)+len(f.graveyard) != 0 {
		t.Fatalf("hooks ran: %v %v", f.destroyed, f.graveyard)
	}
}
