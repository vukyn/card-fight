package engine

import (
	"reflect"
	"testing"
)

func defEquip(def int) Card {
	return Card{ID: "def_equip", Name: "Def Equip", Type: CardTypeSpell, Spell: SpellEquip, Equip: EquipStats{DEF: def}}
}

func flyEquip() Card {
	return Card{ID: "wings", Name: "Wings", Type: CardTypeSpell, Spell: SpellEquip, Equip: EquipStats{Flying: true}}
}

func TestEquipDEFAddsAndStacks(t *testing.T) {
	g := effectDuel(t, nil, unit(5, 5, StanceAttack, 1), unit(2, 3, StanceDefense, 1))
	g.equipOn(1, 0, 0, defEquip(2))
	if got := g.effectiveDEF(1, 0); got != 5 {
		t.Fatalf("def %d, want 5", got)
	}
	g.fields[1][0].DEFBonus = 1
	g.equipOn(1, 1, 0, defEquip(3))
	if got := g.effectiveDEF(1, 0); got != 9 {
		t.Fatalf("stacked def %d, want 9", got)
	}
	if v := g.View(1).Me.Field[0]; v.DEFAura != 5 {
		t.Fatalf("def_aura %d, want 5", v.DEFAura)
	}
	if v := g.View(0).Opponent.Field[0]; v.DEFAura != 5 {
		t.Fatalf("opponent def_aura %d, want 5", v.DEFAura)
	}
}

func TestEquipDEFCapsAtMaxDEF(t *testing.T) {
	g := effectDuel(t, nil, unit(5, 5, StanceAttack, 1), unit(2, MaxDEF-1, StanceDefense, 1))
	g.equipOn(1, 0, 0, defEquip(9))
	if got := g.effectiveDEF(1, 0); got != MaxDEF {
		t.Fatalf("def %d, want %d", got, MaxDEF)
	}
	if v := g.View(1).Me.Field[0]; v.Card.DEF+v.DEFBonus+v.DEFAura != MaxDEF {
		t.Fatalf("view sum %d", v.Card.DEF+v.DEFBonus+v.DEFAura)
	}
}

func TestEquipDEFGoneWhenEquipLeaves(t *testing.T) {
	g := effectDuel(t, nil, unit(5, 5, StanceAttack, 1), unit(2, 3, StanceDefense, 1))
	g.equipOn(1, 0, 0, defEquip(2))
	g.destroySpellZone(1, 0)
	if got := g.effectiveDEF(1, 0); got != 3 {
		t.Fatalf("def %d, want 3", got)
	}
}

func TestEquipDEFInBattle(t *testing.T) {
	g := effectDuel(t, nil, unit(4, 5, StanceAttack, 1), unit(2, 3, StanceDefense, 1))
	g.equipOn(1, 0, 0, defEquip(2))
	if _, err := g.Apply(0, "attack:0:0"); err != nil {
		t.Fatal(err)
	}
	if g.fields[1][0] == nil {
		t.Fatal("defender (DEF 3+2 vs ATK 4) should survive")
	}
}

func TestEquipFlyingAttacksDirect(t *testing.T) {
	g := effectDuel(t, nil, unit(5, 5, StanceAttack, 1), nil)
	g.setField(1, unit(1, 1, StanceAttack, 1), nil, unit(1, 1, StanceDefense, 1))
	g.equipOn(0, 0, 0, flyEquip())
	want := []string{"attack:0:0", "attack:0:2", "attack:0:direct"}
	if got := attackIDs(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("attacks %v, want %v", got, want)
	}
}

func TestEquipFlyingBlockedByTaunt(t *testing.T) {
	g := effectDuel(t, nil, unit(5, 5, StanceAttack, 1), nil)
	g.setField(1, unit(1, 1, StanceAttack, 1), tauntUnit(StanceDefense))
	g.equipOn(0, 0, 0, flyEquip())
	if got := attackIDs(g, 0); !reflect.DeepEqual(got, []string{"attack:0:1"}) {
		t.Fatalf("printed taunt: %v", got)
	}
	g = tauntGrantDuel(t)
	g.equipOn(0, 0, 0, flyEquip())
	if got := attackIDs(g, 0); !reflect.DeepEqual(got, []string{"attack:0:1"}) {
		t.Fatalf("equip taunt: %v", got)
	}
}

func TestEquipFlyingGoneWhenEquipLeaves(t *testing.T) {
	g := effectDuel(t, nil, unit(5, 5, StanceAttack, 1), nil)
	g.setField(1, unit(1, 1, StanceAttack, 1))
	g.equipOn(0, 0, 0, flyEquip())
	g.destroySpellZone(0, 0)
	if got := attackIDs(g, 0); !reflect.DeepEqual(got, []string{"attack:0:0"}) {
		t.Fatalf("attacks %v", got)
	}
}

func TestEquipFlyingInTrapSide(t *testing.T) {
	g := effectDuel(t, nil, unit(5, 5, StanceAttack, 1), nil)
	if g.attackSide(0, 0).Flying {
		t.Fatal("flying without equip")
	}
	g.equipOn(0, 0, 0, flyEquip())
	if !g.attackSide(0, 0).Flying {
		t.Fatal("granted Bay missing from AttackSide")
	}
}

func TestEquipFlyingGrantedInViews(t *testing.T) {
	g := effectDuel(t, nil, unit(5, 5, StanceAttack, 1), unit(1, 1, StanceAttack, 1))
	g.fields[0][1] = flyer(3)
	g.equipOn(0, 0, 0, flyEquip())
	g.equipOn(0, 1, 1, flyEquip())
	if v := g.View(0).Me.Field[0]; !v.FlyingGranted {
		t.Fatal("owner view lacks flying_granted")
	}
	if v := g.View(1).Opponent.Field[0]; !v.FlyingGranted {
		t.Fatal("opponent view lacks flying_granted")
	}
	if v := g.View(0).Me.Field[1]; v.FlyingGranted {
		t.Fatal("printed Bay flagged as granted")
	}
}

func TestEquipDEFStacksWithSelfDEFAndMaterial(t *testing.T) {
	g := waterGame(t)
	son := wUnit("son", 2)
	son.Card.Effects = []Effect{{Trigger: TriggerOnField}}
	son.Material = &Card{ID: "mat", Name: "Mat", DEF: 3}
	g.setField(0, son)
	g.water = 4
	g.equipOn(0, 0, 0, defEquip(2))
	// printed 2 + self_def 4 + material 3 + equip 2.
	if got := g.effectiveDEF(0, 0); got != 11 {
		t.Fatalf("def %d, want 11", got)
	}
	if v := g.View(0).Me.Field[0]; v.DEFAura != 9 {
		t.Fatalf("def_aura %d, want 9", v.DEFAura)
	}
	g.equipOn(0, 1, 0, defEquip(9))
	g.water = 5
	g.fields[0][0].Card.DEF = 80
	if got := g.effectiveDEF(0, 0); got != MaxDEF {
		t.Fatalf("capped def %d, want %d", got, MaxDEF)
	}
}

func TestEquipDEFKeepsUnitAboveRisingWater(t *testing.T) {
	g := waterGame(t)
	g.setField(0, wUnit("bare", 1), wUnit("worn", 1))
	g.equipOn(0, 0, 1, defEquip(2))
	g.raiseWater(3, waterSource, 0)
	if got := fieldIDs(g, 0); !reflect.DeepEqual(got, []string{"-", "worn", "-"}) {
		t.Fatalf("field %v", got)
	}
}
