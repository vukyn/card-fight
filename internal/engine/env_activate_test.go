package engine

import (
	"errors"
	"reflect"
	"testing"
)

// envCard is an environment spell with a per_turn effect and no ATK bonus.
func envCard(id string) Card {
	return Card{ID: id, Name: id, Type: CardTypeSpell, Spell: SpellEnvironment, Effects: []Effect{{Trigger: "per_turn"}}}
}

// envGateFake wraps hookFake with an activation gate answering open and recording the card it was asked about.
type envGateFake struct {
	*hookFake
	open  bool
	asked *[]string
}

func (f *envGateFake) CanActivate(api EffectAPI, _ PlayerID, c Card) bool {
	*f.asked = append(*f.asked, c.ID)
	return f.open
}

// envDuel: seat 0 in Main 1 owns environment "village"; activations are recorded.
func envDuel(t *testing.T, calls *[]string) *Game {
	t.Helper()
	g := activateDuel(t, activations(calls))
	c := envCard("village")
	g.envs[0] = &c
	return g
}

func TestEnvActivateListedOnce(t *testing.T) {
	var calls []string
	g := envDuel(t, &calls)
	a, ok := legalByID(g, 0, "activate:env")
	if !ok || a.Type != ActActivate || a.FieldIdx != -1 || a.GraveIdx != -1 || a.HandIdx != -1 {
		t.Fatalf("action %+v listed %v", a, ok)
	}
	mustApply(t, g, 0, "activate:env")
	if !reflect.DeepEqual(calls, []string{"0:village"}) || !g.envUsed[0] {
		t.Fatalf("calls %v used %v", calls, g.envUsed)
	}
	if got := activateIDs(g, 0); len(got) != 0 {
		t.Fatalf("listed again: %v", got)
	}
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "end_battle")
	if got := activateIDs(g, 0); len(got) != 0 {
		t.Fatalf("listed again in Main 2: %v", got)
	}
}

func TestEnvActivateResetsAtTurnStart(t *testing.T) {
	var calls []string
	g := envDuel(t, &calls)
	mustApply(t, g, 0, "activate:env")
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn")
	if g.current != 0 || g.phase != PhaseMain1 {
		t.Fatalf("current %d phase %s", g.current, g.phase)
	}
	if got := activateIDs(g, 0); !reflect.DeepEqual(got, []string{"activate:env"}) {
		t.Fatalf("next own turn: %v", got)
	}
}

func TestEnvActivateNotForOpponentOrOffTurn(t *testing.T) {
	var calls []string
	g := envDuel(t, &calls)
	c := envCard("other")
	g.envs[1] = &c
	if got := activateIDs(g, 1); len(got) != 0 {
		t.Fatalf("not the actor: %v", got)
	}
	// seat 0 only activates its own; the opponent's env never lists for seat 0.
	if got := activateIDs(g, 0); !reflect.DeepEqual(got, []string{"activate:env"}) {
		t.Fatalf("own: %v", got)
	}
	mustApply(t, g, 0, "to_battle")
	if got := activateIDs(g, 0); len(got) != 0 {
		t.Fatalf("battle phase: %v", got)
	}
	mustApply(t, g, 0, "end_battle")
	mustApply(t, g, 0, "end_turn")
	if got := activateIDs(g, 1); !reflect.DeepEqual(got, []string{"activate:env"}) {
		t.Fatalf("seat 1 own turn: %v", got)
	}
	if got := activateIDs(g, 0); len(got) != 0 {
		t.Fatalf("seat 0 off turn: %v", got)
	}
}

func TestEnvActivateNewEnvSameTurn(t *testing.T) {
	var calls []string
	g := envDuel(t, &calls)
	mustApply(t, g, 0, "activate:env")
	g.hands[0] = []Card{envCard("fresh")}
	mustApply(t, g, 0, "cast:0")
	if g.envs[0] == nil || g.envs[0].ID != "fresh" || g.envUsed[0] {
		t.Fatalf("env %+v used %v", g.envs[0], g.envUsed)
	}
	if got := activateIDs(g, 0); !reflect.DeepEqual(got, []string{"activate:env"}) {
		t.Fatalf("new env same turn: %v", got)
	}
	mustApply(t, g, 0, "activate:env")
	if !reflect.DeepEqual(calls, []string{"0:village", "0:fresh"}) {
		t.Fatalf("calls %v", calls)
	}
}

