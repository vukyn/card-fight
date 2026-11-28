package engine

import (
	"errors"
	"reflect"
	"testing"
)

// EFX-055: Cataclysm (destroy_all_monsters) and Arcane Ward (immune_effect_destroy).

func wardEquip() Card {
	return Card{ID: "ward", Name: "Ward", Type: CardTypeSpell, Spell: SpellEquip, Equip: EquipStats{ImmuneEffectDestroy: true}}
}

func named(id string) *Unit {
	return &Unit{Card: Card{ID: id, Name: id, ATK: 1, DEF: 1}, Stance: StanceAttack, SummonedTurn: 1}
}

// monsterDestroys lists the destroy events of monsters, as "<player>:<id>".
func monsterDestroys(evs []Event) []string {
	var out []string
	for _, e := range evs {
		if e.Type == EvDestroy && e.Card != nil && !e.Card.IsSpell() {
			out = append(out, string(rune('0'+e.Player))+":"+e.Card.ID)
		}
	}
	return out
}

func cataclysmAPI(g *Game, owner PlayerID) effectAPI {
	return effectAPI{g: g, hook: hookCast, owner: owner, slot: -1, trigger: TriggerCast}
}

func TestDestroyAllMonstersCasterFirstInSlotOrder(t *testing.T) {
	g := setup(t)
	g.setField(0, named("a0"), nil, named("a2"))
	g.setField(1, named("b0"), named("b1"))
	start := len(g.log)
	n, err := cataclysmAPI(g, 1).DestroyAllMonsters()
	if err != nil || n != 4 {
		t.Fatalf("n %d err %v", n, err)
	}
	if got := monsterDestroys(g.log[start:]); !reflect.DeepEqual(got, []string{"1:b0", "1:b1", "0:a0", "0:a2"}) {
		t.Fatalf("destroy order %v, want the caster's side first, each in slot order", got)
	}
	for p := PlayerID(0); p < 2; p++ {
		for i, u := range g.fields[p] {
			if u != nil {
				t.Fatalf("p%d slot %d still holds %s", p, i, u.Card.ID)
			}
		}
	}
}

func TestDestroyAllMonstersIgnoresUndyingSparesWard(t *testing.T) {
	g := setup(t)
	brave := named("brave")
	brave.Card.Undying = 2
	g.setField(0, brave, named("warded"))
	g.equipOn(0, 0, 1, wardEquip())
	start := len(g.log)
	n, err := cataclysmAPI(g, 0).DestroyAllMonsters()
	if err != nil || n != 1 {
		t.Fatalf("n %d err %v", n, err)
	}
	if g.fields[0][0] != nil || g.fields[0][1] == nil || g.spells[0][0] == nil {
		t.Fatalf("field %+v spells %+v: Bất tử must not save, the ward must", g.fields[0], g.spells[0])
	}
	var ward []Event
	for _, e := range g.log[start:] {
		if e.Type == EvWard {
			ward = append(ward, e)
		}
	}
	if len(ward) != 1 || ward[0].Player != 0 || ward[0].Card.ID != "warded" || ward[0].Slot == nil || *ward[0].Slot != 1 {
		t.Fatalf("ward events %+v", ward)
	}
}

func TestDestroyAllMonstersOnlyInCast(t *testing.T) {
	g := setup(t)
	g.setField(0, named("a0"))
	for _, h := range []hookKind{hookChoice, hookActivate, hookDestroyed, hookOptions} {
		api := cataclysmAPI(g, 0)
		api.hook = h
		if _, err := api.DestroyAllMonsters(); !errors.Is(err, ErrBadDestroyMonsters) {
			t.Errorf("hook %v: err %v", h, err)
		}
	}
	if g.fields[0][0] == nil {
		t.Fatal("a refused call destroyed a monster")
	}
}

func TestDestroyAllMonstersAfterGameOverNothing(t *testing.T) {
	g := setup(t)
	g.setField(0, named("a0"))
	g.over = true
	if n, _ := cataclysmAPI(g, 0).DestroyAllMonsters(); n != 0 || g.fields[0][0] == nil {
		t.Fatalf("n %d field %+v", n, g.fields[0][0])
	}
}

// Goblin Trap's destroy result goes through the same effect-destroy path.
func TestDestroyByEffectSparesWard(t *testing.T) {
	g := setup(t)
	g.setField(1, named("warded"), named("plain"))
	g.equipOn(1, 0, 0, wardEquip())
	if g.destroyByEffect(1, 0) || g.fields[1][0] == nil {
		t.Fatal("warded unit destroyed")
	}
	if !g.destroyByEffect(1, 1) || g.fields[1][1] != nil {
		t.Fatal("plain unit not destroyed")
	}
}

func TestEffectImmuneInViewsAndField(t *testing.T) {
	g := setup(t)
	g.setField(1, named("warded"), named("plain"))
	g.equipOn(1, 0, 0, wardEquip())
	for _, seat := range []PlayerID{0, 1} {
		side := g.View(seat).Me
		if seat == 0 {
			side = g.View(seat).Opponent
		}
		if !side.Field[0].EffectImmune || side.Field[1].EffectImmune {
			t.Fatalf("seat %d view: %+v / %+v", seat, side.Field[0], side.Field[1])
		}
	}
	api := effectAPI{g: g, hook: hookCastGate, owner: 0, slot: -1, trigger: TriggerCast}
	opp := api.OppField()
	if len(opp) != 2 || !opp[0].EffectImmune || opp[1].EffectImmune {
		t.Fatalf("opp_field %+v", opp)
	}
}
