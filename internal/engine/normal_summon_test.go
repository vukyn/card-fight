package engine

import (
	"encoding/json"
	"strings"
	"testing"
)

func summonEvents(evs []Event) []Event {
	var out []Event
	for _, e := range evs {
		if e.Type == EvSummon {
			out = append(out, e)
		}
	}
	return out
}

// TestNormalSummonMarked: the summon action marks its summon event; Detail stays the stance.
func TestNormalSummonMarked(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{{ID: "a", Name: "A", ATK: 1, DEF: 1}}
	got := summonEvents(mustApply(t, g, 0, "summon:0:0:attack"))
	if len(got) != 1 || !got[0].Normal || got[0].Detail != string(StanceAttack) {
		t.Fatalf("summon events %+v, want one normal attack summon", got)
	}
}

// TestNormalSummonWithSacrificeMarked: only the summon event is marked, not the sacrifices.
func TestNormalSummonWithSacrificeMarked(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{costCard("tribute1", 1, 0)}
	g.setField(0, unit(1, 1, StanceAttack, 1))
	evs := mustApply(t, g, 0, "summon:0:1:attack:0")
	sums := summonEvents(evs)
	if len(sums) != 1 || !sums[0].Normal {
		t.Fatalf("summon events %+v, want one normal", sums)
	}
	n := 0
	for _, e := range evs {
		if e.Type == EvSacrifice {
			n++
			if e.Normal {
				t.Fatalf("sacrifice event marked normal: %+v", e)
			}
		}
	}
	if n != 1 {
		t.Fatalf("%d sacrifice events, want 1", n)
	}
}

// TestEffectSummonsNotNormal: every effect-driven placement leaves the marker off the wire.
func TestEffectSummonsNotNormal(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{{ID: "h", Name: "H"}}
	g.decks[0] = append(g.decks[0], Card{ID: "d", Name: "D"})
	g.discard[0] = []Card{{ID: "gr", Name: "Gr"}}
	api := choiceAPI(g, 0)
	if err := api.SummonToken(0, 0, StanceAttack, Card{ID: "x_token", Name: "X", ATK: 1, DEF: 1}); err != nil {
		t.Fatal(err)
	}
	for i, z := range []struct {
		zone Zone
		id   string
	}{{ZoneHand, "h"}, {ZoneDeck, "d"}} {
		if err := api.SummonCard(z.zone, z.id, i+1, StanceAttack); err != nil {
			t.Fatal(err)
		}
	}
	g.setField(0, nil, nil, nil)
	if err := api.SummonCard(ZoneGrave, "gr", 0, StanceAttack); err != nil {
		t.Fatal(err)
	}
	sums := summonEvents(g.log)
	if len(sums) != 4 {
		t.Fatalf("%d summon events, want 4", len(sums))
	}
	// summon_self, driven by a real activation.
	f := &hookFake{onActivate: func(api EffectAPI, _ PlayerID, _ Card) {
		if err := api.SummonSelf(0, StanceDefense); err != nil {
			t.Errorf("summon_self: %v", err)
		}
	}}
	g2 := activateDuel(t, f)
	g2.discard[0] = []Card{elf(1)}
	sums = append(sums, summonEvents(mustApply(t, g2, 0, "activate:grave:0"))...)
	if len(sums) != 5 {
		t.Fatalf("%d summon events, want 5", len(sums))
	}
	for _, e := range sums {
		if e.Normal {
			t.Fatalf("effect summon marked normal: %+v", e)
		}
		b, err := json.Marshal(e)
		if err != nil || strings.Contains(string(b), `"normal"`) {
			t.Fatalf("json %s (%v) carries normal", b, err)
		}
	}
}

// TestNormalMarkerInBothViews: a summon is public, so both seats keep the marker.
func TestNormalMarkerInBothViews(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{{ID: "a", Name: "A", ATK: 1, DEF: 1}}
	mustApply(t, g, 0, "summon:0:0:attack")
	for _, seat := range []PlayerID{0, 1} {
		var found bool
		for _, e := range ViewEvents(g.Log(), seat) {
			if e.Type == EvSummon {
				found = true
				if !e.Normal {
					t.Fatalf("seat %d lost the marker", seat)
				}
			}
		}
		if !found {
			t.Fatalf("seat %d sees no summon", seat)
		}
	}
}
