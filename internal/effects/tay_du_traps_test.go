package effects

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// CRD-016, the first Tây Du wave, task 5: the three traps, run through the real Lua runner.

// trapDuel is seat 0 holding attacker, summoned in attack stance on slot 0 in turn 1, and seat 1
// holding the trap and defenders. Seat 1 sets the trap in turn 2 and summons one defender per turn
// of its own (slot 0, 1, 2); seat 0 only passes in between. It stops in seat 0's Battle phase, the
// turn after the last defender, so the trap was set in an earlier turn.
func trapDuel(t *testing.T, trapID string, attacker engine.Card, defenders ...string) *engine.Game {
	t.Helper()
	d1 := append(shipped(t, trapID), shipped(t, defenders...)...)
	g := spellDuel(t, []engine.Card{attacker}, d1)
	playHand(t, g, 0, attacker.ID, "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, trapID, "set:%d")
	for i, id := range defenders {
		if i > 0 {
			mustApply(t, g, 1, "end_turn")
			mustApply(t, g, 0, "end_turn")
		}
		playHand(t, g, 1, id, fmt.Sprintf("summon:%%d:%d:defense", i))
	}
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "to_battle")
	return g
}

// trapWindow checks that seat 1 faces the trap window naming the trap and returns its option id.
// smasher kills any defender of these tests, so the slot it hit shows on the field.
var smasher = engine.Card{ID: "smasher", Name: "Smasher", ATK: 9, DEF: 1}

func trapWindow(t *testing.T, g *engine.Game, name string) string {
	t.Helper()
	d := g.View(1).Decision
	if d == nil || d.Window != "trap" || len(d.Options) != 2 || d.Options[0].Label != name {
		t.Fatalf("no %s window: %+v", name, d)
	}
	return d.Options[0].ID
}

func noWindow(t *testing.T, g *engine.Game) {
	t.Helper()
	if d := g.View(1).Decision; d != nil {
		t.Fatalf("a window opened for nothing: %+v", d)
	}
}

func attackTarget(evs []engine.Event) *engine.Card {
	for _, e := range evs {
		if e.Type == engine.EvAttack && e.Target != nil {
			return e.Target
		}
	}
	return nil
}

func inGrave(v engine.SideView, id string) bool {
	return slices.ContainsFunc(v.Discard, func(c engine.Card) bool { return c.ID == id })
}

func TestFlowingSandRiverRedirectsToShaWujing(t *testing.T) {
	pool, _ := loadReal(t)
	// A monster target: seat 1 holds Squire (slot 0) and Sha Wujing (slot 1).
	g := trapDuel(t, "flowing_sand_river", shipped(t, "bulwark")[0], "squire", "sha_wujing")
	mustApply(t, g, 0, "attack:0:0")
	id := trapWindow(t, g, "Flowing Sand River")
	evs := mustApply(t, g, 1, "choose:"+id)
	if tgt := attackTarget(evs); tgt == nil || tgt.ID != "sha_wujing" {
		t.Fatalf("the attack hit %+v, want Sha Wujing", tgt)
	}
	v := g.View(1).Me
	if u := v.Field[0]; u == nil || u.Card.ID != "squire" {
		t.Fatalf("the Squire was touched: %+v", u)
	}
	if !inGrave(v, "flowing_sand_river") {
		t.Fatalf("discard %+v", v.Discard)
	}

	// A direct attack (a Bay attacker past the monster) becomes a battle with Sha Wujing.
	g = trapDuel(t, "flowing_sand_river", free(pool, "celestial_dragonkin"), "sha_wujing")
	hp := g.View(1).Me.HP
	mustApply(t, g, 0, "attack:0:direct")
	id = trapWindow(t, g, "Flowing Sand River")
	evs = mustApply(t, g, 1, "choose:"+id)
	if tgt := attackTarget(evs); tgt == nil || tgt.ID != "sha_wujing" {
		t.Fatalf("the direct attack hit %+v, want a battle with Sha Wujing", tgt)
	}
	if g.View(1).Me.HP != hp {
		t.Fatalf("HP %d (was %d): the battle with Sha Wujing is not a direct hit", g.View(1).Me.HP, hp)
	}
}

