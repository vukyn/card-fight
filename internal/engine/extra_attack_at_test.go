package engine

import (
	"errors"
	"testing"
)

// TestGrantExtraAttackAtInCastChoice: a cast spell's choice gives one own unit one more attack
// this turn (EFX-035, Declaration of War); tokens count.
func TestGrantExtraAttackAtInCastChoice(t *testing.T) {
	g := setup(t)
	tok := unit(1, 1, StanceAttack, 1)
	tok.Card.Token = true
	g.setField(0, nil, unit(2, 2, StanceAttack, 1), tok)
	api := castAPI(g, hookChoice, TriggerCast)
	if err := api.GrantExtraAttackAt(1); err != nil {
		t.Fatal(err)
	}
	if err := api.GrantExtraAttackAt(2); err != nil {
		t.Fatal(err)
	}
	if g.fields[0][1].ExtraAttacks != 1 || g.fields[0][2].ExtraAttacks != 1 {
		t.Fatalf("extra attacks %d %d", g.fields[0][1].ExtraAttacks, g.fields[0][2].ExtraAttacks)
	}
}

func TestGrantExtraAttackAtRefused(t *testing.T) {
	g := setup(t)
	g.setField(0, nil, unit(2, 2, StanceAttack, 1))
	g.setField(1, unit(3, 3, StanceAttack, 1))
	for name, c := range map[string]struct {
		api  effectAPI
		slot int
	}{
		"empty slot":       {castAPI(g, hookChoice, TriggerCast), 0},
		"out of range":     {castAPI(g, hookChoice, TriggerCast), 9},
		"negative":         {castAPI(g, hookChoice, TriggerCast), -1},
		"on_cast":          {castAPI(g, hookCast, TriggerCast), 1},
		"per_turn choice":  {castAPI(g, hookChoice, TriggerPerTurn), 1},
		"destroyed choice": {castAPI(g, hookChoice, "destroyed"), 1},
	} {
		if err := c.api.GrantExtraAttackAt(c.slot); !errors.Is(err, ErrBadExtraAttack) {
			t.Errorf("%s: err %v, want ErrBadExtraAttack", name, err)
		}
	}
	if g.fields[0][1].ExtraAttacks != 0 || g.fields[1][0].ExtraAttacks != 0 {
		t.Fatal("a refused call granted an attack")
	}
}
