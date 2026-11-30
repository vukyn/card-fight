package effects

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

const (
	forestGuardianText = "sacrifice this card, heal 4 HP."
	treantText         = "sacrifice 1 of your other monsters, heal HP equal to its DEF."
)

// payer is a plain unit that costs hp HP to summon, so a game reaches seat 0's Main 1 with its
// HP below the cap without any battle (the shipped cards that cost HP are not needed).
func payer(id string, def, hp int) engine.Card {
	return engine.Card{ID: id, Name: strings.ToUpper(id[:1]) + id[1:], ATK: 1, DEF: def, Cost: engine.Cost{HP: hp}}
}

// healGame plays seat 0's first two turns: moves (seat 0 turn 1 and 3 summons) with seat 1 passing,
// stopping in seat 0's Main 1 of turn 3. The deck holds the cards in front, Ogres after.
func healGame(t *testing.T, r *Runner, front []engine.Card, moves func(p *play)) *engine.Game {
	t.Helper()
	d := slices.Clone(front)
	for len(d) < 10 {
		d = append(d, ogre)
	}
	return elfGame(t, r, d, cardsOf(brute, 10), 30, moves, always)
}

// afterPayer: turn 1 summons first (slot 0), turn 3 summons second (slot 1).
func afterPayer(first, second string) func(p *play) {
	return func(p *play) {
		p.summon(0, first, 0)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		p.summon(0, second, 1)
	}
}

func hpOf(g *engine.Game) int { return g.View(0).Me.HP }

func eventTypes(evs []engine.Event) []engine.EventType {
	var out []engine.EventType
	for _, e := range evs {
		out = append(out, e.Type)
	}
	return out
}

func healAmount(evs []engine.Event) (int, bool) {
	for _, e := range evs {
		if e.Type == engine.EvHeal {
			return e.Amount, true
		}
	}
	return 0, false
}

func TestHealersTextMatchesData(t *testing.T) {
	pool, r := loadReal(t)
	for id, want := range map[string]string{"forest_guardian": forestGuardianText, "treant": treantText} {
		c := pool[id]
		w := []engine.Effect{{Trigger: "per_turn", Text: want}}
		if !slices.Equal(c.Effects, w) || !r.Handles(id) {
			t.Fatalf("%s effects %+v handled %v", id, c.Effects, r.Handles(id))
		}
	}
}

func TestForestGuardianHeals4(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	g := healGame(t, r, []engine.Card{payer("payer", 1, 5), pool["forest_guardian"]}, afterPayer("payer", "forest_guardian"))
	if hpOf(g) != 25 {
		t.Fatalf("hp %d before, want 25", hpOf(g))
	}
	mustApply(t, g, 0, "activate:field:1")
	d := g.View(0).Decision
	want := []engine.ChoiceOption{{ID: "heal", Label: "Hiến tế, hồi 4 HP", LabelEN: "Sacrifice, heal 4 HP"}, {ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}
	if d == nil || d.Private || !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("decision %+v", d)
	}
	evs := mustApply(t, g, 0, "choose:heal")
	v := g.View(0)
	if n, ok := healAmount(evs); !ok || n != 4 || v.Me.HP != 29 {
		t.Fatalf("heal %d (%v), hp %d, want 4 and 29", n, ok, v.Me.HP)
	}
	if v.Me.Field[1] != nil || len(v.Me.Discard) != 1 || v.Me.Discard[0].ID != "forest_guardian" {
		t.Fatalf("field[1] %v, discard %+v: want the Guardian in the graveyard", v.Me.Field[1], v.Me.Discard)
	}
	if !slices.Contains(eventTypes(evs), engine.EvSacrifice) || l.text() != "" {
		t.Fatalf("events %v log %q", eventTypes(evs), l.text())
	}
}

func TestForestGuardianPartialHealAt28(t *testing.T) {
	pool, r := loadReal(t)
	g := healGame(t, r, []engine.Card{payer("payer", 1, 2), pool["forest_guardian"]}, afterPayer("payer", "forest_guardian"))
	if hpOf(g) != 28 {
		t.Fatalf("hp %d before, want 28", hpOf(g))
	}
	mustApply(t, g, 0, "activate:field:1")
	evs := mustApply(t, g, 0, "choose:heal")
	if n, ok := healAmount(evs); !ok || n != 2 || hpOf(g) != 30 {
		t.Fatalf("heal %d (%v), hp %d, want 2 and 30", n, ok, hpOf(g))
	}
}

func TestForestGuardianGateFullHP(t *testing.T) {
	pool, r := loadReal(t)
	g := healGame(t, r, []engine.Card{pool["forest_guardian"]}, func(p *play) { p.summon(0, "forest_guardian", 0) })
	if hpOf(g) != 30 || legalHas(g, "activate:field:0") {
		t.Fatalf("hp %d, activation listed at full HP: %v", hpOf(g), legalHas(g, "activate:field:0"))
	}
}

