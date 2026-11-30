package effects

import (
	"fmt"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-070 task 3: the cards that use the trap aftermath keys (token, lock_attacker, summon, sleep).

// aftermathDuel is trapDuel with card values: seat 0 holds attacker (summoned in attack, turn 1),
// seat 1 the trap, the defenders (one per turn, slots 0, 1, 2, all in defense) and extras that stay
// in hand. It stops in seat 0's Battle phase, the turn after the last defender.
func aftermathDuel(t *testing.T, trapID string, attacker engine.Card, defenders []engine.Card, extras ...string) *engine.Game {
	t.Helper()
	d1 := append(shipped(t, trapID), defenders...)
	d1 = append(d1, shipped(t, extras...)...)
	g := spellDuel(t, []engine.Card{attacker}, d1)
	playHand(t, g, 0, attacker.ID, "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, trapID, "set:%d")
	for i, c := range defenders {
		if i > 0 {
			mustApply(t, g, 1, "end_turn")
			mustApply(t, g, 0, "end_turn")
		}
		playHand(t, g, 1, c.ID, fmt.Sprintf("summon:%%d:%d:defense", i))
	}
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "to_battle")
	return g
}

func fieldIDs(g *engine.Game, seat engine.PlayerID) []string {
	var out []string
	for _, u := range g.View(seat).Me.Field {
		if u == nil {
			out = append(out, "")
		} else {
			out = append(out, u.Card.ID)
		}
	}
	return out
}

func TestSeventyTwoTokenOnlyForSunWukong(t *testing.T) {
	pool, _ := loadReal(t)
	wukong := free(pool, "sun_wukong")
	g := aftermathDuel(t, "seventy_two_transformations", bulwark, []engine.Card{wukong})
	mustApply(t, g, 0, "attack:0:0")
	id := trapWindow(t, g, "72 Transformations")
	evs := mustApply(t, g, 1, "choose:"+id)
	if countType(evs, engine.EvAttackCancel) != 1 {
		t.Fatalf("attack not cancelled: %+v", evs)
	}
	d := g.View(1).Decision
	if d == nil || d.Window != "place" || d.Card.ID != "monkey_clone_token" {
		t.Fatalf("decision %+v, want the Monkey Clone's placement", d)
	}
	answerPlace(t, g, 1, 1, engine.StanceAttack)
	if got := fieldIDs(g, 1); !slices.Equal(got, []string{"sun_wukong", "monkey_clone_token", ""}) {
		t.Fatalf("field %v", got)
	}

	// Another Phe Tây Du target: the attack is cancelled and no token follows.
	g = aftermathDuel(t, "seventy_two_transformations", bulwark, shipped(t, "sha_wujing"))
	mustApply(t, g, 0, "attack:0:0")
	id = trapWindow(t, g, "72 Transformations")
	evs = mustApply(t, g, 1, "choose:"+id)
	if countType(evs, engine.EvAttackCancel) != 1 || g.View(1).Decision != nil {
		t.Fatalf("events %+v decision %+v, want a plain cancel", evs, g.View(1).Decision)
	}
	if got := fieldIDs(g, 1); !slices.Equal(got, []string{"sha_wujing", "", ""}) {
		t.Fatalf("field %v", got)
	}
}

func TestSeventyTwoFullFieldStillCancels(t *testing.T) {
	pool, _ := loadReal(t)
	wukong := free(pool, "sun_wukong")
	g := aftermathDuel(t, "seventy_two_transformations", bulwark, []engine.Card{wukong, bulwark, bulwark})
	mustApply(t, g, 0, "attack:0:0")
	id := trapWindow(t, g, "72 Transformations")
	evs := mustApply(t, g, 1, "choose:"+id)
	if countType(evs, engine.EvAttackCancel) != 1 || countType(evs, engine.EvAttack) != 0 {
		t.Fatalf("events %+v, want the cancel", evs)
	}
	if d := g.View(1).Decision; d != nil {
		t.Fatalf("a window opened on a full field: %+v", d)
	}
	if got := fieldIDs(g, 1); !slices.Equal(got, []string{"sun_wukong", "bulwark", "bulwark"}) {
		t.Fatalf("field %v", got)
	}
}

func TestSpiderWebCancelsAndLocks(t *testing.T) {
	g := aftermathDuel(t, "spider_web", smasher, shipped(t, "bulwark"))
	hp := g.View(1).Me.HP
	mustApply(t, g, 0, "attack:0:0")
	id := trapWindow(t, g, "Spider Web")
	evs := mustApply(t, g, 1, "choose:"+id)
	if countType(evs, engine.EvAttackCancel) != 1 || countType(evs, engine.EvAttack) != 0 || countType(evs, engine.EvLock) != 1 {
		t.Fatalf("events %+v, want cancel and lock", evs)
	}
	if u := g.View(1).Me.Field[0]; u == nil || g.View(1).Me.HP != hp {
		t.Fatalf("defender %+v hp %d (was %d)", u, g.View(1).Me.HP, hp)
	}
	if u := g.View(0).Me.Field[0]; u == nil || !u.AttackLocked {
		t.Fatalf("attacker %+v, want it locked", u)
	}
	// Locked through its owner's next turn (turn 3 here, the lock runs to the end of turn 3 + 2).
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "to_battle")
	if g.View(0).Me.Field[0] == nil || !g.View(0).Me.Field[0].AttackLocked {
		t.Fatal("not locked in the attacker's next turn")
	}
	for _, a := range g.LegalActions(0) {
		if len(a.ID) > 7 && a.ID[:7] == "attack:" {
			t.Fatalf("locked unit can attack: %s", a.ID)
		}
	}
}