// Two Sha Wujing: the owner picks with the engine's public slot step.
func TestFlowingSandRiverTwoShaWujingPick(t *testing.T) {
	g := trapDuel(t, "flowing_sand_river", smasher, "squire", "sha_wujing", "sha_wujing")
	mustApply(t, g, 0, "attack:0:0")
	id := trapWindow(t, g, "Flowing Sand River")
	mustApply(t, g, 1, "choose:"+id)
	d := g.View(1).Decision
	if d == nil || d.Window != "redirect" || d.Private || d.Decider != 1 {
		t.Fatalf("decision %+v, want the public redirect pick", d)
	}
	if got := legalChoose(g, 1); !reflect.DeepEqual(got, []string{"choose:slot:1", "choose:slot:2"}) {
		t.Fatalf("options %v, want both Sha Wujing", got)
	}
	if g.View(0).Decision == nil || g.View(0).Decision.Private {
		t.Fatalf("the opponent should see the public pick: %+v", g.View(0).Decision)
	}
	evs := mustApply(t, g, 1, "choose:slot:2")
	if tgt := attackTarget(evs); tgt == nil || tgt.ID != "sha_wujing" {
		t.Fatalf("the attack hit %+v, want Sha Wujing", tgt)
	}
	// The Smasher (ATK 9) destroys what it fights: slot 2 emptied, slot 1 stands.
	if f := g.View(1).Me.Field; f[2] != nil || f[1] == nil || f[0] == nil {
		t.Fatalf("field %+v %+v %+v, want only slot 2 destroyed", f[0], f[1], f[2])
	}
}

// With Sha Wujing as the target there is no other one to move the attack to, so nothing opens.
func TestFlowingSandRiverNotWhenShaIsTarget(t *testing.T) {
	g := trapDuel(t, "flowing_sand_river", shipped(t, "bulwark")[0], "sha_wujing")
	mustApply(t, g, 0, "attack:0:0")
	noWindow(t, g)
}

// With a second Sha Wujing beside the attacked one it opens.
func TestFlowingSandRiverOtherShaOpens(t *testing.T) {
	g := trapDuel(t, "flowing_sand_river", smasher, "sha_wujing", "sha_wujing")
	mustApply(t, g, 0, "attack:0:0")
	id := trapWindow(t, g, "Flowing Sand River")
	evs := mustApply(t, g, 1, "choose:"+id)
	if tgt := attackTarget(evs); tgt == nil || tgt.ID != "sha_wujing" {
		t.Fatalf("the attack hit %+v, want the other Sha Wujing", tgt)
	}
	// The Smasher destroys what it fights: slot 1 emptied, the attacked slot 0 stands.
	if f := g.View(1).Me.Field; f[1] != nil || f[0] == nil {
		t.Fatalf("field %+v %+v, want only slot 1 destroyed", f[0], f[1])
	}
}

func TestFlowingSandRiverNoShaNoWindow(t *testing.T) {
	pool, _ := loadReal(t)
	g := trapDuel(t, "flowing_sand_river", shipped(t, "bulwark")[0], "squire")
	mustApply(t, g, 0, "attack:0:0")
	noWindow(t, g)
	g = trapDuel(t, "flowing_sand_river", free(pool, "celestial_dragonkin"), "squire")
	mustApply(t, g, 0, "attack:0:direct")
	noWindow(t, g)
}

