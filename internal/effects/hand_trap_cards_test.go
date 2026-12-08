package effects

import (
	"fmt"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// RUL-030, EFX-082: Moth Spirit, Hush Crow, Night Owl (MYT 102-104, Từ tay) and Lookout Tower (MYT 105).

func TestHandTrapCardsData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	cases := []struct {
		id, name, vi, trigger, text, viText string
		no, atk, def                        int
	}{
		{"moth_spirit", "Moth Spirit", "Hồn Bướm Đêm", "from_hand", "when your opponent uses a Spell: send this card to the graveyard, negate that Spell.", "khi đối thủ dùng 1 lá Phép: bỏ lá này vào mộ, vô hiệu lá Phép đó.", 102, 0, 2},
		{"hush_crow", "Hush Crow", "Quạ Câm", "from_hand", "if your opponent activates an effect: send this card to the graveyard; until the end of the turn, your opponent cannot add a card from their deck to their hand by an effect.", "nếu đối thủ kích hoạt hiệu ứng: bỏ lá này vào mộ; đến hết lượt, đối thủ không thêm được lá nào từ deck lên tay bằng hiệu ứng.", 103, 1, 1},
		{"night_owl", "Night Owl", "Cú Mèo Canh Đêm", "from_hand", "during your opponent's turn, when your opponent activates an effect: send this card to the graveyard; until the end of the turn, each time your opponent Special Summons a monster, you draw 1 card (up to 2).", "trong lượt đối thủ, khi đối thủ kích hoạt hiệu ứng: bỏ lá này vào mộ; đến hết lượt, mỗi khi đối thủ Triệu hồi ĐB 1 quái, bạn rút 1 lá (tối đa 2).", 104, 1, 1},
	}
	for _, w := range cases {
		c, m := pool[w.id], meta[w.id]
		if c.Name != w.name || m.NameVI != w.vi || m.Series.Code != "MYT" || m.No != w.no || m.Rarity != "rare" || c.Faction != "" || !r.Handles(w.id) {
			t.Errorf("%s identity: %q %q %s %d %q faction %q handled %v", w.id, c.Name, m.NameVI, m.Series.Code, m.No, m.Rarity, c.Faction, r.Handles(w.id))
		}
		if c.IsSpell() || c.ATK != w.atk || c.DEF != w.def {
			t.Errorf("%s kind/stats: %+v", w.id, c)
		}
		if !slices.Equal(c.Effects, []engine.Effect{{Trigger: w.trigger, Text: w.text, Draws: w.id == "night_owl"}}) || m.ViResolved.Effects[0] != w.viText {
			t.Errorf("%s effects %+v vi %+v", w.id, c.Effects, m.ViResolved.Effects)
		}
		if got := len(m.Printings); got != 2 {
			t.Errorf("%s printings %d, want normal + foil", w.id, got)
		}
	}
	c, m := pool["lookout_tower"], meta["lookout_tower"]
	if c.Name != "Lookout Tower" || m.NameVI != "Chòi Canh" || m.No != 105 || m.Rarity != "rare" || c.Faction != "" || !r.Handles("lookout_tower") {
		t.Fatalf("lookout_tower identity: %+v meta %+v", c, m)
	}
	if !c.IsSpell() || c.Spell != engine.SpellContinuous || c.Continuous.Turns != 3 {
		t.Fatalf("lookout_tower kind: %+v", c)
	}
	if len(c.Effects) != 1 || c.Effects[0].Trigger != "opp_special_summon" || c.Effects[0].Text != "the first time in each of your opponent's turns, you draw 1 card." ||
		m.ViResolved.Effects[0] != "lần đầu trong mỗi lượt của đối thủ, bạn rút 1 lá." {
		t.Fatalf("lookout_tower effects %+v", c.Effects)
	}
}

