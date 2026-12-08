package engine

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

// EFX-078 / EFX-079: the turn player's summon count, the third_summon window it opens for the
// other player, and the result keys a third-summon link applies.

// thirdFake is a handFake that also answers the third-summon window (ThirdSummonEffects). gate
// decides each card's gate (nil = open); result decides what each link returns (nil = nothing).
type thirdFake struct {
	*handFake
	gate   func(c Card, ev LinkInfo) bool
	result func(c Card, ev LinkInfo) (ThirdSummonResult, error)
	gates  []LinkInfo // the event of every third-summon gate call
	seen   []LinkInfo // the event of every third-summon link that resolved
}

func (f *thirdFake) CanTriggerThirdSummon(_ EffectAPI, _ PlayerID, c Card, ev LinkInfo) bool {
	f.gates = append(f.gates, ev)
	return f.gate == nil || f.gate(c, ev)
}

func (f *thirdFake) OnTriggerThirdSummon(_ EffectAPI, _ PlayerID, c Card, ev LinkInfo) (ThirdSummonResult, error) {
	f.seen = append(f.seen, ev)
	if f.result == nil {
		return ThirdSummonResult{}, nil
	}
	return f.result(c, ev)
}

// thirdGame: seat 0 (the current player, turn 3) has the per_turn owl in slot 0, whose
// activation summons batch imp tokens into seat 0's free slots; seat 1 holds hand. The field
// has 6 slots.
func thirdGame(t *testing.T, batch int, hand ...Card) (*Game, *thirdFake, *[]string) {
	t.Helper()
	calls := &[]string{}
	g, hf := handGame(t, calls, false, hand...)
	g.rules.MaxField = 6
	g.setField(0, &Unit{Card: perTurnCard("owl"), Stance: StanceDefense, SummonedTurn: 1})
	g.setField(1)
	hf.hookFake.onActivate = func(api EffectAPI, _ PlayerID, c Card) {
		*calls = append(*calls, "activate:"+c.ID)
		for range batch {
			free := g.freeSlots(0)
			if len(free) == 0 {
				return
			}
			if err := api.SummonToken(0, free[0], StanceAttack, impToken()); err != nil {
				t.Fatal(err)
			}
		}
	}
	f := &thirdFake{handFake: hf}
	g.effects = f
	return g, f, calls
}

// cometCard is a Từ tay monster answering the third-summon window.
func cometCard() Card {
	return Card{ID: "omen", Name: "Omen", ATK: 6, DEF: 2, Effects: []Effect{{Trigger: TriggerFromHand, Text: "x"}}}
}

// starsTrap is a trap answering the third-summon window.
func starsTrap() Card {
	return Card{ID: "stars", Name: "Stars", Type: CardTypeTrap, Effects: []Effect{{Trigger: TriggerOppThirdSummon, Text: "x"}}}
}

func starToken() Card { return Card{ID: "star_token", Name: "Star", ATK: 6, DEF: 2, Token: true} }

// skipChain answers skip while the open decision is a chain window.
func skipChain(t *testing.T, g *Game) {
	t.Helper()
	for g.decision != nil && g.decision.Window == chainWindow {
		mustApply(t, g, g.decision.Decider, "choose:skip")
	}
}

func isThirdSummon(d *Decision) bool { return d != nil && d.Window == ThirdSummonWindow }

// countOpens counts the third_summon decision-open events in evs.
func countOpens(evs []Event) int {
	n := 0
	for _, e := range evs {
		if e.Type == EvDecision && e.Detail == "open" && e.Trigger == TriggerOppThirdSummon {
			n++
		}
	}
	return n
}

// TestThirdSummonCountsEveryUnit: a Normal Summon and every Special Summon unit count 1 for the
// turn player; the other player's summons never count; the Draw phase resets the count.
func TestThirdSummonCountsEveryUnit(t *testing.T) {
	g := setup(t)
	g.effects = &hookFake{}
	g.rules.MaxField = 6
	g.setField(0)
	g.setField(1)
	summonToken(t, g, 0, 0)
	summonToken(t, g, 0, 1)
	summonToken(t, g, 1, 0) // the non-turn player's summon
	g.hands[0] = []Card{plainCard("pup")}
	mustApply(t, g, 0, "summon:0:2:attack")
	if n := g.SummonCount(0); n != 3 {
		t.Fatalf("seat 0 count %d, want 3", n)
	}
	if n := g.SummonCount(1); n != 0 {
		t.Fatalf("seat 1 count %d, want 0", n)
	}
	mustApply(t, g, 0, "end_turn")
	if g.SummonCount(0) != 0 || g.SummonCount(1) != 0 {
		t.Fatalf("counts %d/%d after the turn change, want 0", g.SummonCount(0), g.SummonCount(1))
	}
}

