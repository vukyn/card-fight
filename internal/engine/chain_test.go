package engine

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// chainTrap is a trap with an opp_effect effect (RUL-018).
func chainTrap(id string) Card {
	return Card{ID: id, Name: "Seal " + id, Type: CardTypeTrap, Effects: []Effect{{Trigger: TriggerOppEffect, Text: "x"}}}
}

// setChainTrap sets c face down in p's zone z, on turn 1 (so it may fire from turn 2 on).
func setChainTrap(g *Game, p PlayerID, z int, c Card) {
	g.spells[p][z] = &SpellSlot{Card: c, EquipTo: -1, FaceDown: true, SetTurn: 1}
}

// chainFake is a hookFake whose chain traps may always fire; negate decides what they return.
// calls records every activation as "activate:<id>" and every chain trap's answer as "chain:<id>".
func chainFake(calls *[]string, negate bool) *hookFake {
	return &hookFake{
		onActivate: func(_ EffectAPI, _ PlayerID, c Card) { *calls = append(*calls, "activate:"+c.ID) },
		canTriggerChain: func(EffectAPI, PlayerID, Card, LinkInfo) bool {
			return true
		},
		onTriggerChain: func(_ EffectAPI, _ PlayerID, c Card, _ LinkInfo) ChainTrapResult {
			*calls = append(*calls, "chain:"+c.ID)
			return ChainTrapResult{Negate: negate}
		},
	}
}

// chainLinks lists the Link of every chain event.
func chainLinks(evs []Event) []int {
	var out []int
	for _, e := range eventsOf(evs, EvChain) {
		out = append(out, e.Link)
	}
	return out
}

// effectsOf lists every effect event as "<detail>:<card id>".
func effectsOf(evs []Event) []string {
	var out []string
	for _, e := range eventsOf(evs, EvEffect) {
		out = append(out, e.Detail+":"+e.Card.ID)
	}
	return out
}

// threeLinkGame: seat 0 has the per_turn owl in slot 0 and chain trap t0 in zone 1; seat 1 has
// chain trap t1 in zone 0. Both traps were set on turn 1.
func threeLinkGame(t *testing.T, calls *[]string, negate bool) *Game {
	t.Helper()
	g := setup(t)
	g.effects = chainFake(calls, negate)
	g.setField(0, &Unit{Card: perTurnCard("owl"), Stance: StanceDefense, SummonedTurn: 1})
	setChainTrap(g, 1, 0, chainTrap("t1"))
	setChainTrap(g, 0, 1, chainTrap("t0"))
	return g
}

func TestChainThreeLinksResolveLIFO(t *testing.T) {
	var calls []string
	g := threeLinkGame(t, &calls, false)
	var all []Event
	all = append(all, mustApply(t, g, 0, "activate:field:0")...)
	if g.decision == nil || g.decision.Window != chainWindow || g.decision.Decider != 1 {
		t.Fatalf("no chain window for seat 1: %+v", g.decision)
	}
	all = append(all, mustApply(t, g, 1, "choose:trap:0")...)
	if g.decision == nil || g.decision.Window != chainWindow || g.decision.Decider != 0 {
		t.Fatalf("no chain window for seat 0: %+v", g.decision)
	}
	all = append(all, mustApply(t, g, 0, "choose:trap:1")...)
	if g.decision != nil {
		t.Fatalf("window still open: %+v", g.decision)
	}
	if want := []string{"opp_effect:t0", "opp_effect:t1", "per_turn:owl"}; !reflect.DeepEqual(effectsOf(all), want) {
		t.Fatalf("effects %v, want %v", effectsOf(all), want)
	}
	if want := []string{"chain:t0", "chain:t1", "activate:owl"}; !reflect.DeepEqual(calls, want) {
		t.Fatalf("calls %v, want %v", calls, want)
	}
	if got := chainLinks(all); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Fatalf("chain links %v", got)
	}
	if g.spells[1][0] != nil || g.spells[0][1] != nil {
		t.Fatalf("trap zones not empty: %+v %+v", g.spells[1][0], g.spells[0][1])
	}
	if !slices.ContainsFunc(g.discard[0], func(c Card) bool { return c.ID == "t0" }) || !slices.ContainsFunc(g.discard[1], func(c Card) bool { return c.ID == "t1" }) {
		t.Fatalf("traps not in the graveyards: %v %v", g.discard[0], g.discard[1])
	}
	if len(g.chain) != 0 {
		t.Fatalf("chain left open: %d", len(g.chain))
	}
}