func TestBrickWallGate(t *testing.T) {
	pool, r := loadReal(t)
	wall := pool["brick_wall"]
	atk := engine.AttackSide{Slot: 0, ID: "x", Name: "X", ATK: 5}
	ev := engine.AttackInfo{Attacker: atk, Target: &engine.AttackSide{Slot: 0, ID: "y", Name: "Y"}}
	// The gate reads the owner's hand and deck through the API: a fake that says "none" keeps it shut.
	if r.CanTrigger(&recAPI{}, 1, wall, ev) {
		t.Fatal("open with no Brick House Pig")
	}

	// No pig in hand or deck: no window.
	g := aftermathDuel(t, "brick_wall", smasher, shipped(t, "bulwark"))
	mustApply(t, g, 0, "attack:0:0")
	noWindow(t, g)

	// A pig in hand but a full field: no window.
	g = aftermathDuel(t, "brick_wall", smasher, []engine.Card{bulwark, bulwark, bulwark}, "brick_house_pig")
	mustApply(t, g, 0, "attack:0:0")
	noWindow(t, g)

	// A pig in hand and a free slot: the window opens.
	g = aftermathDuel(t, "brick_wall", smasher, shipped(t, "bulwark"), "brick_house_pig")
	mustApply(t, g, 0, "attack:0:0")
	trapWindow(t, g, "Brick Wall")
}

func TestBrickWallSummonsAndRedirects(t *testing.T) {
	g := aftermathDuel(t, "brick_wall", bulwark, shipped(t, "bulwark"), "brick_house_pig")
	mustApply(t, g, 0, "attack:0:0")
	id := trapWindow(t, g, "Brick Wall")
	mustApply(t, g, 1, "choose:"+id)
	d := g.View(1).Decision
	if d == nil || !d.Private || d.Decider != 1 {
		t.Fatalf("decision %+v, want the private source step", d)
	}
	if got := legalChoose(g, 1); !slices.Contains(got, "choose:hand") {
		t.Fatalf("source options %v, want hand", got)
	}
	mustApply(t, g, 1, "choose:hand")
	evs := answerPlace(t, g, 1, 1, engine.StanceDefense)
	if got := fieldIDs(g, 1); !slices.Equal(got, []string{"bulwark", "brick_house_pig", ""}) {
		t.Fatalf("field %v", got)
	}
	if tgt := attackTarget(evs); tgt == nil || tgt.ID != "brick_house_pig" {
		t.Fatalf("the attack hit %+v, want Brick House Pig", tgt)
	}
	if u := g.View(1).Me.Field[0]; u == nil || u.Card.ID != "bulwark" {
		t.Fatalf("the first defender was touched: %+v", u)
	}
	if inGrave(g.View(1).Me, "brick_wall") != true {
		t.Fatalf("discard %+v", g.View(1).Me.Discard)
	}
}

func TestCursedSpindleSleeps(t *testing.T) {
	g := spellDuel(t, shipped(t, "sprout"), shipped(t, "cursed_spindle"))
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "cursed_spindle", "set:%d")
	mustApply(t, g, 1, "end_turn")
	playHand(t, g, 0, "sprout", "summon:%d:0:attack")
	id := trapWindow(t, g, "Cursed Spindle")
	mustApply(t, g, 1, "choose:"+id)
	u := g.View(0).Me.Field[0]
	if u == nil || u.Stance != engine.StanceDefense || !u.AttackLocked {
		t.Fatalf("summoned unit %+v, want defense and locked", u)
	}
	if !inGrave(g.View(1).Me, "cursed_spindle") {
		t.Fatalf("discard %+v", g.View(1).Me.Discard)
	}
}

func TestFairyTaleFaction(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range engine.Factions {
		if f.ID == "fairy_tale" {
			found = f.Label == "Cổ Tích" && f.LabelEN == "Fairy Tale"
		}
	}
	if !found {
		t.Fatal("engine.Factions lacks fairy_tale / Cổ Tích / Fairy Tale")
	}
	want := map[string]struct {
		no      int
		rarity  string
		faction string
		trap    bool
	}{
		"spider_web":      {44, "common", "tay_du", true},
		"brick_house_pig": {45, "common", "fairy_tale", false},
		"brick_wall":      {46, "rare", "fairy_tale", true},
		"cursed_spindle":  {47, "epic", "fairy_tale", true},
	}
	for id, w := range want {
		c, m := pool[id], meta[id]
		if c.ID == "" || m.No != w.no || m.Rarity != w.rarity || c.Faction != w.faction || c.IsTrap() != w.trap {
			t.Errorf("%s: no %d rarity %q faction %q trap %v", id, m.No, m.Rarity, c.Faction, c.IsTrap())
		}
	}
	if pig := pool["brick_house_pig"]; pig.ATK != 1 || pig.DEF != 6 || !pig.Taunt {
		t.Errorf("pig %+v, want 1/6 with taunt", pig)
	}
}
