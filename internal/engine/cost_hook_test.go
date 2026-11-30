package engine

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

// costFake is a hookFake with a cost hook (RUL-018); onCast records every cast that resolved.
type costFake struct {
	*hookFake
	cost   func(api EffectAPI, c Card, trigger string) bool
	onCast func(api EffectAPI, c Card)
	costs  []string // "<trigger>:<card id>" per Cost call
}

func (f *costFake) Cost(api EffectAPI, _ PlayerID, c Card, trigger string) bool {
	f.costs = append(f.costs, trigger+":"+c.ID)
	return f.cost == nil || f.cost(api, c, trigger)
}

func (f *costFake) OnCast(api EffectAPI, _ PlayerID, c Card) {
	if f.onCast != nil {
		f.onCast(api, c)
	}
}

// eventKinds lists "<type>:<detail>" of each event, cost events carrying their detail.
func eventKinds(evs []Event) []string {
	var out []string
	for _, e := range evs {
		switch e.Type {
		case EvActivate, EvCast, EvCost, EvEffect:
			out = append(out, string(e.Type)+":"+e.Detail)
		}
	}
	return out
}

func TestCostRunsBeforeLink(t *testing.T) {
	t.Run("activate", func(t *testing.T) {
		g := setup(t)
		hooked := false
		f := &costFake{hookFake: &hookFake{}}
		f.cost = func(api EffectAPI, _ Card, _ string) bool {
			if err := api.PayHP(2); err != nil {
				t.Fatal(err)
			}
			return true
		}
		f.hookFake.onActivate = func(EffectAPI, PlayerID, Card) { hooked = true }
		g.effects = f
		g.setField(0, &Unit{Card: perTurnCard("owl"), Stance: StanceDefense, SummonedTurn: 1})
		evs := mustApply(t, g, 0, "activate:field:0")
		want := []string{"activate:", "cost:hp", "effect:per_turn"}
		if got := eventKinds(evs); !reflect.DeepEqual(got, want) {
			t.Fatalf("events %v, want %v", got, want)
		}
		if !hooked || g.hp[0] != g.rules.StartHP-2 || !reflect.DeepEqual(f.costs, []string{"per_turn:owl"}) {
			t.Fatalf("hooked %v hp %d costs %v", hooked, g.hp[0], f.costs)
		}
	})
	t.Run("cast", func(t *testing.T) {
		g := setup(t)
		cast := 0
		f := &costFake{hookFake: &hookFake{}}
		f.cost = func(api EffectAPI, _ Card, _ string) bool { return api.PayHP(3) == nil }
		f.onCast = func(EffectAPI, Card) { cast++ }
		g.effects = f
		g.hands[0] = []Card{instant("bolt", "Bolt")}
		evs := mustApply(t, g, 0, "cast:0")
		want := []string{"cast:instant", "cost:hp", "effect:cast"}
		if got := eventKinds(evs); !reflect.DeepEqual(got, want) {
			t.Fatalf("events %v, want %v", got, want)
		}
		if cast != 1 || g.hp[0] != g.rules.StartHP-3 || !reflect.DeepEqual(f.costs, []string{"cast:bolt"}) {
			t.Fatalf("cast %d hp %d costs %v", cast, g.hp[0], f.costs)
		}
	})
}

func TestCostFalseStopsLink(t *testing.T) {
	t.Run("activate", func(t *testing.T) {
		g := setup(t)
		hooked := false
		f := &costFake{hookFake: &hookFake{}, cost: func(EffectAPI, Card, string) bool { return false }}
		f.hookFake.onActivate = func(EffectAPI, PlayerID, Card) { hooked = true }
		g.effects = f
		u := &Unit{Card: perTurnCard("owl"), Stance: StanceDefense, SummonedTurn: 1}
		g.setField(0, u)
		evs := mustApply(t, g, 0, "activate:field:0")
		if hooked || len(eventsOf(evs, EvEffect)) != 0 || len(g.chain) != 0 {
			t.Fatalf("link built: hooked %v events %v", hooked, eventKinds(evs))
		}
		if !u.Activated || hasAction(g, 0, "activate:field:0") {
			t.Fatalf("the once-per-turn mark must stay used: activated %v", u.Activated)
		}
	})
	t.Run("instant goes to the graveyard", func(t *testing.T) {
		g := setup(t)
		cast := 0
		f := &costFake{hookFake: &hookFake{}, cost: func(EffectAPI, Card, string) bool { return false }}
		f.onCast = func(EffectAPI, Card) { cast++ }
		g.effects = f
		g.hands[0] = []Card{instant("bolt", "Bolt")}
		evs := mustApply(t, g, 0, "cast:0")
		if cast != 0 || len(eventsOf(evs, EvEffect)) != 0 {
			t.Fatalf("link built: cast %d events %v", cast, eventKinds(evs))
		}
		if len(g.hands[0]) != 0 || !slices.ContainsFunc(g.discard[0], func(c Card) bool { return c.ID == "bolt" }) {
			t.Fatalf("hand %v discard %v", g.hands[0], g.discard[0])
		}
	})
	t.Run("graveyard", func(t *testing.T) {
		g := setup(t)
		f := &costFake{hookFake: &hookFake{}, cost: func(EffectAPI, Card, string) bool { return false }}
		g.effects = f
		g.discard[0] = []Card{graveCard("dark")}
		evs := mustApply(t, g, 0, "activate:grave:0")
		if len(eventsOf(evs, EvEffect)) != 0 || !g.graveUsed[0][0] {
			t.Fatalf("events %v graveUsed %v", eventKinds(evs), g.graveUsed[0])
		}
	})
}