func TestChainWindowOnlyWithFirableTrap(t *testing.T) {
	cases := []struct {
		name    string
		prepare func(g *Game, f *hookFake)
	}{
		{"no trap", func(*Game, *hookFake) {}},
		{"gate closed", func(g *Game, f *hookFake) {
			setChainTrap(g, 1, 0, chainTrap("t1"))
			f.canTriggerChain = func(EffectAPI, PlayerID, Card, LinkInfo) bool { return false }
		}},
		{"set this turn", func(g *Game, _ *hookFake) {
			setChainTrap(g, 1, 0, chainTrap("t1"))
			g.spells[1][0].SetTurn = g.turn
		}},
		{"own trap only", func(g *Game, _ *hookFake) {
			setChainTrap(g, 0, 0, chainTrap("t0"))
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			g := setup(t)
			f := chainFake(&calls, false)
			g.effects = f
			g.setField(0, &Unit{Card: perTurnCard("owl"), Stance: StanceDefense, SummonedTurn: 1})
			tc.prepare(g, f)
			evs := mustApply(t, g, 0, "activate:field:0")
			if g.decision != nil || len(eventsOf(evs, EvDecision)) != 0 || len(eventsOf(evs, EvChain)) != 0 {
				t.Fatalf("window opened: %+v %v", g.decision, typesOf(evs))
			}
			if !reflect.DeepEqual(calls, []string{"activate:owl"}) {
				t.Fatalf("calls %v", calls)
			}
		})
	}
}

func TestChainWindowNotAfterGameOver(t *testing.T) {
	var calls []string
	g := threeLinkGame(t, &calls, false)
	g.ForceGameOverForTest(0)
	ran := false
	owl := g.fields[0][0].Card
	g.push(&link{kind: linkActivate, controller: 0, card: owl, trigger: TriggerPerTurn, slot: 0, zone: -1, resolve: func(*Game) { ran = true }})
	if g.decision != nil || ran || len(g.chain) != 0 {
		t.Fatalf("link after game over: decision %+v ran %v chain %d", g.decision, ran, len(g.chain))
	}
	if len(g.LegalActions(0)) != 0 || len(g.LegalActions(1)) != 0 {
		t.Fatal("legal actions after game over")
	}
}

func TestChainWindowPrivate(t *testing.T) {
	var calls []string
	g := setup(t)
	g.effects = chainFake(&calls, false)
	g.setField(0, &Unit{Card: perTurnCard("owl"), Stance: StanceDefense, SummonedTurn: 1})
	secret := Card{ID: "secret_rune", Name: "Bí Ẩn", Type: CardTypeTrap, Effects: []Effect{{Trigger: TriggerOppEffect, Text: "x"}}}
	setChainTrap(g, 1, 2, secret)
	evs := mustApply(t, g, 0, "activate:field:0")
	d1 := g.View(1).Decision
	if d1 == nil || !reflect.DeepEqual(d1.Options, []ChoiceOption{{ID: "trap:2", Label: "Bí Ẩn", LabelEN: "Bí Ẩn"}, {ID: "skip", Label: skipLabel, LabelEN: skipLabelEN}}) {
		t.Fatalf("decider's view %+v", d1)
	}
	d0 := g.View(0).Decision
	if d0 == nil || d0.Window != chainWindow || !d0.Private || d0.Decider != 1 || len(d0.Options) != 0 || d0.Trigger != TriggerOppEffect {
		t.Fatalf("other seat's view %+v", d0)
	}
	if d0.Card.ID != "owl" {
		t.Fatalf("decision card %+v, want the answered link's card", d0.Card)
	}
	for name, v := range map[string]any{"view": g.View(0), "events": ViewEvents(evs, 0)} {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "secret_rune") || strings.Contains(string(b), "Bí Ẩn") {
			t.Fatalf("%s leaks the face-down trap: %s", name, b)
		}
	}
}

