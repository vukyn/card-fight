package effects

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// EFX-056 task 4: the six cards that use targeted Trên sân grants, run through the real scripts.

// auraGame is elfGame on a five-slot field: seat 0 holds d0 (opening hand of five), seat 1 only ogres.
func auraGame(t *testing.T, r *Runner, d0 []engine.Card, moves func(p *play)) *engine.Game {
	t.Helper()
	rules := engine.DefaultRuleset()
	rules.StartHand = 5
	rules.DeckMin, rules.DeckMax = len(d0), len(d0)
	rules.MaxHand = 10
	rules.MaxField = 5
	for seed := int64(1); seed < 20000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{d0, cardsOf(ogre, len(d0))}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		p := &play{g: g}
		moves(p)
		if p.err == nil {
			return g
		}
	}
	t.Fatal("no seed plays the scenario")
	return nil
}

// auraDeck is the named shipped cards (summon costs cleared, as in the other card tests) padded with ogres.
func auraDeck(pool map[string]engine.Card, ids ...string) []engine.Card {
	var d []engine.Card
	for _, id := range ids {
		d = append(d, free(pool, id))
	}
	return fill(d, ogre, 10)
}

// nextTurn passes both seats' turns, so seat 0 is in Main 1 again.
func (p *play) nextTurn() {
	p.do(0, "end_turn")
	p.do(1, "end_turn")
}

// skipFollow answers an open Xuống theo quân question (CRD-040) of seat with skip; nothing else.
func (p *play) skipFollow(seat engine.PlayerID) {
	if p.err != nil {
		return
	}
	if d := p.g.View(seat).Decision; d != nil && d.Trigger == engine.FollowSummonKeyword && d.Decider == seat {
		p.do(seat, "choose:skip")
	}
}

// auraAt is the view's atk_aura of seat 0's unit in slot, -1 for an empty slot (a seed whose moves failed).
func auraAt(g *engine.Game, slot int) int {
	if u := g.View(0).Me.Field[slot]; u != nil {
		return u.ATKAura
	}
	return -1
}

func TestAuraCardsTextMatchesData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	_, r := loadReal(t)
	type eff struct{ trigger, vi, en string }
	cases := []struct {
		id, name, nameVI, faction, script string
		no                                int
		effects                           []eff
	}{
		{"tang_sanzang", "Tang Sanzang", "Đường Tăng", "tay_du", "tang_sanzang.lua", 57, []eff{
			{cards.TriggerOnField, "Tôn Ngộ Không, Trư Bát Giới, Sa Tăng của bạn +2 ATK.", "Your Sun Wukong, Zhu Bajie and Sha Wujing get +2 ATK."}}},
		{"white_dragon_horse", "White Dragon Horse", "Bạch Long Mã", "tay_du", "", 58, nil},
		{"bull_demon_king", "Bull Demon King", "Ngưu Ma Vương", "tay_du", "bull_demon_king.lua", 59, []eff{
			{cards.TriggerKill, "+1 ATK.", "+1 ATK."},
			{cards.TriggerOnField, "Thiết Phiến Công Chúa và Hồng Hài Nhi của bạn +2 ATK.", "Your Princess Iron Fan and Red Boy get +2 ATK."}}},
		{"ruyi_jingu_bang", "Ruyi Jingu Bang", "Như Ý Kim Cô Bổng", "tay_du", "", 60, nil},
		{"lac_lord", "Lac Lord", "Lạc Tướng", "lac_hong", "lac_lord.lua", 11, []eff{
			{cards.TriggerOnField, "+1 ATK cho mỗi token trên sân của bạn.", "+1 ATK for each token on your field."}}},
		{"bo_chinh", "Bo Chinh", "Bồ Chính", "lac_hong", "bo_chinh.lua", 12, []eff{
			{cards.TriggerOnField, "Token của bạn +1 ATK.", "Your tokens get +1 ATK."}}},
	}
	for _, w := range cases {
		c, m := pool[w.id], meta[w.id]
		if c.Name != w.name || m.NameVI != w.nameVI || m.No != w.no || m.Series.Code != "MYT" || c.Faction != w.faction || r.Handles(w.id) != (w.script != "") {
			t.Errorf("%s identity: %q %q no %d faction %q handled %v", w.id, c.Name, m.NameVI, m.No, c.Faction, r.Handles(w.id))
		}
		if len(c.Effects) != len(w.effects) || len(m.Loc.Effects) != len(w.effects) {
			t.Errorf("%s effects %+v loc %+v", w.id, c.Effects, m.Loc.Effects)
			continue
		}
		for i, e := range w.effects {
			if c.Effects[i].Trigger != e.trigger || m.Loc.Effects[i].VI != e.vi || m.Loc.Effects[i].EN != e.en || m.Effects.Script != w.script {
				t.Errorf("%s effect %d: %+v loc %+v meta %+v", w.id, i, c.Effects[i], m.Loc.Effects[i], m.Effects)
			}
		}
	}
	if c := pool["ruyi_jingu_bang"]; c.Text != "Only for Journey West monsters: +2 ATK; on Sun Wukong, +4 ATK." ||
		c.Equip.Bonus == nil || c.Equip.Bonus.Name != "Sun Wukong" || c.Equip.Bonus.ATK != 2 {
		t.Errorf("ruyi text %q equip %+v", c.Text, c.Equip)
	}
}

