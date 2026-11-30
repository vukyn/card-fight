package effects

import (
	"fmt"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// EFX-062: Divine Crossbow, Golden Turtle, An Duong Vuong (MYT 39-41, Phe Lạc Hồng) and Alchemy
// Furnace (MYT 42, Phe Tây Du), the first continuous spells with scripts and counters, run through
// the real scripts.

var (
	myChau = engine.Card{ID: "fake_my_chau", Name: "My Chau", ATK: 1, DEF: 1}
	hammer = engine.Card{ID: "fake_hammer", Name: "Hammer", ATK: 9, DEF: 9}
)

func TestSpellCounterCardsTextMatchesData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	_, r := loadReal(t)
	type effect struct{ trigger, vi, en string }
	cases := []struct {
		id, name, nameVI, rarity, faction string
		no                                int
		effects                           []effect
		styles                            []string
	}{
		{"divine_crossbow", "Divine Crossbow", "Nỏ Thần", "epic", "lac_hong", 39, []effect{
			{cards.TriggerTurnStart, "+1 Lẫy (tối đa 5).", "+1 Bolt (up to 5)."},
			{cards.TriggerPerTurn, "Gây sát thương bằng số Lẫy cho đối thủ, rồi Lẫy về 1.", "Deal damage equal to the Bolt counters to the opponent, then reset Bolt to 1."},
		}, []string{"normal", "foil", "fullart"}},
		{"golden_turtle", "Golden Turtle", "Thần Kim Quy", "rare", "lac_hong", 40, []effect{
			{cards.TriggerPerTurn, "+1 Lẫy cho Nỏ Thần của bạn.", "+1 Bolt on your Divine Crossbow."},
		}, []string{"normal", "foil"}},
		{"an_duong_vuong", "An Duong Vuong", "An Dương Vương", "legendary", "lac_hong", 41, []effect{
			{cards.TriggerOnField, "Nỏ Thần gây thêm 2 sát thương.", "Divine Crossbow deals 2 more damage."},
			{cards.TriggerDestroyed, "Triệu hồi ĐB Thần Kim Quy từ deck.", "Special Summon Golden Turtle from the deck."},
		}, []string{"normal", "foil", "fullart"}},
		{"alchemy_furnace", "Alchemy Furnace", "Lò Luyện Đan", "epic", "tay_du", 42, []effect{
			{cards.TriggerTurnEnd, "+1 Kim Đan (tối đa 3).", "+1 Elixir (up to 3)."},
			{cards.TriggerPerTurn, "Dùng 1 Kim Đan: hồi 3 HP hoặc +2 ATK cho 1 quái đến hết lượt.", "Spend 1 Elixir: heal 3 HP or give 1 monster +2 ATK until end of turn."},
		}, []string{"normal", "foil", "fullart"}},
	}
	for _, w := range cases {
		c, m := pool[w.id], meta[w.id]
		if c.Name != w.name || m.NameVI != w.nameVI || m.No != w.no || m.Rarity != w.rarity || c.Faction != w.faction || m.Series.Code != "MYT" || !r.Handles(w.id) {
			t.Errorf("%s identity: %q %q no %d %q faction %q", w.id, c.Name, m.NameVI, m.No, m.Rarity, c.Faction)
		}
		if len(c.Effects) != len(w.effects) || len(m.Loc.Effects) != len(w.effects) {
			t.Errorf("%s effects %+v loc %+v", w.id, c.Effects, m.Loc.Effects)
			continue
		}
		for i, e := range w.effects {
			if c.Effects[i].Trigger != e.trigger || c.Effects[i].Text != e.en || m.Loc.Effects[i].VI != e.vi || m.Loc.Effects[i].EN != e.en {
				t.Errorf("%s effect %d: %+v loc %+v", w.id, i, c.Effects[i], m.Loc.Effects[i])
			}
		}
		var styles []string
		for _, p := range m.Printings {
			styles = append(styles, p.Style)
		}
		if !slices.Equal(styles, w.styles) {
			t.Errorf("%s printings %v, want %v", w.id, styles, w.styles)
		}
	}
	cb := pool["divine_crossbow"]
	if cb.Spell != engine.SpellContinuous || !cb.OnePerField || cb.CountersStart["bolt"] != 1 || cb.Continuous.Turns != 0 {
		t.Errorf("divine_crossbow data: %+v", cb)
	}
	af := pool["alchemy_furnace"]
	if af.Spell != engine.SpellContinuous || af.Continuous.Turns != 3 || af.OnePerField || len(af.CountersStart) != 0 {
		t.Errorf("alchemy_furnace data: %+v", af)
	}
	if tt := pool["golden_turtle"]; tt.ATK != 2 || tt.DEF != 5 || !tt.Taunt || tt.Cost != (engine.Cost{}) {
		t.Errorf("golden_turtle data: %+v", tt)
	}
	if a := pool["an_duong_vuong"]; a.ATK != 6 || a.DEF != 6 || a.Cost != (engine.Cost{Sacrifice: 2}) {
		t.Errorf("an_duong_vuong data: %+v", a)
	}
}

