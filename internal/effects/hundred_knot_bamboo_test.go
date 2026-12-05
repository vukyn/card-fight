package effects

import (
	"reflect"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// RUL-022: Hundred-Knot Bamboo (Khắc nhập), Lua API v49.

const bambooText = "Merge: combine 2 of your monsters into 1 in the first monster's slot, their ATK and DEF added together."

func TestHundredKnotBambooData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	c, m := pool["hundred_knot_bamboo"], meta["hundred_knot_bamboo"]
	if c.Name != "Hundred-Knot Bamboo" || m.NameVI != "Cây Tre Trăm Đốt" || m.Series.Code != "MYT" || m.No != 23 || m.Rarity != "epic" ||
		c.Faction != "lac_hong" || !c.IsSpell() || c.Spell != engine.SpellInstant || !r.Handles("hundred_knot_bamboo") {
		t.Fatalf("card %+v meta %+v", c, m)
	}
	if !slices.Equal(c.Effects, []engine.Effect{{Trigger: cards.TriggerCast, Text: bambooText}}) {
		t.Fatalf("effects %+v", c.Effects)
	}
	if got := m.ViResolved.Effects[0]; got != "Khắc nhập: gộp 2 quái của bạn thành 1 trong ô quái thứ nhất, ATK và DEF cộng lại." {
		t.Fatalf("vietnamese text %q", got)
	}
	var styles []string
	for _, p := range m.Printings {
		styles = append(styles, p.Style+":"+p.Image)
	}
	if !reflect.DeepEqual(styles, []string{"normal:hundred_knot_bamboo.webp", "foil:hundred_knot_bamboo.webp"}) {
		t.Fatalf("printings %v", styles)
	}
}

func TestHundredKnotBambooGate(t *testing.T) {
	pool, r := loadReal(t)
	bamboo := pool["hundred_knot_bamboo"]
	one := []engine.FieldUnit{{Slot: 0, ID: "a", Name: "A"}}
	two := append(slices.Clone(one), engine.FieldUnit{Slot: 1, ID: "b", Name: "B"})
	if r.CanCast(&recAPI{}, 0, bamboo) || r.CanCast(&recAPI{ownField: one}, 0, bamboo) {
		t.Fatal("castable with fewer than two units")
	}
	merged := []engine.FieldUnit{{Slot: 0, ID: "a", Name: "A", Merged: true}, {Slot: 1, ID: "b", Name: "B"}}
	if r.CanCast(&recAPI{ownField: merged}, 0, bamboo) {
		t.Fatal("castable with only one unmerged unit")
	}
	if !r.CanCast(&recAPI{ownField: two}, 0, bamboo) {
		t.Fatal("not castable with two unmerged units")
	}
}

func TestHundredKnotBambooSteps(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	bamboo := pool["hundred_knot_bamboo"]
	field := []engine.FieldUnit{
		{Slot: 0, ID: "a", Name: "A"},
		{Slot: 1, ID: "b", Name: "B", Merged: true},
		{Slot: 3, ID: "c_token", Name: "C"},
		{Slot: 4, ID: "d", Name: "D"},
	}
	api := &recAPI{ownField: field}
	r.OnCast(api, 0, bamboo)
	if len(api.offered) != 1 || api.offered[0].step != "top" || api.offered[0].private {
		t.Fatalf("offers %+v, want one public top step", api.offered)
	}
	api.step = "top"
	got := r.ChoiceOptions(api, 0, bamboo, cards.TriggerCast)
	want := []engine.ChoiceOption{
		{ID: "slot:0", Label: "A (ô 1)", LabelEN: "A (slot 1)", Card: "a"},
		{ID: "slot:3", Label: "C (ô 4)", LabelEN: "C (slot 4)", Card: "c_token"},
		{ID: "slot:4", Label: "D (ô 5)", LabelEN: "D (slot 5)", Card: "d"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("top options %+v, want %+v (no skip, no merged unit)", got, want)
	}
	r.OnChoice(api, 0, bamboo, cards.TriggerCast, "slot:3")
	if len(api.offered) != 2 || api.offered[1].step != "material:3" || api.offered[1].private || len(api.merged) != 0 {
		t.Fatalf("offers %+v merged %v", api.offered, api.merged)
	}
	api.step = "material:3"
	got = r.ChoiceOptions(api, 0, bamboo, cards.TriggerCast)
	want = []engine.ChoiceOption{want[0], want[2]}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("material options %+v, want %+v (not the top)", got, want)
	}
	r.OnChoice(api, 0, bamboo, cards.TriggerCast, "slot:4")
	if !slices.Equal(api.merged, []string{"3:4"}) || l.text() != "" {
		t.Fatalf("merged %v log %q", api.merged, l.text())
	}
}

// TestHundredKnotBambooInGame: seat 0 keeps Sprout (2/2) in slot 0 and merges Bulwark (1/3) from
// slot 1 under it: slot 1 empties and the unit reads 3/5 in the view.
func TestHundredKnotBambooInGame(t *testing.T) {
	g := spellDuel(t, shipped(t, "hundred_knot_bamboo", "sprout", "bulwark"), []engine.Card{ogre})
	playHand(t, g, 0, "sprout", "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn")
	playHand(t, g, 0, "bulwark", "summon:%d:1:attack")
	playHand(t, g, 0, "hundred_knot_bamboo", "cast:%d")
	d := g.View(0).Decision
	if d == nil || d.Private || d.Window != "" || len(d.Options) != 2 || d.Options[0].ID != "slot:0" || d.Options[1].ID != "slot:1" {
		t.Fatalf("top decision %+v", d)
	}
	mustApply(t, g, 0, "choose:slot:0")
	d = g.View(0).Decision
	if d == nil || d.Private || len(d.Options) != 1 || d.Options[0].ID != "slot:1" || d.Options[0].Card != "bulwark" {
		t.Fatalf("material decision %+v", d)
	}
	evs := mustApply(t, g, 0, "choose:slot:1")
	if !slices.ContainsFunc(evs, func(e engine.Event) bool {
		return e.Type == engine.EvMerge && e.Card.ID == "sprout" && *e.Slot == 0 && e.Target.ID == "bulwark" && *e.TargetSlot == 1
	}) {
		t.Fatalf("no merge event in %+v", evs)
	}
	field := g.View(0).Me.Field
	if field[1] != nil || field[0] == nil || field[0].Material == nil || field[0].Material.ID != "bulwark" {
		t.Fatalf("field %+v", field)
	}
	if unitATK(field[0]) != 3 || field[0].Card.DEF+field[0].DEFAura != 5 {
		t.Fatalf("unit reads %d/%d, want 3/5", unitATK(field[0]), field[0].Card.DEF+field[0].DEFAura)
	}
	// Both are merged, so a second cast is no longer legal even with a copy in hand.
	if legalHasPrefix(g, "cast:") {
		t.Fatal("a cast is still legal with one merged unit")
	}
}