// TestThirdSummonWindowOpensOnceForBatch: a batch crossing 3 (2 -> 5) opens one window for the
// non-turn player; after skip, a 6th summon opens nothing.
func TestThirdSummonWindowOpensOnceForBatch(t *testing.T) {
	g, _, _ := thirdGame(t, 3, plainCard("twig"))
	summonToken(t, g, 0, 4)
	summonToken(t, g, 0, 5)
	var all []Event
	all = append(all, mustApply(t, g, 0, "activate:field:0")...)
	if g.decision == nil || g.decision.Window != chainWindow {
		t.Fatalf("decision %+v, want the owl's chain window first", g.decision)
	}
	all = append(all, mustApply(t, g, 1, "choose:skip")...)
	if g.SummonCount(0) != 5 {
		t.Fatalf("count %d, want 5", g.SummonCount(0))
	}
	d := g.decision
	if !isThirdSummon(d) || d.Decider != 1 || !d.Private || d.Trigger != TriggerOppThirdSummon {
		t.Fatalf("decision %+v, want seat 1's private third_summon window", d)
	}
	all = append(all, mustApply(t, g, 1, "choose:skip")...)
	if g.decision != nil {
		t.Fatalf("decision %+v after skip", g.decision)
	}
	g.setField(0, &Unit{Card: plainCard("a"), Stance: StanceAttack, SummonedTurn: 1})
	g.hands[0] = []Card{plainCard("pup")}
	all = append(all, mustApply(t, g, 0, "summon:0:1:attack")...)
	if g.decision != nil || g.SummonCount(0) != 6 {
		t.Fatalf("decision %+v count %d after the 6th summon", g.decision, g.SummonCount(0))
	}
	if n := countOpens(all); n != 1 {
		t.Fatalf("%d third_summon windows opened, want 1", n)
	}
}

// TestThirdSummonWindowWaitsForChain: a 3rd summon inside a resolving chain opens the window only
// once the chain is empty; the gate sees kind third_summon and the count.
func TestThirdSummonWindowWaitsForChain(t *testing.T) {
	g, f, _ := thirdGame(t, 1, cometCard())
	summonToken(t, g, 0, 4)
	summonToken(t, g, 0, 5)
	mustApply(t, g, 0, "activate:field:0")
	if g.decision == nil || g.decision.Window != chainWindow {
		t.Fatalf("decision %+v, want the chain window", g.decision)
	}
	if len(f.gates) != 0 {
		t.Fatalf("third-summon gate ran during the chain: %+v", f.gates)
	}
	mustApply(t, g, 1, "choose:skip")
	if !isThirdSummon(g.decision) || len(g.chain) != 0 {
		t.Fatalf("decision %+v chain %d, want the window after the chain", g.decision, len(g.chain))
	}
	if got := optionIDs(g.decision); !reflect.DeepEqual(got, []string{"hand:0", "skip"}) {
		t.Fatalf("options %v", got)
	}
	if len(f.gates) == 0 || f.gates[0].Window != ThirdSummonWindow || f.gates[0].Count != 3 || f.gates[0].Controller != 0 {
		t.Fatalf("gate events %+v, want window third_summon, count 3, controller 0", f.gates)
	}
}

// TestThirdSummonWindowDuringAttack: a kill-trigger token as the 3rd summon during an attack
// opens the window, routed by its own Window; skip closes it and touches no attack state.
func TestThirdSummonWindowDuringAttack(t *testing.T) {
	calls := &[]string{}
	g, hf := handGame(t, calls, false, plainCard("twig"))
	f := &thirdFake{handFake: hf}
	g.effects = f
	g.rules.MaxField = 6
	g.forcePhase(PhaseBattle)
	g.setField(0, killUnit("dragon", 9, 7, StanceAttack))
	g.setField(1, unit(1, 1, StanceAttack, 1))
	hf.hookFake.onKill = func(api EffectAPI, _ PlayerID, _ Card) {
		if err := api.SummonToken(0, g.freeSlots(0)[0], StanceAttack, impToken()); err != nil {
			t.Fatal(err)
		}
	}
	hf.hookFake.onChoice = func(_ EffectAPI, _ PlayerID, c Card, id string) {
		t.Fatalf("answer %s routed to OnChoice (card %q)", id, c.ID)
	}
	summonToken(t, g, 0, 4)
	summonToken(t, g, 0, 5)
	mustApply(t, g, 0, "attack:0:0")
	skipChain(t, g)
	d := g.decision
	if !isThirdSummon(d) || d.Decider != 1 {
		t.Fatalf("decision %+v, want seat 1's third_summon window", d)
	}
	if g.pendingAttack != nil {
		t.Fatalf("pending attack %+v", g.pendingAttack)
	}
	mustApply(t, g, 1, "choose:skip")
	if g.decision != nil || g.pendingAttack != nil {
		t.Fatalf("decision %+v pending attack %+v after skip", g.decision, g.pendingAttack)
	}
	if g.phase != PhaseBattle || g.fields[0][0] == nil || g.fields[1][0] != nil {
		t.Fatalf("phase %s, board %v / %v", g.phase, g.fields[0], g.fields[1])
	}
}

