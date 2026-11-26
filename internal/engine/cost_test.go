package engine

import (
	"reflect"
	"strings"
	"testing"
)

func costCard(id string, sacrifice, hp int) Card {
	return Card{ID: id, Name: id, ATK: 5, DEF: 5, Cost: Cost{Sacrifice: sacrifice, HP: hp}}
}

func summonIDs(g *Game, p PlayerID) []string {
	var ids []string
	for _, a := range g.LegalActions(p) {
		if a.Type == ActSummon {
			ids = append(ids, a.ID)
		}
	}
	return ids
}

func findAction(g *Game, p PlayerID, id string) (Action, bool) {
	for _, a := range g.LegalActions(p) {
		if a.ID == id {
			return a, true
		}
	}
	return Action{}, false
}

func eventTypes(evs []Event) []EventType {
	var out []EventType
	for _, e := range evs {
		out = append(out, e.Type)
	}
	return out
}

func TestFreeSummonUnchanged(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{{ID: "a"}}
	g.setField(0, unit(5, 5, StanceAttack, 1))
	want := []string{"summon:0:1:attack", "summon:0:1:defense", "summon:0:2:attack", "summon:0:2:defense"}
	if got := summonIDs(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("summons %v, want %v", got, want)
	}
	for _, a := range g.LegalActions(0) {
		if a.Type == ActSummon && a.Sacrifice != nil {
			t.Fatalf("free summon %s has sacrifice %v", a.ID, a.Sacrifice)
		}
	}
}

func TestHPCostLegality(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{costCard("blood", 0, 29)}
	if !hasPrefixID(g, 0, "summon:0:0:attack") {
		t.Fatal("HP 30, cost 29: summon not listed")
	}
	g.hp[0] = 29
	if hasPrefixID(g, 0, "summon:") {
		t.Fatal("HP 29, cost 29: summon listed")
	}
	g.hp[0] = 30
	evs := mustApply(t, g, 0, "summon:0:0:attack")
	if g.hp[0] != 1 {
		t.Fatalf("hp %d, want 1", g.hp[0])
	}
	var cost *Event
	for i, e := range evs {
		if e.Type == EvDamage {
			t.Fatalf("HP cost emitted damage: %v", eventTypes(evs))
		}
		if e.Type == EvCost {
			cost = &evs[i]
		}
	}
	if cost == nil || cost.Amount != 29 || cost.Detail != "hp" || cost.Player != 0 {
		t.Fatalf("cost event %+v in %v", cost, eventTypes(evs))
	}
	if !reflect.DeepEqual(eventTypes(evs), []EventType{EvCost, EvSummon}) {
		t.Fatalf("events %v", eventTypes(evs))
	}
}

