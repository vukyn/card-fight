package engine

import (
	"strings"
	"testing"
)

// cancelGame is trapGame with a trap that cancels the attack and, with stance set, sends the
// attacker to that stance (EFX-034).
func cancelGame(t *testing.T, stance Stance) (*Game, *trapFake) {
	t.Helper()
	g, f := trapGame(t, true, 0)
	f.cancel, f.stance = true, stance
	return g, f
}

// cancelOne declares attack id for player 0 and fires the trap in zone 0; it returns the events
// of the answer.
func cancelOne(t *testing.T, g *Game, id string) []Event {
	t.Helper()
	apply(t, g, 0, id)
	return apply(t, g, 1, "choose:trap:0")
}

// cancelTypes joins the event types with commas.
func cancelTypes(evs []Event) string {
	var out []string
	for _, t := range eventTypes(evs) {
		out = append(out, string(t))
	}
	return strings.Join(out, ",")
}

func TestCancelAttackSpendsAndDefends(t *testing.T) {
	g, _ := cancelGame(t, StanceDefense)
	wall := g.fields[1][1]
	hp := g.hp
	evs := cancelOne(t, g, "attack:0:1")
	if got := cancelTypes(evs); got != "decision,trap,effect,attack_cancel" {
		t.Fatalf("events %s", got)
	}
	c := eventsOf(evs, EvAttackCancel)[0]
	if c.Player != 0 || c.Card == nil || c.Card.ID != "striker" || c.Slot == nil || *c.Slot != 0 || c.Detail != "defense" {
		t.Fatalf("attack_cancel %+v", c)
	}
	u := g.fields[0][0]
	if !u.Attacked || u.Stance != StanceDefense || u.StanceChanged {
		t.Fatalf("striker attacked %v stance %s changed %v", u.Attacked, u.Stance, u.StanceChanged)
	}
	if g.fields[1][1] != wall || g.hp != hp || g.pendingAttack != nil || g.decision != nil {
		t.Fatal("the attack touched the table or is still pending")
	}
	if d := g.discard[1]; len(d) != 1 || d[0].ID != "oath" {
		t.Fatalf("discard %+v", d)
	}
}

func TestCancelAttackWithoutStanceKeepsAttack(t *testing.T) {
	g, _ := cancelGame(t, "")
	evs := cancelOne(t, g, "attack:0:1")
	c := eventsOf(evs, EvAttackCancel)
	if len(c) != 1 || c[0].Detail != "" {
		t.Fatalf("attack_cancel %+v", c)
	}
	if u := g.fields[0][0]; !u.Attacked || u.Stance != StanceAttack {
		t.Fatalf("striker attacked %v stance %s", u.Attacked, u.Stance)
	}
}

func TestCancelAttackUsesExtraAttack(t *testing.T) {
	g, _ := cancelGame(t, "")
	u := g.fields[0][0]
	u.Attacked, u.ExtraAttacks = true, 1
	evs := cancelOne(t, g, "attack:0:1")
	if len(eventsOf(evs, EvAttackCancel)) != 1 {
		t.Fatalf("events %s", cancelTypes(evs))
	}
	if u.ExtraAttacks != 0 {
		t.Fatalf("extra attacks %d, want 0", u.ExtraAttacks)
	}
	if hasPrefixID(g, 0, "attack:0:") {
		t.Fatalf("the striker can still attack: %v", g.LegalActions(0))
	}
}

func TestCancelAttackFiresNothingOfTheAttack(t *testing.T) {
	g, f := cancelGame(t, StanceDefense)
	u := g.fields[0][0]
	u.Card.Recall = true
	u.Card.Effects = []Effect{{Trigger: TriggerAttack, Text: "x"}}
	f.handled["striker"] = true
	hand := len(g.hands[0])
	evs := cancelOne(t, g, "attack:0:1")
	if len(eventsOf(evs, EvAttack)) != 0 || len(eventsOf(evs, EvReturn)) != 0 {
		t.Fatalf("events %s", cancelTypes(evs))
	}
	if f.attacks != 0 || g.fields[0][0] != u || len(g.hands[0]) != hand {
		t.Fatalf("Khi tấn công calls %d, slot %v, hand %d (was %d)", f.attacks, g.fields[0][0], len(g.hands[0]), hand)
	}
}

func TestCancelledUnitSwitchesBackNextTurn(t *testing.T) {
	g, _ := cancelGame(t, StanceDefense)
	cancelOne(t, g, "attack:0:1")
	if g.fields[0][0].Stance != StanceDefense {
		t.Fatal("the striker is not in defense after the cancel")
	}
	apply(t, g, 0, "end_battle")
	apply(t, g, 0, "end_turn")
	apply(t, g, 1, "end_turn")
	if g.current != 0 || g.phase != PhaseMain1 {
		t.Fatalf("player %d phase %s", g.current, g.phase)
	}
	if !hasPrefixID(g, 0, "stance:0") {
		t.Fatalf("stance:0 not legal: %v", g.LegalActions(0))
	}
}

func TestCancelIgnoresRedirectAndMod(t *testing.T) {
	g, f := cancelGame(t, StanceDefense)
	f.redirect, f.mod = []int{2}, -3
	g.fields[1][2] = knightUnit("Gawain")
	gawain := g.fields[1][2]
	evs := cancelOne(t, g, "attack:0:1")
	if len(eventsOf(evs, EvAttackCancel)) != 1 || len(eventsOf(evs, EvAttack)) != 0 || g.decision != nil {
		t.Fatalf("events %s decision %+v", cancelTypes(evs), g.decision)
	}
	if g.fields[1][2] != gawain {
		t.Fatal("Gawain was touched")
	}
}

func TestStanceWithoutCancelIgnored(t *testing.T) {
	g, f := trapGame(t, true, 0)
	f.stance = StanceDefense
	evs := cancelOne(t, g, "attack:0:1")
	if len(eventsOf(evs, EvAttack)) != 1 || len(eventsOf(evs, EvAttackCancel)) != 0 {
		t.Fatalf("events %s", cancelTypes(evs))
	}
	if g.fields[0][0].Stance != StanceAttack {
		t.Fatal("the striker changed stance without a cancel")
	}
}

func TestCancelOnDirectAttack(t *testing.T) {
	g, _ := cancelGame(t, StanceDefense)
	g.fields[1][1] = nil
	hp := g.hp[1]
	evs := cancelOne(t, g, "attack:0:direct")
	if len(eventsOf(evs, EvAttackCancel)) != 1 || g.hp[1] != hp {
		t.Fatalf("events %s hp %d (was %d)", cancelTypes(evs), g.hp[1], hp)
	}
}
