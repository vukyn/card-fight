package engine

import "testing"

// CRD-031: Goblin Axe gives +2 ATK for each other Goblin monster on the equipped unit's side, at most +4;
// a token (no faction), a monster of another faction and the opponent's Goblins never count.
func axeGoblin(atk int) *Unit {
	return &Unit{Card: Card{ID: "gob", Name: "Goblin", ATK: atk, DEF: 1, Faction: "goblin"}, Stance: StanceAttack, SummonedTurn: 1}
}

func axeCard() Card {
	return Card{ID: "goblin_axe", Name: "Goblin Axe", Type: CardTypeSpell, Spell: SpellEquip, Faction: "goblin",
		Equip: EquipStats{Faction: "goblin", PerAlly: &EquipPerAlly{Faction: "goblin", ATK: 2, Max: 4}}}
}

func TestEquipPerAllyCountsOtherGoblins(t *testing.T) {
	g := setup(t)
	token := &Unit{Card: Card{ID: "tok", Name: "Token", ATK: 1, DEF: 1, Token: true}, Stance: StanceDefense, SummonedTurn: 1}
	g.setField(0, axeGoblin(2), axeGoblin(1), token, forestUnit(1, StanceAttack))
	g.setField(1, axeGoblin(3), axeGoblin(3))
	g.equipOn(0, 0, 0, axeCard())
	if got := g.spellBonus(0, 0); got != 2 {
		t.Fatalf("bonus %d, want 2 (one other Goblin; the token, the Elf and the opponent's Goblins do not count)", got)
	}
	if got := g.spellBonus(0, 1); got != 0 {
		t.Fatalf("unequipped Goblin bonus %d, want 0", got)
	}
}

func TestEquipPerAllyCapsAtMax(t *testing.T) {
	g := setup(t)
	units := []*Unit{axeGoblin(2)}
	for range g.rules.MaxField - 1 {
		units = append(units, axeGoblin(1))
	}
	g.setField(0, units...)
	g.equipOn(0, 0, 0, axeCard())
	// With the default 3-slot field, two other Goblins reach the cap: 2 x 2 = 4.
	want := min(2*(g.rules.MaxField-1), 4)
	if g.rules.MaxField == 3 && want != 4 {
		t.Fatalf("want %d, the cap must be reachable on a 3-slot field", want)
	}
	if got := g.spellBonus(0, 0); got != want {
		t.Fatalf("bonus %d with %d other Goblins, want %d", got, g.rules.MaxField-1, want)
	}
	// Alone it gives nothing.
	g.setField(0, axeGoblin(2))
	if got := g.spellBonus(0, 0); got != 0 {
		t.Fatalf("bonus %d alone, want 0", got)
	}
}