func TestSacrificeLegality(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{costCard("tribute2", 2, 0)}
	g.setField(0, unit(1, 1, StanceAttack, 1))
	if hasPrefixID(g, 0, "summon:") {
		t.Fatalf("Hiến tế (2) with 1 monster: %v", summonIDs(g, 0))
	}
	g.setField(0, unit(1, 1, StanceAttack, 1), unit(1, 1, StanceAttack, 1))
	want := []string{
		"summon:0:0:attack:0,1", "summon:0:1:attack:0,1", "summon:0:2:attack:0,1",
		"summon:0:0:defense:0,1", "summon:0:1:defense:0,1", "summon:0:2:defense:0,1",
	}
	got := summonIDs(g, 0)
	for _, id := range want {
		a, ok := findAction(g, 0, id)
		if !ok {
			t.Fatalf("missing %s in %v", id, got)
		}
		if !reflect.DeepEqual(a.Sacrifice, []int{0, 1}) {
			t.Fatalf("%s sacrifice %v", id, a.Sacrifice)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("summons %v, want %v", got, want)
	}
	// Three monsters: every pair is listed.
	g.setField(0, unit(1, 1, StanceAttack, 1), unit(1, 1, StanceAttack, 1), unit(1, 1, StanceAttack, 1))
	for _, pair := range []string{"0,1", "0,2", "1,2"} {
		found := false
		for _, id := range summonIDs(g, 0) {
			if strings.HasSuffix(id, ":"+pair) {
				found = true
			}
		}
		if !found {
			t.Fatalf("pair %s missing in %v", pair, summonIDs(g, 0))
		}
	}
}

func TestSacrificeOnFullField(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{costCard("tribute1", 1, 0)}
	g.setField(0, unit(1, 1, StanceAttack, 1), unit(1, 1, StanceAttack, 1), unit(1, 1, StanceAttack, 1))
	acts := 0
	for _, a := range g.LegalActions(0) {
		if a.Type != ActSummon {
			continue
		}
		acts++
		if len(a.Sacrifice) != 1 || a.Sacrifice[0] != a.FieldIdx {
			t.Fatalf("%s: slot %d is still occupied after sacrificing %v", a.ID, a.FieldIdx, a.Sacrifice)
		}
	}
	if acts != 6 {
		t.Fatalf("want 6 summons (3 slots x 2 stances), got %v", summonIDs(g, 0))
	}
	// Listing order is hand, sacrifice set, slot, stance.
	wantIDs := []string{
		"summon:0:0:attack:0", "summon:0:0:defense:0",
		"summon:0:1:attack:1", "summon:0:1:defense:1",
		"summon:0:2:attack:2", "summon:0:2:defense:2",
	}
	if got := summonIDs(g, 0); !reflect.DeepEqual(got, wantIDs) {
		t.Fatalf("summon order %v, want %v", got, wantIDs)
	}
}

func TestSacrificeApplyOrder(t *testing.T) {
	f := &trigFake{}
	g := setup(t)
	g.effects = f
	g.hands[0] = []Card{costCard("tribute1", 1, 0)}
	grave := trigUnit("grave", "graveyard", 1, 1)
	g.setField(0, unit(1, 1, StanceAttack, 1), grave, nil)
	evs := mustApply(t, g, 0, "summon:0:1:attack:1")
	if u := g.fields[0][1]; u == nil || u.Card.ID != "tribute1" {
		t.Fatalf("slot 1 holds %+v", u)
	}
	if len(g.discard[0]) != 1 || g.discard[0][0].ID != "grave" {
		t.Fatalf("discard %+v", g.discard[0])
	}
	want := []EventType{EvSacrifice, EvSummon, EvEffect}
	if !reflect.DeepEqual(eventTypes(evs), want) {
		t.Fatalf("events %v, want %v", eventTypes(evs), want)
	}
	if s := evs[0]; s.Card == nil || s.Card.ID != "grave" || s.Slot == nil || *s.Slot != 1 || s.Player != 0 {
		t.Fatalf("sacrifice event %+v", s)
	}
	if evs[2].Detail != "graveyard" {
		t.Fatalf("effect detail %q", evs[2].Detail)
	}
	if !reflect.DeepEqual(f.graveyard, []string{"grave"}) || len(f.destroyed) != 0 {
		t.Fatalf("graveyard %v destroyed %v", f.graveyard, f.destroyed)
	}

	// A destroyed-trigger card fires nothing when sacrificed.
	f2 := &trigFake{}
	g = setup(t)
	g.effects = f2
	g.hands[0] = []Card{costCard("tribute1", 1, 0)}
	g.setField(0, trigUnit("slime", "destroyed", 1, 1))
	evs = mustApply(t, g, 0, "summon:0:0:defense:0")
	if len(f2.destroyed) != 0 || len(f2.graveyard) != 0 {
		t.Fatalf("destroyed %v graveyard %v", f2.destroyed, f2.graveyard)
	}
	if !reflect.DeepEqual(eventTypes(evs), []EventType{EvSacrifice, EvSummon}) {
		t.Fatalf("events %v", eventTypes(evs))
	}
	if len(g.discard[0]) != 1 || g.discard[0][0].ID != "slime" {
		t.Fatalf("discard %+v", g.discard[0])
	}

	// A token vanishes and fires nothing.
	f3 := &trigFake{}
	g = setup(t)
	g.effects = f3
	g.hands[0] = []Card{costCard("tribute1", 1, 0)}
	tok := trigUnit("imp_token", "graveyard", 1, 1)
	tok.Card.Token = true
	g.setField(0, tok)
	evs = mustApply(t, g, 0, "summon:0:0:attack:0")
	if len(g.discard[0]) != 0 || len(f3.graveyard) != 0 || len(f3.destroyed) != 0 {
		t.Fatalf("token: discard %+v graveyard %v destroyed %v", g.discard[0], f3.graveyard, f3.destroyed)
	}
	if !reflect.DeepEqual(eventTypes(evs), []EventType{EvSacrifice, EvSummon}) {
		t.Fatalf("events %v", eventTypes(evs))
	}
	for _, e := range evs {
		if e.Type == EvDestroy {
			t.Fatal("sacrifice emitted destroy")
		}
	}
}

// slotGrabber's Xuống mộ effect tries to put a token into a fixed slot.
type slotGrabber struct {
	slot int
	err  error
}

func (f *slotGrabber) Handles(string) bool                                            { return true }
func (f *slotGrabber) OnDestroyed(EffectAPI, PlayerID, Card)                          {}
func (f *slotGrabber) ChoiceOptions(EffectAPI, PlayerID, Card, string) []ChoiceOption { return nil }
func (f *slotGrabber) OnChoice(EffectAPI, PlayerID, Card, string, string)             {}
func (f *slotGrabber) OnKill(EffectAPI, PlayerID, Card)                               {}
func (f *slotGrabber) OnAttack(EffectAPI, PlayerID, Card) AttackMod                   { return AttackMod{} }
func (f *slotGrabber) OnCast(EffectAPI, PlayerID, Card)                               {}
func (f *slotGrabber) OnTurnEnd(EffectAPI, PlayerID, Card)                            {}
func (f *slotGrabber) OnActivate(EffectAPI, PlayerID, Card, string)                   {}

func (f *slotGrabber) OnGraveyard(api EffectAPI, owner PlayerID, _ Card) {
	f.err = api.SummonToken(owner, f.slot, StanceAttack, Card{ID: "imp_token", Name: "Imp", ATK: 1, DEF: 1})
}

func TestSacrificedEffectCannotTakeSlot(t *testing.T) {
	f := &slotGrabber{slot: 0}
	g := setup(t)
	g.effects = f
	g.hands[0] = []Card{costCard("tribute1", 1, 0)}
	g.setField(0, trigUnit("grave", "graveyard", 1, 1))
	mustApply(t, g, 0, "summon:0:0:attack:0")
	if f.err == nil {
		t.Fatal("token summon into the chosen slot succeeded")
	}
	if u := g.fields[0][0]; u == nil || u.Card.ID != "tribute1" {
		t.Fatalf("slot 0 holds %+v", u)
	}
}

func TestCombinedCost(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{costCard("both", 1, 3)}
	g.hp[0] = 3
	g.setField(0, unit(1, 1, StanceAttack, 1))
	if hasPrefixID(g, 0, "summon:") {
		t.Fatal("HP 3, cost 3: listed")
	}
	g.hp[0] = 4
	g.setField(0)
	if hasPrefixID(g, 0, "summon:") {
		t.Fatal("no monster to sacrifice: listed")
	}
	g.setField(0, unit(1, 1, StanceAttack, 1))
	evs := mustApply(t, g, 0, "summon:0:0:attack:0")
	if g.hp[0] != 1 {
		t.Fatalf("hp %d", g.hp[0])
	}
	if !reflect.DeepEqual(eventTypes(evs), []EventType{EvCost, EvSacrifice, EvSummon}) {
		t.Fatalf("events %v", eventTypes(evs))
	}
	if len(g.discard[0]) != 1 {
		t.Fatalf("discard %+v", g.discard[0])
	}
}

func TestCostedSummonUsesTurnSummon(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{costCard("tribute1", 1, 0), {ID: "free"}}
	g.setField(0, unit(1, 1, StanceAttack, 1))
	mustApply(t, g, 0, "summon:0:0:attack:0")
	if hasPrefixID(g, 0, "summon:") {
		t.Fatalf("second summon listed: %v", summonIDs(g, 0))
	}
}