// settle answers every open decision the way a player who wants no more hand traps would: chain
// windows with skip, placements into the first free slot in attack.
func settleDecisions(t *testing.T, g *engine.Game) {
	t.Helper()
	for range 40 {
		acted := false
		for _, s := range []engine.PlayerID{0, 1} {
			d := g.View(s).Decision
			if d == nil || d.Decider != s {
				continue
			}
			switch d.Window {
			case "chain":
				mustApply(t, g, s, "choose:skip")
			case "place":
				id := d.Options[0].ID
				mustApply(t, g, s, "choose:"+id)
			default:
				t.Fatalf("unexpected decision %+v", d)
			}
			acted = true
		}
		if !acted {
			return
		}
	}
	t.Fatal("decisions never settled")
}

// chainWindow returns the open chain window of seat, or nil.
func chainWindow(g *engine.Game, seat engine.PlayerID) *engine.Decision {
	d := g.View(seat).Decision
	if d == nil || d.Window != "chain" || d.Decider != seat {
		return nil
	}
	return d
}

func chainOptionIDs(d *engine.Decision) []string {
	ids := []string{}
	for _, o := range d.Options {
		ids = append(ids, o.ID)
	}
	return ids
}

func hasEventFor(evs []engine.Event, typ engine.EventType, player engine.PlayerID) bool {
	return slices.ContainsFunc(evs, func(e engine.Event) bool { return e.Type == typ && e.Player == player })
}

// Seat 0 casts Borrowed Luck; seat 1 answers with Moth Spirit from the hand.
func TestMothSpiritNegatesSpell(t *testing.T) {
	g := spellDuel(t, shipped(t, "borrowed_luck"), shipped(t, "moth_spirit"))
	idx := handOf(g, 1, "moth_spirit")
	deck, hp := g.View(0).Me.DeckCount, g.View(0).Opponent.HP
	playHand(t, g, 0, "borrowed_luck", "cast:%d")
	d := chainWindow(g, 1)
	if d == nil || !slices.Equal(chainOptionIDs(d), []string{fmt.Sprintf("hand:%d", idx), "skip"}) {
		t.Fatalf("seat 1 window %+v, want hand:%d and skip", d, idx)
	}
	if d.Options[0].Card != "moth_spirit" {
		t.Fatalf("hand option card %q, want moth_spirit", d.Options[0].Card)
	}
	mustApply(t, g, 1, fmt.Sprintf("choose:hand:%d", idx))
	settleDecisions(t, g)
	v := g.View(0)
	if v.Me.DeckCount != deck {
		t.Fatalf("seat 0 deck %d -> %d: Borrowed Luck drew although negated", deck, v.Me.DeckCount)
	}
	if v.Opponent.HP != hp {
		t.Fatalf("opponent hp %d -> %d: the heal was not negated", hp, v.Opponent.HP)
	}
	if handOf(g, 1, "moth_spirit") >= 0 {
		t.Fatal("Moth Spirit still in seat 1's hand")
	}
}

// A monster's effect (Ember Imp) is not a Spell: Moth Spirit is not offered, the window is skip-only.
func TestMothSpiritNotOfferedAgainstMonsterEffect(t *testing.T) {
	g := spellDuel(t, shipped(t, "ember_imp"), []engine.Card{ogre, shipped(t, "moth_spirit")[0]})
	playHand(t, g, 0, "ember_imp", "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "ogre", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")
	if _, err := g.Apply(0, "activate:field:0"); err != nil {
		t.Fatal(err)
	}
	d := chainWindow(g, 1)
	if d == nil || !slices.Equal(chainOptionIDs(d), []string{"skip"}) {
		t.Fatalf("seat 1 window %+v, want skip only (a monster effect is not a Spell)", d)
	}
}

