package engine

import (
	"slices"
	"strings"
	"testing"
)

// RUL-031: a hand monster Special Summoned onto the opponent's field, under their control, by
// sacrificing N of their monsters. Owner decisions 2026-12-06: no use of the turn's summon, the
// summoner picks the stance, no opp_summon window, the sacrificed cards' Xuống mộ fire.

func serpent(n int) Card {
	return Card{ID: "serpent", Name: "Serpent", ATK: 5, DEF: 6, SummonOpp: &SummonOpp{Sacrifice: n}}
}

func summonOppIDs(g *Game, p PlayerID) []string {
	var out []string
	for _, a := range g.LegalActions(p) {
		if a.Type == ActSummonOpp {
			out = append(out, a.ID)
		}
	}
	return out
}

func TestSummonOppListing(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{serpent(1)}
	if ids := summonOppIDs(g, 0); len(ids) != 0 {
		t.Fatalf("no opponent monster: %v", ids)
	}
	g.setField(1, unit(1, 1, StanceAttack, 1), nil, unit(2, 2, StanceDefense, 1))
	got := summonOppIDs(g, 0)
	want := []string{
		"summon_opp:0:0:attack:0", "summon_opp:0:0:defense:0", "summon_opp:0:1:attack:0", "summon_opp:0:1:defense:0",
		"summon_opp:0:1:attack:2", "summon_opp:0:1:defense:2", "summon_opp:0:2:attack:2", "summon_opp:0:2:defense:2",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("ids\n got %v\nwant %v", got, want)
	}
	a, ok := findAction(g, 0, "summon_opp:0:1:defense:2")
	if !ok || a.HandIdx != 0 || a.FieldIdx != 1 || a.Stance != StanceDefense || !slices.Equal(a.Sacrifice, []int{2}) {
		t.Fatalf("action %+v", a)
	}
	// Two needed, two there: one set, three target slots.
	g.hands[0] = []Card{serpent(2)}
	if ids := summonOppIDs(g, 0); len(ids) != 6 || !strings.HasSuffix(ids[0], ":0,2") {
		t.Fatalf("sacrifice 2: %v", ids)
	}
	g.hands[0] = []Card{serpent(3)}
	if ids := summonOppIDs(g, 0); len(ids) != 0 {
		t.Fatalf("sacrifice 3 with 2 monsters: %v", ids)
	}
}

func TestSummonOppNotGatedBySummonedAndOnlyOnOwnTurn(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{serpent(1)}
	g.setField(1, unit(1, 1, StanceAttack, 1))
	g.summoned = true
	if len(summonOppIDs(g, 0)) == 0 {
		t.Fatal("the turn's summon used: summon_opp must still be legal")
	}
	g.hands[1] = []Card{serpent(1)}
	g.setField(0, unit(1, 1, StanceAttack, 1))
	if ids := summonOppIDs(g, 1); len(ids) != 0 {
		t.Fatalf("the opponent's turn: %v", ids)
	}
	g.forcePhase(PhaseBattle)
	if ids := summonOppIDs(g, 0); len(ids) != 0 {
		t.Fatalf("battle phase: %v", ids)
	}
}

func TestSummonOppApply(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{serpent(2), {ID: "keep", Name: "Keep"}}
	tok := unit(0, 1, StanceDefense, 1)
	tok.Card.Token = true
	guard := unit(3, 3, StanceAttack, 1)
	guard.Card.ID, guard.Card.Undying = "guard", 1
	g.setField(1, guard, tok)
	evs := mustApply(t, g, 0, "summon_opp:0:1:defense:0,1")
	u := g.fields[1][1]
	if u == nil || u.Card.ID != "serpent" || !u.Foreign || u.Stance != StanceDefense || u.SummonedTurn != g.turn {
		t.Fatalf("placed %+v", u)
	}
	if g.fields[1][0] != nil || occupied(g, 1) != 1 {
		t.Fatal("the sacrificed units are still on the field")
	}
	if g.summoned {
		t.Fatal("summon_opp used the turn's summon")
	}
	if len(g.hands[0]) != 1 || g.hands[0][0].ID != "keep" {
		t.Fatalf("hand %v", g.hands[0])
	}
	// The guard (Bất tử ignored) went to its owner's graveyard; the token vanished.
	if len(g.discard[1]) != 1 || g.discard[1][0].ID != "guard" || len(g.discard[0]) != 0 {
		t.Fatalf("graves %v / %v", g.discard[0], g.discard[1])
	}
	sum := eventsOf(evs, EvSummon)
	if len(sum) != 1 || sum[0].Player != 1 || !sum[0].Foreign || sum[0].Normal || sum[0].Detail != "defense" {
		t.Fatalf("summon events %+v", sum)
	}
	if n := len(eventsOf(evs, EvSacrifice)); n != 2 {
		t.Fatalf("%d sacrifice events, want 2", n)
	}
	if n := len(eventsOf(evs, EvDestroy)); n != 0 {
		t.Fatalf("%d destroy events, want 0", n)
	}
}

func TestSummonOppOwnForeignUnitGoesHome(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{serpent(1)}
	mine := unit(1, 1, StanceAttack, 1)
	mine.Card.ID, mine.Foreign = "mine", true // owned by seat 0, controlled by seat 1
	g.setField(1, mine)
	mustApply(t, g, 0, "summon_opp:0:0:attack:0")
	if len(g.discard[0]) != 1 || g.discard[0][0].ID != "mine" || len(g.discard[1]) != 0 {
		t.Fatalf("graves %v / %v", g.discard[0], g.discard[1])
	}
}

// graveCounter counts Xuống mộ hooks by owner.
type graveCounter struct {
	fakeEffects
	owners []PlayerID
}

func (f *graveCounter) Handles(id string) bool { return id == "scout" }
func (f *graveCounter) OnGraveyard(_ EffectAPI, owner PlayerID, _ Card) {
	f.owners = append(f.owners, owner)
}

func TestSummonOppFiresXuongMo(t *testing.T) {
	g := setup(t)
	f := &graveCounter{}
	g.effects = f
	g.hands[0] = []Card{serpent(1)}
	scout := unit(1, 1, StanceAttack, 1)
	scout.Card.ID, scout.Card.Effects = "scout", []Effect{{Trigger: TriggerGraveyard, Text: "x"}}
	g.setField(1, scout)
	mustApply(t, g, 0, "summon_opp:0:0:attack:0")
	if !slices.Equal(f.owners, []PlayerID{1}) {
		t.Fatalf("Xuống mộ owners %v, want [1]", f.owners)
	}
}

func TestSummonOppOpensNoSummonWindow(t *testing.T) {
	g, f := summonTrapGame(t, true, "")
	g.hands[0] = []Card{serpent(1)}
	g.setField(1, unit(1, 1, StanceAttack, 1))
	mustApply(t, g, 0, "summon_opp:0:0:attack:0")
	if g.decision != nil || len(f.gates) != 0 {
		t.Fatalf("a summon window opened: decision %+v gates %d", g.decision, len(f.gates))
	}
}

func TestSpecialOnlyIsNeverNormalSummoned(t *testing.T) {
	g := setup(t)
	c := serpent(1)
	c.SpecialOnly = true
	g.hands[0] = []Card{c}
	if hasPrefixID(g, 0, "summon:") {
		t.Fatal("a special_only card is listed as a normal summon")
	}
	g.setField(1, unit(1, 1, StanceAttack, 1))
	if len(summonOppIDs(g, 0)) == 0 {
		t.Fatal("a special_only card must keep its summon_opp")
	}
}