func TestChainEventOnlyWhenChainForms(t *testing.T) {
	var calls []string
	g := setup(t)
	g.effects = chainFake(&calls, false)
	g.setField(0, &Unit{Card: perTurnCard("owl"), Stance: StanceDefense, SummonedTurn: 1})
	if evs := mustApply(t, g, 0, "activate:field:0"); len(eventsOf(evs, EvChain)) != 0 {
		t.Fatalf("chain event without a window: %v", typesOf(evs))
	}

	g = threeLinkGame(t, &calls, false)
	evs := mustApply(t, g, 0, "activate:field:0")
	ci := slices.IndexFunc(evs, func(e Event) bool { return e.Type == EvChain })
	di := slices.IndexFunc(evs, func(e Event) bool { return e.Type == EvDecision && e.Detail == "open" })
	if ci < 0 || di < 0 || ci > di {
		t.Fatalf("chain at %d, decision at %d: %v", ci, di, typesOf(evs))
	}
	c := evs[ci]
	if c.Link != 1 || c.Player != 0 || c.Card.ID != "owl" || c.Detail != string(linkActivate) || c.Trigger != TriggerPerTurn {
		t.Fatalf("chain event %+v", c)
	}
}

func TestNegatedActivationKeepsMark(t *testing.T) {
	cases := []struct {
		name    string
		prepare func(g *Game)
		action  string
		used    func(g *Game) bool
	}{
		{"field", func(g *Game) {
			g.setField(0, &Unit{Card: perTurnCard("owl"), Stance: StanceDefense, SummonedTurn: 1})
		}, "activate:field:0", func(g *Game) bool { return g.fields[0][0].Activated }},
		{"env", func(g *Game) {
			c := envCard("shrine")
			g.envs[0] = &c
		}, "activate:env", func(g *Game) bool { return g.envUsed[0] }},
		{"grave", func(g *Game) {
			g.discard[0] = []Card{graveCard("ghost")}
		}, "activate:grave:0", func(g *Game) bool { return g.graveUsed[0][0] }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			g := setup(t)
			g.effects = chainFake(&calls, true)
			tc.prepare(g)
			setChainTrap(g, 1, 0, chainTrap("t1"))
			mustApply(t, g, 0, tc.action)
			evs := mustApply(t, g, 1, "choose:trap:0")
			neg := eventsOf(evs, EvNegate)
			if len(neg) != 1 || neg[0].Player != 0 || neg[0].Link != 1 {
				t.Fatalf("negate events %+v", neg)
			}
			if !reflect.DeepEqual(calls, []string{"chain:t1"}) {
				t.Fatalf("calls %v: the negated hook ran", calls)
			}
			if !tc.used(g) {
				t.Fatal("once-per-turn mark not kept")
			}
			if hasActionID(g, 0, tc.action) {
				t.Fatalf("%s legal again", tc.action)
			}
		})
	}
}

// castRecorder is a hookFake that records the instants it cast.
type castRecorder struct {
	*hookFake
	casts []string
}

func (f *castRecorder) OnCast(_ EffectAPI, _ PlayerID, c Card) { f.casts = append(f.casts, c.ID) }