// Hush Crow locks the opponent's deck: the draw of the very Spell it answered is blocked.
func TestHushCrowBlocksTheAnsweredDraw(t *testing.T) {
	run := func(answer bool) (deck int, evs []engine.Event) {
		g := spellDuel(t, shipped(t, "borrowed_luck"), shipped(t, "hush_crow"))
		idx := handOf(g, 1, "hush_crow")
		deck = g.View(0).Me.DeckCount
		evs = playHand(t, g, 0, "borrowed_luck", "cast:%d")
		d := chainWindow(g, 1)
		if d == nil || !slices.Contains(chainOptionIDs(d), fmt.Sprintf("hand:%d", idx)) {
			t.Fatalf("seat 1 window %+v, want the Hush Crow option (no gate)", d)
		}
		answerID := "choose:skip"
		if answer {
			answerID = fmt.Sprintf("choose:hand:%d", idx)
		}
		evs = append(evs, mustApply(t, g, 1, answerID)...)
		settleDecisions(t, g)
		return g.View(0).Me.DeckCount, evs
	}
	// Control: without the crow Borrowed Luck draws one.
	var base int
	{
		g := spellDuel(t, shipped(t, "borrowed_luck"), shipped(t, "hush_crow"))
		base = g.View(0).Me.DeckCount
	}
	if got, _ := run(false); got != base-1 {
		t.Fatalf("control deck %d, want %d (one draw)", got, base-1)
	}
	got, evs := run(true)
	if got != base {
		t.Fatalf("locked deck %d, want %d: the draw was not blocked", got, base)
	}
	if !hasEventFor(evs, engine.EvDeckLock, 0) || !hasEventFor(evs, engine.EvHandTrap, 1) {
		t.Fatalf("events lack deck_lock for seat 0 / hand_trap for seat 1: %+v", evs)
	}
}

// Night Owl needs the opponent's turn: offered on seat 0's turn to seat 1, never to seat 0 on its own turn.
func TestNightOwlOnlyOnOpponentTurn(t *testing.T) {
	g := spellDuel(t, shipped(t, "borrowed_luck"), shipped(t, "night_owl"))
	idx := handOf(g, 1, "night_owl")
	playHand(t, g, 0, "borrowed_luck", "cast:%d")
	d := chainWindow(g, 1)
	if d == nil || !slices.Contains(chainOptionIDs(d), fmt.Sprintf("hand:%d", idx)) {
		t.Fatalf("seat 1 window %+v, want Night Owl on the opponent's turn", d)
	}

	// Seat 0 holds the owl on its own turn: seat 1 answers its Spell with Moth Spirit; seat 0's window
	// on that link must not list the owl.
	g = spellDuel(t, shipped(t, "borrowed_luck", "night_owl"), shipped(t, "moth_spirit"))
	mothIdx := handOf(g, 1, "moth_spirit")
	playHand(t, g, 0, "borrowed_luck", "cast:%d")
	if _, err := g.Apply(1, fmt.Sprintf("choose:hand:%d", mothIdx)); err != nil {
		t.Fatal(err)
	}
	d = chainWindow(g, 0)
	if d == nil || !slices.Equal(chainOptionIDs(d), []string{"skip"}) {
		t.Fatalf("seat 0 window %+v, want skip only on its own turn", d)
	}
}

// Night Owl draws on the opponent's Special Summons, tokens included, at most 2: Snow White fills the
// four free slots of a 5-slot field with Dwarf tokens, four Special Summons for one Normal Summon.
func TestNightOwlDrawsAtMostTwo(t *testing.T) {
	g := wideDuel(t, shipped(t, "snow_white"), shipped(t, "night_owl"))
	owl := handOf(g, 1, "night_owl")
	playHand(t, g, 0, "snow_white", "summon:%d:0:attack")
	d := chainWindow(g, 1)
	if d == nil || !slices.Contains(chainOptionIDs(d), fmt.Sprintf("hand:%d", owl)) {
		t.Fatalf("seat 1 window %+v, want Night Owl on the opponent's Snow White trigger", d)
	}
	deck, hand := g.View(1).Me.DeckCount, len(g.View(1).Me.Hand)
	mustApply(t, g, 1, fmt.Sprintf("choose:hand:%d", owl))
	settleDecisions(t, g)
	tokens := 0
	for _, u := range g.View(0).Me.Field {
		if u != nil && u.Card.Token {
			tokens++
		}
	}
	if tokens != 4 {
		t.Fatalf("%d Dwarf tokens, want 4 (four Special Summons)", tokens)
	}
	v := g.View(1).Me
	if v.DeckCount != deck-2 || len(v.Hand) != hand-1+2 {
		t.Fatalf("seat 1 deck %d -> %d, hand %d -> %d; want exactly 2 draws (owl spent)", deck, v.DeckCount, hand, len(v.Hand))
	}
}