func TestCostHookPowers(t *testing.T) {
	g := setup(t)
	u := &Unit{Card: perTurnCard("owl"), Stance: StanceDefense, SummonedTurn: 1}
	g.setField(0, u)
	api := func(trigger string) effectAPI {
		return effectAPI{g: g, hook: hookCost, owner: 0, card: u.Card, slot: 0, unit: u, trigger: trigger}
	}
	if err := api(TriggerPerTurn).PayHP(2); err != nil || g.hp[0] != g.rules.StartHP-2 {
		t.Fatalf("pay_hp: %v hp %d", err, g.hp[0])
	}
	if got := api(TriggerPerTurn).FreeSlots(0); len(got) != g.rules.MaxField-1 {
		t.Fatalf("free slots %v", got)
	}
	if err := api(TriggerPerTurn).EndAttacks(); err != nil || !u.Attacked {
		t.Fatalf("end_attacks: %v attacked %v", err, u.Attacked)
	}
	if err := api(TriggerCast).EndAttacks(); !errors.Is(err, ErrBadEndAttacks) {
		t.Fatalf("end_attacks in a cast cost: %v", err)
	}
	if err := api(TriggerCast).SkipBattle(); err != nil || !g.noBattle {
		t.Fatalf("skip_battle: %v noBattle %v", err, g.noBattle)
	}
	g.noBattle = false
	if err := api(TriggerPerTurn).SkipBattle(); !errors.Is(err, ErrBadSkipBattle) || g.noBattle {
		t.Fatalf("skip_battle in an activation cost: %v", err)
	}
	if err := api(TriggerPerTurn).SacrificeSelf(); err != nil || g.fields[0][0] != nil {
		t.Fatalf("sacrifice_self: %v field %v", err, g.fields[0][0])
	}
	if !slices.ContainsFunc(g.discard[0], func(c Card) bool { return c.ID == "owl" }) {
		t.Fatalf("sacrificed card not in the graveyard: %v", g.discard[0])
	}

	// Nothing else acts.
	hp, hand := g.hp[1], len(g.hands[0])
	a := api(TriggerPerTurn)
	if n := a.Draw(0, 1); n != 0 || len(g.hands[0]) != hand {
		t.Fatalf("draw %d", n)
	}
	if n := a.Damage(2); n != 0 || g.hp[1] != hp {
		t.Fatalf("damage %d", n)
	}
	before := g.hp[0]
	if n := a.Heal(2); n != 0 || g.hp[0] != before {
		t.Fatalf("heal %d", n)
	}
	a.Offer("x", false)
	if len(g.offers) != 0 {
		t.Fatalf("offer queued: %v", g.offers)
	}
	tok := Card{ID: "rubble_token", Name: "Rubble", Token: true}
	if err := a.SummonToken(0, 1, StanceDefense, tok); !errors.Is(err, ErrBadToken) || g.fields[0][1] != nil {
		t.Fatalf("summon_token: %v", err)
	}
}

func TestNegatedLinkKeepsPaidCost(t *testing.T) {
	var calls []string
	g := setup(t)
	f := &costFake{hookFake: chainFake(&calls, true)}
	f.cost = func(api EffectAPI, _ Card, _ string) bool { return api.PayHP(2) == nil }
	g.effects = f
	g.setField(0, &Unit{Card: perTurnCard("owl"), Stance: StanceDefense, SummonedTurn: 1})
	setChainTrap(g, 1, 0, chainTrap("t1"))
	mustApply(t, g, 0, "activate:field:0")
	if g.decision == nil {
		t.Fatal("no chain window")
	}
	evs := mustApply(t, g, 1, "choose:trap:0")
	if len(eventsOf(evs, EvNegate)) != 1 || slices.Contains(calls, "activate:owl") {
		t.Fatalf("not negated: calls %v", calls)
	}
	if g.hp[0] != g.rules.StartHP-2 {
		t.Fatalf("hp %d: the paid cost must stay paid", g.hp[0])
	}
}
