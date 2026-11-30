package engine

import (
	"reflect"
	"testing"
)

// multiFake is a card "multi" that lists destroyed, graveyard and kill. Its destroyed and
// graveyard effects each offer a decision; it records the trigger every hook saw.
type multiFake struct {
	options []string // triggers ChoiceOptions saw
	choices []string // triggers OnChoice saw
}

func (f *multiFake) Handles(cardID string) bool { return cardID == "multi" }
func (f *multiFake) OnDestroyed(api EffectAPI, _ PlayerID, _ Card) {
	api.Offer("", false)
}
func (f *multiFake) OnGraveyard(api EffectAPI, _ PlayerID, _ Card) {
	api.Offer("", false)
}
func (f *multiFake) OnKill(EffectAPI, PlayerID, Card)             {}
func (f *multiFake) OnAttack(EffectAPI, PlayerID, Card) AttackMod { return AttackMod{} }
func (f *multiFake) OnCast(EffectAPI, PlayerID, Card)             {}
func (f *multiFake) OnTurnEnd(EffectAPI, PlayerID, Card)          {}
func (f *multiFake) OnActivate(EffectAPI, PlayerID, Card, string) {}
func (f *multiFake) ChoiceOptions(_ EffectAPI, _ PlayerID, _ Card, trigger string) []ChoiceOption {
	f.options = append(f.options, trigger)
	return []ChoiceOption{{ID: "ok", Label: "Ok", LabelEN: "Ok"}}
}
func (f *multiFake) OnChoice(_ EffectAPI, _ PlayerID, _ Card, trigger, _ string) {
	f.choices = append(f.choices, trigger)
}

func multiUnit(atk, def int, st Stance) *Unit {
	return &Unit{Card: Card{ID: "multi", Name: "Multi", ATK: atk, DEF: def, Effects: []Effect{
		{Trigger: "destroyed", Text: "d"}, {Trigger: "graveyard", Text: "g"}, {Trigger: "kill", Text: "k"},
	}}, Stance: st, SummonedTurn: 1}
}

func TestMultiEffectsFireInOrder(t *testing.T) {
	// Attacking and winning fires only kill.
	g := effectDuel(t, &multiFake{}, multiUnit(9, 9, StanceAttack), unit(1, 1, StanceAttack, 1))
	evs := mustApply(t, g, 0, "attack:0:0")
	if got, want := typesOf(evs, EvEffect), []string{"effect(kill)"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("kill events %v, want %v", got, want)
	}
	// Later destroyed: destroyed, then graveyard.
	g = effectDuel(t, &multiFake{}, unit(9, 9, StanceAttack, 1), multiUnit(1, 1, StanceDefense))
	evs = mustApply(t, g, 0, "attack:0:0")
	if got, want := typesOf(evs, EvEffect), []string{"effect(destroyed)", "effect(graveyard)"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("destroy events %v, want %v", got, want)
	}
}

func TestTwoOffersCarryTheirTrigger(t *testing.T) {
	f := &multiFake{}
	g := effectDuel(t, f, unit(9, 9, StanceAttack, 1), multiUnit(1, 1, StanceDefense))
	mustApply(t, g, 0, "attack:0:0")
	if v := g.View(1).Decision; v == nil || v.Trigger != "destroyed" || v.Card.ID != "multi" {
		t.Fatalf("first decision %+v", v)
	}
	mustApply(t, g, 1, "choose:ok")
	if v := g.View(1).Decision; v == nil || v.Trigger != "graveyard" {
		t.Fatalf("second decision %+v", v)
	}
	mustApply(t, g, 1, "choose:ok")
	if g.View(1).Decision != nil {
		t.Fatalf("decision still open: %+v", g.View(1).Decision)
	}
	want := []string{"destroyed", "graveyard"}
	if !reflect.DeepEqual(f.options, want) || !reflect.DeepEqual(f.choices, want) {
		t.Fatalf("choice_options saw %v, on_choice saw %v, want %v", f.options, f.choices, want)
	}
}
