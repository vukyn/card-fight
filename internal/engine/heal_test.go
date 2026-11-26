package engine

import "testing"

func healAPI(g *Game, p PlayerID) effectAPI {
	return effectAPI{g: g, hook: hookDestroyed, owner: p, slot: -1, trigger: "destroyed"}
}

func healEvents(g *Game) []Event {
	var out []Event
	for _, e := range g.log {
		if e.Type == EvHeal {
			out = append(out, e)
		}
	}
	return out
}

func TestHealCapsAtStartHP(t *testing.T) {
	g := slimeDuel(t, nil, nil, nil)
	g.hp[agent] = 25
	if got := healAPI(g, agent).Heal(10); got != 5 {
		t.Fatalf("Heal returned %d, want 5", got)
	}
	if g.hp[agent] != g.rules.StartHP {
		t.Fatalf("hp %d, want %d", g.hp[agent], g.rules.StartHP)
	}
	ev := healEvents(g)
	if len(ev) != 1 || ev[0].Amount != 5 || ev[0].Player != agent {
		t.Fatalf("events %+v", ev)
	}
	g.hp[agent] = 29
	if got := healAPI(g, agent).Heal(5); got != 1 || g.hp[agent] != 30 {
		t.Fatalf("29+5: got %d hp %d", got, g.hp[agent])
	}
}

func TestHealAtCapNoEvent(t *testing.T) {
	g := slimeDuel(t, nil, nil, nil)
	g.hp[agent] = g.rules.StartHP
	if got := healAPI(g, agent).Heal(3); got != 0 {
		t.Fatalf("Heal at cap returned %d", got)
	}
	if len(healEvents(g)) != 0 {
		t.Fatalf("heal event at the cap: %+v", healEvents(g))
	}
}

func TestHealOwnerOnly(t *testing.T) {
	g := slimeDuel(t, nil, nil, nil)
	g.hp[agent], g.hp[human] = 10, 10
	healAPI(g, agent).Heal(4)
	if g.hp[agent] != 14 || g.hp[human] != 10 {
		t.Fatalf("hp agent %d human %d", g.hp[agent], g.hp[human])
	}
}

func TestHealUsesRuleset(t *testing.T) {
	g := slimeDuel(t, nil, nil, nil)
	g.rules.StartHP = 20
	g.hp[agent] = 18
	api := healAPI(g, agent)
	if got := api.Heal(9); got != 2 || g.hp[agent] != 20 {
		t.Fatalf("got %d hp %d, want 2 and 20", got, g.hp[agent])
	}
	if api.MaxHP() != 20 {
		t.Fatalf("MaxHP %d", api.MaxHP())
	}
}

// healFake heals its owner on a destroyed "heal_unit" (Bị phá) and on a kill, and records
// what each Heal returned and how often OnKill ran.
type healFake struct {
	amount  int
	healed  []int
	killRan int
}

func (f *healFake) Handles(id string) bool { return id == "heal_unit" }
func (f *healFake) OnDestroyed(api EffectAPI, _ PlayerID, _ Card) {
	f.healed = append(f.healed, api.Heal(f.amount))
}
func (f *healFake) OnKill(api EffectAPI, _ PlayerID, _ Card) {
	f.killRan++
	f.healed = append(f.healed, api.Heal(f.amount))
}
func (f *healFake) OnAttack(EffectAPI, PlayerID, Card) AttackMod { return AttackMod{} }
func (f *healFake) OnCast(EffectAPI, PlayerID, Card)             {}
func (f *healFake) OnTurnEnd(EffectAPI, PlayerID, Card)          {}
func (f *healFake) OnActivate(EffectAPI, PlayerID, Card, string) {}
func (f *healFake) OnGraveyard(api EffectAPI, _ PlayerID, _ Card) {
	f.healed = append(f.healed, api.Heal(f.amount))
}
func (f *healFake) ChoiceOptions(EffectAPI, PlayerID, Card, string) []ChoiceOption {
	return nil
}
func (f *healFake) OnChoice(EffectAPI, PlayerID, Card, string, string) {}

func healUnit(atk, def int, st Stance, trigger string) *Unit {
	return &Unit{Card: Card{ID: "heal_unit", Name: "Healer", ATK: atk, DEF: def, Effects: []Effect{{Trigger: trigger, Text: "x"}}}, Stance: st, SummonedTurn: 1}
}