func TestEnvActivateGoneWhenDestroyed(t *testing.T) {
	var calls []string
	g := envDuel(t, &calls)
	mustApply(t, g, 0, "activate:env")
	g.destroySpellZone(0, -1)
	if g.envUsed[0] {
		t.Fatal("mark survived the env leaving")
	}
	if got := activateIDs(g, 0); len(got) != 0 {
		t.Fatalf("empty zone lists %v", got)
	}
	c := envCard("again")
	g.envs[0] = &c
	if got := activateIDs(g, 0); !reflect.DeepEqual(got, []string{"activate:env"}) {
		t.Fatalf("refilled zone: %v", got)
	}
}

func TestEnvActivateRules(t *testing.T) {
	var calls []string
	g := envDuel(t, &calls)
	g.envs[0].Effects = []Effect{{Trigger: "graveyard"}}
	if got := activateIDs(g, 0); len(got) != 0 {
		t.Fatalf("env without per_turn lists %v", got)
	}
	g.envs[0].Effects = []Effect{{Trigger: "per_turn"}}
	g.effects = nil
	if got := activateIDs(g, 0); len(got) != 0 {
		t.Fatalf("no effects: %v", got)
	}
}

func TestEnvActivateGate(t *testing.T) {
	var calls, asked []string
	g := envDuel(t, &calls)
	f := &envGateFake{hookFake: activations(&calls), asked: &asked}
	g.effects = f
	if got := activateIDs(g, 0); len(got) != 0 {
		t.Fatalf("closed gate lists %v", got)
	}
	f.open = true
	g.effects = f
	if got := activateIDs(g, 0); !reflect.DeepEqual(got, []string{"activate:env"}) {
		t.Fatalf("open gate: %v", got)
	}
	if len(asked) == 0 || asked[0] != "village" {
		t.Fatalf("gate asked %v", asked)
	}
}

func TestEnvActivateEvents(t *testing.T) {
	var calls []string
	var api EffectAPI
	g := envDuel(t, &calls)
	g.effects = &hookFake{onActivate: func(a EffectAPI, _ PlayerID, _ Card) { api = a }}
	evs := mustApply(t, g, 0, "activate:env")
	if len(evs) < 2 || evs[0].Type != EvActivate || evs[0].Zone != ZoneEnv || evs[0].Card.ID != "village" || evs[0].Slot != nil {
		t.Fatalf("events %v", typesOf(evs))
	}
	if evs[1].Type != EvEffect || evs[1].Detail != TriggerPerTurn || evs[1].Card.ID != "village" {
		t.Fatalf("effect event %+v", evs[1])
	}
	// A no-unit api must answer the unit-bound calls without panicking.
	if api == nil {
		t.Fatal("OnActivate not called")
	}
	if api.Counter("growth") != 0 || api.Attacked() {
		t.Fatal("no-unit api answered a unit read")
	}
	if err := api.AddATK(1); err == nil {
		t.Fatal("add_atk without a unit succeeded")
	}
	if err := api.EndAttacks(); err != nil || api.GrantExtraAttack() == nil {
		t.Fatal("end_attacks must be a no-op and grant_extra_attack refused without a unit")
	}
}

func TestEnvActivatedInView(t *testing.T) {
	var calls []string
	g := envDuel(t, &calls)
	if v := g.View(0); v.Me.EnvActivated || v.Opponent.EnvActivated {
		t.Fatal("mark before use")
	}
	mustApply(t, g, 0, "activate:env")
	if v := g.View(0); !v.Me.EnvActivated || v.Opponent.EnvActivated {
		t.Fatalf("owner view me %v opp %v", v.Me.EnvActivated, v.Opponent.EnvActivated)
	}
	if v := g.View(1); v.Me.EnvActivated || !v.Opponent.EnvActivated {
		t.Fatalf("opponent view me %v opp %v", v.Me.EnvActivated, v.Opponent.EnvActivated)
	}
}

// envChoiceFake: activate:env offers one public decision with the option "go", and onChoice
// runs choice on the answer.
func envChoiceFake(onActivate func(api EffectAPI), choice func(api EffectAPI)) *hookFake {
	return &hookFake{
		options: []ChoiceOption{{ID: "go", Label: "Go", LabelEN: "Go"}},
		onActivate: func(api EffectAPI, _ PlayerID, _ Card) {
			if onActivate != nil {
				onActivate(api)
			}
			api.Offer("", false)
		},
		onChoice: func(api EffectAPI, _ PlayerID, _ Card, _ string) { choice(api) },
	}
}