func TestNegatedSpellReachesGraveyard(t *testing.T) {
	t.Run("instant", func(t *testing.T) {
		var calls []string
		g := setup(t)
		f := &castRecorder{hookFake: chainFake(&calls, true)}
		g.effects = f
		g.hands[0] = []Card{instant("bolt", "Bolt")}
		setChainTrap(g, 1, 0, chainTrap("t1"))
		evs := mustApply(t, g, 0, "cast:0")
		evs = append(evs, mustApply(t, g, 1, "choose:trap:0")...)
		if len(f.casts) != 0 {
			t.Fatalf("on_cast ran: %v", f.casts)
		}
		if n := len(g.discard[0]); n == 0 || g.discard[0][n-1].ID != "bolt" {
			t.Fatalf("discard %v", g.discard[0])
		}
		for _, e := range evs {
			if (e.Type == EvDestroy || e.Type == EvDiscard) && e.Card != nil && e.Card.ID == "bolt" {
				t.Fatalf("%s event for the negated instant", e.Type)
			}
		}
		if neg := eventsOf(evs, EvNegate); len(neg) != 1 || neg[0].Card.ID != "bolt" || neg[0].Link != 1 {
			t.Fatalf("negate %+v", neg)
		}
	})
	t.Run("continuous", func(t *testing.T) {
		var calls []string
		g := setup(t)
		g.effects = chainFake(&calls, true)
		setChainTrap(g, 1, 0, chainTrap("t1"))
		z := castLabyrinth(t, g)
		if s := g.spells[0][z]; s == nil || !s.Pending || g.attacksLocked(1) || g.View(1).Me.AttacksLocked {
			t.Fatalf("pending zone %+v locked %v", s, g.attacksLocked(1))
		}
		evs := mustApply(t, g, 1, "choose:trap:0")
		if g.spells[0][z] != nil || g.attacksLocked(1) {
			t.Fatalf("zone %+v locked %v", g.spells[0][z], g.attacksLocked(1))
		}
		var found bool
		for _, e := range eventsOf(evs, EvDestroy) {
			if e.Card.ID == "forest_labyrinth" && e.Detail == "negated" && e.Zone == itoa(z) {
				found = true
			}
		}
		if !found {
			t.Fatalf("no destroy(negated): %v", typesOf(evs))
		}
		if n := len(g.discard[0]); n == 0 || g.discard[0][n-1].ID != "forest_labyrinth" {
			t.Fatalf("discard %v", g.discard[0])
		}
	})
}

// TestNegatedEnvironmentKeepsTheOld: a negated environment cast never takes the zone; the old
// environment stays and the new card reaches the graveyard (destroy "negated", zone env).
func TestNegatedEnvironmentKeepsTheOld(t *testing.T) {
	var calls []string
	g := setup(t)
	g.effects = chainFake(&calls, true)
	old := forestEnv()
	g.envs[0] = &old
	g.hands[0] = []Card{plainEnv(2)}
	setChainTrap(g, 1, 0, chainTrap("t1"))
	mustApply(t, g, 0, "cast:0")
	evs := mustApply(t, g, 1, "choose:trap:0")
	if g.envs[0] == nil || g.envs[0].ID != "ancient_forest" {
		t.Fatalf("env %+v", g.envs[0])
	}
	d := eventsOf(evs, EvDestroy)
	if len(d) != 1 || d[0].Card.ID != "sun" || d[0].Zone != ZoneEnv || d[0].Detail != "negated" {
		t.Fatalf("destroy %+v", d)
	}
	if n := len(g.discard[0]); n == 0 || g.discard[0][n-1].ID != "sun" {
		t.Fatalf("discard %v", g.discard[0])
	}
}

func TestNegatedTriggerDoesNothing(t *testing.T) {
	var calls []string
	g := setup(t)
	f := chainFake(&calls, true)
	destroyed := 0
	f.onDestroyed = func(EffectAPI, PlayerID, Card) { destroyed++ }
	g.effects = f
	g.setField(0, &Unit{Card: Card{ID: "striker", Name: "Striker", ATK: 8, DEF: 1}, Stance: StanceAttack, SummonedTurn: 1})
	g.setField(1, trigUnit("slime", "destroyed", 1, 1))
	g.fields[1][0].Stance = StanceAttack
	setChainTrap(g, 0, 0, chainTrap("t0"))
	g.forcePhase(PhaseBattle)
	mustApply(t, g, 0, "attack:0:0")
	if g.decision == nil || g.decision.Window != chainWindow || g.decision.Decider != 0 || g.decision.Card.ID != "slime" {
		t.Fatalf("no window on Bị phá: %+v", g.decision)
	}
	evs := mustApply(t, g, 0, "choose:trap:0")
	if destroyed != 0 {
		t.Fatal("negated Bị phá ran")
	}
	if neg := eventsOf(evs, EvNegate); len(neg) != 1 || neg[0].Player != 1 || neg[0].Card.ID != "slime" {
		t.Fatalf("negate %+v", neg)
	}
	if !slices.ContainsFunc(g.discard[1], func(c Card) bool { return c.ID == "slime" }) {
		t.Fatalf("slime left the graveyard: %v", g.discard[1])
	}
}

