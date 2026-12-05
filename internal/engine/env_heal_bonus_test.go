package engine

import "testing"

// CRD-033: Ancient Forest's heal_bonus: every effect heal of the environment's owner heals 1 more, still
// capped at the starting HP; the opponent's heals are untouched.
func healForest() *Card {
	return &Card{ID: "ancient_forest", Name: "Ancient Forest", Type: CardTypeSpell, Spell: SpellEnvironment, Faction: "forest",
		Environment: EnvStats{ATK: 1, DEF: 2, Faction: "forest", OwnOnly: true, HealBonus: 1}}
}

func TestEnvHealBonus(t *testing.T) {
	g := setup(t)
	g.envs[0] = healForest()
	g.hp[0], g.hp[1] = 20, 20
	heal := func(p PlayerID, n int) int {
		return effectAPI{g: g, hook: hookActivate, owner: p, slot: -1, trigger: TriggerPerTurn}.Heal(n)
	}
	if got := heal(0, 2); got != 3 || g.hp[0] != 23 {
		t.Fatalf("owner healed %d to %d, want 3 to 23", got, g.hp[0])
	}
	if got := heal(1, 2); got != 2 || g.hp[1] != 22 {
		t.Fatalf("opponent healed %d to %d, want 2 to 22 (no bonus)", got, g.hp[1])
	}
	g.hp[0] = g.rules.StartHP - 1
	if got := heal(0, 2); got != 1 || g.hp[0] != g.rules.StartHP {
		t.Fatalf("capped heal %d to %d, want 1 to %d", got, g.hp[0], g.rules.StartHP)
	}
	if got := heal(0, 2); got != 0 {
		t.Fatalf("heal at full HP %d, want 0", got)
	}
}

func TestEnvOwnForestAura(t *testing.T) {
	g := setup(t)
	g.envs[0] = healForest()
	g.setField(0, forestUnit(2, StanceAttack))
	g.setField(1, forestUnit(2, StanceAttack))
	if a, b := g.spellBonus(0, 0), g.spellBonus(1, 0); a != 1 || b != 0 {
		t.Fatalf("ATK bonus own %d opponent %d, want 1 and 0", a, b)
	}
}