// TestThirdSummonPublicFacts: a hand with no firable card and an unused mark opens a private
// skip-only window; the turn player sees no options; with the mark used and no trap, none opens.
func TestThirdSummonPublicFacts(t *testing.T) {
	g, f, _ := thirdGame(t, 1, plainCard("twig"))
	f.gate = func(Card, LinkInfo) bool { return false }
	summonToken(t, g, 0, 4)
	summonToken(t, g, 0, 5)
	mustApply(t, g, 0, "activate:field:0")
	skipChain(t, g)
	d := g.decision
	if !isThirdSummon(d) || !d.Private {
		t.Fatalf("decision %+v, want the private window", d)
	}
	if got := optionIDs(d); !reflect.DeepEqual(got, []string{"skip"}) {
		t.Fatalf("options %v, want only skip", got)
	}
	if v := g.View(0).Decision; v == nil || len(v.Options) != 0 || v.Window != ThirdSummonWindow {
		t.Fatalf("seat 0 sees %+v, want the window with no options", v)
	}

	g2, _, _ := thirdGame(t, 1, plainCard("twig"))
	g2.handTrapUsed[1] = true
	summonToken(t, g2, 0, 4)
	summonToken(t, g2, 0, 5)
	mustApply(t, g2, 0, "activate:field:0")
	if g2.decision != nil {
		t.Fatalf("decision %+v with the mark used and no trap", g2.decision)
	}

	// An empty hand with an unused mark opens nothing either.
	g3, _, _ := thirdGame(t, 1)
	summonToken(t, g3, 0, 4)
	summonToken(t, g3, 0, 5)
	mustApply(t, g3, 0, "activate:field:0")
	if g3.decision != nil {
		t.Fatalf("decision %+v with an empty hand", g3.decision)
	}
}

