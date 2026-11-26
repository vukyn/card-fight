package engine

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func damageEvents(g *Game) []Event {
	var out []Event
	for _, e := range g.log {
		if e.Type == EvDamage {
			out = append(out, e)
		}
	}
	return out
}

func mageDuel(t *testing.T) *Game {
	t.Helper()
	u := unit(2, 2, StanceAttack, 1)
	u.Card.ID, u.Card.Name = "mage", "Mage"
	return slimeDuel(t, nil, []*Unit{u}, nil)
}

func TestEffectDamageHitsOpponent(t *testing.T) {
	g := mageDuel(t)
	g.hp[agent], g.hp[human] = 20, 20
	if got := activateAPI(g, agent, 0, TriggerPerTurn).Damage(2); got != 2 {
		t.Fatalf("Damage returned %d, want 2", got)
	}
	if g.hp[human] != 18 || g.hp[agent] != 20 {
		t.Fatalf("hp human %d agent %d", g.hp[human], g.hp[agent])
	}
	if ev := damageEvents(g); len(ev) != 1 || ev[0].Player != human || ev[0].Amount != 2 {
		t.Fatalf("events %+v", ev)
	}
}

func TestEffectDamageLethalEndsGame(t *testing.T) {
	g := mageDuel(t)
	g.hp[human] = 2
	if got := activateAPI(g, agent, 0, TriggerPerTurn).Damage(2); got != 2 {
		t.Fatalf("Damage returned %d, want 2", got)
	}
	if w, over := g.Winner(); !over || w != agent || g.hp[human] != 0 {
		t.Fatalf("winner %d over %v hp %d", w, over, g.hp[human])
	}
	// Overkill reports the HP actually removed.
	g = mageDuel(t)
	g.hp[human] = 1
	if got := activateAPI(g, agent, 0, TriggerPerTurn).Damage(2); got != 1 {
		t.Fatalf("overkill returned %d, want 1", got)
	}
}

func TestEffectDamageEventCarriesCard(t *testing.T) {
	g := mageDuel(t)
	activateAPI(g, agent, 0, TriggerPerTurn).Damage(2)
	ev := damageEvents(g)
	if len(ev) != 1 || ev[0].Card == nil || ev[0].Card.ID != "mage" {
		t.Fatalf("effect damage event %+v", ev)
	}
	// Battle damage stays without a card.
	g = slimeDuel(t, nil, []*Unit{unit(3, 3, StanceAttack, 1)}, nil)
	g.hp[human] = 20
	mustApply(t, g, agent, "attack:0:direct")
	if ev := damageEvents(g); len(ev) != 1 || ev[0].Card != nil {
		t.Fatalf("battle damage event %+v", ev)
	}
	for _, viewer := range []PlayerID{human, agent} {
		found := false
		for _, e := range ViewEvents(g.log, viewer) {
			found = found || e.Type == EvDamage
		}
		if !found {
			t.Fatalf("seat %d does not see the damage event", viewer)
		}
	}
}

func TestEffectDamageAfterGameOverZero(t *testing.T) {
	g := mageDuel(t)
	g.hp[human] = 1
	api := activateAPI(g, agent, 0, TriggerPerTurn)
	api.Damage(5)
	g.hp[human] = 10
	n := len(damageEvents(g))
	if got := api.Damage(2); got != 0 || g.hp[human] != 10 || len(damageEvents(g)) != n {
		t.Fatalf("damage after game over: got %d hp %d", got, g.hp[human])
	}
	if err := api.EndAttacks(); err != nil {
		t.Fatalf("EndAttacks after game over: %v", err)
	}
}

func TestEffectDamageAllowedHooks(t *testing.T) {
	for hook, want := range map[hookKind]bool{
		hookDestroyed: true, hookGraveyard: true, hookKill: true, hookTurnEnd: true, hookActivate: true, hookChoice: true,
		hookOptions: false, hookField: false, hookGate: false, hookAttack: false,
	} {
		g := mageDuel(t)
		g.hp[human] = 20
		api := effectAPI{g: g, hook: hook, owner: agent, card: g.fields[agent][0].Card, slot: 0, unit: g.fields[agent][0], trigger: TriggerPerTurn}
		got := api.Damage(2)
		if want && (got != 2 || g.hp[human] != 18) || !want && (got != 0 || g.hp[human] != 20) {
			t.Errorf("hook %v: got %d hp %d, allowed %v", hook, got, g.hp[human], want)
		}
	}
}

func TestEndAttacksBlocksAttackAndExtra(t *testing.T) {
	g := mageDuel(t)
	g.fields[agent][0].ExtraAttacks = 1
	if !hasPrefixID(g, agent, "attack:0:") {
		t.Fatalf("setup: no attack legal: %v", legalIDs(g, agent))
	}
	if err := activateAPI(g, agent, 0, TriggerPerTurn).EndAttacks(); err != nil {
		t.Fatal(err)
	}
	if u := g.fields[agent][0]; !u.Attacked || u.ExtraAttacks != 0 {
		t.Fatalf("unit %+v", u)
	}
	if hasPrefixID(g, agent, "attack:0:") {
		t.Fatalf("attack still legal: %v", legalIDs(g, agent))
	}
}

func TestEndAttacksOnlyPerTurnActivate(t *testing.T) {
	for name, api := range map[string]func(g *Game) effectAPI{
		"from_graveyard": func(g *Game) effectAPI { return activateAPI(g, agent, 0, TriggerFromGraveyard) },
		"turn_end": func(g *Game) effectAPI {
			a := activateAPI(g, agent, 0, TriggerPerTurn)
			a.hook = hookTurnEnd
			return a
		},
		"choice": func(g *Game) effectAPI {
			a := activateAPI(g, agent, 0, TriggerPerTurn)
			a.hook = hookChoice
			return a
		},
		"gate": func(g *Game) effectAPI {
			a := activateAPI(g, agent, 0, TriggerPerTurn)
			a.hook = hookGate
			return a
		},
	} {
		g := mageDuel(t)
		err := api(g).EndAttacks()
		if !errors.Is(err, ErrBadEndAttacks) || g.fields[agent][0].Attacked {
			t.Errorf("%s: err %v attacked %v", name, err, g.fields[agent][0].Attacked)
		}
	}
}

func TestAttackedReadableInGate(t *testing.T) {
	g := mageDuel(t)
	gate := activateAPI(g, agent, 0, TriggerPerTurn)
	gate.hook = hookGate
	if gate.Attacked() {
		t.Fatal("fresh unit reads attacked in the gate")
	}
	mustApply(t, g, agent, "attack:0:direct")
	if !gate.Attacked() {
		t.Fatal("the gate cannot see that the unit attacked")
	}
	if !strings.Contains(strings.Join(legalIDs(g, agent), ","), "end_turn") || slices.Contains(legalIDs(g, agent), "attack:0:direct") {
		t.Fatalf("legal %v", legalIDs(g, agent))
	}
}