func TestFlowingSandRiverScript(t *testing.T) {
	pool, r := loadReal(t)
	trap := pool["flowing_sand_river"]
	field := []engine.FieldUnit{
		{Slot: 0, ID: "squire", Name: "Squire", Faction: "knight"},
		{Slot: 1, ID: "sha_wujing", Name: "Sha Wujing", Faction: "tay_du"},
		{Slot: 2, ID: "sha_wujing", Name: "Sha Wujing", Faction: "tay_du"},
	}
	atk := engine.AttackSide{Slot: 0, ID: "x", Name: "X", ATK: 5}
	onSquire := engine.AttackInfo{Attacker: atk, Target: &engine.AttackSide{Slot: 0, ID: "squire", Name: "Squire"}}
	onSha := engine.AttackInfo{Attacker: atk, Target: &engine.AttackSide{Slot: 1, ID: "sha_wujing", Name: "Sha Wujing"}}
	direct := engine.AttackInfo{Attacker: atk}
	api := func(units ...engine.FieldUnit) *recAPI { return &recAPI{ownField: units} }
	if got := r.OnTrigger(api(field...), 1, trap, onSquire); !reflect.DeepEqual(got.Redirect, []int{1, 2}) {
		t.Fatalf("on Squire: %+v, want both Sha Wujing", got)
	}
	if got := r.OnTrigger(api(field...), 1, trap, onSha); !reflect.DeepEqual(got.Redirect, []int{2}) {
		t.Fatalf("on Sha Wujing: %+v, want the other one", got)
	}
	if !r.CanTrigger(api(field...), 1, trap, direct) {
		t.Fatal("closed on a direct attack with Sha Wujing")
	}
	if r.CanTrigger(api(field[0]), 1, trap, onSquire) || r.CanTrigger(api(field[:2]...), 1, trap, onSha) {
		t.Fatal("open with no other Sha Wujing")
	}
	// Only the card itself counts: a token or another Tây Du monster does not.
	other := engine.FieldUnit{Slot: 1, ID: "zhu_bajie", Name: "Zhu Bajie", Faction: "tay_du"}
	if r.CanTrigger(api(field[0], other), 1, trap, onSquire) {
		t.Fatal("open for a monster that is not Sha Wujing")
	}
}

func TestHeavensNetCancelsDirectOnly(t *testing.T) {
	pool, _ := loadReal(t)

	// A non-Bay direct attack: cancelled, the attacker stays in attack stance.
	g := trapDuel(t, "heavens_net", shipped(t, "bulwark")[0])
	hp := g.View(1).Me.HP
	mustApply(t, g, 0, "attack:0:direct")
	id := trapWindow(t, g, "Heaven's Net")
	evs := mustApply(t, g, 1, "choose:"+id)
	if countType(evs, engine.EvAttackCancel) != 1 || countType(evs, engine.EvAttack) != 0 || countType(evs, engine.EvDestroy) != 0 {
		t.Fatalf("events %+v", evs)
	}
	if u := g.View(0).Me.Field[0]; u == nil || u.Stance != engine.StanceAttack {
		t.Fatalf("the attacker %+v, want it untouched in attack", u)
	}
	if g.View(1).Me.HP != hp || !inGrave(g.View(1).Me, "heavens_net") {
		t.Fatalf("hp %d (was %d), discard %+v", g.View(1).Me.HP, hp, g.View(1).Me.Discard)
	}

	// A Bay direct attack: cancelled and the attacker is destroyed.
	g = trapDuel(t, "heavens_net", free(pool, "celestial_dragonkin"))
	hp = g.View(1).Me.HP
	mustApply(t, g, 0, "attack:0:direct")
	id = trapWindow(t, g, "Heaven's Net")
	evs = mustApply(t, g, 1, "choose:"+id)
	if countType(evs, engine.EvAttackCancel) != 1 || countType(evs, engine.EvAttack) != 0 {
		t.Fatalf("events %+v", evs)
	}
	if g.View(0).Me.Field[0] != nil || !inGrave(g.View(0).Me, "celestial_dragonkin") || g.View(1).Me.HP != hp {
		t.Fatalf("field %+v discard %+v hp %d (was %d)", g.View(0).Me.Field[0], g.View(0).Me.Discard, g.View(1).Me.HP, hp)
	}
}

// A warded Bay attacker is cancelled but stays: the ward keeps it from the effect destroy.
func TestHeavensNetWardedBayAttackerStays(t *testing.T) {
	pool, _ := loadReal(t)
	d1 := shipped(t, "heavens_net")
	g := spellDuel(t, []engine.Card{free(pool, "celestial_dragonkin"), pool["arcane_ward"]}, d1)
	playHand(t, g, 0, "celestial_dragonkin", "summon:%d:0:attack")
	playHand(t, g, 0, "arcane_ward", "cast:%d:0")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "heavens_net", "set:%d")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "attack:0:direct")
	id := trapWindow(t, g, "Heaven's Net")
	evs := mustApply(t, g, 1, "choose:"+id)
	if countType(evs, engine.EvAttackCancel) != 1 || countType(evs, engine.EvWard) != 1 || countType(evs, engine.EvAttack) != 0 {
		t.Fatalf("events %+v", evs)
	}
	if u := g.View(0).Me.Field[0]; u == nil || u.Card.ID != "celestial_dragonkin" {
		t.Fatalf("the warded attacker is gone: %+v", u)
	}
}