// TestThirdSummonHandAnswer: a hand answer spends the card and the mark and publishes "hand";
// its result sacrifices both fields, lands the card on its owner's field and a token on the
// opponent's, and does not add to the turn player's count.
func TestThirdSummonHandAnswer(t *testing.T) {
	g, f, calls := thirdGame(t, 1, plainCard("twig"), cometCard())
	f.result = func(Card, LinkInfo) (ThirdSummonResult, error) {
		return ThirdSummonResult{SacrificeBoard: true, SummonSelf: true, OppToken: "star_token", OppTokenCard: starToken()}, nil
	}
	f.hookFake.onGraveyard = func(_ EffectAPI, _ PlayerID, c Card) { *calls = append(*calls, "graveyard:"+c.ID) }
	// Seat 0: the owl, an equipped knight, a foreign unit owned by seat 1, and 2 tokens.
	knight := &Unit{Card: Card{ID: "knight", Name: "Knight", ATK: 2, DEF: 2, Undying: 2, Effects: []Effect{{Trigger: "graveyard"}}}, Stance: StanceAttack, SummonedTurn: 1}
	g.fields[0][1] = knight
	g.spells[0][0] = &SpellSlot{Card: Card{ID: "blade", Name: "Blade", Type: CardTypeSpell, Spell: SpellEquip}, EquipTo: 1}
	g.fields[0][2] = &Unit{Card: plainCard("stray"), Stance: StanceAttack, SummonedTurn: 1, Foreign: true}
	summonToken(t, g, 0, 4)
	summonToken(t, g, 0, 5)
	// Seat 1: a guard.
	g.fields[1][0] = &Unit{Card: plainCard("guard"), Stance: StanceDefense, SummonedTurn: 1}
	mustApply(t, g, 0, "activate:field:0")
	skipChain(t, g)
	if !isThirdSummon(g.decision) {
		t.Fatalf("decision %+v", g.decision)
	}
	count := g.SummonCount(0)
	evs := mustApply(t, g, 1, "choose:hand:1")
	skipChain(t, g)
	if g.decision != nil {
		t.Fatalf("decision %+v", g.decision)
	}
	if !g.handTrapUsed[1] || len(g.hands[1]) != 1 || g.hands[1][0].ID != "twig" {
		t.Fatalf("mark %v hand %v", g.handTrapUsed, g.hands[1])
	}
	if ht := eventsOf(evs, EvHandTrap); len(ht) != 1 || ht[0].Card.ID != "omen" || ht[0].Player != 1 {
		t.Fatalf("hand_trap events %+v", ht)
	}
	var answers []string
	for _, e := range eventsOf(evs, EvDecision) {
		if e.Detail != "open" {
			answers = append(answers, e.Detail)
		}
	}
	if !reflect.DeepEqual(answers, []string{"hand"}) {
		t.Fatalf("answer events %v, want [hand]", answers)
	}
	// Seat 1: only the omen, attack stance. Seat 0: only the star token.
	var own, opp []string
	for _, u := range g.fields[1] {
		if u != nil {
			own = append(own, u.Card.ID+":"+string(u.Stance))
		}
	}
	for _, u := range g.fields[0] {
		if u != nil {
			opp = append(opp, u.Card.ID+":"+string(u.Stance))
		}
	}
	if !reflect.DeepEqual(own, []string{"omen:attack"}) || !reflect.DeepEqual(opp, []string{"star_token:attack"}) {
		t.Fatalf("fields seat 1 %v, seat 0 %v", own, opp)
	}
	ids := func(cs []Card) []string {
		var out []string
		for _, c := range cs {
			out = append(out, c.ID)
		}
		return out
	}
	// Tokens vanish; the foreign unit goes to seat 1's graveyard; the equip to seat 0's.
	if got := ids(g.discard[0]); !reflect.DeepEqual(got, []string{"owl", "knight", "blade"}) && !reflect.DeepEqual(got, []string{"owl", "blade", "knight"}) {
		t.Fatalf("seat 0 graveyard %v", got)
	}
	if got := ids(g.discard[1]); !slices.Contains(got, "stray") || !slices.Contains(got, "guard") || slices.Contains(got, "omen") {
		t.Fatalf("seat 1 graveyard %v", got)
	}
	if g.spells[0][0] != nil {
		t.Fatalf("equip still in its zone")
	}
	if !slices.Contains(*calls, "graveyard:knight") {
		t.Fatalf("Xuống mộ not raised: %v", *calls)
	}
	for _, e := range eventsOf(evs, EvDestroy) {
		if e.Zone == "" {
			t.Fatalf("unit destroy event %+v", e)
		}
	}
	if n := len(eventsOf(evs, EvSacrifice)); n != 7 {
		t.Fatalf("%d sacrifice events, want 7", n)
	}
	if g.SummonCount(0) != count || g.SummonCount(1) != 0 {
		t.Fatalf("counts %d/%d, want %d/0", g.SummonCount(0), g.SummonCount(1), count)
	}
	if len(f.seen) != 1 || f.seen[0].Window != ThirdSummonWindow {
		t.Fatalf("link events %+v", f.seen)
	}
}