// windowChainFake is a trapFake (an attacked trap) whose opp_effect traps may always fire.
type windowChainFake struct {
	*trapFake
	negate bool
}

func (f *windowChainFake) CanTriggerChain(_ EffectAPI, _ PlayerID, c Card, _ LinkInfo) bool {
	return c.HasTrigger(TriggerOppEffect)
}

func (f *windowChainFake) OnTriggerChain(EffectAPI, PlayerID, Card, LinkInfo) ChainTrapResult {
	return ChainTrapResult{Negate: f.negate}
}

func TestNegatedWindowTrapAttackAsSkipped(t *testing.T) {
	g, tf := trapGame(t, true, -3)
	tf.handled["seal"] = true
	g.effects = &windowChainFake{trapFake: tf, negate: true}
	g.setField(1)
	setChainTrap(g, 0, 0, chainTrap("seal"))
	mustApply(t, g, 0, "attack:0:direct")
	if g.decision == nil || g.decision.Window != trapWindow {
		t.Fatalf("no trap window: %+v", g.decision)
	}
	evs := mustApply(t, g, 1, "choose:trap:0")
	if g.decision == nil || g.decision.Window != chainWindow || g.decision.Decider != 0 || g.decision.Card.ID != "oath" {
		t.Fatalf("no chain window on the fired trap: %+v", g.decision)
	}
	if c := eventsOf(evs, EvChain); len(c) != 1 || c[0].Link != 1 || c[0].Card.ID != "oath" || c[0].Trigger != TriggerAttacked {
		t.Fatalf("chain %+v", c)
	}
	if s := g.spells[1][0]; s == nil || s.FaceDown {
		t.Fatalf("fired trap must stay face up in its zone: %+v", s)
	}
	evs = mustApply(t, g, 0, "choose:trap:0")
	if len(tf.fires) != 0 {
		t.Fatal("negated attacked trap ran")
	}
	if neg := eventsOf(evs, EvNegate); len(neg) != 1 || neg[0].Player != 1 || neg[0].Card.ID != "oath" || neg[0].Link != 1 {
		t.Fatalf("negate %+v", neg)
	}
	atk := eventsOf(evs, EvAttack)
	if len(atk) != 1 || atk[0].AttackerMod != 0 {
		t.Fatalf("attack %+v", atk)
	}
	if g.hp[1] != 30-8 {
		t.Fatalf("hp %v, want the unmodified 8 damage", g.hp)
	}
	if g.spells[1][0] != nil || !slices.ContainsFunc(g.discard[1], func(c Card) bool { return c.ID == "oath" }) {
		t.Fatalf("oath not in the graveyard: %+v %v", g.spells[1][0], g.discard[1])
	}
}