// counterDuel is spellDuel with a chosen starting HP and a predicate on the dealt hands (seat 0
// first, every listed card in the opening hand).
func counterDuel(t *testing.T, startHP int, d0, d1 []engine.Card, ok func(g *engine.Game) bool) *engine.Game {
	t.Helper()
	_, r := loadReal(t)
	const deckSize = 14
	rules := engine.DefaultRuleset()
	rules.StartHand = 9
	rules.MaxHand = 12
	rules.DeckSize = deckSize
	if startHP > 0 {
		rules.StartHP = startHP
	}
	padTo := func(d []engine.Card) []engine.Card {
		return append(slices.Clone(d), slices.Repeat([]engine.Card{pad}, deckSize-len(d))...)
	}
	holds := func(g *engine.Game, p engine.PlayerID, d []engine.Card) bool {
		for _, c := range d {
			if countID(g.View(p).Me.Hand, c.ID) < countID(d, c.ID) {
				return false
			}
		}
		return true
	}
	for seed := int64(1); seed < 20000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{padTo(d0), padTo(d1)}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() == 0 && holds(g, 0, d0) && holds(g, 1, d1) && (ok == nil || ok(g)) {
			return g
		}
	}
	t.Fatal("no seed deals the hands")
	return nil
}

// crossbowCards is a free (no Hiến tế) set from the shipped pool plus the fakes.
func crossbowCards(t *testing.T, ids ...string) []engine.Card {
	t.Helper()
	pool, _ := loadReal(t)
	var out []engine.Card
	for _, id := range ids {
		switch id {
		case "fake_my_chau":
			out = append(out, myChau)
		case "fake_hammer":
			out = append(out, hammer)
		case "sprout":
			out = append(out, sprout)
		default:
			c, ok := pool[id]
			if !ok {
				t.Fatalf("unknown card %s", id)
			}
			c.Cost = engine.Cost{}
			out = append(out, c)
		}
	}
	return out
}

func zoneBolt(g *engine.Game, seat engine.PlayerID) int {
	s := g.View(seat).Me.Spells[0]
	if s == nil {
		return -1
	}
	for _, c := range s.CounterView {
		if c.Kind == "bolt" {
			return c.Count
		}
	}
	return 0
}

func zoneCount(g *engine.Game, seat engine.PlayerID, kind string) int {
	s := g.View(seat).Me.Spells[0]
	if s == nil {
		return -1
	}
	for _, c := range s.CounterView {
		if c.Kind == kind {
			return c.Count
		}
	}
	return 0
}