// TestEnvActivateUnitCallsFail: an environment's activation and the decision it offers have no
// source unit, so every unit-bound call is refused (or a documented no-op) and changes nothing.
func TestEnvActivateUnitCallsFail(t *testing.T) {
	var calls []string
	g := envDuel(t, &calls)
	u := perTurnUnit()
	u.Counters = map[string]int{"growth": 1}
	g.setField(0, u)
	var errs []string
	check := func(name string, err error) {
		if err == nil {
			errs = append(errs, name)
		}
	}
	unitCalls := func(api EffectAPI) {
		check("add_atk", api.AddATK(1))
		check("grant_extra_attack", api.GrantExtraAttack())
		check("sacrifice_self", api.SacrificeSelf())
		check("add_counter", api.AddCounter("growth"))
		check("summon_self", api.SummonSelf(1, StanceAttack))
		if err := api.EndAttacks(); err != nil && !errors.Is(err, ErrBadEndAttacks) {
			errs = append(errs, "end_attacks: "+err.Error())
		}
		if api.Counter("growth") != 0 || api.SelfSlot() != -1 || api.Attacked() {
			errs = append(errs, "a unit read answered for a missing unit")
		}
	}
	g.effects = envChoiceFake(unitCalls, unitCalls)
	start := len(g.log)
	mustApply(t, g, 0, "activate:env")
	if g.View(0).Decision == nil || g.View(0).Decision.Card.ID != "village" {
		t.Fatalf("decision %+v, want one from the environment", g.View(0).Decision)
	}
	mustApply(t, g, 0, "choose:go")
	if len(errs) != 0 {
		t.Fatalf("allowed without a unit: %v", errs)
	}
	if got := typesOf(g.log[start:], EvBuff, EvSacrifice, EvCounter, EvSummon, EvDestroy); got != nil {
		t.Fatalf("a refused call moved something: %v", got)
	}
	if g.fields[0][0] != u || u.ATKBonus != 0 || u.ExtraAttacks != 0 || u.Attacked || u.Counters["growth"] != 1 {
		t.Fatalf("unit changed: %+v", u)
	}
}

// TestEnvChoiceSacrificesOwnUnit: a per_turn decision from an environment may sacrifice any own
// unit (there is no source slot to exclude); empty and out-of-range slots stay refused.
func TestEnvChoiceSacrificesOwnUnit(t *testing.T) {
	var calls []string
	g := envDuel(t, &calls)
	g.setField(0, unit(1, 3, StanceAttack, 1))
	var errs []error
	var def int
	g.effects = envChoiceFake(nil, func(api EffectAPI) {
		_, err := api.Sacrifice(1)
		errs = append(errs, err)
		_, err = api.Sacrifice(-1)
		errs = append(errs, err)
		def, err = api.Sacrifice(0)
		errs = append(errs, err)
	})
	mustApply(t, g, 0, "activate:env")
	evs := mustApply(t, g, 0, "choose:go")
	if errs[0] == nil || errs[1] == nil || errs[2] != nil || def != 3 {
		t.Fatalf("errs %v def %d", errs, def)
	}
	if g.fields[0][0] != nil || len(g.discard[0]) != 1 || typesOf(evs, EvSacrifice) == nil {
		t.Fatalf("field %+v discard %v", g.fields[0], g.discard[0])
	}
}

// TestEnvChoiceDestroysSpell: destroy_spell is allowed in on_choice of an environment's per_turn
// decision.
func TestEnvChoiceDestroysSpell(t *testing.T) {
	var calls []string
	g := envDuel(t, &calls)
	g.setField(1, unit(2, 2, StanceAttack, 1))
	g.equipOn(1, 0, 0, swordCard())
	var err error
	g.effects = envChoiceFake(nil, func(api EffectAPI) { err = api.DestroySpell(1, "0") })
	mustApply(t, g, 0, "activate:env")
	mustApply(t, g, 0, "choose:go")
	if err != nil || g.spells[1][0] != nil || len(g.discard[1]) != 1 {
		t.Fatalf("err %v spells %v discard %v", err, g.spells[1], g.discard[1])
	}
}
