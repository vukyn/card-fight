package engine

import (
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
