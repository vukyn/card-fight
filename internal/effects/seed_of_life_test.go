package effects

import (
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

func TestSeedOfLifeData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	c, ok := pool["seed_of_life"]
	if !ok {
		t.Fatal("seed_of_life is not in the pool")
	}
	m := meta["seed_of_life"]
	if c.Name != "Seed of Life" || m.NameVI != "Hạt Giống Sự Sống" || m.No != 36 || m.Rarity != "rare" || c.Faction != "forest" ||
		c.Spell != engine.SpellEquip || c.Equip != (engine.EquipStats{Faction: "forest"}) ||
		c.Text != "Equip only to a Forest monster. When the equipped monster is destroyed: heal 4 HP." {
		t.Fatalf("card %+v meta %+v", c, m)
	}
	if !slices.Equal(c.Effects, []engine.Effect{{Trigger: cards.TriggerEquipDestroyed, Text: "heal 4 HP."}}) || !r.Handles("seed_of_life") {
		t.Fatalf("effects %+v handled %v", c.Effects, r.Handles("seed_of_life"))
	}
}

// seedGame: seat 0 summons an Elf Archer (3/1, Phe Rừng) in slot 0 and equips it with Seed of Life
// in turn 1, then passes; seat 1 holds an Ogre (5/5) and a Gust.
func seedGame(t *testing.T) *engine.Game {
	t.Helper()
	g := spellDuel(t, shipped(t, "elf_archer", "seed_of_life"), append([]engine.Card{ogre}, shipped(t, "gust")...))
	playHand(t, g, 0, "elf_archer", "summon:%d:0:attack")
	playHand(t, g, 0, "seed_of_life", "cast:%d:0")
	mustApply(t, g, 0, "end_turn")
	return g
}

func TestSeedOfLifeHealsWhenWearerDies(t *testing.T) {
	g := seedGame(t)
	playHand(t, g, 1, "ogre", "summon:%d:0:attack")
	mustApply(t, g, 1, "to_battle")
	evs := mustApply(t, g, 1, "attack:0:0")
	var order []string
	for _, e := range evs {
		switch {
		case e.Type == engine.EvDamage && e.Player == 0:
			order = append(order, "damage")
		case e.Type == engine.EvEffect && e.Detail == cards.TriggerEquipDestroyed && e.Card.ID == "seed_of_life":
			order = append(order, "effect")
		case e.Type == engine.EvHeal && e.Card != nil && e.Card.ID == "seed_of_life" && e.Amount == 2:
			order = append(order, "heal")
		}
	}
	if !slices.Equal(order, []string{"damage", "effect", "heal"}) {
		t.Fatalf("order %v in %+v", order, evs)
	}
	if hp := g.View(0).Me.HP; hp != 30 {
		t.Fatalf("hp %d, want 30 (2 battle damage, healed back up to the cap)", hp)
	}
	if g.View(0).Me.Spells[0] != nil {
		t.Fatal("Seed of Life still on the field")
	}
}

func TestSeedOfLifeNotWhenGustDestroysIt(t *testing.T) {
	g := seedGame(t)
	playHand(t, g, 1, "gust", "cast:%d")
	evs := mustApply(t, g, 1, "choose:p0:0")
	for _, e := range evs {
		if e.Type == engine.EvHeal || (e.Type == engine.EvEffect && e.Detail == cards.TriggerEquipDestroyed) {
			t.Fatalf("fired on Gust: %+v", e)
		}
	}
	if g.View(0).Me.Spells[0] != nil || g.View(0).Me.Field[0] == nil {
		t.Fatal("want the equip gone and the Elf Archer still on the field")
	}
}

// TestSeedOfLifeHealFeedsSovereign (EFX-053): the Seed's heal is a heal like any other, so Sylvan
// Sovereign makes the opponent lose the HP it restored.
func TestSeedOfLifeHealFeedsSovereign(t *testing.T) {
	pool, _ := loadReal(t)
	d0 := append([]engine.Card{sovereign(pool, 5)}, shipped(t, "elf_archer", "seed_of_life")...)
	g := spellDuel(t, d0, []engine.Card{ogre})
	playHand(t, g, 0, "sylvan_sovereign", "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "ogre", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")
	playHand(t, g, 0, "elf_archer", "summon:%d:1:attack")
	playHand(t, g, 0, "seed_of_life", "cast:%d:1")
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "to_battle")
	opp := g.View(1).Me.HP
	evs := mustApply(t, g, 1, "attack:0:1")
	healed := 0
	for _, e := range evs {
		if e.Type == engine.EvHeal && e.Card != nil && e.Card.ID == "seed_of_life" {
			healed = e.Amount
		}
	}
	dmg, n := sovereignDamage(evs)
	if healed == 0 || dmg != healed || n != 1 || g.View(1).Me.HP != opp-healed {
		t.Fatalf("seed healed %d, sovereign dealt %d in %d events, opponent %d (was %d)", healed, dmg, n, g.View(1).Me.HP, opp)
	}
}

func TestSeedOfLifeOnlyOnForest(t *testing.T) {
	g := spellDuel(t, shipped(t, "slime", "elf_archer", "seed_of_life"), []engine.Card{ogre})
	playHand(t, g, 0, "slime", "summon:%d:0:attack")
	if got := equipTargets(t, g, "seed_of_life"); len(got) != 0 {
		t.Fatalf("targets beside a faction-less Slime: %v", got)
	}
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "ogre", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")
	// EFX-053: the Slime dies on the Ogre and leaves a token in slot 0, which is never a target.
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "attack:0:0")
	mustApply(t, g, 0, "choose:summon")
	answerPlace(t, g, 0, 0, engine.StanceDefense)
	if u := g.View(0).Me.Field[0]; u == nil || !u.Card.Token {
		t.Fatalf("slot 0 %+v, want the Slime token", u)
	}
	mustApply(t, g, 0, "end_battle")
	playHand(t, g, 0, "elf_archer", "summon:%d:1:attack")
	if got := equipTargets(t, g, "seed_of_life"); !slices.Equal(got, []string{"1"}) {
		t.Fatalf("targets %v, want only the Elf Archer in slot 1 (not the token in slot 0)", got)
	}
}