func TestHeavensNetMonsterTargetNoWindow(t *testing.T) {
	pool, _ := loadReal(t)
	g := trapDuel(t, "heavens_net", shipped(t, "bulwark")[0], "squire")
	mustApply(t, g, 0, "attack:0:0")
	noWindow(t, g)
	g = trapDuel(t, "heavens_net", free(pool, "celestial_dragonkin"), "squire")
	mustApply(t, g, 0, "attack:0:0")
	noWindow(t, g)
}

func TestHeavensNetScript(t *testing.T) {
	pool, r := loadReal(t)
	trap := pool["heavens_net"]
	plain := engine.AttackSide{Slot: 0, ID: "x", Name: "X", ATK: 5}
	bay := plain
	bay.Flying = true
	target := &engine.AttackSide{Slot: 1, ID: "y", Name: "Y"}
	if r.CanTrigger(&recAPI{}, 1, trap, engine.AttackInfo{Attacker: bay, Target: target}) {
		t.Fatal("open on a monster target")
	}
	if got := r.OnTrigger(&recAPI{}, 1, trap, engine.AttackInfo{Attacker: plain}); !reflect.DeepEqual(got, engine.TrapResult{Cancel: true}) {
		t.Fatalf("plain direct: %+v", got)
	}
	if got := r.OnTrigger(&recAPI{}, 1, trap, engine.AttackInfo{Attacker: bay}); !reflect.DeepEqual(got, engine.TrapResult{Cancel: true, DestroyAttacker: true}) {
		t.Fatalf("Bay direct: %+v", got)
	}
}

func TestSeventyTwoCancelsForTayDu(t *testing.T) {
	pool, _ := loadReal(t)
	// A Tây Du target: cancelled.
	g := trapDuel(t, "seventy_two_transformations", shipped(t, "bulwark")[0], "sha_wujing")
	hp := g.View(1).Me.HP
	mustApply(t, g, 0, "attack:0:0")
	id := trapWindow(t, g, "72 Transformations")
	evs := mustApply(t, g, 1, "choose:"+id)
	if countType(evs, engine.EvAttackCancel) != 1 || countType(evs, engine.EvAttack) != 0 {
		t.Fatalf("events %+v", evs)
	}
	if u := g.View(1).Me.Field[0]; u == nil || u.Card.ID != "sha_wujing" || g.View(1).Me.HP != hp {
		t.Fatalf("the defender %+v hp %d (was %d)", u, g.View(1).Me.HP, hp)
	}
	if u := g.View(0).Me.Field[0]; u == nil || u.Stance != engine.StanceAttack {
		t.Fatalf("the attacker %+v, want it in attack stance", u)
	}
	// Another faction as target, and a direct attack: no window.
	g = trapDuel(t, "seventy_two_transformations", shipped(t, "bulwark")[0], "squire")
	mustApply(t, g, 0, "attack:0:0")
	noWindow(t, g)
	g = trapDuel(t, "seventy_two_transformations", free(pool, "celestial_dragonkin"))
	mustApply(t, g, 0, "attack:0:direct")
	noWindow(t, g)
}

func TestSeventyTwoScript(t *testing.T) {
	pool, r := loadReal(t)
	trap := pool["seventy_two_transformations"]
	atk := engine.AttackSide{Slot: 0, ID: "x", Name: "X", ATK: 5}
	on := func(faction string) engine.AttackInfo {
		return engine.AttackInfo{Attacker: atk, Target: &engine.AttackSide{Slot: 1, ID: "y", Name: "Y", Faction: faction}}
	}
	if !r.CanTrigger(&recAPI{}, 1, trap, on("tay_du")) {
		t.Fatal("closed on a Tây Du target")
	}
	// A token has no faction, so it is never protected.
	for _, f := range []string{"", "knight", "lac_hong"} {
		if r.CanTrigger(&recAPI{}, 1, trap, on(f)) {
			t.Fatalf("open on faction %q", f)
		}
	}
	if r.CanTrigger(&recAPI{}, 1, trap, engine.AttackInfo{Attacker: atk}) {
		t.Fatal("open on a direct attack")
	}
	if got := r.OnTrigger(&recAPI{}, 1, trap, on("tay_du")); !reflect.DeepEqual(got, engine.TrapResult{Cancel: true}) {
		t.Fatalf("on_trigger %+v", got)
	}
}
