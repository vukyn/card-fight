package engine

import (
	"fmt"
	"slices"
	"testing"
)

// equipFake is a castFake that also runs Khi quái được gắn bị phá: each call records the equip, the
// log length at the call and the api's owner, then heals heal HP when heal > 0 and runs during
// when set.
type equipFake struct {
	*castFake
	calls  []equipCall
	heal   int
	during func(g *Game)
}

type equipCall struct {
	equip  string
	logLen int
	owner  PlayerID
}

func (f *equipFake) OnEquipDestroyed(api EffectAPI, owner PlayerID, equip Card) {
	a := api.(effectAPI)
	f.calls = append(f.calls, equipCall{equip: equip.ID, logLen: len(a.g.log), owner: owner})
	if f.heal > 0 {
		api.Heal(f.heal)
	}
	if f.during != nil {
		f.during(a.g)
	}
}

var _ EquipEffects = (*equipFake)(nil)

// seedCard is an equip whose only effect is equip_destroyed.
func seedCard(id string) Card {
	return Card{ID: id, Name: "Seed " + id, Type: CardTypeSpell, Spell: SpellEquip, Text: "x",
		Effects: []Effect{{Trigger: TriggerEquipDestroyed, Text: "hồi 4 HP."}}}
}

// equipDuel: seat 0 attacks from slot 0 with atk; seat 1 defends in slot 0 with def, wearing a seed
// equip in each of zones; seat 1's HP is 20 so a heal shows.
func equipDuel(t *testing.T, atk, def int, defender *Unit, zones ...int) (*Game, *equipFake) {
	t.Helper()
	ids := []string{}
	for _, z := range zones {
		ids = append(ids, "seed"+itoaZ(z))
	}
	fx := &equipFake{castFake: newCastFake(ids...)}
	if defender == nil {
		defender = unit(0, def, StanceAttack, 1)
	}
	g := effectDuel(t, fx, unit(atk, 0, StanceAttack, 1), defender)
	for _, z := range zones {
		g.spells[1][z] = &SpellSlot{Card: seedCard("seed" + itoaZ(z)), EquipTo: 0}
	}
	g.hp[1] = 20
	return g, fx
}

func itoaZ(z int) string { return string(rune('0' + z)) }

