package effects

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-078, EFX-079: Omen Comet (MYT 114, Từ tay), Falling Stars (MYT 115, Bẫy) and the Star Shard token.

func TestThirdSummonCardsData(t *testing.T) {
	_, meta, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	c, m := pool["omen_comet"], meta["omen_comet"]
	if c.Name != "Omen Comet" || m.NameVI != "Sao Chổi Điềm Dữ" || m.No != 114 || m.Rarity != "epic" || c.Faction != "" || c.ATK != 6 || c.DEF != 2 || !c.SpecialOnly || !r.Handles("omen_comet") {
		t.Fatalf("omen_comet %+v meta %+v", c, m)
	}
	if len(c.Effects) != 1 || c.Effects[0].Trigger != cards.TriggerFromHand || len(m.Printings) != 2 {
		t.Fatalf("omen_comet effects %+v printings %d", c.Effects, len(m.Printings))
	}
	f, fm := pool["falling_stars"], meta["falling_stars"]
	if f.Name != "Falling Stars" || fm.NameVI != "Mưa Sao Băng" || fm.No != 115 || fm.Rarity != "rare" || f.Faction != "" || !f.IsTrap() || !r.Handles("falling_stars") {
		t.Fatalf("falling_stars %+v meta %+v", f, fm)
	}
	if len(f.Effects) != 1 || f.Effects[0].Trigger != cards.TriggerOppThirdSummon || f.Effects[0].Text != "destroy every monster your opponent summoned this turn." || len(fm.Printings) != 2 {
		t.Fatalf("falling_stars effects %+v", f.Effects)
	}
	tk, ok := tokens["star_shard_token"]
	if !ok || tk.Name != "Star Shard" || tk.NameVI != "Mảnh Sao" || tk.ATK != 6 || tk.DEF != 2 || len(tk.Printings) != 2 {
		t.Fatalf("star_shard_token %+v ok %v", tk, ok)
	}
}

// thirdSummonDuel deals seat 0 a Sprout and Snow White (one Normal Summon plus Dwarf tokens: well past
// three summons in one turn) and seat 1 the given cards, on a 5-slot field.
func thirdSummonDuel(t *testing.T, d1 []engine.Card) *engine.Game {
	t.Helper()
	return wideDuel(t, shipped(t, "sprout", "snow_white"), d1)
}

// summonSnowWhite plays Snow White into slot 0 and places her Dwarf tokens until seat 1's
// third-summon window opens, which it returns.
func summonSnowWhite(t *testing.T, g *engine.Game, slot int) *engine.Decision {
	t.Helper()
	playHand(t, g, 0, "snow_white", fmt.Sprintf("summon:%%d:%d:attack", slot))
	for range 10 {
		if d := g.View(1).Decision; d != nil && d.Window == engine.ThirdSummonWindow {
			return d
		}
		d := g.View(0).Decision
		if d == nil || d.Window != "place" {
			break
		}
		mustApply(t, g, 0, "choose:"+d.Options[0].ID)
	}
	return g.View(1).Decision
}

func TestOmenCometAnswersThirdSummon(t *testing.T) {
	g := thirdSummonDuel(t, shipped(t, "omen_comet"))
	idx := handOf(g, 1, "omen_comet")
	d := summonSnowWhite(t, g, 0)
	if d == nil || d.Window != engine.ThirdSummonWindow || d.Decider != 1 || !slices.Contains(chainOptionIDs(d), fmt.Sprintf("hand:%d", idx)) {
		t.Fatalf("decision %+v, want the third-summon window with hand:%d", d, idx)
	}
	mustApply(t, g, 1, fmt.Sprintf("choose:hand:%d", idx))
	settleDecisions(t, g)
	mine, theirs := g.View(1).Me.Field, g.View(0).Me.Field
	var comets, shards int
	for _, u := range mine {
		if u != nil {
			if u.Card.ID != "omen_comet" || u.Stance != engine.StanceAttack || unitATK(u) != 6 || u.Card.DEF != 2 {
				t.Fatalf("seat 1 field unit %+v", u)
			}
			comets++
		}
	}
	for _, u := range theirs {
		if u != nil {
			if u.Card.ID != "star_shard_token" || u.Stance != engine.StanceAttack || unitATK(u) != 6 || u.Card.DEF != 2 {
				t.Fatalf("seat 0 field unit %+v", u)
			}
			shards++
		}
	}
	if comets != 1 || shards != 1 {
		t.Fatalf("fields hold %d comet / %d shard, want 1 / 1", comets, shards)
	}
	if handOf(g, 1, "omen_comet") >= 0 {
		t.Fatal("Omen Comet still in hand")
	}
	if d := g.View(1).Decision; d != nil {
		t.Fatalf("decision %+v still open", d)
	}
}

// In an ordinary RUL-030 chain window the comet is not offered (its gate wants kind third_summon).
func TestOmenCometNotOfferedInChainWindow(t *testing.T) {
	g := spellDuel(t, shipped(t, "borrowed_luck"), shipped(t, "omen_comet", "moth_spirit"))
	playHand(t, g, 0, "borrowed_luck", "cast:%d")
	d := chainWindow(g, 1)
	if d == nil || d.Window != "chain" {
		t.Fatalf("seat 1 decision %+v, want the open RUL-030 chain window", d)
	}
	// Moth Spirit keeps the window open (the comet's closed gate alone would leave no option, so no window).
	if !slices.ContainsFunc(d.Options, func(o engine.ChoiceOption) bool { return o.Card == "moth_spirit" }) ||
		slices.ContainsFunc(d.Options, func(o engine.ChoiceOption) bool { return o.Card == "omen_comet" }) {
		t.Fatalf("chain window offers Omen Comet: %+v", d)
	}
}

func TestFallingStarsDestroysOnlyThisTurnsSummons(t *testing.T) {
	g := thirdSummonDuel(t, shipped(t, "falling_stars"))
	playHand(t, g, 0, "sprout", "summon:%d:0:attack") // the older unit, turn 1
	mustApply(t, g, 0, "end_turn")
	settleDecisions(t, g)
	playHand(t, g, 1, "falling_stars", "set:%d")
	mustApply(t, g, 1, "end_turn")
	settleDecisions(t, g)
	d := summonSnowWhite(t, g, 1)
	if d == nil || d.Window != engine.ThirdSummonWindow || !slices.ContainsFunc(d.Options, func(o engine.ChoiceOption) bool { return strings.HasPrefix(o.ID, "trap:") }) {
		t.Fatalf("decision %+v, want the third-summon window with the trap", d)
	}
	trap := slices.IndexFunc(d.Options, func(o engine.ChoiceOption) bool { return strings.HasPrefix(o.ID, "trap:") })
	mustApply(t, g, 1, "choose:"+d.Options[trap].ID)
	settleDecisions(t, g)
	field := g.View(0).Me.Field
	if field[0] == nil {
		t.Fatal("the older unit was destroyed")
	}
	for slot := 1; slot < len(field); slot++ {
		if field[slot] != nil {
			t.Fatalf("slot %d still holds %s", slot, field[slot].Card.ID)
		}
	}
}
