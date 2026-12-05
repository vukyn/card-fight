package effects

import (
	"fmt"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-060 / EFX-073: Princess Iron Fan (MYT 36) and Purple-Gold Gourd (MYT 37), the first cards that
// Thu hồi on purpose, run through the real scripts.

func TestRecallCardsTextMatchesData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	_, r := loadReal(t)
	cases := []struct {
		id, name, nameVI, rarity, trigger, vi, en string
		no                                        int
		trap                                      bool
		styles                                    []string
	}{
		{"princess_iron_fan", "Princess Iron Fan", "Thiết Phiến Công Chúa", "rare", cards.TriggerPerTurn,
			"Thu hồi 1 quái đối thủ (Quạt Ba Tiêu).", "Recall 1 opponent monster (Banana Leaf Fan).", 60, false, []string{"normal", "foil"}},
		{"purple_gold_gourd", "Purple-Gold Gourd", "Bình Hồ Lô", "epic", cards.TriggerAttacked,
			"Thu hồi quái tấn công về deck của chủ nó. Có Kim Giác Ngân Giác trên sân: rút 1 lá.",
			"Recall the attacking monster to its owner's deck. If you have Golden & Silver Horn Kings on the field: draw 1 card.", 61, true,
			[]string{"normal", "foil", "fullart"}},
	}
	for _, w := range cases {
		c, m := pool[w.id], meta[w.id]
		if c.Name != w.name || m.NameVI != w.nameVI || m.No != w.no || m.Rarity != w.rarity || c.Faction != "tay_du" || m.Series.Code != "MYT" || !r.Handles(w.id) {
			t.Errorf("%s identity: %q %q no %d %q faction %q", w.id, c.Name, m.NameVI, m.No, m.Rarity, c.Faction)
		}
		if c.IsTrap() != w.trap || (!w.trap && (c.ATK != 3 || c.DEF != 3 || c.Cost != (engine.Cost{}))) {
			t.Errorf("%s type: trap %v atk %d def %d cost %+v", w.id, c.IsTrap(), c.ATK, c.DEF, c.Cost)
		}
		if len(c.Effects) != 1 || c.Effects[0].Trigger != w.trigger || c.Effects[0].Text != w.en || m.Loc.Effects[0].VI != w.vi || len(m.Loc.Effects) != 1 || m.Loc.Effects[0].EN != w.en {
			t.Errorf("%s effects %+v loc %+v", w.id, c.Effects, m.Loc.Effects)
		}
		var styles []string
		for _, p := range m.Printings {
			styles = append(styles, p.Style)
		}
		if !slices.Equal(styles, w.styles) {
			t.Errorf("%s printings %v, want %v", w.id, styles, w.styles)
		}
	}
}

// princessDuel: seat 0 holds Princess Iron Fan (summoned in slot 0 on turn 1); seat 1 holds Sun
// Wukong, summoned in slot 0 on turn 2 and, with place, activated to put a Monkey Clone token in
// slot 1. It stops in seat 0's Main 1 of turn 3. Without place the opponent field is only Wukong.
func princessDuel(t *testing.T, withToken bool) *engine.Game {
	t.Helper()
	pool, _ := loadReal(t)
	g := spellDuel(t, shipped(t, "princess_iron_fan"), []engine.Card{free(pool, "sun_wukong")})
	playHand(t, g, 0, "princess_iron_fan", "summon:%d:0:attack")
	passTurn(t, g, 0)
	playHand(t, g, 1, "sun_wukong", "summon:%d:0:attack")
	if withToken {
		mustApply(t, g, 1, "activate:field:0")
		answerPlace(t, g, 1, 1, engine.StanceAttack)
	}
	passTurn(t, g, 1)
	return g
}

func TestPrincessIronFanGateNeedsOpponentUnit(t *testing.T) {
	g := spellDuel(t, shipped(t, "princess_iron_fan"), nil)
	playHand(t, g, 0, "princess_iron_fan", "summon:%d:0:attack")
	if hasLegal(g, 0, "activate:field:0") {
		t.Fatalf("activation legal with an empty opponent field: %v", actionIDs(g.LegalActions(0)))
	}
	passTurn(t, g, 0)
	passTurn(t, g, 1)
	if hasLegal(g, 0, "activate:field:0") {
		t.Fatal("activation legal with an empty opponent field on a later turn")
	}
}

