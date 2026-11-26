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

func TestHealDoesNotUndoGameOver(t *testing.T) {
	g := slimeDuel(t, nil, nil, nil)
	g.hp[agent] = 0
	g.over = true
	if got := healAPI(g, agent).Heal(5); got != 0 || g.hp[agent] != 0 || !g.over {
		t.Fatalf("heal after game over: got %d hp %d over %v", got, g.hp[agent], g.over)
	}
	g.over = false // 0 HP alone also blocks a revive
	if got := healAPI(g, agent).Heal(5); got != 0 || g.hp[agent] != 0 {
		t.Fatalf("heal at 0 HP: got %d hp %d", got, g.hp[agent])
	}
	if len(healEvents(g)) != 0 {
		t.Fatal("heal event emitted")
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