// RUL-024: a negated opp_summon window trap does nothing; the summoned monster stays and its
// Khi được Triệu hồi thường still runs, and the trap reaches the graveyard (summonChainFake:
// trap_aftermath_test.go, its chain trap always negates).
func TestNegatedWindowTrapSummonAsSkipped(t *testing.T) {
	g, f := summonTrapGame(t, true, SummonTrapReturn)
	f.handled["seal"] = true
	g.effects = &summonChainFake{f}
	setChainTrap(g, 0, 0, chainTrap("seal"))
	mustApply(t, g, 0, "summon:0:1:attack")
	if g.decision == nil || g.decision.Window != trapWindow || g.decision.Trigger != TriggerOppSummon {
		t.Fatalf("no summon trap window: %+v", g.decision)
	}
	mustApply(t, g, 1, "choose:trap:0")
	if g.decision == nil || g.decision.Window != chainWindow || g.decision.Decider != 0 || g.decision.Card.ID != "gtrap" {
		t.Fatalf("no chain window on the fired summon trap: %+v", g.decision)
	}
	if len(f.summoned) != 0 {
		t.Fatal("Khi được Triệu hồi thường ran before the chain resolved")
	}
	evs := mustApply(t, g, 0, "choose:trap:0")
	if len(f.fires) != 0 {
		t.Fatal("the negated summon trap ran")
	}
	if neg := eventsOf(evs, EvNegate); len(neg) != 1 || neg[0].Player != 1 || neg[0].Card.ID != "gtrap" || neg[0].Link != 1 {
		t.Fatalf("negate %+v", neg)
	}
	if u := g.fields[0][1]; u == nil || u.Card.ID != "pup" {
		t.Fatalf("the summoned monster left: %+v", u)
	}
	if !slices.Equal(f.summoned, []string{"pup"}) || len(eventsOf(evs, EvReturn)) != 0 {
		t.Fatalf("summoned %v, returns %+v", f.summoned, eventsOf(evs, EvReturn))
	}
	if g.spells[1][0] != nil || !slices.ContainsFunc(g.discard[1], func(c Card) bool { return c.ID == "gtrap" }) {
		t.Fatalf("gtrap not in the graveyard: %+v %v", g.spells[1][0], g.discard[1])
	}
	if g.decision != nil {
		t.Fatalf("a decision is still open: %+v", g.decision)
	}
}

func TestFieldSpellReservesZoneUntilResolved(t *testing.T) {
	prepare := func(t *testing.T) *Game {
		var calls []string
		g := setup(t)
		g.effects = chainFake(&calls, false)
		g.setField(0, unit(3, 3, StanceAttack, 1))
		g.hands[0] = []Card{swordCard()}
		setChainTrap(g, 1, 0, chainTrap("t1"))
		mustApply(t, g, 0, "cast:0:0")
		s := g.spells[0][0]
		if s == nil || !s.Pending || s.EquipTo != -1 || g.View(0).Me.Field[0].ATKAura != 0 {
			t.Fatalf("reserved zone %+v aura %d", s, g.View(0).Me.Field[0].ATKAura)
		}
		return g
	}
	t.Run("attaches", func(t *testing.T) {
		g := prepare(t)
		mustApply(t, g, 1, "choose:skip")
		s := g.spells[0][0]
		if s == nil || s.Pending || s.EquipTo != 0 || g.View(0).Me.Field[0].ATKAura != 2 {
			t.Fatalf("equip %+v aura %d", s, g.View(0).Me.Field[0].ATKAura)
		}
	})
	t.Run("target gone", func(t *testing.T) {
		g := prepare(t)
		g.fields[0][0] = nil
		evs := mustApply(t, g, 1, "choose:skip")
		d := eventsOf(evs, EvDestroy)
		if len(d) != 1 || d[0].Card.ID != "iron_sword" || d[0].Detail != "no_target" || d[0].Zone != "0" {
			t.Fatalf("destroy %+v", d)
		}
		if g.spells[0][0] != nil || g.discard[0][len(g.discard[0])-1].ID != "iron_sword" {
			t.Fatalf("zone %+v discard %v", g.spells[0][0], g.discard[0])
		}
	})
}

func TestViewChainBottomFirst(t *testing.T) {
	var calls []string
	g := threeLinkGame(t, &calls, false)
	if g.View(0).Chain != nil {
		t.Fatal("chain view with no chain")
	}
	mustApply(t, g, 0, "activate:field:0")
	mustApply(t, g, 1, "choose:trap:0")
	for _, s := range []PlayerID{0, 1} {
		got := g.View(s).Chain
		if len(got) != 2 {
			t.Fatalf("seat %d chain %+v", s, got)
		}
		if got[0].Player != 0 || got[0].Card.ID != "owl" || got[0].Kind != "activate" || got[0].Trigger != TriggerPerTurn {
			t.Fatalf("seat %d link 1 %+v", s, got[0])
		}
		if got[1].Player != 1 || got[1].Card.ID != "t1" || got[1].Kind != "trap" || got[1].Trigger != TriggerOppEffect {
			t.Fatalf("seat %d link 2 %+v", s, got[1])
		}
	}
	mustApply(t, g, 0, "choose:skip")
	if g.View(0).Chain != nil || g.View(1).Chain != nil {
		t.Fatal("chain view after resolution")
	}
}

