package engine

import "testing"

// EFX-075: HealOpponent heals the owner's opponent through the Heal path: the cap, that seat's own
// environment heal_bonus, the heal event naming that seat; nothing in a read-only hook.
func TestHealOpponent(t *testing.T) {
	g := setup(t)
	g.hp[0], g.hp[1] = 20, 20
	api := effectAPI{g: g, hook: hookCast, owner: 0, slot: -1, trigger: TriggerCast, card: Card{ID: "borrowed_luck", Name: "Borrowed Luck"}}
	start := len(g.log)
	if got := api.HealOpponent(2); got != 2 || g.hp[1] != 22 || g.hp[0] != 20 {
		t.Fatalf("healed %d, hp %v; want 2 to the opponent only", got, g.hp)
	}
	var heal *Event
	for i := range g.log[start:] {
		if e := &g.log[start+i]; e.Type == EvHeal {
			heal = e
		}
	}
	if heal == nil || heal.Player != 1 || heal.Amount != 2 || heal.Card == nil || heal.Card.ID != "borrowed_luck" {
		t.Fatalf("heal event %+v, want player 1, amount 2, card borrowed_luck", heal)
	}

	// The healed seat's own Ancient Forest adds its bonus; the caster's does not.
	g.envs[0] = healForest()
	if got := api.HealOpponent(2); got != 2 {
		t.Fatalf("healed %d with the caster's Forest, want 2 (the bonus is the healed seat's)", got)
	}
	g.envs[0], g.envs[1] = nil, healForest()
	if got := api.HealOpponent(2); got != 3 {
		t.Fatalf("healed %d with the opponent's Forest, want 3", got)
	}

	// Capped at the starting HP; nothing at full HP or in a read-only hook.
	g.envs[1] = nil
	g.hp[1] = g.rules.StartHP - 1
	if got := api.HealOpponent(2); got != 1 || g.hp[1] != g.rules.StartHP {
		t.Fatalf("capped heal %d to %d", got, g.hp[1])
	}
	if got := api.HealOpponent(2); got != 0 {
		t.Fatalf("heal at full HP %d, want 0", got)
	}
	g.hp[1] = 10
	if got := (effectAPI{g: g, hook: hookGate, owner: 0, slot: -1}).HealOpponent(2); got != 0 || g.hp[1] != 10 {
		t.Fatalf("read-only hook healed %d", got)
	}
}
