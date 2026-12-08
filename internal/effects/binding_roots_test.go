package effects

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

const bindingRootsText = "Choose 1 of the opponent's monsters: it cannot attack during the opponent's next turn."

func TestBindingRootsTextMatchesData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	c, ok := pool["binding_roots"]
	if !ok {
		t.Fatal("binding_roots is not in the pool")
	}
	m := meta["binding_roots"]
	if c.Name != "Binding Roots" || m.NameVI != "Rễ Quấn" || m.No != 37 || m.Rarity != "rare" || c.Faction != "forest" || !c.IsSpell() || c.Spell != engine.SpellInstant {
		t.Fatalf("card %+v meta %+v", c, m)
	}
	if !slices.Equal(c.Effects, []engine.Effect{{Trigger: cards.TriggerCast, Text: bindingRootsText}}) || !r.Handles("binding_roots") {
		t.Fatalf("effects %+v handled %v", c.Effects, r.Handles("binding_roots"))
	}
}

func TestBindingRootsGate(t *testing.T) {
	pool, r := loadReal(t)
	roots := pool["binding_roots"]
	if r.CanCast(&recAPI{}, 0, roots) {
		t.Fatal("castable with no opponent unit")
	}
	locked := []engine.FieldUnit{{Slot: 0, ID: "ogre", Name: "Ogre", AttackLocked: true}, {Slot: 2, ID: "ogre", Name: "Ogre", AttackLocked: true}}
	if r.CanCast(&recAPI{oppField: locked}, 0, roots) {
		t.Fatal("castable when every opponent unit is already locked")
	}
	if !r.CanCast(&recAPI{oppField: append(locked, engine.FieldUnit{Slot: 1, ID: "slime_token", Name: "Baby Slime"})}, 0, roots) {
		t.Fatal("not castable beside an unlocked token")
	}
}

func TestBindingRootsOptions(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	roots := pool["binding_roots"]
	api := &recAPI{oppField: []engine.FieldUnit{
		{Slot: 0, ID: "ogre", Name: "Ogre", AttackLocked: true},
		{Slot: 2, ID: "bruiser", Name: "Bruiser"},
		{Slot: 3, ID: "slime_token", Name: "Baby Slime"},
	}}
	r.OnCast(api, 0, roots)
	if len(api.offered) != 1 || api.offered[0].private {
		t.Fatalf("offers %+v, want one public decision", api.offered)
	}
	got := r.ChoiceOptions(api, 0, roots, cards.TriggerCast)
	want := []engine.ChoiceOption{{ID: "slot:2", Label: "Bruiser (ô 3)", LabelEN: "Bruiser (slot 3)", Card: "bruiser"}, {ID: "slot:3", Label: "Baby Slime (ô 4)", LabelEN: "Baby Slime (slot 4)", Card: "slime_token"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("options %+v, want %+v (no skip, no locked unit)", got, want)
	}
	r.OnChoice(api, 0, roots, cards.TriggerCast, "slot:2")
	if !slices.Equal(api.locked, []int{2}) || l.text() != "" {
		t.Fatalf("locked %v log %q", api.locked, l.text())
	}
}

// TestBindingRootsInGame: seat 0 locks seat 1's Ogre in turn 3; the Ogre has no attack in turn 4
// and attacks again in turn 6.
func TestBindingRootsInGame(t *testing.T) {
	// EFX-051: two copies, so the real gate (can_cast over the engine's OppField) is checked after the lock.
	g := spellDuel(t, shipped(t, "binding_roots", "binding_roots"), []engine.Card{ogre})
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "ogre", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")

	playHand(t, g, 0, "binding_roots", "cast:%d")
	d := g.View(0).Decision
	if d == nil || d.Private || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{{ID: "slot:0", Label: "Ogre (ô 1)", LabelEN: "Ogre (slot 1)", Card: "ogre"}}) {
		t.Fatalf("decision %+v", d)
	}
	evs := mustApply(t, g, 0, "choose:slot:0")
	if !slices.ContainsFunc(evs, func(e engine.Event) bool {
		return e.Type == engine.EvLock && e.Player == 1 && e.Slot != nil && *e.Slot == 0 && e.Card != nil && e.Card.ID == "ogre"
	}) {
		t.Fatalf("no lock event in %+v", evs)
	}
	// The second copy is still in hand, but the only enemy unit is locked: the gate closes it.
	second := handOf(g, 0, "binding_roots")
	if second < 0 {
		t.Fatal("the second Binding Roots is not in hand")
	}
	if legalHasPrefix(g, "cast:"+strconv.Itoa(second)) {
		t.Fatalf("the second copy is castable with the only Ogre locked: %v", actionIDs(g.LegalActions(0)))
	}
	mustApply(t, g, 0, "end_turn")

	mustApply(t, g, 1, "to_battle")
	if ids := attackIDs(g, 1); len(ids) != 0 {
		t.Fatalf("turn 4: the locked Ogre attacks %v", ids)
	}
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "to_battle")
	if ids := attackIDs(g, 1); len(ids) == 0 {
		t.Fatal("turn 6: the Ogre still cannot attack")
	}
}

func attackIDs(g *engine.Game, p engine.PlayerID) []string {
	var out []string
	for _, id := range actionIDs(g.LegalActions(p)) {
		if strings.HasPrefix(id, "attack:") {
			out = append(out, id)
		}
	}
	return out
}