func TestCrossbowEntersWithOneBolt(t *testing.T) {
	g := spellDuel(t, shipped(t, "divine_crossbow"), nil)
	if hasLegal(g, 0, "activate:zone:0") {
		t.Fatal("activation legal before the cast")
	}
	evs := playHand(t, g, 0, "divine_crossbow", "cast:%d")
	s := g.View(0).Me.Spells[0]
	if s == nil || s.Card.ID != "divine_crossbow" || s.TurnsLeft != 0 || zoneBolt(g, 0) != 1 {
		t.Fatalf("zone %+v, want a Crossbow with 1 bolt and no countdown", s)
	}
	if o := g.View(1).Opponent.Spells[0]; o == nil || len(o.CounterView) != 1 || o.CounterView[0].Count != 1 {
		t.Fatalf("the opponent does not see the public counter: %+v", o)
	}
	if countType(evs, engine.EvCounter) != 1 {
		t.Fatalf("want one counter event for the starting bolt: %+v", evs)
	}
	if !hasLegal(g, 0, "activate:zone:0") {
		t.Fatalf("no activation with 1 bolt: %v", actionIDs(g.LegalActions(0)))
	}
}

func TestCrossbowTurnStartAddsUpToFive(t *testing.T) {
	g := spellDuel(t, shipped(t, "divine_crossbow"), nil)
	playHand(t, g, 0, "divine_crossbow", "cast:%d")
	var seen []int
	for i := 0; i < 5; i++ {
		passTurn(t, g, 0)
		passTurn(t, g, 1)
		seen = append(seen, zoneBolt(g, 0))
	}
	if !slices.Equal(seen, []int{2, 3, 4, 5, 5}) {
		t.Fatalf("bolts at each own turn start %v, want 2 3 4 5 5 (max 5)", seen)
	}
}

func TestCrossbowFiresAndResets(t *testing.T) {
	g := spellDuel(t, shipped(t, "divine_crossbow"), nil)
	playHand(t, g, 0, "divine_crossbow", "cast:%d")
	passTurn(t, g, 0)
	passTurn(t, g, 1)
	if zoneBolt(g, 0) != 2 {
		t.Fatalf("bolts %d, want 2", zoneBolt(g, 0))
	}
	hp := g.View(0).Opponent.HP
	mustApply(t, g, 0, "activate:zone:0")
	if d := g.View(0).Decision; d == nil || d.Private || len(d.Options) != 1 || d.Options[0].ID != "fire" {
		t.Fatalf("decision %+v, want one public fire option", d)
	}
	mustApply(t, g, 0, "choose:fire")
	if got := g.View(0).Opponent.HP; got != hp-2 {
		t.Fatalf("opponent HP %d, want %d (damage = bolts)", got, hp-2)
	}
	if zoneBolt(g, 0) != 1 {
		t.Fatalf("bolts %d, want reset to 1", zoneBolt(g, 0))
	}
	if s := g.View(0).Me.Spells[0]; s == nil || !s.Activated || hasLegal(g, 0, "activate:zone:0") {
		t.Fatalf("zone %+v, want the activation spent for the turn", s)
	}
}

func TestCrossbowBonusFromKingAndMyChau(t *testing.T) {
	g := counterDuel(t, 0, crossbowCards(t, "divine_crossbow", "an_duong_vuong", "fake_my_chau"), nil, nil)
	playHand(t, g, 0, "divine_crossbow", "cast:%d")
	playHand(t, g, 0, "an_duong_vuong", "summon:%d:0:defense")
	if u := g.View(0).Me.Field[0]; u == nil || u.ATKAura != 0 {
		t.Fatalf("An Duong Vuong %+v, want no ATK aura (the hook returns 0)", u)
	}
	passTurn(t, g, 0)
	passTurn(t, g, 1)
	playHand(t, g, 0, "fake_my_chau", "summon:%d:1:defense") // one summon a turn
	passTurn(t, g, 0)
	passTurn(t, g, 1)
	hp := g.View(0).Opponent.HP
	mustApply(t, g, 0, "activate:zone:0")
	mustApply(t, g, 0, "choose:fire")
	if got, want := g.View(0).Opponent.HP, hp-(3+2*2); got != want {
		t.Fatalf("opponent HP %d, want %d (3 bolts + 2 each for the king and My Chau)", got, want)
	}
}

