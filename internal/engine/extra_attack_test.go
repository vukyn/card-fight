package engine

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// activateAPI is the api of a per_turn activation run by p's unit in slot.
func activateAPI(g *Game, p PlayerID, slot int, trigger string) effectAPI {
	u := g.fields[p][slot]
	if u == nil {
		return effectAPI{g: g, hook: hookActivate, owner: p, slot: -1, trigger: trigger}
	}
	return effectAPI{g: g, hook: hookActivate, owner: p, card: u.Card, slot: slot, unit: u, trigger: trigger}
}

func viewJSON(t *testing.T, u *Unit) string {
	t.Helper()
	b, err := json.Marshal(u)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestExtraAttackConsumed: a granted extra attack lets the unit attack twice; the second
// attack uses it up and a third is not legal. The view shows extra_attacks only while > 0.
func TestExtraAttackConsumed(t *testing.T) {
	g := slimeDuel(t, nil, []*Unit{unit(5, 5, StanceAttack, 1)}, nil)
	if s := viewJSON(t, g.View(agent).Me.Field[0]); strings.Contains(s, "extra_attacks") {
		t.Fatalf("view %s carries extra_attacks before a grant", s)
	}
	if err := activateAPI(g, agent, 0, TriggerPerTurn).GrantExtraAttack(); err != nil {
		t.Fatal(err)
	}
	if u := g.View(agent).Me.Field[0]; u.ExtraAttacks != 1 || !strings.Contains(viewJSON(t, u), `"extra_attacks":1`) {
		t.Fatalf("view after grant %s", viewJSON(t, u))
	}
	hp := g.hp[human]
	mustApply(t, g, agent, "attack:0:direct")
	if u := g.View(agent).Me.Field[0]; u.ExtraAttacks != 1 {
		t.Fatalf("first attack used the extra one: %+v", u)
	}
	mustApply(t, g, agent, "attack:0:direct")
	if g.hp[human] != hp-10 {
		t.Fatalf("hp %d -> %d, want two hits of 5", hp, g.hp[human])
	}
	if s := viewJSON(t, g.View(agent).Me.Field[0]); strings.Contains(s, "extra_attacks") {
		t.Fatalf("view %s still carries extra_attacks", s)
	}
	if hasPrefixID(g, agent, "attack:0:") {
		t.Fatalf("third attack legal: %v", legalIDs(g, agent))
	}
}

// TestExtraAttackResetsAtTurnStart: an unused extra attack is gone at its owner's next turn
// start, with Attacked; the other player's units keep theirs.
func TestExtraAttackResetsAtTurnStart(t *testing.T) {
	g := slimeDuel(t, nil, []*Unit{unit(5, 5, StanceAttack, 1)}, []*Unit{unit(1, 1, StanceDefense, 1)})
	g.fields[agent][0].ExtraAttacks, g.fields[agent][0].Attacked = 1, true
	g.fields[human][0].ExtraAttacks = 1
	g.drawPhase()
	if u := g.fields[agent][0]; u.ExtraAttacks != 0 || u.Attacked {
		t.Fatalf("agent unit after its turn start %+v", u)
	}
	if g.fields[human][0].ExtraAttacks != 1 {
		t.Fatal("the opponent's unit lost its extra attack")
	}
}

// TestExtraAttackNoStanceChange: a unit that attacked still cannot change stance, extra
// attack or not.
func TestExtraAttackNoStanceChange(t *testing.T) {
	g := slimeDuel(t, nil, []*Unit{unit(5, 5, StanceAttack, 1)}, nil)
	if err := activateAPI(g, agent, 0, TriggerPerTurn).GrantExtraAttack(); err != nil {
		t.Fatal(err)
	}
	mustApply(t, g, agent, "attack:0:direct")
	mustApply(t, g, agent, "end_battle")
	if hasPrefixID(g, agent, "stance:0") {
		t.Fatalf("stance change legal after an attack: %v", legalIDs(g, agent))
	}
}

func TestPayHPRefusedAtOrBelow(t *testing.T) {
	g := slimeDuel(t, nil, []*Unit{unit(5, 5, StanceAttack, 1)}, nil)
	api := activateAPI(g, agent, 0, TriggerPerTurn)
	g.hp[agent] = 2
	before := len(g.log)
	if err := api.PayHP(2); !errors.Is(err, ErrBadPayment) {
		t.Fatalf("pay 2 at HP 2: err %v", err)
	}
	if g.hp[agent] != 2 || len(g.log) != before {
		t.Fatalf("refused payment changed hp %d or logged %d events", g.hp[agent], len(g.log)-before)
	}
	g.hp[agent] = 3
	if err := api.PayHP(2); err != nil {
		t.Fatal(err)
	}
	if g.hp[agent] != 1 || g.over {
		t.Fatalf("hp %d over %v, want 1 and the game on", g.hp[agent], g.over)
	}
	if e := g.log[len(g.log)-1]; len(g.log) != before+1 || e.Type != EvCost || e.Amount != 2 || e.Player != agent || e.Detail != "hp" {
		t.Fatalf("event %+v, want cost 2 hp for the agent", e)
	}
	for name, c := range map[string]struct {
		api effectAPI
		n   int
	}{
		"n 0":       {api, 0},
		"n 100":     {api, 100},
		"kill hook": {effectAPI{g: g, hook: hookKill, owner: agent, slot: 0, unit: g.fields[agent][0], trigger: "kill"}, 1},
		"choice":    {effectAPI{g: g, hook: hookChoice, owner: agent, slot: -1}, 1},
		"gate":      {effectAPI{g: g, hook: hookGate, owner: agent, slot: 0, unit: g.fields[agent][0], trigger: TriggerPerTurn}, 1},
	} {
		g.hp[agent] = 30
		if err := c.api.PayHP(c.n); !errors.Is(err, ErrBadPayment) || g.hp[agent] != 30 {
			t.Errorf("%s: err %v, hp %d", name, err, g.hp[agent])
		}
	}
}

func TestGrantExtraAttackOnlyPerTurn(t *testing.T) {
	g := slimeDuel(t, nil, []*Unit{unit(5, 5, StanceAttack, 1)}, nil)
	u := g.fields[agent][0]
	for name, api := range map[string]effectAPI{
		"from_graveyard": {g: g, hook: hookActivate, owner: agent, slot: -1, trigger: TriggerFromGraveyard},
		"kill":           {g: g, hook: hookKill, owner: agent, slot: 0, unit: u, trigger: "kill"},
		"gate":           {g: g, hook: hookGate, owner: agent, slot: 0, unit: u, trigger: TriggerPerTurn},
		"choice":         {g: g, hook: hookChoice, owner: agent, slot: -1},
		"left the field": {g: g, hook: hookActivate, owner: agent, slot: 1, unit: &Unit{}, trigger: TriggerPerTurn},
	} {
		if err := api.GrantExtraAttack(); !errors.Is(err, ErrBadExtraAttack) {
			t.Errorf("%s: err %v", name, err)
		}
	}
	if u.ExtraAttacks != 0 {
		t.Fatalf("extra attacks %d after refused grants", u.ExtraAttacks)
	}
}

// TestOwnerHPEveryHook: the owner's HP is public, so every hook reads it, the gate included.
func TestOwnerHPEveryHook(t *testing.T) {
	g := slimeDuel(t, nil, []*Unit{unit(5, 5, StanceAttack, 1)}, nil)
	g.hp[agent], g.hp[human] = 7, 9
	for _, h := range []hookKind{hookDestroyed, hookGraveyard, hookOptions, hookChoice, hookKill, hookActivate, hookField, hookTurnEnd, hookGate, hookAttack} {
		if got := (effectAPI{g: g, hook: h, owner: agent, slot: -1}).OwnerHP(); got != 7 {
			t.Errorf("hook %d: OwnerHP %d, want 7", h, got)
		}
	}
}