func TestPrincessIronFanRecallsOpponent(t *testing.T) {
	g := princessDuel(t, true)
	if !hasLegal(g, 0, "activate:field:0") {
		t.Fatalf("no activation: %v", actionIDs(g.LegalActions(0)))
	}
	mustApply(t, g, 0, "activate:field:0")
	for _, seat := range []engine.PlayerID{0, 1} {
		d := g.View(seat).Decision
		if d == nil || d.Private || d.Decider != 0 {
			t.Fatalf("seat %d decision %+v, want a public one decided by seat 0", seat, d)
		}
		want := fmt.Sprint([]engine.ChoiceOption{{ID: "slot:0", Label: "Sun Wukong (ô 1)", LabelEN: "Sun Wukong (slot 1)", Card: "sun_wukong"}, {ID: "slot:1", Label: "Monkey Clone (ô 2)", LabelEN: "Monkey Clone (slot 2)", Card: "monkey_clone_token"}})
		if fmt.Sprint(d.Options) != want {
			t.Fatalf("seat %d options %v, want %s (every opponent unit, token included, no skip)", seat, d.Options, want)
		}
	}
	hand := len(g.View(1).Me.Hand)
	evs := mustApply(t, g, 0, "choose:slot:0")
	v := g.View(1).Me
	if v.Field[0] != nil || len(v.Hand) != hand+1 || countID(v.Hand, "sun_wukong") != 1 {
		t.Fatalf("Wukong not in the opponent's hand: field %+v hand %d (was %d)", v.Field[0], len(v.Hand), hand)
	}
	if countType(evs, engine.EvReturn) != 1 || countType(evs, engine.EvDestroy) != 0 || len(v.Discard) != 0 {
		t.Fatalf("a recall is not a destroy: events %+v discard %+v", evs, v.Discard)
	}
	if u := g.View(0).Me.Field[0]; u == nil || u.Card.ID != "princess_iron_fan" || !u.Activated {
		t.Fatalf("Princess %+v, want her on the field with the activation spent", u)
	}
}

func TestPrincessIronFanRecallsToken(t *testing.T) {
	g := princessDuel(t, true)
	hand := len(g.View(1).Me.Hand)
	mustApply(t, g, 0, "activate:field:0")
	evs := mustApply(t, g, 0, "choose:slot:1")
	v := g.View(1).Me
	if v.Field[1] != nil || len(v.Hand) != hand || len(v.Discard) != 0 {
		t.Fatalf("token: field %+v hand %d (was %d) discard %+v, want it gone and nothing added", v.Field[1], len(v.Hand), hand, v.Discard)
	}
	if u := v.Field[0]; u == nil || u.Card.ID != "sun_wukong" {
		t.Fatalf("Wukong %+v, want it untouched", u)
	}
	var detail string
	for _, e := range evs {
		if e.Type == engine.EvReturn {
			detail = e.Detail
		}
	}
	if detail != "token" {
		t.Fatalf("return detail %q, want token", detail)
	}
}

func TestBullDemonKingBuffsPrincess(t *testing.T) {
	pool, r := loadReal(t)
	g := auraGame(t, r, auraDeck(pool, "bull_demon_king", "princess_iron_fan"), func(p *play) {
		needHand(p, "bull_demon_king", "princess_iron_fan")
		p.summon(0, "bull_demon_king", 0)
		p.nextTurn()
		p.summon(0, "princess_iron_fan", 1)
	})
	if got := auraAt(g, 1); got != 2 {
		t.Fatalf("Princess Iron Fan atk_aura = %d, want 2 (Bull Demon King names her)", got)
	}
}

// gourdDuel: seat 1 sets the Purple-Gold Gourd on turn 2 (with the extra cards summoned first);
// seat 0's hitter (ATK 5) is summoned on turn 1 and stops in its battle phase of turn 3.
func gourdDuel(t *testing.T, own ...engine.Card) *engine.Game {
	t.Helper()
	hitter := engine.Card{ID: "hitter", Name: "Hitter", ATK: 5, DEF: 1}
	g := spellDuel(t, []engine.Card{hitter}, append(shipped(t, "purple_gold_gourd"), own...))
	playHand(t, g, 0, "hitter", "summon:%d:0:attack")
	passTurn(t, g, 0)
	playHand(t, g, 1, "purple_gold_gourd", "set:%d")
	for i, c := range own {
		playHand(t, g, 1, c.ID, fmt.Sprintf("summon:%%d:%d:defense", i))
	}
	passTurn(t, g, 1)
	mustApply(t, g, 0, "to_battle")
	return g
}

