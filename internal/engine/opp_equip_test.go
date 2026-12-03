package engine

import (
	"reflect"
	"testing"
)

// headband is an EFX-068 equip: cast on an opponent's monster, -2 ATK, and that monster cannot
// attack while its caster has a "Tang Sanzang" on the field.
func headband() Card {
	return Card{ID: "golden_headband", Name: "Golden Headband", Type: CardTypeSpell, Spell: SpellEquip,
		Equip: EquipStats{ATK: -2, Opponent: true, LockAttackWhile: &Presence{Name: "Tang Sanzang"}}}
}

func tang() *Unit {
	return &Unit{Card: Card{ID: "tang_sanzang", Name: "Tang Sanzang", ATK: 0, DEF: 3}, Stance: StanceDefense, SummonedTurn: 1}
}

// oppEquipOn attaches c, in p's zone, to the opponent's unit in target.
func (g *Game) oppEquipOn(p PlayerID, zone, target int, c Card) {
	g.spells[p][zone] = &SpellSlot{Card: c, EquipTo: target, EquipOpp: true}
}

func TestOppEquipCastListsOpponentUnitsOnly(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(2, 2, StanceAttack, 1))
	g.setField(1, unit(4, 4, StanceAttack, 1), nil, unit(3, 3, StanceDefense, 1))
	g.hands[0] = []Card{headband()}
	if got, want := actionIDs(g, 0, "cast:"), []string{"cast:0:0", "cast:0:2"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("cast actions %v, want %v", got, want)
	}
	g.setField(1)
	if got := actionIDs(g, 0, "cast:"); len(got) != 0 {
		t.Fatalf("no opponent unit: cast actions %v, want none", got)
	}
}

func TestOppEquipCastAttachesToOpponentUnit(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(2, 2, StanceAttack, 1))
	g.setField(1, nil, unit(4, 4, StanceAttack, 1))
	g.hands[0] = []Card{headband()}
	evs := mustApply(t, g, 0, "cast:0:1")
	s := g.spells[0][0]
	if s == nil || !s.EquipOpp || s.EquipTo != 1 || s.Pending {
		t.Fatalf("zone %+v", s)
	}
	if got := g.effectiveATK(1, 1); got != 2 {
		t.Fatalf("headbanded ATK %d, want 2", got)
	}
	// The caster's own unit in the same slot index wears nothing.
	if got := g.effectiveATK(0, 0); got != 2 || g.equipped(0, 1) {
		t.Fatalf("own unit ATK %d", got)
	}
	if !g.equipped(1, 1) {
		t.Fatal("headbanded unit should count as equipped")
	}
	for _, e := range evs {
		if e.Type == EvCast && (e.Target == nil || e.Target.ATK != 4 || e.Slot == nil || *e.Slot != 1 || !e.Foreign) {
			t.Fatalf("cast event %+v", e)
		}
	}
	for _, v := range []PlayerView{g.View(0), g.View(1)} {
		var u *Unit
		var z *SpellSlot
		if v.You == 0 {
			u, z = v.Opponent.Field[1], v.Me.Spells[0]
		} else {
			u, z = v.Me.Field[1], v.Opponent.Spells[0]
		}
		if u.Card.ATK+u.ATKBonus+u.ATKAura != 2 || u.ATKAura != -2 {
			t.Fatalf("seat %d unit view %+v", v.You, u)
		}
		if !z.EquipOpp || z.EquipTo != 1 {
			t.Fatalf("seat %d zone view %+v", v.You, z)
		}
	}
}

// Owner decision 2026-11-30: no ATK ever reads below 0.
func TestOppEquipATKFloorsAtZero(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(2, 2, StanceAttack, 1))
	g.setField(1, unit(1, 1, StanceAttack, 1))
	g.oppEquipOn(0, 0, 0, headband())
	if got := g.effectiveATK(1, 0); got != 0 {
		t.Fatalf("ATK %d, want 0", got)
	}
	v := g.View(1).Me.Field[0]
	if sum := v.Card.ATK + v.ATKBonus + v.ATKAura; sum != 0 {
		t.Fatalf("view ATK %d (aura %d), want 0", sum, v.ATKAura)
	}
	// A floored attacker hits for 0.
	g.forceState(1, 4)
	g.forcePhase(PhaseBattle)
	g.setField(0)
	g.setField(1, unit(1, 1, StanceAttack, 1))
	g.oppEquipOn(0, 0, 0, headband())
	mustApply(t, g, 1, "attack:0:direct")
	if g.hp[0] != g.rules.StartHP {
		t.Fatalf("hp %v, want no damage", g.hp)
	}
}