// Lookout Tower draws on the first Special Summon of an opponent turn only: Snow White's four Dwarf
// tokens are four Special Summons, one draw.
func TestLookoutTowerDrawsOnlyOnTheFirstSummon(t *testing.T) {
	g := wideDuel(t, shipped(t, "lookout_tower"), shipped(t, "snow_white"))
	playHand(t, g, 0, "lookout_tower", "cast:%d")
	settleDecisions(t, g)
	mustApply(t, g, 0, "end_turn")
	settleDecisions(t, g)
	deck := g.View(0).Me.DeckCount
	playHand(t, g, 1, "snow_white", "summon:%d:0:attack")
	settleDecisions(t, g)
	if got := g.View(0).Me.DeckCount; got != deck-1 {
		t.Fatalf("four Special Summons: seat 0 deck %d -> %d, want exactly one draw", deck, got)
	}
}

// The tower ends with its owner's third End phase: it still draws on the opponent's turns 2 and 4,
// and is gone for turn 6.
func TestLookoutTowerExpiresAfterThreeTurns(t *testing.T) {
	g := wideDuel(t, shipped(t, "lookout_tower"), shipped(t, "dark_forest"))
	playHand(t, g, 0, "lookout_tower", "cast:%d")
	settleDecisions(t, g)
	mustApply(t, g, 0, "end_turn")
	settleDecisions(t, g)
	playHand(t, g, 1, "dark_forest", "cast:%d")
	settleDecisions(t, g)

	towerOn := func() bool {
		return slices.ContainsFunc(g.View(0).Me.Spells, func(s *engine.SpellSlot) bool { return s != nil && s.Card.ID == "lookout_tower" })
	}
	activate := func() int {
		before := g.View(0).Me.DeckCount
		mustApply(t, g, 1, "activate:env")
		settleDecisions(t, g)
		return before - g.View(0).Me.DeckCount
	}
	endTurns := func() {
		mustApply(t, g, 1, "end_turn")
		settleDecisions(t, g)
		mustApply(t, g, 0, "end_turn")
		settleDecisions(t, g)
	}
	// Turn 2: the draw (own turn-start draws are not in the measure: it is taken around the activation).
	if got := activate(); got != 1 {
		t.Fatalf("turn 2: %d cards drawn, want 1", got)
	}
	endTurns() // turn 3 (seat 0) ends: the tower's second End phase
	if !towerOn() {
		t.Fatal("the tower is gone before turn 4")
	}
	if got := activate(); got != 1 {
		t.Fatalf("turn 4: %d cards drawn, want 1", got)
	}
	endTurns() // turn 5 (seat 0) ends: the third End phase
	if towerOn() {
		t.Fatal("the tower outlived its 3 turns")
	}
	if got := activate(); got != 0 {
		t.Fatalf("turn 6: %d cards drawn, want none from an expired tower", got)
	}
}

// wideDuel is spellDuel on a 5-slot field, so one turn can hold three Special Summons and their tokens.
func wideDuel(t *testing.T, d0, d1 []engine.Card) *engine.Game {
	t.Helper()
	_, r := loadReal(t)
	rules := engine.DefaultRuleset()
	rules.StartHand = 9
	rules.MaxHand = 12
	rules.MaxField = 5
	rules.DeckMin, rules.DeckMax = 14, 14
	padTo := func(d []engine.Card) []engine.Card {
		return append(slices.Clone(d), slices.Repeat([]engine.Card{pad}, 14-len(d))...)
	}
	holds := func(g *engine.Game, p engine.PlayerID, d []engine.Card) bool {
		for _, c := range d {
			if countID(g.View(p).Me.Hand, c.ID) < countID(d, c.ID) {
				return false
			}
		}
		return true
	}
	for seed := int64(1); seed < 5000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{padTo(d0), padTo(d1)}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() == 0 && holds(g, 0, d0) && holds(g, 1, d1) {
			return g
		}
	}
	t.Fatal("no seed deals both hands")
	return nil
}