func TestCrossbowOnePerField(t *testing.T) {
	g := spellDuel(t, shipped(t, "divine_crossbow", "divine_crossbow"), nil)
	i := handOf(g, 0, "divine_crossbow")
	mustApply(t, g, 0, fmt.Sprintf("cast:%d", i))
	j := handOf(g, 0, "divine_crossbow")
	if j < 0 {
		t.Fatal("the second Crossbow left the hand")
	}
	if hasLegal(g, 0, fmt.Sprintf("cast:%d", j)) {
		t.Fatalf("a second Crossbow is castable: %v", actionIDs(g.LegalActions(0)))
	}
}

func TestCrossbowLethalShot(t *testing.T) {
	g := counterDuel(t, 2, crossbowCards(t, "divine_crossbow"), nil, nil)
	playHand(t, g, 0, "divine_crossbow", "cast:%d")
	passTurn(t, g, 0)
	passTurn(t, g, 1)
	mustApply(t, g, 0, "activate:zone:0")
	mustApply(t, g, 0, "choose:fire")
	v := g.View(0)
	if !v.Over || v.Winner == nil || *v.Winner != 0 || v.Opponent.HP != 0 {
		t.Fatalf("over %v winner %v opponent HP %d, want seat 0 winning at 0 HP", v.Over, v.Winner, v.Opponent.HP)
	}
}

func TestTurtleAddsBolt(t *testing.T) {
	alone := spellDuel(t, crossbowCards(t, "golden_turtle"), nil)
	playHand(t, alone, 0, "golden_turtle", "summon:%d:0:attack")
	if hasLegal(alone, 0, "activate:field:0") {
		t.Fatal("the Turtle activates without a Crossbow")
	}

	g := spellDuel(t, append(crossbowCards(t, "divine_crossbow"), crossbowCards(t, "golden_turtle")...), nil)
	playHand(t, g, 0, "divine_crossbow", "cast:%d")
	playHand(t, g, 0, "golden_turtle", "summon:%d:0:attack")
	mustApply(t, g, 0, "activate:field:0")
	if zoneBolt(g, 0) != 2 {
		t.Fatalf("bolts %d after the first activation, want 2", zoneBolt(g, 0))
	}
	passTurn(t, g, 0)
	passTurn(t, g, 1) // turn start +1 -> 3
	mustApply(t, g, 0, "activate:field:0")
	if zoneBolt(g, 0) != 4 {
		t.Fatalf("bolts %d, want 4", zoneBolt(g, 0))
	}
	passTurn(t, g, 0)
	passTurn(t, g, 1) // turn start +1 -> 5
	if zoneBolt(g, 0) != 5 || hasLegal(g, 0, "activate:field:0") {
		t.Fatalf("bolts %d legal %v, want 5 bolts and no Turtle activation", zoneBolt(g, 0), actionIDs(g.LegalActions(0)))
	}
}

func TestAnDuongVuongSummonsTurtleFromDeck(t *testing.T) {
	d0 := crossbowCards(t, "an_duong_vuong")
	g := counterDuelWithDeckCard(t, d0, crossbowCards(t, "fake_hammer"), "golden_turtle")
	playHand(t, g, 0, "an_duong_vuong", "summon:%d:0:attack")
	passTurn(t, g, 0)
	playHand(t, g, 1, "fake_hammer", "summon:%d:0:attack")
	passTurn(t, g, 1)
	passTurn(t, g, 0)
	deck := g.View(0).Me.DeckCount
	mustApply(t, g, 1, "to_battle")
	mustApply(t, g, 1, "attack:0:0")
	evs := answerPlace(t, g, 0, 1, engine.StanceDefense)
	f := g.View(0).Me.Field
	if f[0] != nil || f[1] == nil || f[1].Card.ID != "golden_turtle" || f[1].Stance != engine.StanceDefense {
		t.Fatalf("field %+v %+v, want the king gone and a Turtle in slot 1 (defense)", f[0], f[1])
	}
	if got := g.View(0).Me.DeckCount; got != deck-1 {
		t.Fatalf("deck %d, want %d", got, deck-1)
	}
	var from string
	for _, e := range evs {
		if e.Type == engine.EvSummon {
			from = string(e.From)
		}
	}
	if from != "deck" {
		t.Fatalf("summon came from %q, want the deck: %+v", from, evs)
	}
}

