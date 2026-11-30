package effects

import (
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

const ancientOathText = "If the target is one of your Dragon monsters, the attacking monster gets −3 ATK for that battle."

var (
	// dragonling is a Dragon wall: a 4 ATK raider beats its 3 DEF, a 1 ATK one does not.
	dragonling = engine.Card{ID: "dragonling", Name: "Dragonling", ATK: 1, DEF: 3, Faction: "dragon"}
	raider     = engine.Card{ID: "raider", Name: "Raider", ATK: 4, DEF: 1}
)

func TestAncientOathTextMatchesData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	_, r := loadReal(t)
	c, ok := pool["ancient_oath"]
	if !ok {
		t.Fatal("ancient_oath is not in the pool")
	}
	m := meta["ancient_oath"]
	if c.Name != "Ancient Oath" || m.NameVI != "Lời Thề Cổ Xưa" || m.No != 35 || m.Rarity != "rare" || c.Faction != "dragon" || !c.IsTrap() {
		t.Errorf("card %+v meta %+v", c, m)
	}
	if !slices.Equal(c.Effects, []engine.Effect{{Trigger: "attacked", Text: ancientOathText}}) || !r.Handles("ancient_oath") {
		t.Errorf("effects %+v handled %v", c.Effects, r.Handles("ancient_oath"))
	}
	img := "ancient_oath.webp"
	if len(m.Printings) != 3 || m.Printings[0] != (cards.Printing{Style: "normal", Image: img}) || m.Printings[1] != (cards.Printing{Style: "foil", Image: img}) || m.Printings[2] != (cards.Printing{Style: "fullart", Image: img}) {
		t.Errorf("printings %+v", m.Printings)
	}
}

// oathDuel: seat 0 summons the target in defense and sets Ancient Oath, then ends the turn;
// seat 1 summons the raider and enters battle.
func oathDuel(t *testing.T, target engine.Card) *engine.Game {
	t.Helper()
	g := spellDuel(t,
		append(shipped(t, "ancient_oath"), target),
		append(shipped(t), raider))
	playHand(t, g, 0, target.ID, "summon:%d:0:defense")
	playHand(t, g, 0, "ancient_oath", "set:%d")
	if g.View(0).Decision != nil || g.View(1).Decision != nil {
		t.Fatal("setting a trap opened a decision")
	}
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "raider", "summon:%d:0:attack")
	mustApply(t, g, 1, "to_battle")
	return g
}

func TestAncientOathFiresForDragonTarget(t *testing.T) {
	g := oathDuel(t, dragonling)
	mustApply(t, g, 1, "attack:0:0")
	d := g.View(0).Decision
	if d == nil || d.Window != "trap" || d.Decider != 0 {
		t.Fatalf("decision %+v, want the trap window for seat 0", d)
	}
	ids := []string{}
	for _, o := range d.Options {
		ids = append(ids, o.ID)
	}
	if !slices.Equal(ids, []string{"trap:0", "skip"}) {
		t.Fatalf("options %v", ids)
	}
	evs := mustApply(t, g, 0, "choose:trap:0")
	var mod int
	for _, e := range evs {
		if e.Type == engine.EvAttack {
			mod = e.AttackerMod
		}
	}
	// 4 ATK would break the 3 DEF wall; at 4-3 = 1 it does not.
	if mod != -3 || g.View(0).Me.Field[0] == nil {
		t.Fatalf("attacker_mod %d, dragonling left %v", mod, g.View(0).Me.Field[0] != nil)
	}
	if g.View(0).Me.Spells[0] != nil {
		t.Fatal("the fired trap stayed on the field")
	}
}

func TestAncientOathSkipLetsTheWallFall(t *testing.T) {
	g := oathDuel(t, dragonling)
	mustApply(t, g, 1, "attack:0:0")
	mustApply(t, g, 0, "choose:skip")
	if g.View(0).Me.Field[0] != nil {
		t.Fatal("without the trap the 4 ATK raider must break the 3 DEF wall")
	}
}

func TestAncientOathNoWindowNonDragonOrDirect(t *testing.T) {
	// A target of another faction opens no window and the attack resolves.
	g := oathDuel(t, bulwark)
	mustApply(t, g, 1, "attack:0:0")
	if g.View(0).Decision != nil || g.View(1).Decision != nil {
		t.Fatal("a non-Dragon target opened a window")
	}
	// No monster at all: a direct attack never opens it either.
	g = spellDuel(t, shipped(t, "ancient_oath"), append(shipped(t), raider))
	playHand(t, g, 0, "ancient_oath", "set:%d")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "raider", "summon:%d:0:attack")
	mustApply(t, g, 1, "to_battle")
	mustApply(t, g, 1, "attack:0:direct")
	if g.View(0).Decision != nil {
		t.Fatal("a direct attack opened the window")
	}
}

func TestAncientOathNotInSetTurn(t *testing.T) {
	// The trap set this turn stays face down and silent: no decision for either seat.
	g := spellDuel(t, append(shipped(t, "ancient_oath"), dragonling), shipped(t))
	playHand(t, g, 0, "dragonling", "summon:%d:0:defense")
	playHand(t, g, 0, "ancient_oath", "set:%d")
	if g.View(0).Decision != nil || g.View(1).Decision != nil {
		t.Fatal("a trap fired in its set turn")
	}
	if s := g.View(0).Me.Spells[0]; s == nil || !s.FaceDown {
		t.Fatalf("spell zone %+v, want a face-down trap", s)
	}
}
