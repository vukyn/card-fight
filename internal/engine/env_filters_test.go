package engine

import (
	"reflect"
	"testing"
)

// CRD-011 Enchanted Castle: an environment aura filtered by stance and by its owner's field.

func castleEnv() Card {
	return Card{ID: "enchanted_castle", Name: "Enchanted Castle", Type: CardTypeSpell, Spell: SpellEnvironment, Faction: "fairy_tale",
		Environment: EnvStats{DEF: 2, Stance: StanceDefense, OwnOnly: true}}
}

func TestEnvStanceAndOwnOnlyFilterDEF(t *testing.T) {
	g := setup(t)
	env := castleEnv()
	g.envs[0] = &env
	token := unit(1, 1, StanceDefense, 1)
	token.Card.Token = true
	g.setField(0, unit(1, 3, StanceDefense, 1), unit(1, 3, StanceAttack, 1), token)
	g.setField(1, unit(1, 3, StanceDefense, 1))
	got := []int{g.effectiveDEF(0, 0), g.effectiveDEF(0, 1), g.effectiveDEF(0, 2), g.effectiveDEF(1, 0)}
	if !reflect.DeepEqual(got, []int{5, 3, 3, 3}) {
		t.Fatalf("effective DEF %v, want [5 3 3 3]", got)
	}
	if a := g.View(0).Me.Field[0].DEFAura; a != 2 {
		t.Fatalf("def_aura %d, want 2", a)
	}
	if a := g.View(1).Me.Field[0].DEFAura; a != 0 {
		t.Fatalf("opponent def_aura %d, want 0", a)
	}
}

func TestEnvStanceFilterFollowsStanceChange(t *testing.T) {
	g := setup(t)
	env := castleEnv()
	g.envs[0] = &env
	g.setField(0, unit(1, 3, StanceAttack, 1))
	if got := g.effectiveDEF(0, 0); got != 3 {
		t.Fatalf("attack stance DEF %d, want 3", got)
	}
	g.fields[0][0].Stance = StanceDefense
	if got := g.effectiveDEF(0, 0); got != 5 {
		t.Fatalf("defense stance DEF %d, want 5", got)
	}
}

func TestEnvFiltersApplyToATK(t *testing.T) {
	g := setup(t)
	g.envs[1] = &Card{ID: "banner", Name: "Banner", Type: CardTypeSpell, Spell: SpellEnvironment,
		Environment: EnvStats{ATK: 2, Stance: StanceAttack, OwnOnly: true}}
	g.setField(0, unit(1, 1, StanceAttack, 1))
	g.setField(1, unit(1, 1, StanceAttack, 1), unit(1, 1, StanceDefense, 1))
	if got := []int{g.spellBonus(0, 0), g.spellBonus(1, 0), g.spellBonus(1, 1)}; !reflect.DeepEqual(got, []int{0, 2, 0}) {
		t.Fatalf("ATK bonus %v, want [0 2 0]", got)
	}
}