func TestAnDuongVuongNoTurtleNoDecision(t *testing.T) {
	g := counterDuel(t, 0, crossbowCards(t, "an_duong_vuong"), crossbowCards(t, "fake_hammer"), nil)
	playHand(t, g, 0, "an_duong_vuong", "summon:%d:0:attack")
	passTurn(t, g, 0)
	playHand(t, g, 1, "fake_hammer", "summon:%d:0:attack")
	passTurn(t, g, 1)
	passTurn(t, g, 0)
	mustApply(t, g, 1, "to_battle")
	mustApply(t, g, 1, "attack:0:0")
	if d := g.View(0).Decision; d != nil {
		t.Fatalf("decision %+v with no Turtle anywhere", d)
	}
	if f := g.View(0).Me.Field[0]; f != nil {
		t.Fatalf("the king survived: %+v", f)
	}
}

// counterDuelWithDeckCard deals d0/d1 in hand and keeps one copy of id out of seat 0's opening
// hand, inside its deck.
func counterDuelWithDeckCard(t *testing.T, d0, d1 []engine.Card, id string) *engine.Game {
	t.Helper()
	pool, _ := loadReal(t)
	c := pool[id]
	c.Cost = engine.Cost{}
	return counterDuelDeck(t, d0, d1, c)
}

func counterDuelDeck(t *testing.T, d0, d1 []engine.Card, deckCard engine.Card) *engine.Game {
	t.Helper()
	_, r := loadReal(t)
	const deckSize = 14
	rules := engine.DefaultRuleset()
	rules.StartHand = 9
	rules.MaxHand = 12
	rules.DeckSize = deckSize
	full := func(d []engine.Card, extra ...engine.Card) []engine.Card {
		out := append(slices.Clone(d), extra...)
		return append(out, slices.Repeat([]engine.Card{pad}, deckSize-len(out))...)
	}
	for seed := int64(1); seed < 20000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{full(d0, deckCard), full(d1)}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 || countID(g.View(0).Me.Hand, deckCard.ID) != 0 {
			continue
		}
		ok := true
		for _, c := range d0 {
			ok = ok && countID(g.View(0).Me.Hand, c.ID) >= countID(d0, c.ID)
		}
		for _, c := range d1 {
			ok = ok && countID(g.View(1).Me.Hand, c.ID) >= countID(d1, c.ID)
		}
		if ok {
			return g
		}
	}
	t.Fatal("no seed keeps the card in the deck")
	return nil
}

func TestFurnaceTurnEndAddsElixir(t *testing.T) {
	g := spellDuel(t, shipped(t, "alchemy_furnace"), nil)
	playHand(t, g, 0, "alchemy_furnace", "cast:%d")
	if zoneCount(g, 0, "elixir") != 0 || hasLegal(g, 0, "activate:zone:0") {
		t.Fatalf("a fresh Furnace holds %d elixir, activation %v", zoneCount(g, 0, "elixir"), hasLegal(g, 0, "activate:zone:0"))
	}
	var seen []int
	for i := 0; i < 2; i++ {
		passTurn(t, g, 0)
		seen = append(seen, zoneCount(g, 0, "elixir"))
		passTurn(t, g, 1)
	}
	if !slices.Equal(seen, []int{1, 2}) {
		t.Fatalf("elixir after each own End phase %v, want 1 2", seen)
	}
}