func TestChainReplayDeterministic(t *testing.T) {
	run := func() []Event {
		var calls []string
		g := threeLinkGame(t, &calls, false)
		mustApply(t, g, 0, "activate:field:0")
		mustApply(t, g, 1, "choose:trap:0")
		mustApply(t, g, 0, "choose:skip")
		return g.Log()
	}
	if a, b := run(), run(); !reflect.DeepEqual(a, b) {
		t.Fatal("same seed and actions gave different logs")
	}
}

// Review Focus 1: a window on a Cuối lượt link pauses the End phase, which resumes once.
func TestEndPhaseChainWindowResumesOnce(t *testing.T) {
	var calls []string
	g := setup(t)
	f := chainFake(&calls, false)
	ends := 0
	f.onTurnEnd = func(EffectAPI, PlayerID, Card) { ends++ }
	g.effects = f
	g.setField(0, trigUnit("sentry", TriggerTurnEnd, 1, 1))
	g.spells[0][1] = &SpellSlot{Card: labyrinth(), EquipTo: -1, TurnsLeft: 3}
	setChainTrap(g, 1, 0, chainTrap("t1"))
	evs := mustApply(t, g, 0, "end_turn")
	if g.decision == nil || g.decision.Window != chainWindow || g.decision.Card.ID != "sentry" {
		t.Fatalf("no window on Cuối lượt: %+v", g.decision)
	}
	if len(eventsOf(evs, EvCost)) != 0 || len(eventsOf(evs, EvTurnStart)) != 0 || ends != 0 {
		t.Fatalf("End phase went on under the window: %v", typesOf(evs))
	}
	evs = append(evs, mustApply(t, g, 1, "choose:skip")...)
	if ends != 1 || len(eventsOf(evs, EvCost)) != 1 || len(eventsOf(evs, EvTurnStart)) != 1 {
		t.Fatalf("ends %d events %v", ends, typesOf(evs))
	}
	if g.turn != 4 || g.current != 1 || g.hp[0] != 27 {
		t.Fatalf("turn %d current %d hp %v", g.turn, g.current, g.hp)
	}
}

// Review Focus 2: a window on a Đầu lượt link holds Main 1 until it is answered.
func TestTurnStartChainWindowDelaysMain1(t *testing.T) {
	var calls []string
	g := setup(t)
	g.forceState(1, 3)
	starts := 0
	f := &turnStartFake{hookFake: *chainFake(&calls, false), onTurnStart: func(EffectAPI, PlayerID, Card) { starts++ }}
	g.effects = f
	g.setField(0, turnStartUnit("drummer"))
	setChainTrap(g, 1, 0, chainTrap("t1"))
	evs := mustApply(t, g, 1, "end_turn")
	if g.decision == nil || g.decision.Window != chainWindow || g.decision.Decider != 1 || starts != 0 {
		t.Fatalf("no window on Đầu lượt: %+v starts %d", g.decision, starts)
	}
	if slices.Contains(typesOf(evs, EvPhaseStart), "phase_start(main1)") || g.phase == PhaseMain1 {
		t.Fatalf("Main 1 started under the window: %v", typesOf(evs))
	}
	evs = append(evs, mustApply(t, g, 1, "choose:skip")...)
	n := 0
	for _, s := range typesOf(evs, EvPhaseStart) {
		if s == "phase_start(main1)" {
			n++
		}
	}
	if starts != 1 || n != 1 || g.phase != PhaseMain1 || g.current != 0 {
		t.Fatalf("starts %d main1 %d phase %s current %d", starts, n, g.phase, g.current)
	}
}

