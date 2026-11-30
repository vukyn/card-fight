package engine

import (
	"reflect"
	"testing"
)

// knightUnit is a 1/9 Phe Hiệp sĩ wall in defense: the striker (8 ATK) never breaks it.
func knightUnit(name string) *Unit {
	return &Unit{Card: Card{ID: "k_" + name, Name: name, ATK: 1, DEF: 9, Faction: "knight"}, Stance: StanceDefense, SummonedTurn: 1}
}

// redirectGame is trapGame with knights beside the wall: player 1 has Lancelot in slot 0, the
// wall in slot 1 and Gawain in slot 2; the trap's on_trigger returns redirect (and mod).
func redirectGame(t *testing.T, mod int, redirect ...int) (*Game, *trapFake) {
	t.Helper()
	g, f := trapGame(t, true, mod)
	f.redirect = redirect
	g.fields[1][0] = knightUnit("Lancelot")
	g.fields[1][2] = knightUnit("Gawain")
	return g, f
}

// attackTarget is the name of the monster the one attack event hit.
func attackTarget(t *testing.T, evs []Event) string {
	t.Helper()
	att := eventsOf(evs, EvAttack)
	if len(att) != 1 || att[0].Target == nil {
		t.Fatalf("attack events %+v", att)
	}
	return att[0].Target.Name
}

func TestRedirectOneCandidateResolvesAtOnce(t *testing.T) {
	g, _ := redirectGame(t, 0, 2)
	wall := g.fields[1][1]
	apply(t, g, 0, "attack:0:1")
	evs := apply(t, g, 1, "choose:trap:0")
	if got := attackTarget(t, evs); got != "Gawain" {
		t.Fatalf("attack hit %s, want Gawain", got)
	}
	if g.fields[1][1] != wall || g.decision != nil || g.pendingAttack != nil {
		t.Fatal("the wall was touched or the window is still open")
	}
}

func TestRedirectSeveralCandidatesAsks(t *testing.T) {
	g, _ := redirectGame(t, 0, 0, 2)
	apply(t, g, 0, "attack:0:1")
	apply(t, g, 1, "choose:trap:0")
	d := g.decision
	if d == nil || d.Decider != 1 || d.Window != redirectWindow || d.Private || d.Card.ID != "oath" {
		t.Fatalf("decision %+v", d)
	}
	want := []ChoiceOption{{ID: "slot:0", Label: "Lancelot (ô 1)", LabelEN: "Lancelot (slot 1)", Card: "k_Lancelot"}, {ID: "slot:2", Label: "Gawain (ô 3)", LabelEN: "Gawain (slot 3)", Card: "k_Gawain"}}
	if !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("options %+v, want %+v (no skip)", d.Options, want)
	}
	if len(g.LegalActions(0)) != 0 {
		t.Fatalf("the attacker can act: %v", g.LegalActions(0))
	}
	if v := g.View(0).Decision; v == nil || !reflect.DeepEqual(v.Options, want) {
		t.Fatalf("the attacker's view %+v, want the public options", v)
	}
	evs := apply(t, g, 1, "choose:slot:0")
	if got := attackTarget(t, evs); got != "Lancelot" {
		t.Fatalf("attack hit %s, want Lancelot", got)
	}
	if g.decision != nil || g.pendingAttack != nil {
		t.Fatal("still pending after the pick")
	}
}

func TestRedirectFiltersBadSlots(t *testing.T) {
	// The original target (1), an out-of-range slot (7), a duplicate and a negative one are dropped.
	g, _ := redirectGame(t, 0, 1, 7, 0, 0, -1)
	apply(t, g, 0, "attack:0:1")
	evs := apply(t, g, 1, "choose:trap:0")
	if got := attackTarget(t, evs); got != "Lancelot" {
		t.Fatalf("attack hit %s, want Lancelot", got)
	}
}

func TestRedirectEmptySlotDropped(t *testing.T) {
	g, _ := redirectGame(t, 0, 2)
	g.fields[1][2] = nil
	apply(t, g, 0, "attack:0:1")
	evs := apply(t, g, 1, "choose:trap:0")
	if got := attackTarget(t, evs); got != "Wall" {
		t.Fatalf("attack hit %s, want the original target", got)
	}
}

func TestRedirectDirectAttack(t *testing.T) {
	g, _ := redirectGame(t, 0, 0)
	g.fields[0][0].Card.Flying = true // Bay: a direct attack past the defender's monsters
	hp := g.hp[1]
	apply(t, g, 0, "attack:0:direct")
	evs := apply(t, g, 1, "choose:trap:0")
	if got := attackTarget(t, evs); got != "Lancelot" {
		t.Fatalf("attack hit %s, want Lancelot", got)
	}
	if g.hp[1] != hp {
		t.Fatalf("defender lost HP %d -> %d on a redirected direct attack", hp, g.hp[1])
	}
}

func TestRedirectKeepsAttackerMod(t *testing.T) {
	g, _ := redirectGame(t, -3, 0, 2)
	apply(t, g, 0, "attack:0:1")
	apply(t, g, 1, "choose:trap:0")
	evs := apply(t, g, 1, "choose:slot:2")
	if att := eventsOf(evs, EvAttack); len(att) != 1 || att[0].AttackerMod != -3 {
		t.Fatalf("attack %+v, want attacker_mod -3", att)
	}
}

func TestRedirectDroppedWhenAttackerLeft(t *testing.T) {
	g, _ := redirectGame(t, 0, 0, 2)
	apply(t, g, 0, "attack:0:1")
	apply(t, g, 1, "choose:trap:0")
	g.fields[0][0] = nil
	evs := apply(t, g, 1, "choose:slot:2")
	if len(eventsOf(evs, EvAttack)) != 0 || g.pendingAttack != nil {
		t.Fatalf("an attack without its attacker resolved: %+v", evs)
	}
}
