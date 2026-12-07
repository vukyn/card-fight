package engine

import (
	"slices"
	"testing"
)

// EFX-082: the per-turn Special Summon count, a hand trap's summon_draw (RUL-030) and the
// continuous-spell trigger opp_special_summon.

// oppSSFake also runs a continuous spell's opp_special_summon (OppSpecialSummonEffects).
type oppSSFake struct {
	zoneFake
	calls []SpecialSummonInfo
	zones []int
	onOpp func(api EffectAPI, owner PlayerID, c Card, zone int, ev SpecialSummonInfo)
}

func (f *oppSSFake) OnOppSpecialSummon(api EffectAPI, owner PlayerID, c Card, zone int, ev SpecialSummonInfo) {
	f.calls = append(f.calls, ev)
	f.zones = append(f.zones, zone)
	if f.onOpp != nil {
		f.onOpp(api, owner, c, zone, ev)
	}
}

func impToken() Card { return Card{ID: "imp_token", Name: "Imp", ATK: 1, DEF: 1} }

// summonToken summons an imp token for p into slot through the effect API.
func summonToken(t *testing.T, g *Game, p PlayerID, slot int) {
	t.Helper()
	if err := castChoice(g, p).SummonToken(p, slot, StanceAttack, impToken()); err != nil {
		t.Fatal(err)
	}
}

func lookoutTower() Card { return zoneSpell("lookout_tower", 3, TriggerOppSpecialSummon) }

// Every Special Summon path counts for the summoner and feeds the opponent's summon_draw: a
// token, summon_card, a trap's summon (landPlacement), a placed token, summon_opp and summon_free.
// A Triệu hồi thường does not.
func TestSummonDrawCountsEverySpecialSummon(t *testing.T) {
	g := setup(t)
	g.decks[1] = []Card{plainCard("d1"), plainCard("d2"), plainCard("d3"), plainCard("d4"), plainCard("d5"), plainCard("d6"), plainCard("d7")}
	g.summonDraw[1] = summonDraw{turn: g.turn, left: 99}
	step := func(name string, run func()) {
		t.Helper()
		before, hand := g.specialSummons[0], len(g.hands[1])
		run()
		if g.specialSummons[0] != before+1 || len(g.hands[1]) != hand+1 {
			t.Fatalf("%s: count %d -> %d, seat 1 hand %d -> %d; want +1 each", name, before, g.specialSummons[0], hand, len(g.hands[1]))
		}
	}
	step("token", func() { summonToken(t, g, 0, 0) })
	g.hands[0] = []Card{plainCard("pup")}
	step("summon_card", func() {
		if err := castChoice(g, 0).SummonCard(ZoneHand, "pup", 1, StanceAttack); err != nil {
			t.Fatal(err)
		}
	})
	g.hands[0] = []Card{plainCard("guard")}
	step("trap summon", func() {
		g.landPlacement(&placement{owner: 0, card: plainCard("guard"), zone: ZoneHand, slot: 2, stance: StanceDefense})
	})
	g.setField(0)
	step("placed token", func() {
		g.landPlacement(&placement{owner: 0, card: Card{ID: "imp_token", Name: "Imp", Token: true}, token: true, slot: 0, stance: StanceAttack})
	})
	g.setField(0)
	g.setField(1, unit(1, 1, StanceAttack, 1))
	g.hands[0] = []Card{serpent(1)}
	step("summon_opp", func() { mustApply(t, g, 0, "summon_opp:0:0:attack:0") })
	g.setField(1, &Unit{Card: Card{ID: "mark", Name: "Mark", ATK: 1, DEF: 1, Tags: []string{"prey"}}, Stance: StanceAttack})
	g.hands[0] = []Card{{ID: "hunter", Name: "Hunter", ATK: 1, DEF: 1, SummonFree: &SummonFree{OppTag: "prey"}}}
	step("summon_free", func() { mustApply(t, g, 0, "summon_free:0:1:attack") })

	g.hands[0] = []Card{plainCard("plain")}
	before, hand := g.specialSummons[0], len(g.hands[1])
	mustApply(t, g, 0, "summon:0:2:attack")
	if g.specialSummons[0] != before || len(g.hands[1]) != hand {
		t.Fatalf("a Triệu hồi thường counted: %d -> %d, hand %d -> %d", before, g.specialSummons[0], hand, len(g.hands[1]))
	}
	if g.specialSummons[1] != 0 {
		t.Fatalf("seat 1 count %d, want 0", g.specialSummons[1])
	}
}