// Review Focus 3: a link whose resolution ends the game stops the chain: lower links never run.
func TestChainStopsAtGameOver(t *testing.T) {
	var calls []string
	g := threeLinkGame(t, &calls, false)
	f := g.effects.(*hookFake)
	f.onTriggerChain = func(_ EffectAPI, owner PlayerID, c Card, _ LinkInfo) ChainTrapResult {
		calls = append(calls, "chain:"+c.ID)
		g.ForceGameOverForTest(owner)
		return ChainTrapResult{}
	}
	mustApply(t, g, 0, "activate:field:0")
	mustApply(t, g, 1, "choose:trap:0")
	evs := mustApply(t, g, 0, "choose:skip")
	if !reflect.DeepEqual(calls, []string{"chain:t1"}) {
		t.Fatalf("calls %v: a lower link ran after game over", calls)
	}
	if len(eventsOf(evs, EvNegate)) != 0 || g.decision != nil {
		t.Fatalf("window or negate after game over: %v", typesOf(evs))
	}
	if len(g.pending) != 0 || len(g.triggers) != 0 || len(g.chain) != 0 {
		t.Fatalf("left over: pending %d triggers %d chain %d", len(g.pending), len(g.triggers), len(g.chain))
	}
	if len(g.LegalActions(0)) != 0 || len(g.LegalActions(1)) != 0 {
		t.Fatal("legal actions after game over")
	}
}

// Review Focus 4: an activation's offer opens only once the chain and the action's checkpoint are done.
func TestOfferOpensAfterChainResolves(t *testing.T) {
	var calls []string
	g := setup(t)
	f := chainFake(&calls, false)
	f.onActivate = func(api EffectAPI, _ PlayerID, c Card) {
		calls = append(calls, "activate:"+c.ID)
		api.Offer("", false)
	}
	f.options = []ChoiceOption{{ID: "yes", Label: "Có", LabelEN: "Có"}}
	g.effects = f
	g.setField(0, &Unit{Card: perTurnCard("owl"), Stance: StanceDefense, SummonedTurn: 1})
	setChainTrap(g, 1, 0, chainTrap("t1"))
	mustApply(t, g, 0, "activate:field:0")
	evs := mustApply(t, g, 1, "choose:trap:0")
	ei := slices.IndexFunc(evs, func(e Event) bool { return e.Type == EvEffect && e.Detail == TriggerPerTurn })
	di := slices.IndexFunc(evs, func(e Event) bool { return e.Type == EvDecision && e.Detail == "open" })
	if ei < 0 || di < ei {
		t.Fatalf("effect at %d, decision at %d: %v", ei, di, typesOf(evs))
	}
	if g.decision == nil || g.decision.Window != "" || g.decision.Card.ID != "owl" || g.decision.Decider != 0 {
		t.Fatalf("offer %+v", g.decision)
	}
}

// Review Focus 5: a Dưới mộ link keeps its graveyard card while traps above it reach the graveyard.
func TestGraveLinkSurvivesTrapToGraveyard(t *testing.T) {
	var calls []string
	g := threeLinkGame(t, &calls, false)
	g.setField(0)
	f := g.effects.(*hookFake)
	var summonErr error
	f.onActivate = func(api EffectAPI, _ PlayerID, c Card) {
		calls = append(calls, "activate:"+c.ID)
		summonErr = api.SummonSelf(0, StanceDefense)
	}
	g.discard[0] = []Card{graveCard("bone"), graveCard("elf")}
	mustApply(t, g, 0, "activate:grave:1")
	mustApply(t, g, 1, "choose:trap:0")
	mustApply(t, g, 0, "choose:trap:1")
	if summonErr != nil {
		t.Fatalf("summon_self: %v", summonErr)
	}
	if u := g.fields[0][0]; u == nil || u.Card.ID != "elf" {
		t.Fatalf("slot 0 %+v", u)
	}
	ids := make([]string, 0, len(g.discard[0]))
	for _, c := range g.discard[0] {
		ids = append(ids, c.ID)
	}
	if !reflect.DeepEqual(ids, []string{"bone", "t0"}) {
		t.Fatalf("graveyard %v", ids)
	}
}
