package engine

import "testing"

// CRD-022: the wedding gifts' own effects. An equip may grant water immunity (Nine-Tusk Elephant),
// carry a Tiêu diệt that fires when its monster kills (Nine-Spur Rooster), and give its monster an
// extra attack from Khi gắn (Nine-Mane Horse).

// killFake records every OnKill with the card and what ctx.equipped() names, and draws 1.
type killFake struct {
	*castFake
	kills []killCall
}

type killCall struct {
	card     string
	owner    PlayerID
	equipped string
}

func (f *killFake) OnKill(api EffectAPI, owner PlayerID, card Card) {
	k := killCall{card: card.ID, owner: owner}
	if u := api.Equipped(); u != nil {
		k.equipped = u.ID
	}
	f.kills = append(f.kills, k)
	api.Draw(owner, 1)
}

func roosterCard() Card {
	return Card{ID: "rooster", Name: "Rooster", Type: CardTypeSpell, Spell: SpellEquip, Text: "x",
		Equip: EquipStats{ATK: 2, ImmuneEffectDestroy: true}, Effects: []Effect{{Trigger: "kill", Text: "rút 1 lá."}}}
}

func TestEquipWaterImmuneKeepsUnit(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(2, 1, StanceAttack, 1), unit(2, 1, StanceAttack, 1))
	g.equipOn(0, 0, 0, Card{ID: "elephant", Name: "Elephant", Type: CardTypeSpell, Spell: SpellEquip, Equip: EquipStats{DEF: 1, WaterImmune: true}})
	if v := g.View(0).Me.Field[0]; !v.WaterImmuneGranted {
		t.Fatal("view lacks water_immune_granted")
	}
	g.raiseWater(5, Card{ID: "tsunami", Name: "Tsunami"}, 0)
	g.resolveQueued()
	if g.fields[0][0] == nil {
		t.Fatal("the equipped unit was recalled by the water")
	}
	if g.fields[0][1] != nil {
		t.Fatal("the plain unit stayed")
	}
}

func TestEquipKillTriggerFiresForEquipOwner(t *testing.T) {
	fx := &killFake{castFake: newCastFake("rooster")}
	g := effectDuel(t, fx, unit(5, 5, StanceAttack, 1), unit(1, 1, StanceAttack, 1))
	g.fields[0][0].Card.ID = "hero"
	g.equipOn(0, 1, 0, roosterCard())
	hand := len(g.hands[0])
	evs := mustApply(t, g, 0, "attack:0:0")
	if len(fx.kills) != 1 || fx.kills[0] != (killCall{card: "rooster", owner: 0, equipped: "hero"}) {
		t.Fatalf("kills %+v", fx.kills)
	}
	if len(g.hands[0]) != hand+1 {
		t.Fatalf("hand %d, want %d", len(g.hands[0]), hand+1)
	}
	var found bool
	for _, e := range evs {
		if e.Type == EvEffect && e.Detail == "kill" && e.Card != nil && e.Card.ID == "rooster" && e.Zone == "1" {
			found = true
		}
	}
	if !found {
		t.Fatalf("no zoned kill effect event: %v", typesOf(evs))
	}
}

func TestEquipKillTriggerNotOnTieOrDirect(t *testing.T) {
	fx := &killFake{castFake: newCastFake("rooster")}
	// 3 + 2 ATK from the rooster against a 5/5 in attack: a tie, both destroyed.
	g := effectDuel(t, fx, unit(3, 3, StanceAttack, 1), unit(5, 5, StanceAttack, 1))
	g.equipOn(0, 0, 0, roosterCard())
	mustApply(t, g, 0, "attack:0:0")
	if len(fx.kills) != 0 {
		t.Fatalf("a tie fired Tiêu diệt: %+v", fx.kills)
	}
	g2 := effectDuel(t, fx, unit(3, 3, StanceAttack, 1), nil)
	g2.equipOn(0, 0, 0, roosterCard())
	mustApply(t, g2, 0, "attack:0:direct")
	if len(fx.kills) != 0 {
		t.Fatalf("a direct attack fired Tiêu diệt: %+v", fx.kills)
	}
}

func TestEquipAttachedGrantsExtraAttack(t *testing.T) {
	g := setup(t)
	u := unit(2, 2, StanceAttack, 1)
	g.setField(0, u)
	a := effectAPI{g: g, hook: hookDestroyed, owner: 0, slot: -1, trigger: TriggerEquipAttached, equip: &equipSource{owner: 0, slot: 0, unit: u}}
	if err := a.GrantExtraAttack(); err != nil || u.ExtraAttacks != 1 {
		t.Fatalf("err %v extra %d", err, u.ExtraAttacks)
	}
	g.fields[0][0] = nil
	if err := a.GrantExtraAttack(); err == nil {
		t.Fatal("granted to a unit that left")
	}
}
