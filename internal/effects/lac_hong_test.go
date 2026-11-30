package effects

import (
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// CRD-015: the four scripted cards of the first Lạc Hồng wave, run through the real Lua runner.

func TestCoconutBoyDrawsWhenDestroyed(t *testing.T) {
	pool, r := loadReal(t)
	if !r.Handles("coconut_boy") {
		t.Fatal("no script for coconut_boy")
	}
	api := &recAPI{}
	r.OnDestroyed(api, 1, pool["coconut_boy"])
	if !slices.Equal(api.calls, [][2]int{{1, 1}}) {
		t.Fatalf("draws %v, want [[1 1]]", api.calls)
	}
}

func TestMaiAnTiemDrawsOnlyWhenItDidNotAttack(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["mai_an_tiem"]
	idle := &recAPI{}
	r.OnTurnEnd(idle, 0, card)
	if !slices.Equal(idle.calls, [][2]int{{0, 1}}) {
		t.Fatalf("idle draws %v, want [[0 1]]", idle.calls)
	}
	fought := &recAPI{attacked: true}
	r.OnTurnEnd(fought, 0, card)
	if len(fought.calls) != 0 {
		t.Fatalf("draws after attacking %v, want none", fought.calls)
	}
}

func TestSquareRiceCakeGateHealAndDraw(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["square_rice_cake"]
	if r.CanCast(&recAPI{hp: 30, maxHP: 30}, 0, card) {
		t.Fatal("castable at full HP")
	}
	if !r.CanCast(&recAPI{hp: 29, maxHP: 30}, 0, card) {
		t.Fatal("not castable with 1 HP missing")
	}
	api := &recAPI{}
	r.OnCast(api, 0, card)
	if !slices.Equal(api.healed, []int{3}) || !slices.Equal(api.calls, [][2]int{{0, 1}}) {
		t.Fatalf("healed %v draws %v, want [3] and [[0 1]]", api.healed, api.calls)
	}
}

func TestHungKingsOfferingWithAndWithoutTheKing(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["hung_kings_offering"]
	plain := &recAPI{ownField: []engine.FieldUnit{{Slot: 0, ID: "coconut_boy", Name: "Coconut Boy"}}}
	r.OnCast(plain, 0, card)
	if len(plain.healed) != 0 || !slices.Equal(plain.calls, [][2]int{{0, 1}}) {
		t.Fatalf("without the King: healed %v draws %v", plain.healed, plain.calls)
	}
	king := &recAPI{ownField: []engine.FieldUnit{{Slot: 2, ID: "hung_king_xviii", Name: "Hung King XVIII"}}}
	r.OnCast(king, 0, card)
	if !slices.Equal(king.healed, []int{3}) || !slices.Equal(king.calls, [][2]int{{0, 1}, {0, 1}}) {
		t.Fatalf("with the King: healed %v draws %v", king.healed, king.calls)
	}
}

// In a real game the Offering resolves through the engine: one draw, no error logged, to the graveyard.
func TestHungKingsOfferingInGame(t *testing.T) {
	g := spellDuel(t, shipped(t, "hung_kings_offering"), nil)
	hand := len(g.View(0).Me.Hand)
	evs := playHand(t, g, 0, "hung_kings_offering", "cast:%d")
	draws := 0
	for _, e := range evs {
		if e.Type == engine.EvDraw && e.Player == 0 {
			draws++
		}
	}
	v := g.View(0)
	if draws != 1 || len(v.Me.Hand) != hand || v.Me.Discard[len(v.Me.Discard)-1].ID != "hung_kings_offering" {
		t.Fatalf("draws %d hand %d (was %d) discard %+v", draws, len(v.Me.Hand), hand, v.Me.Discard)
	}
}

// Lang Lieu (EFX-065): its Triệu hồi thường creates a Square Rice Cake in the hand; once cast,
// the created cake vanishes instead of reaching the graveyard.
func TestLangLieuCreatesCakeThatVanishes(t *testing.T) {
	pool, r := loadReal(t)
	g := elfGame(t, r, append([]engine.Card{pool["lang_lieu"]}, cardsOf(ogre, 10)...), append([]engine.Card{brute}, cardsOf(ogre, 10)...), 30, func(p *play) {
		needHand(p, "lang_lieu")
		p.summon(0, "lang_lieu", 0)
	}, always)
	i := slices.IndexFunc(g.View(0).Me.Hand, func(c engine.Card) bool { return c.ID == "square_rice_cake" })
	if i < 0 || !g.View(0).Me.Hand[i].Created {
		t.Fatalf("no created cake in hand: %+v", g.View(0).Me.Hand)
	}
	p := &play{g: g}
	p.do(0, "end_turn")
	p.summon(1, "brute", 0)
	p.do(1, "to_battle")
	p.do(1, "attack:0:0")
	p.do(1, "end_turn")
	p.cast(0, "square_rice_cake")
	if p.err != nil {
		t.Fatal(p.err)
	}
	for _, c := range g.View(0).Me.Discard {
		if c.ID == "square_rice_cake" {
			t.Fatalf("the created cake reached the graveyard: %+v", g.View(0).Me.Discard)
		}
	}
	if slices.ContainsFunc(g.View(0).Me.Hand, func(c engine.Card) bool { return c.ID == "square_rice_cake" }) {
		t.Fatal("the cake is still in hand")
	}
}