// fireGourd attacks with attackID and answers the trap window by firing the gourd.
func fireGourd(t *testing.T, g *engine.Game, attackID string) []engine.Event {
	t.Helper()
	evs := mustApply(t, g, 0, attackID)
	d := g.View(1).Decision
	if d == nil || d.Window != "trap" || d.Options[0].Label != "Purple-Gold Gourd" {
		t.Fatalf("no trap window: %+v (events %+v)", d, evs)
	}
	return mustApply(t, g, 1, "choose:"+d.Options[0].ID)
}

func TestGourdRecallsAttackerToDeck(t *testing.T) {
	wall := engine.Card{ID: "wall", Name: "Wall", ATK: 1, DEF: 3}
	g := gourdDuel(t, wall)
	deck, hand, hp := g.View(0).Me.DeckCount, len(g.View(0).Me.Hand), g.View(1).Me.HP
	evs := fireGourd(t, g, "attack:0:0")
	me := g.View(0).Me
	if me.Field[0] != nil || me.DeckCount != deck+1 || len(me.Hand) != hand || len(me.Discard) != 0 {
		t.Fatalf("attacker: field %+v deck %d (was %d) hand %d (was %d) discard %+v", me.Field[0], me.DeckCount, deck, len(me.Hand), hand, me.Discard)
	}
	if u := g.View(1).Me.Field[0]; u == nil || u.Card.ID != "wall" || g.View(1).Me.HP != hp {
		t.Fatalf("defender %+v hp %d (was %d), want no damage", u, g.View(1).Me.HP, hp)
	}
	if countType(evs, engine.EvDestroy) != 0 || countType(evs, engine.EvAttack) != 0 || countType(evs, engine.EvDamage) != 0 {
		t.Fatalf("a recall ends the attack with no destroy, battle or damage: %+v", evs)
	}
	var kinds []engine.EventType
	for _, e := range evs {
		if e.Type == engine.EvReturn {
			if e.Detail != "deck" || e.HandIdx != nil {
				t.Errorf("return event %+v, want detail deck and no hand_idx", e)
			}
		}
		if e.Type == engine.EvReturn || e.Type == engine.EvShuffle {
			kinds = append(kinds, e.Type)
		}
	}
	if !slices.Equal(kinds, []engine.EventType{engine.EvReturn, engine.EvShuffle}) {
		t.Fatalf("events %v, want return then shuffle", kinds)
	}
	if !slices.ContainsFunc(g.View(1).Me.Discard, func(c engine.Card) bool { return c.ID == "purple_gold_gourd" }) {
		t.Fatalf("the gourd is not in the graveyard: %+v", g.View(1).Me.Discard)
	}
}

func TestGourdOnDirectAttack(t *testing.T) {
	g := gourdDuel(t)
	deck, hp := g.View(0).Me.DeckCount, g.View(1).Me.HP
	fireGourd(t, g, "attack:0:direct")
	if g.View(0).Me.Field[0] != nil || g.View(0).Me.DeckCount != deck+1 || g.View(1).Me.HP != hp {
		t.Fatalf("direct attack: field %+v deck %d (was %d) hp %d (was %d)", g.View(0).Me.Field[0], g.View(0).Me.DeckCount, deck, g.View(1).Me.HP, hp)
	}
}

func TestGourdDrawsWithHornKings(t *testing.T) {
	kings := engine.Card{ID: "horn_kings", Name: "Golden & Silver Horn Kings", ATK: 1, DEF: 1}
	other := engine.Card{ID: "other_unit", Name: "Other Unit", ATK: 1, DEF: 1}
	for _, tc := range []struct {
		own  engine.Card
		draw int
	}{{kings, 1}, {other, 0}} {
		g := gourdDuel(t, tc.own)
		hand := len(g.View(1).Me.Hand)
		fireGourd(t, g, "attack:0:0")
		if got := len(g.View(1).Me.Hand) - hand; got != tc.draw {
			t.Errorf("with %s on the field: hand grew by %d, want %d", tc.own.Name, got, tc.draw)
		}
		if g.View(0).Me.Field[0] != nil {
			t.Errorf("with %s: the attacker stayed", tc.own.Name)
		}
	}
}