func TestTangSanzangBuffsDisciples(t *testing.T) {
	pool, r := loadReal(t)
	for others, want := range map[string]int{"sun_wukong": 2, "zhu_bajie": 2, "sha_wujing": 2, "heavenly_soldier": 0} {
		ids := []string{"tang_sanzang", others}
		g := auraGame(t, r, auraDeck(pool, ids...), func(p *play) {
			needHand(p, ids...)
			p.summon(0, "tang_sanzang", 0)
			p.skipFollow(0) // a Heavenly Soldier in the hand is asked to follow Tang down (CRD-040)
			p.nextTurn()
			p.summon(0, others, 1)
		})
		if got := auraAt(g, 1); got != want {
			t.Errorf("%s atk_aura = %d, want %d", others, got, want)
		}
		if got := auraAt(g, 0); got != 0 {
			t.Errorf("Tang Sanzang gives itself %d, want 0 (%s)", got, others)
		}
	}
}

// CRD-040: any Tây Du monster is the Horse's Hiện diện (it was Tang Sanzang only).
func TestWhiteDragonHorseNeedsTayDuMonster(t *testing.T) {
	pool, r := loadReal(t)
	d0 := auraDeck(pool, "white_dragon_horse", "tang_sanzang", "sha_wujing")
	d0[0] = pool["white_dragon_horse"] // keeps its Hiện diện cost
	summonsHorse := func(g *engine.Game) bool {
		i := handIndex(g, "white_dragon_horse")
		return slices.ContainsFunc(g.LegalActions(0), func(a engine.Action) bool {
			return strings.HasPrefix(a.ID, fmt.Sprintf("summon:%d:", i))
		})
	}
	without := auraGame(t, r, d0, func(p *play) { needHand(p, "white_dragon_horse") })
	if summonsHorse(without) {
		t.Fatalf("horse summonable without a Tây Du monster: %v", without.LegalActions(0))
	}
	// An ogre (no faction) on the field is not enough.
	ogreOnly := auraGame(t, r, d0, func(p *play) {
		needHand(p, "white_dragon_horse", "ogre")
		p.summon(0, "ogre", 0)
		p.nextTurn()
	})
	if summonsHorse(ogreOnly) {
		t.Fatalf("horse summonable beside an ogre: %v", ogreOnly.LegalActions(0))
	}
	// Sha Wujing is Tây Du and not Tang Sanzang: enough now.
	withSha := auraGame(t, r, d0, func(p *play) {
		needHand(p, "white_dragon_horse", "sha_wujing")
		p.summon(0, "sha_wujing", 0)
		p.nextTurn()
	})
	if !summonsHorse(withSha) {
		t.Fatalf("horse not summonable with Sha Wujing: %v", withSha.LegalActions(0))
	}
	with := auraGame(t, r, d0, func(p *play) {
		needHand(p, "white_dragon_horse", "tang_sanzang")
		p.summon(0, "tang_sanzang", 0)
		p.nextTurn()
	})
	if !summonsHorse(with) {
		t.Fatalf("horse not summonable with Tang Sanzang: %v", with.LegalActions(0))
	}
}

func TestBullDemonKingAuraAndKill(t *testing.T) {
	pool, r := loadReal(t)
	g := auraGame(t, r, auraDeck(pool, "bull_demon_king", "red_boy"), func(p *play) {
		needHand(p, "bull_demon_king", "red_boy")
		p.summon(0, "bull_demon_king", 0)
		p.do(0, "end_turn")
		p.summon(1, "ogre", 0)
		p.do(1, "end_turn")
		p.summon(0, "red_boy", 1)
		if p.err == nil && auraAt(p.g, 1) != 2 {
			p.err = fmt.Errorf("red boy aura %d", auraAt(p.g, 1))
		}
		p.do(0, "to_battle")
		p.do(0, "attack:0:0")
	})
	if got := g.View(0).Me.Field[0].ATKBonus; got != 1 {
		t.Fatalf("Bull Demon King atk_bonus after a kill = %d, want 1", got)
	}
	if got := auraAt(g, 1); got != 2 {
		t.Fatalf("Red Boy atk_aura = %d, want 2", got)
	}
}