// TestThirdSummonTrapDestroysThisTurnsSummons: a set trap answers with destroy_summoned: every
// unit the turn player controls summoned this turn is destroyed by effect, Bất tử included (it
// never stops an effect destroy); older units stay.
func TestThirdSummonTrapDestroysThisTurnsSummons(t *testing.T) {
	g, f, _ := thirdGame(t, 1)
	g.spells[1][0] = &SpellSlot{Card: starsTrap(), EquipTo: -1, FaceDown: true, SetTurn: 1}
	f.result = func(c Card, _ LinkInfo) (ThirdSummonResult, error) {
		if c.ID != "stars" {
			t.Fatalf("result asked of %s", c.ID)
		}
		return ThirdSummonResult{DestroySummoned: true}, nil
	}
	g.fields[0][1] = &Unit{Card: plainCard("old"), Stance: StanceAttack, SummonedTurn: 1}
	g.fields[0][2] = &Unit{Card: Card{ID: "brave", Name: "Brave", ATK: 1, DEF: 1, Undying: 1}, Stance: StanceAttack, SummonedTurn: g.turn}
	summonToken(t, g, 0, 4)
	summonToken(t, g, 0, 5)
	mustApply(t, g, 0, "activate:field:0")
	d := g.decision
	if !isThirdSummon(d) {
		t.Fatalf("decision %+v", d)
	}
	if got := optionIDs(d); !reflect.DeepEqual(got, []string{"trap:0", "skip"}) {
		t.Fatalf("options %v", got)
	}
	evs := mustApply(t, g, 1, "choose:trap:0")
	skipChain(t, g)
	if tr := eventsOf(evs, EvTrap); len(tr) != 1 || tr[0].Card.ID != "stars" {
		t.Fatalf("trap events %+v", tr)
	}
	var left []string
	for _, u := range g.fields[0] {
		if u != nil {
			left = append(left, u.Card.ID)
		}
	}
	if !reflect.DeepEqual(left, []string{"owl", "old"}) {
		t.Fatalf("seat 0 field %v, want owl, old", left)
	}
	if n := len(eventsOf(evs, EvProtect)); n != 0 {
		t.Fatalf("%d protect events, want 0", n)
	}
	var destroyed []string
	for _, e := range eventsOf(evs, EvDestroy) {
		if e.Zone == "" {
			destroyed = append(destroyed, e.Card.ID)
		}
	}
	if !reflect.DeepEqual(destroyed, []string{"brave", "imp_token", "imp_token", "imp_token"}) {
		t.Fatalf("destroyed %v, want brave and the 3 tokens", destroyed)
	}
	if g.spells[1][0] != nil || !slices.ContainsFunc(g.discard[1], func(c Card) bool { return c.ID == "stars" }) {
		t.Fatalf("trap not spent: zone %v graveyard %v", g.spells[1][0], g.discard[1])
	}
}

// TestThirdSummonKeysRefusedElsewhere: a hand-only key on a trap's link, or destroy_summoned on a
// hand link, refuses the whole result (its valid keys too); a result with an error applies nothing.
func TestThirdSummonKeysRefusedElsewhere(t *testing.T) {
	board := func(g *Game) []string {
		var out []string
		for p := range 2 {
			for _, u := range g.fields[p] {
				if u != nil {
					out = append(out, u.Card.ID)
				}
			}
		}
		return out
	}

	// A trap returning sacrifice_board (valid) with opp_token (hand only): the whole result is refused.
	g, f, _ := thirdGame(t, 1)
	g.spells[1][0] = &SpellSlot{Card: starsTrap(), EquipTo: -1, FaceDown: true, SetTurn: 1}
	f.result = func(Card, LinkInfo) (ThirdSummonResult, error) {
		return ThirdSummonResult{SacrificeBoard: true, OppToken: "star_token", OppTokenCard: starToken()}, nil
	}
	summonToken(t, g, 0, 4)
	summonToken(t, g, 0, 5)
	mustApply(t, g, 0, "activate:field:0")
	before := board(g)
	mustApply(t, g, 1, "choose:trap:0")
	skipChain(t, g)
	if got := board(g); !reflect.DeepEqual(got, before) {
		t.Fatalf("board %v, want %v unchanged", got, before)
	}

	// A trap returning destroy_summoned (valid) with summon_self (hand only).
	g, f, _ = thirdGame(t, 1)
	g.spells[1][0] = &SpellSlot{Card: starsTrap(), EquipTo: -1, FaceDown: true, SetTurn: 1}
	f.result = func(Card, LinkInfo) (ThirdSummonResult, error) {
		return ThirdSummonResult{DestroySummoned: true, SummonSelf: true}, nil
	}
	summonToken(t, g, 0, 4)
	summonToken(t, g, 0, 5)
	mustApply(t, g, 0, "activate:field:0")
	before = board(g)
	mustApply(t, g, 1, "choose:trap:0")
	skipChain(t, g)
	if got := board(g); !reflect.DeepEqual(got, before) {
		t.Fatalf("board %v, want %v unchanged", got, before)
	}

	// A hand card returning sacrifice_board and summon_self (valid) with destroy_summoned (trap only).
	g, f, _ = thirdGame(t, 1, cometCard())
	f.result = func(Card, LinkInfo) (ThirdSummonResult, error) {
		return ThirdSummonResult{SacrificeBoard: true, SummonSelf: true, DestroySummoned: true}, nil
	}
	summonToken(t, g, 0, 4)
	summonToken(t, g, 0, 5)
	mustApply(t, g, 0, "activate:field:0")
	skipChain(t, g)
	before = board(g)
	mustApply(t, g, 1, "choose:hand:0")
	skipChain(t, g)
	if got := board(g); !reflect.DeepEqual(got, before) {
		t.Fatalf("board %v, want %v unchanged", got, before)
	}

	// A script error: nothing of the result applies.
	g, f, _ = thirdGame(t, 1, cometCard())
	f.result = func(Card, LinkInfo) (ThirdSummonResult, error) {
		return ThirdSummonResult{SacrificeBoard: true, SummonSelf: true}, errors.New("bad key")
	}
	summonToken(t, g, 0, 4)
	summonToken(t, g, 0, 5)
	mustApply(t, g, 0, "activate:field:0")
	skipChain(t, g)
	before = board(g)
	mustApply(t, g, 1, "choose:hand:0")
	skipChain(t, g)
	if got := board(g); !reflect.DeepEqual(got, before) {
		t.Fatalf("board %v, want %v unchanged", got, before)
	}

	// The same keys on a chain-window hand link do not exist: its result type is ChainTrapResult,
	// and the third-summon hooks never run there.
	g, f, _ = thirdGame(t, 0, cometCard())
	mustApply(t, g, 0, "activate:field:0")
	if g.decision == nil || g.decision.Window != chainWindow {
		t.Fatalf("decision %+v", g.decision)
	}
	mustApply(t, g, 1, "choose:hand:0")
	skipChain(t, g)
	if len(f.seen) != 0 || len(f.gates) != 0 {
		t.Fatalf("third-summon hooks ran in a chain window: gates %+v links %+v", f.gates, f.seen)
	}
}

