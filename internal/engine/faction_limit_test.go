package engine

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// EFX-085: a continuous spell with faction_limit limits every field's monsters by faction while it
// stands (one_each: 1 per faction, faction-less free; one_faction: one faction per field,
// faction-less counted as its own), and purges each side over the limit when it lands.

func limitSpell(limit string) Card {
	return Card{ID: "lim_" + limit, Name: "Limit " + limit, Type: CardTypeSpell, Spell: SpellContinuous,
		Text: "Tồn tại 5 lượt.", Continuous: ContinuousStats{Turns: 5, FactionLimit: limit}}
}

func facCard(id, faction string) Card {
	return Card{ID: id, Name: id, ATK: 1, DEF: 1, Faction: faction}
}

func facUnit(id, faction string) *Unit {
	return &Unit{Card: facCard(id, faction), Stance: StanceAttack, SummonedTurn: 1}
}

// summonable reports whether hand card h has any summon action for seat 0.
func summonable(g *Game, h int) bool {
	return slices.ContainsFunc(legalIDs(g, 0), func(id string) bool { return strings.HasPrefix(id, fmt.Sprintf("summon:%d:", h)) })
}

func TestFactionLimitOneEachBlocksSummons(t *testing.T) {
	g := setup(t)
	g.setField(0, facUnit("gob", "goblin"))
	g.hands[0] = []Card{facCard("gob2", "goblin"), facCard("drg", "dragon"), facCard("merc", "")}
	if !summonable(g, 0) {
		t.Fatal("no limit yet: the second goblin must be summonable")
	}
	g.spells[1][0] = &SpellSlot{Card: limitSpell(FactionLimitOneEach), EquipTo: -1, TurnsLeft: 5} // the opponent's spell limits both sides
	if summonable(g, 0) || !summonable(g, 1) || !summonable(g, 2) {
		t.Fatalf("legal %v: want the second goblin refused, the dragon and the faction-less card allowed", legalIDs(g, 0))
	}
	g.spells[1][0].Pending = true
	if !summonable(g, 0) {
		t.Fatal("a pending spell must not limit")
	}
}

func TestFactionLimitOneFactionBlocksSummons(t *testing.T) {
	g := setup(t)
	g.setField(0, facUnit("gob", "goblin"))
	g.hands[0] = []Card{facCard("gob2", "goblin"), facCard("drg", "dragon"), facCard("merc", "")}
	g.spells[0][0] = &SpellSlot{Card: limitSpell(FactionLimitOneFaction), EquipTo: -1, TurnsLeft: 5}
	if !summonable(g, 0) || summonable(g, 1) || summonable(g, 2) {
		t.Fatalf("legal %v: want only the goblin", legalIDs(g, 0))
	}
	g.setField(0, facUnit("merc0", ""))
	if summonable(g, 0) || summonable(g, 1) || !summonable(g, 2) {
		t.Fatalf("legal %v: faction-less is its own faction, want only the faction-less card", legalIDs(g, 0))
	}
}

func TestFactionLimitOneEachPurgesWhenItLands(t *testing.T) {
	g := setup(t)
	g.setField(0, facUnit("gobA", "goblin"), facUnit("gobB", "goblin"), facUnit("drg", "dragon"))
	g.setField(1, facUnit("kniA", "knight"), facUnit("kniB", "knight"), facUnit("merc", ""))
	g.hands[0] = []Card{limitSpell(FactionLimitOneEach)}
	mustApply(t, g, 0, "cast:0")
	d := g.decision
	if d == nil || d.Window != "purge" || d.Decider != 0 || d.Card.ID != "lim_one_each" {
		t.Fatalf("decision %+v, want the caster's purge first", d)
	}
	if got := legalIDs(g, 0); !equalStrings(got, []string{"choose:slot:0", "choose:slot:1"}) {
		t.Fatalf("caster options %v, want the two goblins", got)
	}
	mustApply(t, g, 0, "choose:slot:0")
	if g.fields[0][0] != nil || g.fields[0][1] == nil || len(g.discard[0]) != 1 || g.discard[0][0].ID != "gobA" {
		t.Fatalf("caster field %v discard %v", fieldIDs(g, 0), g.discard[0])
	}
	d = g.decision
	if d == nil || d.Window != "purge" || d.Decider != 1 {
		t.Fatalf("decision %+v, want the opponent's purge", d)
	}
	if got := legalIDs(g, 1); !equalStrings(got, []string{"choose:slot:0", "choose:slot:1"}) {
		t.Fatalf("opponent options %v, want the two knights", got)
	}
	mustApply(t, g, 1, "choose:slot:1")
	if g.decision != nil || g.fields[1][1] != nil || g.fields[1][2] == nil {
		t.Fatalf("decision %+v, opponent field %v", g.decision, fieldIDs(g, 1))
	}
}

func TestFactionLimitOneFactionPurgesUntilOne(t *testing.T) {
	g := setup(t)
	g.setField(0, facUnit("gob", "goblin"), facUnit("drg", "dragon"), facUnit("merc", ""))
	g.hands[0] = []Card{limitSpell(FactionLimitOneFaction)}
	mustApply(t, g, 0, "cast:0")
	for step := 0; step < 2; step++ {
		if d := g.decision; d == nil || d.Window != "purge" || d.Decider != 0 {
			t.Fatalf("step %d: decision %+v", step, d)
		}
		ids := legalIDs(g, 0)
		if len(ids) != 3-step || slices.Contains(ids, "choose:skip") {
			t.Fatalf("step %d: options %v, want every monster and no skip", step, ids)
		}
		mustApply(t, g, 0, ids[0])
	}
	if g.decision != nil || len(g.discard[0]) != 2 {
		t.Fatalf("decision %+v, discard %v", g.decision, g.discard[0])
	}
}

// A token counts as faction-less whatever its faction: free under one_each, one group with the
// faction-less monsters under one_faction.
func TestFactionLimitTokensAreFactionless(t *testing.T) {
	g := setup(t)
	tok := facUnit("tok", "goblin")
	tok.Card.Token = true
	g.setField(0, facUnit("gob", "goblin"), tok)
	if got := g.purgeSlots(0, FactionLimitOneEach); got != nil {
		t.Errorf("one_each purge %v, want none: the token is free", got)
	}
	if got := g.purgeSlots(0, FactionLimitOneFaction); len(got) != 2 {
		t.Errorf("one_faction purge %v, want both: goblin and the faction-less token", got)
	}
	g.setField(0, facUnit("merc", ""), tok)
	if got := g.purgeSlots(0, FactionLimitOneFaction); got != nil {
		t.Errorf("one_faction purge %v, want none: the token counts with the faction-less", got)
	}
}
