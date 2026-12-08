package effects

import (
	"fmt"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestKnightCommanderData pins Knight Commander's identity, price and texts (RUL-016, EFX-035).
func TestKnightCommanderData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	c, m := pool["knight_commander"], meta["knight_commander"]
	if c.Name != "Knight Commander" || m.NameVI != "Thống Lĩnh Hiệp Sĩ" || m.No != 48 || m.Rarity != "legendary" || c.Faction != "knight" {
		t.Errorf("identity: %q %q no %d %q %q", c.Name, m.NameVI, m.No, m.Rarity, c.Faction)
	}
	if c.ATK != 9 || c.DEF != 8 || !c.NoSpecialSummon {
		t.Errorf("stats %d/%d no_special_summon %v", c.ATK, c.DEF, c.NoSpecialSummon)
	}
	want := []engine.Presence{{Name: "Elite Swordsman"}, {Name: "Dark Knight"}}
	if c.Cost.Sacrifice != 2 || !slices.Equal(c.Cost.Requirements(), want) || c.Cost.HP != 0 || c.Cost.Presence != nil || c.Cost.SacrificeMatch != nil {
		t.Errorf("cost %+v requirements %+v", c.Cost, c.Cost.Requirements())
	}
	// Elite's effect reads like Elite's; the Khi tấn công keeps Dark Knight's old −2/−2 (CRD-021 cut
	// only Dark Knight's to −1/−1).
	commanderAttackText := "the attacked monster gets −2 ATK / −2 DEF for that battle."
	wantEffects := []engine.Effect{{Trigger: "attack", Text: commanderAttackText}, {Trigger: "on_field", Text: eliteOnFieldText}}
	if !slices.Equal(c.Effects, wantEffects) || m.Effects == nil || m.Effects.Script != "knight_commander.lua" {
		t.Errorf("effects %+v meta %+v", c.Effects, m.Effects)
	}
}

// commanderGame plays seat 0 (seat 1 only ends turns): Ogres in slots 0 and 1, Elite Swordsman
// over slot 0, Dark Knight over slot 1, Knight Commander over both, then an Ogre in slot 1.
func commanderGame(t *testing.T) *engine.Game {
	t.Helper()
	pool, r := loadReal(t)
	d0 := append([]engine.Card{pool["elite_swordsman"], pool["dark_knight"], pool["knight_commander"]}, cardsOf(ogre, 12)...)
	hand := func(p *play, id string) int {
		i := slices.IndexFunc(p.g.View(0).Me.Hand, func(c engine.Card) bool { return c.ID == id })
		if i < 0 && p.err == nil {
			p.err = fmt.Errorf("no %s in hand", id)
		}
		return i
	}
	pass := func(p *play) {
		p.do(0, "end_turn")
		p.do(1, "end_turn")
	}
	moves := func(p *play) {
		p.summon(0, "ogre", 0)
		pass(p)
		p.summon(0, "ogre", 1)
		pass(p)
		p.do(0, fmt.Sprintf("summon:%d:0:attack:0", hand(p, "elite_swordsman")))
		pass(p)
		p.do(0, fmt.Sprintf("summon:%d:1:attack:1", hand(p, "dark_knight")))
		pass(p)
		p.do(0, fmt.Sprintf("summon:%d:0:attack:0,1", hand(p, "knight_commander")))
		pass(p)
		p.summon(0, "ogre", 1)
	}
	return duelGame(t, r, d0, cardsOf(victim, 15), 5, moves, always)
}

func TestKnightCommanderSummonedOverEliteAndDarkKnight(t *testing.T) {
	g := commanderGame(t)
	v := g.View(0)
	if u := v.Me.Field[0]; u == nil || u.Card.ID != "knight_commander" || u.ATKAura != 0 {
		t.Fatalf("slot 0 %+v, want the Commander with no aura of its own", u)
	}
	// Trên sân: +1 ATK to every other own monster.
	if u := v.Me.Field[1]; u == nil || u.Card.ID != "ogre" || u.ATKAura != 1 {
		t.Fatalf("slot 1 %+v, want an Ogre with aura 1", u)
	}
	var grave []string
	for _, c := range v.Me.Discard {
		grave = append(grave, c.ID)
	}
	if !slices.Contains(grave, "elite_swordsman") || !slices.Contains(grave, "dark_knight") {
		t.Fatalf("graveyard %v, want both sacrificed knights", grave)
	}
}

func TestKnightCommanderWeakensTarget(t *testing.T) {
	g := commanderGame(t)
	mustApply(t, g, 0, "end_turn")
	victimHand := slices.IndexFunc(g.View(1).Me.Hand, func(c engine.Card) bool { return c.ID == "victim" })
	mustApply(t, g, 1, fmt.Sprintf("summon:%d:0:defense", victimHand))
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "to_battle")
	evs := mustApply(t, g, 0, "attack:0:0")
	var mod string
	for _, e := range evs {
		if e.Type == engine.EvEffect && e.Detail == engine.TriggerAttack { // RUL-018 OC4: the mod rides on effect(attack)
			mod = e.Mod
		}
	}
	if mod != "-2/-2" {
		t.Fatalf("attack mod %q, want -2/-2", mod)
	}
}