func TestForestGuardianSkip(t *testing.T) {
	pool, r := loadReal(t)
	g := healGame(t, r, []engine.Card{payer("payer", 1, 5), pool["forest_guardian"]}, afterPayer("payer", "forest_guardian"))
	mustApply(t, g, 0, "activate:field:1")
	evs := mustApply(t, g, 0, "choose:skip")
	v := g.View(0)
	if _, ok := healAmount(evs); ok || v.Me.HP != 25 || v.Me.Field[1] == nil || len(v.Me.Discard) != 0 || v.Decision != nil {
		t.Fatalf("skip changed things: hp %d, field %v, discard %d, decision %+v, events %v", v.Me.HP, v.Me.Field[1] != nil, len(v.Me.Discard), v.Decision, eventTypes(evs))
	}
}

func TestTreantOptionsListOtherUnits(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["treant"]
	api := &recAPI{selfSlot: 1, ownField: []engine.FieldUnit{
		{Slot: 0, ID: "a", Name: "Alpha", DEF: 3},
		{Slot: 1, ID: "treant", Name: "Treant", DEF: 7},
		{Slot: 2, ID: "slime_token", Name: "Baby Slime", DEF: 1},
	}}
	got := r.ChoiceOptions(api, 0, card, "per_turn")
	want := []engine.ChoiceOption{
		{ID: "slot:0", Label: "Alpha (DEF 3)", LabelEN: "Alpha (DEF 3)", Card: "a"},
		{ID: "slot:2", Label: "Baby Slime (DEF 1)", LabelEN: "Baby Slime (DEF 1)", Card: "slime_token"},
		{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("options %+v, want %+v", got, want)
	}
}

func TestTreantHealsSacrificedDEF(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	g := healGame(t, r, []engine.Card{payer("payer", 3, 5), pool["treant"]}, afterPayer("payer", "treant"))
	mustApply(t, g, 0, "activate:field:1")
	d := g.View(0).Decision
	if d == nil || d.Private || len(d.Options) != 2 || d.Options[0].ID != "slot:0" || d.Options[0].Label != "Payer (DEF 3)" {
		t.Fatalf("decision %+v", d)
	}
	evs := mustApply(t, g, 0, "choose:slot:0")
	v := g.View(0)
	if n, ok := healAmount(evs); !ok || n != 3 || v.Me.HP != 28 {
		t.Fatalf("heal %d (%v), hp %d, want 3 and 28", n, ok, v.Me.HP)
	}
	if v.Me.Field[0] != nil || v.Me.Field[1] == nil || len(v.Me.Discard) != 1 || v.Me.Discard[0].ID != "payer" || l.text() != "" {
		t.Fatalf("field %v/%v discard %+v log %q", v.Me.Field[0] != nil, v.Me.Field[1] != nil, v.Me.Discard, l.text())
	}
}

func TestTreantSacrificesPhoenixThroughUndying(t *testing.T) {
	pool, r := loadReal(t)
	phoenix := pool["phoenix_warrior"]
	if phoenix.Undying != 2 {
		t.Fatalf("phoenix undying %d, want 2", phoenix.Undying)
	}
	phoenix.Cost = engine.Cost{HP: 10} // the shipped Hiến tế 2 would need two units first
	g := healGame(t, r, []engine.Card{phoenix, pool["treant"]}, afterPayer("phoenix_warrior", "treant"))
	if hpOf(g) != 20 {
		t.Fatalf("hp %d before, want 20", hpOf(g))
	}
	mustApply(t, g, 0, "activate:field:1")
	evs := mustApply(t, g, 0, "choose:slot:0")
	v := g.View(0)
	if v.Me.Field[0] != nil || len(v.Me.Discard) != 1 || v.Me.Discard[0].ID != "phoenix_warrior" || v.Me.HP != 26 {
		t.Fatalf("field %v discard %+v hp %d, want the Phoenix sacrificed and 26 HP", v.Me.Field[0] != nil, v.Me.Discard, v.Me.HP)
	}
	for _, e := range evs {
		if e.Type == "protect" || e.Type == engine.EvDestroy {
			t.Fatalf("event %s: Bất tử must not stop a sacrifice, nor is it a destroy", e.Type)
		}
	}
}

func TestTreantSacrificesToken(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	d0 := []engine.Card{pool["slime"], pool["treant"]}
	for len(d0) < 10 {
		d0 = append(d0, ogre)
	}
	// Turn 1: Slime. Turn 2: a Brute destroys it; the answer summons a Baby Slime in slot 0.
	g := elfGame(t, r, d0, cardsOf(brute, 10), 30, func(p *play) {
		p.summon(0, "slime", 0)
		p.do(0, "end_turn")
		p.summon(1, "brute", 0)
		p.do(1, "to_battle")
		p.do(1, "attack:0:0")
		p.do(0, "choose:summon")
		p.place(0, 0, engine.StanceAttack)
		p.do(1, "end_turn")
		p.summon(0, "treant", 1)
	}, always)
	before := hpOf(g)
	if before >= 30 || g.View(0).Me.Field[0] == nil || !g.View(0).Me.Field[0].Card.Token {
		t.Fatalf("hp %d, slot 0 %+v: want a token and HP below the cap", before, g.View(0).Me.Field[0])
	}
	mustApply(t, g, 0, "activate:field:1")
	d := g.View(0).Decision
	if d == nil || d.Options[0].Label != "Baby Slime (DEF 1)" {
		t.Fatalf("decision %+v", d)
	}
	graveBefore := len(g.View(0).Me.Discard)
	evs := mustApply(t, g, 0, "choose:slot:0")
	v := g.View(0)
	if n, ok := healAmount(evs); !ok || n != 1 || v.Me.HP != before+1 {
		t.Fatalf("heal %d (%v), hp %d -> %d, want +1", n, ok, before, v.Me.HP)
	}
	if v.Me.Field[0] != nil || len(v.Me.Discard) != graveBefore || l.text() != "" {
		t.Fatalf("token left a card in the graveyard or stayed: field %v discard %d -> %d log %q", v.Me.Field[0] != nil, graveBefore, len(v.Me.Discard), l.text())
	}
}

// The sacrificed Goblin Scout's Xuống mộ fires once the Treant's hook has finished (RUL-018 OC1):
// sacrifice, then the heal, then its effect and draw. (No shipped Xuống mộ offers a decision, so the "decision opens
// after the Treant decision closes" case has no real card to run on.)
func TestTreantSacrificedGraveyardEffectFires(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	scout := pool["goblin_scout"]
	scout.Cost = engine.Cost{HP: 5}
	g := healGame(t, r, []engine.Card{scout, pool["treant"]}, afterPayer("goblin_scout", "treant"))
	handBefore := len(g.View(0).Me.Hand)
	mustApply(t, g, 0, "activate:field:1")
	evs := mustApply(t, g, 0, "choose:slot:0")
	index := func(f func(e engine.Event) bool) int { return slices.IndexFunc(evs, f) }
	iSac := index(func(e engine.Event) bool { return e.Type == engine.EvSacrifice })
	iEff := index(func(e engine.Event) bool { return e.Type == engine.EvEffect && e.Detail == "graveyard" })
	iDraw := index(func(e engine.Event) bool { return e.Type == engine.EvDraw })
	iHeal := index(func(e engine.Event) bool { return e.Type == engine.EvHeal })
	if iSac < 0 || iEff < 0 || iDraw < 0 || iHeal < 0 || !(iSac < iHeal && iHeal < iEff && iEff < iDraw) {
		t.Fatalf("order sacrifice %d, effect %d, draw %d, heal %d in %v", iSac, iEff, iDraw, iHeal, eventTypes(evs))
	}
	v := g.View(0)
	if len(v.Me.Hand) != handBefore+1 || v.Me.HP != 26 {
		t.Fatalf("hand %d -> %d, hp %d", handBefore, len(v.Me.Hand), v.Me.HP)
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

func TestTreantGateNoOtherUnit(t *testing.T) {
	pool, r := loadReal(t)
	api := &recAPI{hp: 20, maxHP: 30, ownField: []engine.FieldUnit{{Slot: 1, ID: "treant", Name: "Treant", DEF: 7}}}
	if r.CanActivate(api, 0, pool["treant"]) {
		t.Fatal("gate true with only the Treant on the field")
	}
	api.ownField = append(api.ownField, engine.FieldUnit{Slot: 0, ID: "a", Name: "A", DEF: 1})
	if !r.CanActivate(api, 0, pool["treant"]) {
		t.Fatal("gate false with another own unit and missing HP")
	}
}

func TestTreantGateFullHP(t *testing.T) {
	pool, r := loadReal(t)
	api := &recAPI{hp: 30, maxHP: 30, ownField: []engine.FieldUnit{{Slot: 0, ID: "a", Name: "A", DEF: 1}, {Slot: 1, ID: "treant", Name: "Treant", DEF: 7}}}
	if r.CanActivate(api, 0, pool["treant"]) {
		t.Fatal("gate true at full HP")
	}
}

// The chosen unit left between the options and the answer: the script error closes the
// decision with no heal.
func TestTreantChosenUnitGone(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	api := &recAPI{selfSlot: 1, sacrificeSlotErr: errors.New("slot 0 is empty")}
	r.OnChoice(api, 0, pool["treant"], "per_turn", "slot:0")
	if len(api.healed) != 0 || !strings.Contains(l.text(), "sacrifice") {
		t.Fatalf("healed %v log %q", api.healed, l.text())
	}
	// And a printed DEF of 0 heals nothing.
	api = &recAPI{selfSlot: 1, sacrificeDEF: 0}
	r.OnChoice(api, 0, pool["treant"], "per_turn", "slot:0")
	if len(api.healed) != 0 || len(api.slotSacrificed) != 1 {
		t.Fatalf("healed %v sacrificed %v", api.healed, api.slotSacrificed)
	}
}
