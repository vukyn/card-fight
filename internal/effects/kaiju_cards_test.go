package effects

import (
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-076, EFX-077: the Kaiju-role cards of CRD-028, River Serpent (MYT 97) and Molten Giant (BAS 70).

func TestKaijuCardsData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	rs, rm := pool["river_serpent"], meta["river_serpent"]
	if rs.Name != "River Serpent" || rm.NameVI != "Thuồng Luồng" || rm.Series.Code != "MYT" || rm.No != 97 || rm.Rarity != "rare" || rs.ATK != 5 || rs.DEF != 6 ||
		!slices.Equal(rs.Tags, []string{"kaiju"}) || rs.TagLimit != "kaiju" || rs.SummonOpp == nil || rs.SummonOpp.Sacrifice != 1 ||
		rs.SummonFree == nil || rs.SummonFree.OppTag != "kaiju" || rs.SpecialOnly || rs.Faction != "" {
		t.Errorf("river_serpent %+v meta %+v", rs, rm)
	}
	mg, mm := pool["molten_giant"], meta["molten_giant"]
	if mg.Name != "Molten Giant" || mm.NameVI != "Khổng Lồ Dung Nham" || mm.Series.Code != "BAS" || mm.No != 70 || mm.Rarity != "epic" || mg.ATK != 6 || mg.DEF != 6 ||
		!mg.SpecialOnly || mg.SummonOpp == nil || mg.SummonOpp.Sacrifice != 2 || mg.Faction != "" || !r.Handles("molten_giant") {
		t.Errorf("molten_giant %+v meta %+v", mg, mm)
	}
	if !slices.Equal(mg.Effects, []engine.Effect{{Trigger: engine.TriggerControllerTurnStart, Text: "Its controller loses 2 HP."}}) {
		t.Errorf("molten_giant effects %+v", mg.Effects)
	}
}

func TestMoltenGiantBurnsItsController(t *testing.T) {
	g := mercDuel(t, shipped(t, "molten_giant"), []engine.Card{ogre, ogre}, 16, 30)
	if legalHasPrefix(g, "summon:") && slices.ContainsFunc(g.LegalActions(0), func(a engine.Action) bool {
		return a.Type == engine.ActSummon && g.View(0).Me.Hand[a.HandIdx].ID == "molten_giant"
	}) {
		t.Fatal("Molten Giant listed for a Normal Summon")
	}
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "ogre", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "ogre", "summon:%d:1:attack")
	mustApply(t, g, 1, "end_turn")
	playHand(t, g, 0, "molten_giant", "summon_opp:%d:0:defense:0,1")
	v := g.View(0)
	if u := v.Opponent.Field[0]; u == nil || u.Card.ID != "molten_giant" || !u.Foreign {
		t.Fatalf("opponent field %+v", v.Opponent.Field)
	}
	me, opp := v.Me.HP, v.Opponent.HP
	mustApply(t, g, 0, "end_turn")
	if v := g.View(0); v.Opponent.HP != opp-2 || v.Me.HP != me {
		t.Fatalf("hp me %d -> %d, opponent %d -> %d; want the controller to lose 2", me, v.Me.HP, opp, v.Opponent.HP)
	}
}

func TestRiverSerpentFreeSummonAgainstAKaiju(t *testing.T) {
	serpent := shipped(t, "river_serpent")
	g := mercDuel(t, append(slices.Clone(serpent), serpent...), []engine.Card{ogre}, 16, 30)
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "ogre", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")
	if legalHasPrefix(g, "summon_free:") {
		t.Fatal("summon_free listed while the opponent holds no Cự Thú")
	}
	playHand(t, g, 0, "river_serpent", "summon_opp:%d:0:attack:0")
	// The opponent now holds a Cự Thú: only one may stand on their field, so a summon_opp must
	// sacrifice it (slot 0); the second copy also comes free to your own field.
	for _, a := range g.LegalActions(0) {
		if a.Type == engine.ActSummonOpp && !slices.Equal(a.Sacrifice, []int{0}) {
			t.Fatalf("a second Cự Thú onto their field beside the first: %s", a.ID)
		}
	}
	playHand(t, g, 0, "river_serpent", "summon_free:%d:2:defense")
	if u := g.View(0).Me.Field[2]; u == nil || u.Card.ID != "river_serpent" || u.Foreign {
		t.Fatalf("own field %+v", g.View(0).Me.Field)
	}
}