// healBattle: the agent's 7/0 attacker hits the human's 2/2 healer in attack stance (5 damage
// to the human). The human has hp, the healer's Bị phá heals heal.
func healBattle(t *testing.T, hp, heal int) (*Game, *healFake, []Event) {
	t.Helper()
	f := &healFake{amount: heal}
	g := slimeDuel(t, f, []*Unit{unit(7, 0, StanceAttack, 1)}, []*Unit{healUnit(2, 2, StanceAttack, "destroyed")})
	g.hp[human] = hp
	return g, f, mustApply(t, g, agent, "attack:0:0")
}

func indexOfType(evts []Event, ty EventType) int {
	for i, e := range evts {
		if e.Type == ty {
			return i
		}
	}
	return -1
}

// TestBattleDamageBeforeBiPhaHealLethal: the battle damage is applied first and ends the game;
// the destroyed card still reaches the graveyard, but its Bị phá never runs, so no heal.
func TestBattleDamageBeforeBiPhaHealLethal(t *testing.T) {
	g, f, evts := healBattle(t, 3, 10) // 5 damage on 3 HP: lethal before the heal could run
	if w, over := g.Winner(); !over || w != agent {
		t.Fatalf("winner %d over %v, want the agent", w, over)
	}
	if g.hp[human] != 0 {
		t.Fatalf("loser hp %d", g.hp[human])
	}
	if len(f.healed) != 0 || indexOfType(evts, EvHeal) >= 0 || indexOfType(evts, EvEffect) >= 0 {
		t.Fatalf("an effect ran after a lethal hit: healed %v (%v)", f.healed, typesOf(evts))
	}
	if d, x := indexOfType(evts, EvDamage), indexOfType(evts, EvDestroy); d < 0 || x < 0 || d > x {
		t.Fatalf("damage at %d, destroy at %d (%v)", d, x, typesOf(evts))
	}
	if n := len(g.discard[human]); n != 1 || g.discard[human][0].ID != "heal_unit" {
		t.Fatalf("destroyed card not in the graveyard: %+v", g.discard[human])
	}
}