// Night Owl's gate reads ctx.is_opp_turn(): open only while the current player is not the owner.
func TestIsOppTurnGate(t *testing.T) {
	pool, r := loadReal(t)
	ev := engine.LinkInfo{Kind: "activate", Trigger: "per_turn", Controller: 1, Card: engine.LinkCard{ID: "x", Name: "X", Type: "monster"}}
	for _, w := range []struct {
		current engine.PlayerID
		open    bool
	}{{1, true}, {0, false}} {
		if got := r.CanTriggerHand(&recAPI{current: w.current}, 0, pool["night_owl"], ev); got != w.open {
			t.Errorf("owner 0, current %d: gate %v, want %v", w.current, got, w.open)
		}
	}
	// The same read from the other seat.
	if !r.CanTriggerHand(&recAPI{current: 0}, 1, pool["night_owl"], ev) {
		t.Error("owner 1, current 0: gate closed")
	}
}

// Lookout Tower draws only on count 1 of an opponent turn: not when opp_turn is false, not on count 2.
func TestLookoutTowerHookConditions(t *testing.T) {
	pool, r := loadReal(t)
	card := func(count int, oppTurn bool) []([2]int) {
		api := newZoneAPI(2)
		r.OnOppSpecialSummon(api, 0, pool["lookout_tower"], 2, engine.SpecialSummonInfo{Count: count, Card: engine.LinkCard{ID: "imp_token", Name: "Imp", Type: "monster"}, OppTurn: oppTurn})
		return api.recAPI.calls
	}
	if calls := card(1, true); len(calls) != 1 || calls[0] != [2]int{0, 1} {
		t.Fatalf("first summon on the opponent's turn: draws %v, want one for seat 0", calls)
	}
	if calls := card(1, false); len(calls) != 0 {
		t.Fatalf("opp_turn false: draws %v, want none", calls)
	}
	if calls := card(2, true); len(calls) != 0 {
		t.Fatalf("second summon: draws %v, want none", calls)
	}
}

// Hush Crow blocks the search that resolves under it: Wayfinding fetches Dark Forest, unless the crow answered.
func TestHushCrowBlocksTheAnsweredSearch(t *testing.T) {
	run := func(answer bool) bool {
		pool, r := loadReal(t)
		rules := engine.DefaultRuleset()
		rules.StartHand, rules.MaxHand, rules.DeckMin, rules.DeckMax = 9, 12, 14, 14
		deck := func(c ...engine.Card) []engine.Card {
			return append(slices.Clone(c), slices.Repeat([]engine.Card{pad}, 14-len(c))...)
		}
		var g *engine.Game
		for seed := int64(1); seed < 5000 && g == nil; seed++ {
			cand, err := engine.New(rules, [2][]engine.Card{deck(pool["wayfinding"], pool["dark_forest"]), deck(pool["hush_crow"])}, seed, engine.WithEffects(r))
			if err != nil {
				t.Fatal(err)
			}
			enginetest.Start(t, cand)
			if cand.Current() == 0 && handOf(cand, 0, "wayfinding") >= 0 && handOf(cand, 0, "dark_forest") < 0 && handOf(cand, 1, "hush_crow") >= 0 {
				g = cand
			}
		}
		if g == nil {
			t.Fatal("no seed holds Wayfinding with Dark Forest still in the deck")
		}
		idx := handOf(g, 1, "hush_crow")
		playHand(t, g, 0, "wayfinding", "cast:%d")
		answerID := "choose:skip"
		if answer {
			answerID = fmt.Sprintf("choose:hand:%d", idx)
		}
		mustApply(t, g, 1, answerID)
		for range 10 {
			if d := g.View(0).Decision; d != nil && d.Decider == 0 && d.Window != "chain" {
				mustApply(t, g, 0, "choose:"+d.Options[0].ID)
			} else if d := chainWindow(g, 0); d != nil {
				mustApply(t, g, 0, "choose:skip")
			} else if d := chainWindow(g, 1); d != nil {
				mustApply(t, g, 1, "choose:skip")
			}
		}
		return handOf(g, 0, "dark_forest") >= 0
	}
	if !run(false) {
		t.Fatal("control: Wayfinding did not add Dark Forest to the hand")
	}
	if run(true) {
		t.Fatal("Dark Forest was searched under Hush Crow's lock")
	}
}
