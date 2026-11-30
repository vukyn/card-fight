package engine

import (
	"slices"
	"testing"
)

// healTriggerFake handles "ht_unit" and records every OnHeal call. onHeal, when set, runs
// inside the hook with its api.
type healTriggerFake struct {
	calls  []string
	onHeal func(api EffectAPI, call int)
}

func (f *healTriggerFake) Handles(id string) bool { return id == "ht_unit" }
func (f *healTriggerFake) OnHeal(api EffectAPI, owner PlayerID, card Card, amount int) {
	f.calls = append(f.calls, card.Name)
	if f.onHeal != nil {
		f.onHeal(api, len(f.calls))
	}
}
func (f *healTriggerFake) OnDestroyed(EffectAPI, PlayerID, Card) {}
func (f *healTriggerFake) OnGraveyard(EffectAPI, PlayerID, Card) {}
func (f *healTriggerFake) OnKill(EffectAPI, PlayerID, Card)      {}
func (f *healTriggerFake) OnActivate(EffectAPI, PlayerID, Card, string) {
}
func (f *healTriggerFake) ChoiceOptions(EffectAPI, PlayerID, Card, string) []ChoiceOption {
	return nil
}
func (f *healTriggerFake) OnChoice(EffectAPI, PlayerID, Card, string, string) {}
func (f *healTriggerFake) OnTurnEnd(EffectAPI, PlayerID, Card)                {}
func (f *healTriggerFake) OnAttack(EffectAPI, PlayerID, Card) AttackMod       { return AttackMod{} }
func (f *healTriggerFake) OnCast(EffectAPI, PlayerID, Card)                   {}

// plainEffects implements Effects but not HealEffects.
type plainEffects struct{ healTriggerFake }

func (plainEffects) OnHeal() {} // wrong signature on purpose: not a HealEffects

func healOnUnit(name string, token bool) *Unit {
	return &Unit{Card: Card{ID: "ht_unit", Name: name, ATK: 1, DEF: 1, Token: token, Effects: []Effect{{Trigger: TriggerHeal, Text: "x"}}}, Stance: StanceDefense, SummonedTurn: 1}
}

func healTriggerGame(t *testing.T, f Effects, humanUnits ...*Unit) *Game {
	t.Helper()
	g := slimeDuel(t, f, []*Unit{healOnUnit("Foe", false)}, humanUnits)
	g.hp[human], g.hp[agent] = 10, 10
	return g
}

func TestHealTriggerFiresPerOwnUnit(t *testing.T) {
	f := &healTriggerFake{}
	g := healTriggerGame(t, f, healOnUnit("A", false), unit(1, 1, StanceDefense, 1), healOnUnit("B", false))
	if got := healAPI(g, human).Heal(3); got != 3 {
		t.Fatalf("Heal %d", got)
	}
	g.resolveQueued() // outside Apply, the raised triggers resolve at an explicit checkpoint
	if !slices.Equal(f.calls, []string{"A", "B"}) {
		t.Fatalf("calls %v, want slot order A, B (the opponent's unit never)", f.calls)
	}
}

func TestHealTriggerNotOnZero(t *testing.T) {
	f := &healTriggerFake{}
	g := healTriggerGame(t, f, healOnUnit("A", false))
	g.hp[human] = g.rules.StartHP
	healAPI(g, human).Heal(3)
	g.resolveQueued()
	if len(f.calls) != 0 || len(typesOf(g.log, EvEffect)) != 0 {
		t.Fatalf("fired at the cap: %v", f.calls)
	}
}

func TestHealTriggerNotForOpponentHeal(t *testing.T) {
	f := &healTriggerFake{}
	g := healTriggerGame(t, f, healOnUnit("A", false))
	healAPI(g, agent).Heal(3) // the agent's own Foe fires, the human's A does not
	g.resolveQueued()
	if !slices.Equal(f.calls, []string{"Foe"}) {
		t.Fatalf("calls %v", f.calls)
	}
}

func TestHealTriggerTokensNever(t *testing.T) {
	f := &healTriggerFake{}
	g := healTriggerGame(t, f, healOnUnit("T", true))
	healAPI(g, human).Heal(3)
	g.resolveQueued()
	if len(f.calls) != 0 {
		t.Fatalf("a token fired: %v", f.calls)
	}
}

func TestHealTriggerStopsAtGameOver(t *testing.T) {
	f := &healTriggerFake{onHeal: func(api EffectAPI, call int) { api.Damage(1) }}
	g := healTriggerGame(t, f, healOnUnit("A", false), healOnUnit("B", false))
	g.hp[agent] = 1
	healAPI(g, human).Heal(3)
	g.resolveQueued()
	if _, over := g.Winner(); !over {
		t.Fatal("game not over")
	}
	if !slices.Equal(f.calls, []string{"A"}) {
		t.Fatalf("calls %v, want only A", f.calls)
	}
}

func TestHealTriggerEventOrder(t *testing.T) {
	f := &healTriggerFake{}
	g := healTriggerGame(t, f, healOnUnit("A", false))
	healAPI(g, human).Heal(3)
	g.resolveQueued()
	got := typesOf(g.log, EvHeal, EvEffect)
	if !equalStrings(got, []string{"heal", "effect(heal)"}) {
		t.Fatalf("events %v", got)
	}
}

// Without HealEffects no hook runs and no effect event is logged.
func TestHealTriggerNeedsInterface(t *testing.T) {
	g := healTriggerGame(t, &plainEffects{}, healOnUnit("A", false))
	healAPI(g, human).Heal(3)
	g.resolveQueued()
	if got := typesOf(g.log, EvEffect); len(got) != 0 {
		t.Fatalf("effect event without the interface: %v", got)
	}
}

// Inside the hook only Damage acts; Heal (the loop guard) and Draw gain nothing.
func TestHealTriggerHookIsRestricted(t *testing.T) {
	var healed, drawn, dmg int
	f := &healTriggerFake{onHeal: func(api EffectAPI, call int) {
		healed = api.Heal(1)
		drawn = api.Draw(0, 1) + api.Draw(1, 1)
		dmg = api.Damage(2)
		api.Offer("", false)
		if api.AddATK(1) == nil || api.AddCounter("growth") == nil || api.SummonToken(0, 2, StanceAttack, Card{ID: "x_token", Name: "X"}) == nil {
			t.Error("an acting call did not refuse")
		}
		if api.PayHP(1) == nil || api.GrantExtraAttack() == nil || api.EndAttacks() == nil {
			t.Error("pay_hp, grant_extra_attack or end_attacks did not refuse")
		}
		if _, err := api.Sacrifice(0); err == nil {
			t.Error("sacrifice did not refuse")
		}
		if api.SummonCard(ZoneHand, "a", 2, StanceAttack) == nil {
			t.Error("summon_card did not refuse")
		}
	}}
	g := healTriggerGame(t, f, healOnUnit("A", false))
	hand := len(g.hands[human])
	healAPI(g, human).Heal(3)
	g.resolveQueued()
	if healed != 0 || drawn != 0 || dmg != 2 {
		t.Fatalf("healed %d drawn %d dmg %d", healed, drawn, dmg)
	}
	if len(g.hands[human]) != hand || len(g.offers) != 0 || g.hp[human] != 13 {
		t.Fatalf("hand %d offers %d hp %d", len(g.hands[human]), len(g.offers), g.hp[human])
	}
}