// TestThirdSummonSummonSelfRevivesAnsweringCopy: summon_self revives the answering card itself,
// not a newer same-id copy that sacrifice_board sent to the graveyard after it.
func TestThirdSummonSummonSelfRevivesAnsweringCopy(t *testing.T) {
	answering := cometCard()
	answering.Printing = "foil"
	g, f, _ := thirdGame(t, 1, answering)
	f.result = func(Card, LinkInfo) (ThirdSummonResult, error) {
		return ThirdSummonResult{SacrificeBoard: true, SummonSelf: true}, nil
	}
	fieldCopy := cometCard()
	fieldCopy.Printing = "normal"
	g.fields[1][0] = &Unit{Card: fieldCopy, Stance: StanceDefense, SummonedTurn: 1}
	summonToken(t, g, 0, 4)
	summonToken(t, g, 0, 5)
	mustApply(t, g, 0, "activate:field:0")
	skipChain(t, g)
	if !isThirdSummon(g.decision) {
		t.Fatalf("decision %+v", g.decision)
	}
	mustApply(t, g, 1, "choose:hand:0")
	skipChain(t, g)
	var revived []string
	for _, u := range g.fields[1] {
		if u != nil {
			revived = append(revived, u.Card.ID+":"+u.Card.Printing)
		}
	}
	if !reflect.DeepEqual(revived, []string{"omen:foil"}) {
		t.Fatalf("seat 1 field %v, want the answering foil omen", revived)
	}
	if len(g.discard[1]) != 1 || g.discard[1][0].Printing != "normal" {
		t.Fatalf("seat 1 graveyard %+v, want only the sacrificed normal copy", g.discard[1])
	}
}

// TestThirdSummonInsideEndPhase: a 3rd summon landed by a step of the End phase itself opens the
// window for the non-turn player before the turn passes; after skip the turn passes normally.
func TestThirdSummonInsideEndPhase(t *testing.T) {
	g, _, _ := thirdGame(t, 0, plainCard("twig"))
	g.summons[0] = 2
	g.enterPhase(PhaseEnd)
	g.then(func(g *Game) {
		if err := castChoice(g, 0).SummonToken(0, 1, StanceAttack, impToken()); err != nil {
			t.Fatal(err)
		}
	})
	g.settle()
	if !isThirdSummon(g.decision) || g.decision.Decider != 1 {
		t.Fatalf("decision %+v, want seat 1's third_summon window", g.decision)
	}
	if g.Phase() != PhaseEnd || g.Turn() != 3 {
		t.Fatalf("phase %s turn %d, want the End phase of turn 3 still open", g.Phase(), g.Turn())
	}
	mustApply(t, g, 1, "choose:skip")
	if g.decision != nil || g.Turn() != 4 || g.Current() != 1 {
		t.Fatalf("decision %+v turn %d current %d after skip, want the turn passed to seat 1", g.decision, g.Turn(), g.Current())
	}
}