// summon_draw stops at n, draws only for the opponent's summons, and logs summon then draw.
func TestSummonDrawStopsAtN(t *testing.T) {
	g := setup(t)
	g.decks[1] = []Card{plainCard("d1"), plainCard("d2"), plainCard("d3")}
	g.applyChainResult(1, &link{}, ChainTrapResult{SummonDraw: 2}, true)
	summonToken(t, g, 1, 0) // seat 1's own summon draws nothing
	start := len(g.log)
	summonToken(t, g, 0, 0)
	evs := g.log[start:]
	if len(evs) != 2 || evs[0].Type != EvSummon || evs[1].Type != EvDraw || evs[1].Player != 1 {
		t.Fatalf("events %+v, want summon then seat 1's draw", evs)
	}
	summonToken(t, g, 0, 1)
	summonToken(t, g, 0, 2)
	if len(g.hands[1]) != 2 || g.summonDraw[1].left != 0 {
		t.Fatalf("seat 1 hand %d, left %d; want 2 draws then none", len(g.hands[1]), g.summonDraw[1].left)
	}
}

// summon_draw and the count end at the turn change.
func TestSummonDrawEndsAtTurnEnd(t *testing.T) {
	g := setup(t)
	g.decks[1] = []Card{plainCard("d1"), plainCard("d2"), plainCard("d3")}
	g.summonDraw[1] = summonDraw{turn: g.turn, left: 2}
	summonToken(t, g, 0, 0)
	if g.specialSummons[0] != 1 {
		t.Fatalf("count %d", g.specialSummons[0])
	}
	mustApply(t, g, 0, "end_turn")
	if g.specialSummons != [2]int{} {
		t.Fatalf("counts %v after the turn change, want reset", g.specialSummons)
	}
	hand := len(g.hands[1])
	summonToken(t, g, 0, 1)
	if len(g.hands[1]) != hand {
		t.Fatal("summon_draw drew in the next turn")
	}
}

// A summon_draw draw is an effect draw: an empty deck loses, a deck_lock on the owner blocks it.
func TestSummonDrawEmptyDeckLosesAndLockBlocks(t *testing.T) {
	g := setup(t)
	g.decks[1] = nil
	g.summonDraw[1] = summonDraw{turn: g.turn, left: 2}
	g.deckLock[1] = g.turn
	summonToken(t, g, 0, 0)
	if g.over {
		t.Fatal("a locked summon_draw lost the game")
	}
	g.deckLock[1] = 0
	summonToken(t, g, 0, 1)
	if !g.over || g.winner != 0 {
		t.Fatalf("over %v winner %d, want seat 1 to lose by deck-out", g.over, g.winner)
	}
}

// The trigger fires once per opponent Special Summon, in zone order, with count, card and opp_turn.
func TestOppSpecialSummonFiresPerSummon(t *testing.T) {
	g := setup(t)
	f := &oppSSFake{}
	g.effects = f
	placeZone(g, 1, 2, lookoutTower())
	placeZone(g, 1, 0, lookoutTower())
	summonToken(t, g, 0, 0)
	if len(g.triggers) != 2 {
		t.Fatalf("raised %d links, want one per zone", len(g.triggers))
	}
	g.resolveQueued()
	summonToken(t, g, 0, 1)
	g.resolveQueued()
	if len(f.calls) != 4 || !slices.Equal(f.zones, []int{0, 2, 0, 2}) {
		t.Fatalf("calls %+v zones %v", f.calls, f.zones)
	}
	for i, ev := range f.calls {
		if ev.Count != i/2+1 || ev.Card.ID != "imp_token" || ev.Card.Type != "monster" || !ev.OppTurn {
			t.Fatalf("call %d %+v", i, ev)
		}
	}
	effects := 0
	for _, e := range eventsOf(g.Log(), EvEffect) {
		if e.Detail == TriggerOppSpecialSummon && e.Player == 1 && e.Card.ID == "lookout_tower" {
			effects++
		}
	}
	if effects != 4 {
		t.Fatalf("%d effect events, want 4", effects)
	}
}