// TestBattleDamageBeforeBiPhaHealSurvives: a surviving owner takes the damage, then the heal.
func TestBattleDamageBeforeBiPhaHealSurvives(t *testing.T) {
	g, f, evts := healBattle(t, 20, 10) // 20-5 = 15, then +10
	if _, over := g.Winner(); over {
		t.Fatal("game over")
	}
	if g.hp[human] != 25 {
		t.Fatalf("hp %d, want 25", g.hp[human])
	}
	if len(f.healed) != 1 || f.healed[0] != 10 {
		t.Fatalf("healed %v", f.healed)
	}
	want := []string{"damage", "destroy", "effect(destroyed)", "heal"}
	if got := typesOf(evts, EvDamage, EvDestroy, EvEffect, EvHeal); !equalStrings(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
	// The cap still binds: 28-5 = 23, then a heal of 10 gains only 7.
	g2, _, _ := healBattle(t, 28, 10)
	if g2.hp[human] != g2.rules.StartHP {
		t.Fatalf("capped hp %d, want %d", g2.hp[human], g2.rules.StartHP)
	}
}

// attackerDies: the agent's 2/2 healer attacks the human's 7/0 monster in attack stance, so the
// attacker is destroyed in battle and its owner takes 5 damage. The healer's effect (trigger)
// heals its owner, the agent, who starts at hp.
func attackerDies(t *testing.T, trigger string, hp, heal int) (*Game, *healFake, []Event) {
	t.Helper()
	f := &healFake{amount: heal}
	g := slimeDuel(t, f, []*Unit{healUnit(2, 2, StanceAttack, trigger)}, []*Unit{unit(7, 0, StanceAttack, 1)})
	g.hp[agent] = hp
	return g, f, mustApply(t, g, agent, "attack:0:0")
}

// TestBattleDamageBeforeAttackerBiPhaHeal: the attacker's own Bị phá runs after its owner's
// battle damage (battle.go, diff < 0), so the heal can no longer absorb a lethal hit.
func TestBattleDamageBeforeAttackerBiPhaHeal(t *testing.T) {
	g, f, evts := attackerDies(t, "destroyed", 20, 10) // 20-5 = 15, then +10
	if _, over := g.Winner(); over {
		t.Fatal("game over")
	}
	if g.hp[agent] != 25 {
		t.Fatalf("hp %d, want 25", g.hp[agent])
	}
	if len(f.healed) != 1 || f.healed[0] != 10 {
		t.Fatalf("healed %v", f.healed)
	}
	want := []string{"damage", "destroy", "effect(destroyed)", "heal"}
	if got := typesOf(evts, EvDamage, EvDestroy, EvEffect, EvHeal); !equalStrings(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
}

// TestBattleDamageBeforeAttackerXuongMoHeal: the same holds for Xuống mộ.
func TestBattleDamageBeforeAttackerXuongMoHeal(t *testing.T) {
	g, f, evts := attackerDies(t, "graveyard", 20, 10)
	if _, over := g.Winner(); over {
		t.Fatal("game over")
	}
	if g.hp[agent] != 25 {
		t.Fatalf("hp %d, want 25", g.hp[agent])
	}
	if len(f.healed) != 1 || f.healed[0] != 10 {
		t.Fatalf("healed %v", f.healed)
	}
	d, h := indexOfType(evts, EvDamage), indexOfType(evts, EvHeal)
	if d < 0 || h < 0 || d > h {
		t.Fatalf("damage at %d, heal at %d (%v)", d, h, typesOf(evts))
	}
}

// TestBattleDamageBeforeAttackerHealLethal: a lethal hit on the destroyed attacker's owner ends
// the game first; the Bị phá / Xuống mộ heal never runs and the card is in the graveyard.
func TestBattleDamageBeforeAttackerHealLethal(t *testing.T) {
	for _, trigger := range []string{"destroyed", "graveyard"} {
		g, f, evts := attackerDies(t, trigger, 3, 10)
		if w, over := g.Winner(); !over || w != human {
			t.Fatalf("%s: winner %d over %v", trigger, w, over)
		}
		if len(f.healed) != 0 || indexOfType(evts, EvHeal) >= 0 {
			t.Fatalf("%s: heal ran after a lethal hit: %v", trigger, f.healed)
		}
		if len(g.discard[agent]) != 1 {
			t.Fatalf("%s: attacker not in the graveyard: %+v", trigger, g.discard[agent])
		}
	}
}

// TestHealAfterGameOverReturnsZero: the engine never runs a hook once a lethal battle ended
// the game (on_kill is skipped), and a heal through an api held across game over gains nothing.
func TestHealAfterGameOverReturnsZero(t *testing.T) {
	f := &healFake{amount: 5}
	g := slimeDuel(t, f, []*Unit{healUnit(7, 0, StanceAttack, "kill")}, []*Unit{unit(2, 2, StanceAttack, 1)})
	g.hp[human] = 3
	evts := mustApply(t, g, agent, "attack:0:0")
	if w, over := g.Winner(); !over || w != agent {
		t.Fatalf("winner %d over %v", w, over)
	}
	if f.killRan != 0 || len(f.healed) != 0 || indexOfType(evts, EvHeal) >= 0 {
		t.Fatalf("a hook ran after game over: kill %d healed %v", f.killRan, f.healed)
	}
	api := effectAPI{g: g, hook: hookKill, owner: agent, slot: 0, unit: g.fields[agent][0], trigger: "kill"}
	g.hp[agent] = 10
	if got := api.Heal(5); got != 0 || g.hp[agent] != 10 || len(healEvents(g)) != 0 {
		t.Fatalf("heal after game over: got %d hp %d", got, g.hp[agent])
	}
}

func TestHealEventInBothViews(t *testing.T) {
	_, _, evts := healBattle(t, 20, 10)
	for _, viewer := range []PlayerID{human, agent} {
		var got *Event
		for _, e := range ViewEvents(evts, viewer) {
			if e.Type == EvHeal {
				got = &e
			}
		}
		if got == nil || got.Player != human || got.Amount != 10 || got.Card == nil || got.Card.ID != "heal_unit" {
			t.Fatalf("viewer %d sees heal event %+v", viewer, got)
		}
	}
}

func TestHealReadOnlyHooksGainNothing(t *testing.T) {
	g := slimeDuel(t, nil, nil, nil)
	g.hp[agent] = 10
	for _, h := range []hookKind{hookField, hookAttack, hookGate, hookOptions} {
		api := effectAPI{g: g, hook: h, owner: agent, slot: -1}
		if got := api.Heal(3); got != 0 || g.hp[agent] != 10 {
			t.Fatalf("hook %d healed %d", h, got)
		}
	}
}