func TestFurnaceHealOrBoost(t *testing.T) {
	// Without a monster the step offers only the heal.
	g := spellDuel(t, shipped(t, "alchemy_furnace"), nil)
	playHand(t, g, 0, "alchemy_furnace", "cast:%d")
	passTurn(t, g, 0)
	passTurn(t, g, 1)
	mustApply(t, g, 0, "activate:zone:0")
	if got := zoneCount(g, 0, "elixir"); got != 0 {
		t.Fatalf("elixir %d right after activating, want 0 (spent in the cost)", got)
	}
	d := g.View(0).Decision
	if d == nil || d.Private || len(d.Options) != 1 || d.Options[0].ID != "heal" {
		t.Fatalf("decision %+v, want one public heal option", d)
	}

	// Heal: the opponent's Hammer hits the empty field first.
	g = counterDuel(t, 0, crossbowCards(t, "alchemy_furnace"), crossbowCards(t, "fake_hammer"), nil)
	playHand(t, g, 0, "alchemy_furnace", "cast:%d")
	passTurn(t, g, 0)
	playHand(t, g, 1, "fake_hammer", "summon:%d:0:attack")
	passTurn(t, g, 1)
	passTurn(t, g, 0)
	mustApply(t, g, 1, "to_battle")
	mustApply(t, g, 1, "attack:0:direct")
	passTurn(t, g, 1)
	hp := g.View(0).Me.HP
	if hp >= 30 {
		t.Fatalf("HP %d, the Hammer should have hit", hp)
	}
	mustApply(t, g, 0, "activate:zone:0")
	evs := mustApply(t, g, 0, "choose:heal")
	if got := g.View(0).Me.HP; got != hp+3 || countType(evs, engine.EvHeal) != 1 {
		t.Fatalf("HP %d, want %d with one heal event", got, hp+3)
	}

	// Boost: +2 ATK to the picked monster, gone next turn.
	g = spellDuel(t, append(shipped(t, "alchemy_furnace"), sprout), nil)
	playHand(t, g, 0, "alchemy_furnace", "cast:%d")
	playHand(t, g, 0, "sprout", "summon:%d:2:attack")
	passTurn(t, g, 0)
	passTurn(t, g, 1)
	mustApply(t, g, 0, "activate:zone:0")
	mustApply(t, g, 0, "choose:atk")
	d = g.View(0).Decision
	if d == nil || d.Private || len(d.Options) != 1 || d.Options[0].ID != "slot:2" {
		t.Fatalf("pick %+v, want a public slot:2", d)
	}
	mustApply(t, g, 0, "choose:slot:2")
	if got := unitATK(g.View(0).Me.Field[2]); got != 4 {
		t.Fatalf("ATK %d, want 4", got)
	}
	passTurn(t, g, 0)
	passTurn(t, g, 1)
	if got := unitATK(g.View(0).Me.Field[2]); got != 2 {
		t.Fatalf("ATK %d next turn, want the +2 gone", got)
	}
}

func TestFurnaceExpiresAfterThreeTurns(t *testing.T) {
	g := spellDuel(t, shipped(t, "alchemy_furnace"), nil)
	playHand(t, g, 0, "alchemy_furnace", "cast:%d")
	var left []int
	for i := 0; i < 2; i++ {
		passTurn(t, g, 0)
		left = append(left, g.View(0).Me.Spells[0].TurnsLeft)
		passTurn(t, g, 1)
	}
	if !slices.Equal(left, []int{2, 1}) {
		t.Fatalf("turns left %v, want 2 1", left)
	}
	passTurn(t, g, 0)
	v := g.View(0).Me
	if v.Spells[0] != nil || countID(v.Discard, "alchemy_furnace") != 1 {
		t.Fatalf("spells %+v discard %d, want the Furnace in the graveyard", v.Spells[0], len(v.Discard))
	}
}