// The owner's own summons and a Triệu hồi thường raise nothing.
func TestOppSpecialSummonNotOwnNorNormal(t *testing.T) {
	g := setup(t)
	f := &oppSSFake{}
	g.effects = f
	placeZone(g, 1, 0, lookoutTower())
	summonToken(t, g, 1, 0)
	g.hands[0] = []Card{plainCard("plain")}
	mustApply(t, g, 0, "summon:0:0:attack")
	g.resolveQueued()
	if len(f.calls) != 0 {
		t.Fatalf("calls %+v", f.calls)
	}
}

// opp_turn is false when the summoner summons on the zone owner's turn.
func TestOppSpecialSummonOppTurnFalse(t *testing.T) {
	g := setup(t)
	f := &oppSSFake{}
	g.effects = f
	g.current = 1
	placeZone(g, 1, 0, lookoutTower())
	summonToken(t, g, 0, 0)
	g.resolveQueued()
	if len(f.calls) != 1 || f.calls[0].OppTurn || f.calls[0].Count != 1 {
		t.Fatalf("calls %+v", f.calls)
	}
}

// The hook has Đầu lượt's powers on the zone (it may draw), and nothing fires after game over.
func TestOppSpecialSummonDrawsAndStopsAtGameOver(t *testing.T) {
	g := setup(t)
	g.decks[1] = []Card{plainCard("d1")}
	f := &oppSSFake{onOpp: func(api EffectAPI, owner PlayerID, _ Card, _ int, _ SpecialSummonInfo) {
		if api.Zone() != 0 {
			t.Errorf("zone %d", api.Zone())
		}
		api.Draw(owner, 1)
	}}
	g.effects = f
	placeZone(g, 1, 0, lookoutTower())
	summonToken(t, g, 0, 0)
	g.resolveQueued()
	if len(g.hands[1]) != 1 {
		t.Fatalf("hook draw: hand %v", g.hands[1])
	}
	summonToken(t, g, 0, 1)
	g.ForceGameOverForTest(0)
	g.resolveQueued()
	g.noteSpecialSummon(0, impToken())
	if len(f.calls) != 1 {
		t.Fatalf("fired after game over: %d calls", len(f.calls))
	}
}

// A token an effect puts on the opponent's field is the effect owner's Special Summon: it feeds
// neither the owner's own summon_draw nor the owner's opp_special_summon spell, and it does feed
// the opponent's.
func TestTokenOnOpponentFieldIsTheEffectOwnersSummon(t *testing.T) {
	g := setup(t)
	f := &oppSSFake{}
	g.effects = f
	g.decks[0] = []Card{plainCard("a1"), plainCard("a2")}
	g.decks[1] = []Card{plainCard("b1"), plainCard("b2")}
	placeZone(g, 1, 0, lookoutTower())
	g.summonDraw[1] = summonDraw{turn: g.turn, left: 2}
	g.summonDraw[0] = summonDraw{turn: g.turn, left: 2}
	if err := castChoice(g, 1).SummonToken(0, 0, StanceAttack, impToken()); err != nil {
		t.Fatal(err)
	}
	g.resolveQueued()
	if g.fields[0][0] == nil || g.specialSummons != [2]int{0, 1} {
		t.Fatalf("field %v counts %v, want the token on seat 0's field counted for seat 1", g.fields[0][0], g.specialSummons)
	}
	if len(g.hands[1]) != 0 || len(f.calls) != 0 {
		t.Fatalf("seat 1 hand %d, tower calls %d: its own summon fed them", len(g.hands[1]), len(f.calls))
	}
	if len(g.hands[0]) != 1 {
		t.Fatalf("seat 0 hand %d, want its summon_draw to draw 1", len(g.hands[0]))
	}
}