func TestOppEquipStacksWithOwnEquip(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(2, 2, StanceAttack, 1), unit(2, 2, StanceAttack, 1))
	g.setField(1, unit(1, 1, StanceAttack, 1), unit(4, 4, StanceAttack, 1))
	g.equipOn(0, 0, 1, swordCard())   // p0's own sword on p0's slot 1
	g.oppEquipOn(0, 1, 1, headband()) // p0's headband on p1's slot 1
	g.equipOn(1, 0, 1, swordCard())   // p1's own sword on p1's slot 1
	if got := g.effectiveATK(0, 1); got != 4 {
		t.Fatalf("p0 slot 1 ATK %d, want 4 (sword only)", got)
	}
	if got := g.effectiveATK(1, 1); got != 4 {
		t.Fatalf("p1 slot 1 ATK %d, want 4 (4+2-2)", got)
	}
}

func TestOppEquipLockWhileNamedCardOnCasterField(t *testing.T) {
	g := setup(t)
	g.forceState(1, 4)
	g.forcePhase(PhaseBattle)
	g.setField(0, unit(1, 1, StanceDefense, 1))
	g.setField(1, unit(5, 5, StanceAttack, 1))
	g.oppEquipOn(0, 0, 0, headband())
	if got := attackIDs(g, 1); !reflect.DeepEqual(got, []string{"attack:0:0"}) {
		t.Fatalf("no Tang: attacks %v", got)
	}
	if v := g.View(0).Opponent.Field[0]; v.AttackLocked {
		t.Fatal("no Tang: view should not be locked")
	}
	g.fields[0][1] = tang()
	if got := attackIDs(g, 1); len(got) != 0 {
		t.Fatalf("Tang on caster field: attacks %v, want none", got)
	}
	for _, v := range []*Unit{g.View(0).Opponent.Field[0], g.View(1).Me.Field[0]} {
		if !v.AttackLocked || v.AttackLockWhile == nil || v.AttackLockWhile.Name != "Tang Sanzang" {
			t.Fatalf("locked view %+v", v)
		}
	}
	// A Tang on the headbanded unit's own side does not count.
	g.fields[0][1] = nil
	g.fields[1][1] = tang()
	if got := attackIDs(g, 1); !reflect.DeepEqual(got, []string{"attack:0:0"}) {
		t.Fatalf("Tang on the wrong side: attacks %v", got)
	}
	// The lock goes with the equip.
	g.fields[1][1] = nil
	g.fields[0][1] = tang()
	g.destroySpellZone(0, 0)
	if got := attackIDs(g, 1); !reflect.DeepEqual(got, []string{"attack:0:0", "attack:0:1"}) {
		t.Fatalf("headband gone: attacks %v", got)
	}
}

func TestOppEquipLeavesToCasterGraveyard(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(2, 2, StanceAttack, 1))
	g.setField(1, unit(4, 4, StanceAttack, 1))
	g.oppEquipOn(0, 2, 0, headband())
	g.destroy(1, 0)
	g.resolveQueued()
	if g.spells[0][2] != nil {
		t.Fatalf("zone still holds %+v", g.spells[0][2])
	}
	if len(g.discard[0]) != 1 || g.discard[0][0].ID != "golden_headband" {
		t.Fatalf("caster discard %v", ids(g.discard[0]))
	}
	for _, c := range g.discard[1] {
		if c.ID == "golden_headband" {
			t.Fatal("headband reached the opponent's graveyard")
		}
	}
	if got := spellDestroys(g.log); !reflect.DeepEqual(got, []string{"0:golden_headband@2"}) {
		t.Fatalf("spell destroys %v", got)
	}
}