func TestRuyiOnSunWukong(t *testing.T) {
	pool, r := loadReal(t)
	// ruyiGame fields Sun Wukong (slot 0), Zhu Bajie (slot 1) and an Ogre (slot 2), Ruyi still in hand.
	ruyiGame := func(t *testing.T) *engine.Game {
		return auraGame(t, r, auraDeck(pool, "sun_wukong", "zhu_bajie", "ruyi_jingu_bang"), func(p *play) {
			needHand(p, "sun_wukong", "zhu_bajie", "ruyi_jingu_bang", "ogre")
			p.summon(0, "sun_wukong", 0)
			p.nextTurn()
			p.summon(0, "zhu_bajie", 1)
			p.nextTurn()
			p.summon(0, "ogre", 2)
		})
	}
	castable := func(g *engine.Game, slot int) bool {
		return slices.ContainsFunc(g.LegalActions(0), func(a engine.Action) bool {
			return a.ID == fmt.Sprintf("cast:%d:%d", handIndex(g, "ruyi_jingu_bang"), slot)
		})
	}
	for name, c := range map[string]struct{ slot, want int }{"on Sun Wukong": {0, 4}, "on another Tay Du monster": {1, 2}} {
		t.Run(name, func(t *testing.T) {
			g := ruyiGame(t)
			if !castable(g, 0) || !castable(g, 1) || castable(g, 2) {
				t.Fatalf("Ruyi targets wrong (want slots 0 and 1, not the Ogre in 2): %v", g.LegalActions(0))
			}
			if _, err := applySkip(g, 0, fmt.Sprintf("cast:%d:%d", handIndex(g, "ruyi_jingu_bang"), c.slot)); err != nil {
				t.Fatal(err)
			}
			if got := auraAt(g, c.slot); got != c.want {
				t.Fatalf("slot %d atk_aura = %d, want %d", c.slot, got, c.want)
			}
		})
	}
}

// clones: seat 0 fields the lord, then Sun Wukong, which makes one Monkey Clone per later turn.
func TestLacLordCountsTokens(t *testing.T) {
	pool, r := loadReal(t)
	want := []int{0, 1, 2}
	var seen []int
	auraGame(t, r, auraDeck(pool, "lac_lord", "sun_wukong"), func(p *play) {
		needHand(p, "lac_lord", "sun_wukong")
		seen = nil
		p.summon(0, "lac_lord", 0)
		seen = append(seen, auraAt(p.g, 0))
		p.nextTurn()
		p.summon(0, "sun_wukong", 1)
		p.nextTurn()
		for slot := 2; slot < 4; slot++ {
			p.do(0, "activate:field:1")
			p.place(0, slot, engine.StanceAttack)
			seen = append(seen, auraAt(p.g, 0))
			p.nextTurn()
		}
	})
	if !slices.Equal(seen, want) {
		t.Fatalf("Lac Lord atk_aura with 0, 1, 2 tokens = %v, want %v", seen, want)
	}
}

func TestBoChinhBuffsTokens(t *testing.T) {
	pool, r := loadReal(t)
	g := auraGame(t, r, auraDeck(pool, "bo_chinh", "sun_wukong"), func(p *play) {
		needHand(p, "bo_chinh", "sun_wukong")
		p.summon(0, "bo_chinh", 0)
		p.nextTurn()
		p.summon(0, "sun_wukong", 1)
		p.nextTurn()
		p.do(0, "activate:field:1")
		p.place(0, 2, engine.StanceAttack)
	})
	f := g.View(0).Me.Field
	if f[2] == nil || f[2].Card.ID != "monkey_clone_token" {
		t.Fatalf("slot 2 = %+v, want the Monkey Clone", f[2])
	}
	if f[2].ATKAura != 1 || f[1].ATKAura != 0 || f[0].ATKAura != 0 {
		t.Fatalf("auras token %d, monster %d, Bo Chinh %d; want 1, 0, 0", f[2].ATKAura, f[1].ATKAura, f[0].ATKAura)
	}
}