func TestEquipTriggerFiresOnBattleDestroy(t *testing.T) {
	g, fx := equipDuel(t, 9, 0, nil, 0)
	fx.heal = 4
	evs := mustApply(t, g, 0, "attack:0:0")
	if len(fx.calls) != 1 || fx.calls[0].equip != "seed0" || fx.calls[0].owner != 1 {
		t.Fatalf("calls %+v", fx.calls)
	}
	// EFX-053: the hook runs right after its own effect event.
	if n := fx.calls[0].logLen; n < 1 || g.log[n-1].Type != EvEffect || g.log[n-1].Card.ID != "seed0" {
		t.Fatalf("the hook ran at log length %d, not right after its effect event", fx.calls[0].logLen)
	}
	var got []string
	for _, e := range evs {
		switch e.Type {
		case EvDestroy, EvEffect, EvHeal:
			got = append(got, string(e.Type)+":"+e.Card.ID+":"+e.Zone+":"+e.Detail)
		}
	}
	// The equip's destroy comes before its effect event (RUL-018 OC5).
	want := []string{"destroy:u::", "destroy:seed0:0:", "effect:seed0:0:equip_destroyed", "heal:seed0::"}
	if !slices.Equal(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
	if g.hp[1] != 24-9 {
		// the defender (DEF 0, attack stance ATK 0) takes 9 battle damage first, then heals 4
		t.Fatalf("hp %d, want %d", g.hp[1], 24-9)
	}
}

func TestEquipTriggerNotOnUndyingSave(t *testing.T) {
	g, fx := equipDuel(t, 9, 0, undyingUnit(0, 0, StanceAttack, 1), 0)
	evs := mustApply(t, g, 0, "attack:0:0")
	if len(fx.calls) != 0 || len(eventsOf(evs, EvEffect)) != 0 || g.spells[1][0] == nil {
		t.Fatalf("calls %+v effects %v", fx.calls, eventsOf(evs, EvEffect))
	}
}

func TestEquipTriggerNotOnSacrificeOrReturn(t *testing.T) {
	g, fx := equipDuel(t, 9, 0, nil, 0)
	g.sacrificeUnit(1, 0)
	g.setField(1, unit(0, 0, StanceAttack, 1))
	g.spells[1][1] = &SpellSlot{Card: seedCard("seed1"), EquipTo: 0}
	fx.handled["seed1"] = true
	g.returnToHand(1, 0)
	if len(fx.calls) != 0 {
		t.Fatalf("calls %+v", fx.calls)
	}
	if g.spells[1][0] != nil || g.spells[1][1] != nil {
		t.Fatal("equips did not leave with their unit")
	}
}

func TestEquipTriggerSelfDestructAndDirectDestroy(t *testing.T) {
	g, fx := equipDuel(t, 9, 0, nil, 0)
	g.selfDestruct(1, 0, SDOwnTurnEnd)
	g.resolveQueued() // outside Apply, the raised trigger resolves at an explicit checkpoint
	if len(fx.calls) != 1 {
		t.Fatalf("self-destruct calls %+v", fx.calls)
	}
	// Goblin Trap's destroy branch calls g.destroy directly (summon_trap.go).
	g.setField(1, unit(0, 0, StanceAttack, 1))
	g.spells[1][2] = &SpellSlot{Card: seedCard("seed2"), EquipTo: 0}
	fx.handled["seed2"] = true
	g.destroy(1, 0)
	g.resolveQueued()
	if len(fx.calls) != 2 || fx.calls[1].equip != "seed2" {
		t.Fatalf("destroy calls %+v", fx.calls)
	}
}

func TestEquipTriggerNotAfterGameOver(t *testing.T) {
	g, fx := equipDuel(t, 9, 0, nil, 0)
	g.hp[1] = 5
	mustApply(t, g, 0, "attack:0:0")
	if !g.over || len(fx.calls) != 0 {
		t.Fatalf("over %v calls %+v", g.over, fx.calls)
	}
	if g.spells[1][0] != nil || !slices.ContainsFunc(g.discard[1], func(c Card) bool { return c.ID == "seed0" }) {
		t.Fatal("equip not in the graveyard")
	}
}

func TestTwoEquipTriggersInZoneOrder(t *testing.T) {
	g, _ := equipDuel(t, 9, 0, nil, 0, 2)
	evs := mustApply(t, g, 0, "attack:0:0")
	var got []string
	for _, e := range evs {
		if (e.Type == EvEffect || e.Type == EvDestroy) && e.Zone != "" {
			got = append(got, string(e.Type)+":"+e.Zone)
		}
	}
	// Both equips leave first, then their hooks run in zone order (RUL-018 OC5).
	if !slices.Equal(got, []string{"destroy:0", "destroy:2", "effect:0", "effect:2"}) {
		t.Fatalf("order %v", got)
	}
}

func TestEquipTriggerUnhandledOrNoTriggerSilent(t *testing.T) {
	g, fx := equipDuel(t, 9, 0, nil, 0)
	delete(fx.handled, "seed0")
	evs := mustApply(t, g, 0, "attack:0:0")
	if len(fx.calls) != 0 || len(eventsOf(evs, EvEffect)) != 0 {
		t.Fatalf("unhandled equip fired: %+v", fx.calls)
	}
}

// TestEquipHookSeesNoLaterEquipOnTheSlot (EFX-053): the equips of the destroyed monster are
// detached before the first hook runs, so a unit placed into the emptied slot by that hook never
// wears a later equip (+3 ATK in zone 1) while the hooks run; both equips still go to the graveyard.
func TestEquipHookSeesNoLaterEquipOnTheSlot(t *testing.T) {
	g, fx := equipDuel(t, 9, 0, nil, 0)
	g.spells[1][1] = &SpellSlot{Card: Card{ID: "blade", Name: "Blade", Type: CardTypeSpell, Spell: SpellEquip, Text: "x", Equip: EquipStats{ATK: 3}}, EquipTo: 0}
	atk := -1
	fx.during = func(g *Game) {
		g.fields[1][0] = &Unit{Card: Card{ID: "rubble_token", Name: "Rubble", ATK: 0, DEF: 2, Token: true}, Stance: StanceDefense, SummonedTurn: g.turn}
		atk = g.effectiveATK(1, 0)
	}
	mustApply(t, g, 0, "attack:0:0")
	if atk != 0 {
		t.Fatalf("the unit placed by the hook had ATK %d, want 0 (no equip from zone 1)", atk)
	}
	if g.spells[1][0] != nil || g.spells[1][1] != nil {
		t.Fatalf("equips left on the field: %+v %+v", g.spells[1][0], g.spells[1][1])
	}
}

// TestEquipTriggerBeforeMonsterEffects (EFX-053): order step 3, the destroyed monster's own Bị phá
// and Xuống mộ run after its equips' hooks and their destroy events. Since RUL-018 (OC5) every
// destroy event comes before the first effect event.
func TestEquipTriggerBeforeMonsterEffects(t *testing.T) {
	defender := unit(0, 0, StanceAttack, 1)
	defender.Card.Effects = []Effect{{Trigger: "destroyed", Text: "x"}, {Trigger: "graveyard", Text: "y"}}
	g, fx := equipDuel(t, 9, 0, defender, 0)
	fx.handled["u"] = true
	evs := mustApply(t, g, 0, "attack:0:0")
	var got []string
	for _, e := range evs {
		switch e.Type {
		case EvDestroy, EvEffect:
			got = append(got, string(e.Type)+":"+e.Card.ID+":"+e.Zone+":"+e.Detail)
		}
	}
	want := []string{"destroy:u::", "destroy:seed0:0:", "effect:seed0:0:equip_destroyed", "effect:u::destroyed", "effect:u::graveyard"}
	if !slices.Equal(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
}

// offerEquipFake is an equipFake whose hook offers a decision; it answers the choice hooks for the
// equip and records each answer with the trigger and source slot its API carried.
type offerEquipFake struct {
	*equipFake
	answers []string
}

func (f *offerEquipFake) OnEquipDestroyed(api EffectAPI, owner PlayerID, equip Card) {
	f.equipFake.OnEquipDestroyed(api, owner, equip)
	api.Offer("", false)
}

func (f *offerEquipFake) ChoiceOptions(EffectAPI, PlayerID, Card, string) []ChoiceOption {
	return []ChoiceOption{{ID: "heal", Label: "Hồi", LabelEN: "Hồi"}, {ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}
}

func (f *offerEquipFake) OnChoice(api EffectAPI, _ PlayerID, card Card, trigger, id string) {
	f.answers = append(f.answers, fmt.Sprint(card.ID, " ", trigger, " ", id, " ", api.SelfSlot()))
}

// TestEquipTriggerOfferOpensDecision (EFX-053): an offer from the equip hook opens a public
// decision for the equip's owner with the equip as its card and no source unit, and the answer
// reaches on_choice with trigger equip_destroyed.
func TestEquipTriggerOfferOpensDecision(t *testing.T) {
	g, base := equipDuel(t, 9, 0, nil, 0)
	fx := &offerEquipFake{equipFake: base}
	g.effects = fx
	mustApply(t, g, 0, "attack:0:0")
	d := g.decision
	if d == nil || d.Decider != 1 || d.Card.ID != "seed0" || d.Trigger != TriggerEquipDestroyed || d.Private {
		t.Fatalf("decision %+v", d)
	}
	mustApply(t, g, 1, "choose:heal")
	if !slices.Equal(fx.answers, []string{"seed0 equip_destroyed heal -1"}) {
		t.Fatalf("answers %v", fx.answers)
	}
}
