package effects

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// The four Lạc Hồng cards of the DEF-mod work (EFX-059, nos 6-9).

func TestDefCardsTextMatchesData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	_, r := loadReal(t)
	type want struct {
		no              int
		name, nameVI    string
		rarity, trigger string
		text, textEN    string
		script          string
		monster, isTrap bool
	}
	cases := map[string]want{
		"saint_giong": {no: 6, name: "Saint Giong", nameVI: "Thánh Gióng", rarity: "legendary", trigger: cards.TriggerTurnStart, monster: true,
			text: "+2 ATK, +2 DEF (up to +8).", textEN: "+2 ATK, +2 DEF (up to +8).", script: "saint_giong.lua"},
		"golden_bamboo": {no: 7, name: "Golden Bamboo", nameVI: "Tre Đằng Ngà", rarity: "common", trigger: cards.TriggerCast,
			text:   "One of your Lac Hong monsters gets +3 ATK this turn; +5 instead of +3 if it has no equipment.",
			textEN: "One of your Lac Hong monsters gets +3 ATK this turn; +5 instead of +3 if it has no equipment.", script: "golden_bamboo.lua"},
		"fifty_mountains_fifty_sea": {no: 8, name: "Fifty Up, Fifty Down", nameVI: "50 Lên Non, 50 Xuống Biển", rarity: "epic", trigger: cards.TriggerCast,
			text:   "Split your monsters into 2 groups: the mountain group switches to Defense and gets +3 DEF until the end of your opponent's turn; the sea group gets +2 ATK this turn.",
			textEN: "Split your monsters into 2 groups: the mountain group switches to Defense and gets +3 DEF until the end of your opponent's turn; the sea group gets +2 ATK this turn.",
			script: "fifty_mountains_fifty_sea.lua"},
		"rising_mountain": {no: 9, name: "Rising Mountain", nameVI: "Núi Dâng", rarity: "rare", trigger: cards.TriggerAttacked, isTrap: true,
			text:   "When your monster is attacked: it gets +3 DEF for the battle. If it is Son Tinh: cancel the attack.",
			textEN: "When your monster is attacked: it gets +3 DEF for the battle. If it is Son Tinh: cancel the attack.", script: "rising_mountain.lua"},
	}
	for id, w := range cases {
		c, m := pool[id], meta[id]
		if c.Name != w.name || m.NameVI != w.nameVI || m.No != w.no || m.Rarity != w.rarity || c.Faction != "lac_hong" || m.Series.Code != "MYT" || !r.Handles(id) {
			t.Errorf("%s identity: %q %q no %d %q faction %q", id, c.Name, m.NameVI, m.No, m.Rarity, c.Faction)
		}
		if len(c.Effects) != 1 || c.Effects[0].Trigger != w.trigger || c.Effects[0].Text != w.text || m.Effects == nil || m.Effects.Script != w.script {
			t.Errorf("%s effects %+v meta %+v", id, c.Effects, m.Effects)
		}
		if len(m.Loc.Effects) != 1 || m.Loc.Effects[0].EN != w.textEN {
			t.Errorf("%s loc %+v, want en %q", id, m.Loc.Effects, w.textEN)
		}
		if w.isTrap != c.IsTrap() || (w.monster && (c.ATK != 1 || c.DEF != 1 || c.Cost != (engine.Cost{}))) {
			t.Errorf("%s type: trap %v atk %d def %d cost %+v", id, c.IsTrap(), c.ATK, c.DEF, c.Cost)
		}
		var styles []string
		for _, p := range m.Printings {
			styles = append(styles, p.Style)
		}
		wantStyles := []string{"normal", "foil", "fullart"}
		if w.monster && w.rarity != "legendary" {
			wantStyles = wantStyles[:2]
		}
		if !slices.Equal(styles, wantStyles) {
			t.Errorf("%s printings %v, want %v", id, styles, wantStyles)
		}
	}
}

// passTurn ends seat's turn, discarding down to the hand limit when the End phase asks.
func passTurn(t *testing.T, g *engine.Game, seat engine.PlayerID) {
	t.Helper()
	mustApply(t, g, seat, "end_turn")
	for legalHasPrefix(g, "discard:") || hasLegal(g, seat, "discard:0") {
		mustApply(t, g, seat, "discard:0")
	}
}

func hasLegal(g *engine.Game, seat engine.PlayerID, id string) bool {
	return slices.Contains(actionIDs(g.LegalActions(seat)), id)
}

func effATK(u *engine.Unit) int { return u.Card.ATK + u.ATKBonus + u.ATKAura }
func effDEF(u *engine.Unit) int { return u.EffectiveDEF() + u.DEFAura }

// TestSaintGiongGrowsToEight: the summon turn gives nothing; each own turn start adds +2 ATK and
// +2 DEF: +2, +4, +6, +8, then it stays at +8.
func TestSaintGiongGrowsToEight(t *testing.T) {
	g := spellDuel(t, shipped(t, "saint_giong"), nil)
	playHand(t, g, 0, "saint_giong", "summon:%d:0:attack")
	if u := g.View(0).Me.Field[0]; u.ATKBonus != 0 || u.DEFBonus != 0 {
		t.Fatalf("summon turn %+v", u)
	}
	passTurn(t, g, 0)
	if u := g.View(0).Me.Field[0]; u.ATKBonus != 0 || u.DEFBonus != 0 {
		t.Fatalf("opponent's turn start %+v", u)
	}
	for i, want := range []int{2, 4, 6, 8, 8} {
		passTurn(t, g, 1)
		u := g.View(0).Me.Field[0]
		if u.ATKBonus != want || u.DEFBonus != want || effATK(u) != 1+want || effDEF(u) != 1+want {
			t.Fatalf("own turn start %d: %+v, want +%d", i+1, u, want)
		}
		if i < 4 {
			passTurn(t, g, 0)
		}
	}
}

func TestGoldenBambooGateNeedsLacHong(t *testing.T) {
	pool, r := loadReal(t)
	bamboo := pool["golden_bamboo"]
	api := &recAPI{ownField: []engine.FieldUnit{{Slot: 0, ID: "pearl_token", Name: "Pearl"}, {Slot: 1, ID: "sprout", Name: "Sprout", Faction: "forest"}}}
	if r.CanCast(api, 0, bamboo) {
		t.Fatal("castable with a token and another faction only")
	}
	if r.CanCast(&recAPI{}, 0, bamboo) {
		t.Fatal("castable on an empty field")
	}
	api.ownField = append(api.ownField, engine.FieldUnit{Slot: 2, ID: "coconut_boy", Name: "Coconut Boy", Faction: "lac_hong"})
	if !r.CanCast(api, 0, bamboo) {
		t.Fatal("not castable beside a Lac Hong monster")
	}
	r.OnCast(api, 0, bamboo)
	if len(api.offered) != 1 || api.offered[0].private {
		t.Fatalf("offers %+v, want one public decision", api.offered)
	}
	want := []engine.ChoiceOption{{ID: "slot:2", Label: "Coconut Boy (ô 3)", LabelEN: "Coconut Boy (slot 3)", Card: "coconut_boy"}}
	if got := r.ChoiceOptions(api, 0, bamboo, cards.TriggerCast); !reflect.DeepEqual(got, want) {
		t.Fatalf("options %+v, want %+v (no skip, no token, no other faction)", got, want)
	}
}

func TestGoldenBambooBoostValues(t *testing.T) {
	pool, r := loadReal(t)
	bamboo := pool["golden_bamboo"]
	for _, c := range []struct {
		equipped bool
		atk      int
	}{{false, 5}, {true, 3}} {
		api := &recAPI{turn: 7, ownField: []engine.FieldUnit{{Slot: 1, ID: "coconut_boy", Name: "Coconut Boy", Faction: "lac_hong", Equipped: c.equipped}}}
		r.OnChoice(api, 0, bamboo, cards.TriggerCast, "slot:1")
		if want := [][4]int{{1, c.atk, 0, 7}}; !slices.Equal(api.boosts, want) {
			t.Errorf("equipped %v: boosts %v, want %v", c.equipped, api.boosts, want)
		}
	}
}

// goldenDuel is seat 0 holding a Coconut Boy (summoned in slot 0, attack) and the cards.
func goldenDuel(t *testing.T, extra ...string) *engine.Game {
	t.Helper()
	g := spellDuel(t, shipped(t, append([]string{"coconut_boy", "golden_bamboo"}, extra...)...), nil)
	playHand(t, g, 0, "coconut_boy", "summon:%d:0:attack")
	return g
}

func TestGoldenBambooFiveWithoutEquip(t *testing.T) {
	g := goldenDuel(t)
	playHand(t, g, 0, "golden_bamboo", "cast:%d")
	if d := g.View(0).Decision; d == nil || d.Decider != 0 || len(d.Options) != 1 || d.Options[0].ID != "slot:0" {
		t.Fatalf("decision %+v", d)
	}
	mustApply(t, g, 0, "choose:slot:0")
	if u := g.View(0).Me.Field[0]; effATK(u) != 5 {
		t.Fatalf("ATK %d, want 0+5", effATK(u))
	}
}

func TestGoldenBambooThreeWithEquip(t *testing.T) {
	g := goldenDuel(t, "iron_sword")
	playHand(t, g, 0, "iron_sword", "cast:%d:0")
	playHand(t, g, 0, "golden_bamboo", "cast:%d")
	mustApply(t, g, 0, "choose:slot:0")
	if u := g.View(0).Me.Field[0]; effATK(u) != 0+2+3 {
		t.Fatalf("ATK %d, want sword +2 and bamboo +3", effATK(u))
	}
}

func TestGoldenBambooExpiresEndOfTurn(t *testing.T) {
	g := goldenDuel(t)
	playHand(t, g, 0, "golden_bamboo", "cast:%d")
	mustApply(t, g, 0, "choose:slot:0")
	passTurn(t, g, 0)
	if u := g.View(0).Me.Field[0]; effATK(u) != 0 {
		t.Fatalf("ATK %d in the opponent's turn, want the boost gone", effATK(u))
	}
}

func fiftyField(slots ...int) []engine.FieldUnit {
	var out []engine.FieldUnit
	for _, s := range slots {
		out = append(out, engine.FieldUnit{Slot: s, ID: "u", Name: "Unit" + string(rune('A'+s))})
	}
	return out
}

// TestFiftySkipsEmptiedSlot: the next step asks the next occupied slot, so a slot emptied
// meanwhile is skipped; the last answer opens nothing.
func TestFiftySkipsEmptiedSlot(t *testing.T) {
	pool, r := loadReal(t)
	fifty := pool["fifty_mountains_fifty_sea"]
	api := &recAPI{turn: 5, ownField: fiftyField(0, 1, 2)}
	if !r.CanCast(api, 0, fifty) || r.CanCast(&recAPI{}, 0, fifty) {
		t.Fatal("gate: castable with a unit only")
	}
	r.OnCast(api, 0, fifty)
	if want := []offerRec{{"u:0", false, false}}; !slices.Equal(api.offered, want) {
		t.Fatalf("opening offer %+v, want %+v", api.offered, want)
	}
	api.offered = nil
	api.step = "u:0"
	api.ownField = fiftyField(0, 2) // slot 1 emptied meanwhile
	r.OnChoice(api, 0, fifty, cards.TriggerCast, "sea")
	if want := []offerRec{{"u:2", false, false}}; !slices.Equal(api.offered, want) || !slices.Equal(api.boosts, [][4]int{{0, 2, 0, 5}}) {
		t.Fatalf("after slot 0: offers %+v boosts %v", api.offered, api.boosts)
	}
	api.offered = nil
	api.step = "u:2"
	r.OnChoice(api, 0, fifty, cards.TriggerCast, "up")
	if len(api.offered) != 0 || !slices.Equal(api.stances, []int{2}) || !slices.Equal(api.boosts[1:], [][4]int{{2, 0, 3, 6}}) {
		t.Fatalf("last step: offers %+v stances %v boosts %v", api.offered, api.stances, api.boosts)
	}
}

// TestFiftyLabelFitsLimit: a long name is cut so label stays within 60 characters and keeps the
// slot and the group name.
func TestFiftyLabelFitsLimit(t *testing.T) {
	pool, r := loadReal(t)
	fifty := pool["fifty_mountains_fifty_sea"]
	long := strings.Repeat("Đại Hiệp ", 12)
	api := &recAPI{step: "u:2", ownField: []engine.FieldUnit{{Slot: 2, ID: "u", Name: long}}}
	opts := r.ChoiceOptions(api, 0, fifty, cards.TriggerCast)
	if len(opts) != 2 || opts[0].ID != "up" || opts[1].ID != "sea" {
		t.Fatalf("options %+v", opts)
	}
	for i, suffix := range []string{" (ô 3): Lên non", " (ô 3): Xuống biển"} {
		l := opts[i].Label
		if n := utf8.RuneCountInString(l); n > 60 || !utf8.ValidString(l) || !strings.HasSuffix(l, suffix) || !strings.HasPrefix(l, "Đại Hiệp") {
			t.Errorf("label %q (%d chars)", l, n)
		}
	}
	short := &recAPI{step: "u:0", ownField: []engine.FieldUnit{{Slot: 0, ID: "u", Name: "Wolf Pup"}}}
	want := []engine.ChoiceOption{{ID: "up", Label: "Wolf Pup (ô 1): Lên non", LabelEN: "Wolf Pup (slot 1): Up the mountain", Card: "u"}, {ID: "sea", Label: "Wolf Pup (ô 1): Xuống biển", LabelEN: "Wolf Pup (slot 1): Down to the sea", Card: "u"}}
	if got := r.ChoiceOptions(short, 0, fifty, cards.TriggerCast); !reflect.DeepEqual(got, want) {
		t.Fatalf("options %+v, want %+v", got, want)
	}
}

// TestFiftyStepsPerUnit: three own units (a token is not needed here) give three public steps in
// slot order, each named after its unit, and each answer applies at once.
func TestFiftyStepsPerUnit(t *testing.T) {
	g := spellDuel(t, shipped(t, "coconut_boy", "bulwark", "sprout", "fifty_mountains_fifty_sea"), nil)
	playHand(t, g, 0, "coconut_boy", "summon:%d:0:attack")
	passTurn(t, g, 0)
	passTurn(t, g, 1)
	playHand(t, g, 0, "bulwark", "summon:%d:1:attack")
	passTurn(t, g, 0)
	passTurn(t, g, 1)
	playHand(t, g, 0, "sprout", "summon:%d:2:attack")
	playHand(t, g, 0, "fifty_mountains_fifty_sea", "cast:%d")

	names := []string{"Coconut Boy", "Bulwark", "Sprout"}
	answers := []string{"up", "sea", "up"}
	for slot, name := range names {
		d := g.View(0).Decision
		if d == nil || d.Decider != 0 || d.Private || len(d.Options) != 2 {
			t.Fatalf("step %d: decision %+v", slot, d)
		}
		cardID := strings.ToLower(strings.ReplaceAll(name, " ", "_"))
		want := []engine.ChoiceOption{{ID: "up", Label: name + " (ô " + string(rune('1'+slot)) + "): Lên non", LabelEN: name + " (slot " + string(rune('1'+slot)) + "): Up the mountain", Card: cardID}, {ID: "sea", Label: name + " (ô " + string(rune('1'+slot)) + "): Xuống biển", LabelEN: name + " (slot " + string(rune('1'+slot)) + "): Down to the sea", Card: cardID}}
		if !reflect.DeepEqual(d.Options, want) {
			t.Fatalf("step %d options %+v, want %+v", slot, d.Options, want)
		}
		if opp := g.View(1).Decision; opp == nil || len(opp.Options) != 2 {
			t.Fatalf("step %d: the opponent sees %+v, want the public decision", slot, opp)
		}
		mustApply(t, g, 0, "choose:"+answers[slot])
	}
	if d := g.View(0).Decision; d != nil {
		t.Fatalf("a fourth step %+v", d)
	}
	f := g.View(0).Me.Field
	if f[0].Stance != engine.StanceDefense || effDEF(f[0]) != 4+3 || f[2].Stance != engine.StanceDefense || effDEF(f[2]) != 2+3 {
		t.Fatalf("up units %+v %+v", f[0], f[2])
	}
	if f[1].Stance != engine.StanceAttack || effATK(f[1]) != 1+2 {
		t.Fatalf("sea unit %+v", f[1])
	}
}

// TestFiftyUpDefendsAndLastsThroughOppTurn: +3 DEF holds through the opponent's turn and is gone
// at the caster's next turn; the stance stays Defense.
func TestFiftyUpDefendsAndLastsThroughOppTurn(t *testing.T) {
	g := spellDuel(t, shipped(t, "coconut_boy", "fifty_mountains_fifty_sea"), nil)
	playHand(t, g, 0, "coconut_boy", "summon:%d:0:attack")
	passTurn(t, g, 0)
	passTurn(t, g, 1)
	playHand(t, g, 0, "fifty_mountains_fifty_sea", "cast:%d")
	mustApply(t, g, 0, "choose:up")
	if u := g.View(0).Me.Field[0]; u.Stance != engine.StanceDefense || effDEF(u) != 7 {
		t.Fatalf("after cast %+v", u)
	}
	passTurn(t, g, 0)
	if u := g.View(0).Me.Field[0]; effDEF(u) != 7 || u.Stance != engine.StanceDefense {
		t.Fatalf("opponent's turn %+v, want +3 DEF to last", u)
	}
	passTurn(t, g, 1)
	if u := g.View(0).Me.Field[0]; effDEF(u) != 4 || u.Stance != engine.StanceDefense {
		t.Fatalf("next own turn %+v, want the DEF gone and Defense kept", u)
	}
}

// risingDuel is seat 0 with hitter (ATK 5) summoned in attack on turn 1 and seat 1 with Rising
// Mountain set and target summoned in slot 1 on turn 2; it stops in seat 0's battle phase of turn 3.
func risingDuel(t *testing.T, target engine.Card, stance string) *engine.Game {
	t.Helper()
	hitter := engine.Card{ID: "hitter", Name: "Hitter", ATK: 5, DEF: 1}
	g := spellDuel(t, []engine.Card{hitter}, append(shipped(t, "rising_mountain"), target))
	playHand(t, g, 0, "hitter", "summon:%d:0:attack")
	passTurn(t, g, 0)
	playHand(t, g, 1, "rising_mountain", "set:%d")
	playHand(t, g, 1, target.ID, "summon:%d:1:"+stance)
	passTurn(t, g, 1)
	mustApply(t, g, 0, "to_battle")
	return g
}

func fireRising(t *testing.T, g *engine.Game, id string) []engine.Event {
	t.Helper()
	mustApply(t, g, 0, id)
	d := g.View(1).Decision
	if d == nil || d.Window != "trap" || d.Options[0].Label != "Rising Mountain" {
		t.Fatalf("no trap window: %+v", d)
	}
	return mustApply(t, g, 1, "choose:"+d.Options[0].ID)
}

var (
	wallCard = engine.Card{ID: "wall", Name: "Wall", ATK: 1, DEF: 3}
	sonTinh  = engine.Card{ID: "son_tinh", Name: "Son Tinh", ATK: 1, DEF: 1}
)

// TestRisingMountainPlusThreeDEF: Hitter (ATK 5) would beat Wall (DEF 3); with +3 DEF (6) Wall
// holds and no damage reaches its owner.
func TestRisingMountainPlusThreeDEF(t *testing.T) {
	g := risingDuel(t, wallCard, "defense")
	hp := g.View(1).Me.HP
	fireRising(t, g, "attack:0:1")
	v := g.View(1).Me
	if u := v.Field[1]; u == nil || u.Card.ID != "wall" || v.HP != hp {
		t.Fatalf("wall %+v hp %d (was %d), want it standing", u, v.HP, hp)
	}
	if !slices.ContainsFunc(v.Discard, func(c engine.Card) bool { return c.ID == "rising_mountain" }) {
		t.Fatalf("discard %+v", v.Discard)
	}
	if u := g.View(0).Me.Field[0]; u == nil {
		t.Fatal("the attacker was destroyed")
	}
}

// TestRisingMountainControl: the same battle without the trap destroys Wall, so the test above
// proves the +3.
func TestRisingMountainControl(t *testing.T) {
	g := risingDuel(t, wallCard, "defense")
	mustApply(t, g, 0, "attack:0:1")
	if d := g.View(1).Decision; d != nil {
		mustApply(t, g, 1, "choose:skip")
	}
	if u := g.View(1).Me.Field[1]; u != nil {
		t.Fatalf("wall %+v survived without the trap", u)
	}
}

// TestRisingMountainAttackStanceNoChange: a target in attack stance fights by ATK, so +3 DEF
// changes nothing: Hitter (5) still destroys it.
func TestRisingMountainAttackStanceNoChange(t *testing.T) {
	g := risingDuel(t, wallCard, "attack")
	hp := g.View(1).Me.HP
	fireRising(t, g, "attack:0:1")
	if u := g.View(1).Me.Field[1]; u != nil {
		t.Fatalf("attack-stance wall %+v survived", u)
	}
	if got := g.View(1).Me.HP; got != hp-(5-wallCard.ATK) {
		t.Fatalf("HP %d, want %d: battle by ATK 5 vs 1, no +3 anywhere", got, hp-(5-wallCard.ATK))
	}
}

// TestRisingMountainNoWindowOnDirect: a direct attack has no target, so no window opens.
func TestRisingMountainNoWindowOnDirect(t *testing.T) {
	hitter := engine.Card{ID: "hitter", Name: "Hitter", ATK: 5, DEF: 1}
	g := spellDuel(t, []engine.Card{hitter}, shipped(t, "rising_mountain"))
	playHand(t, g, 0, "hitter", "summon:%d:0:attack")
	passTurn(t, g, 0)
	playHand(t, g, 1, "rising_mountain", "set:%d")
	passTurn(t, g, 1)
	mustApply(t, g, 0, "to_battle")
	hp := g.View(1).Me.HP
	mustApply(t, g, 0, "attack:0:direct")
	if d := g.View(1).Decision; d != nil {
		t.Fatalf("window on a direct attack: %+v", d)
	}
	if got := g.View(1).Me.HP; got != hp-5 {
		t.Fatalf("HP %d, want %d", got, hp-5)
	}
}

// TestRisingMountainCancelsForSonTinh: with a stand-in Son Tinh (the card is RUL-020, not built),
// the trap cancels the attack, so Son Tinh survives although Hitter would destroy it.
func TestRisingMountainCancelsForSonTinh(t *testing.T) {
	g := risingDuel(t, sonTinh, "defense")
	hp := g.View(1).Me.HP
	evs := fireRising(t, g, "attack:0:1")
	if countType(evs, engine.EvAttackCancel) != 1 || countType(evs, engine.EvAttack) != 0 {
		t.Fatalf("events %+v", evs)
	}
	if u := g.View(1).Me.Field[1]; u == nil || u.Card.ID != "son_tinh" || g.View(1).Me.HP != hp {
		t.Fatalf("Son Tinh %+v", u)
	}
	if u := g.View(0).Me.Field[0]; u == nil || u.Stance != engine.StanceAttack {
		t.Fatalf("attacker %+v, want it untouched in attack stance", u)
	}
}

func TestRisingMountainScript(t *testing.T) {
	pool, r := loadReal(t)
	trap := pool["rising_mountain"]
	attacker := engine.AttackSide{Slot: 0, ID: "x", Name: "X", ATK: 5}
	direct := engine.AttackInfo{Attacker: attacker}
	onWall := engine.AttackInfo{Attacker: attacker, Target: &engine.AttackSide{Slot: 1, ID: "wall", Name: "Wall"}}
	onSon := engine.AttackInfo{Attacker: attacker, Target: &engine.AttackSide{Slot: 1, ID: "son_tinh", Name: "Son Tinh"}}
	if r.CanTrigger(&recAPI{}, 1, trap, direct) || !r.CanTrigger(&recAPI{}, 1, trap, onWall) {
		t.Fatal("gate: a target is needed, and only a target")
	}
	if got := r.OnTrigger(&recAPI{}, 1, trap, onWall); !reflect.DeepEqual(got, engine.TrapResult{TargetDEF: 3}) {
		t.Fatalf("on a monster: %+v", got)
	}
	if got := r.OnTrigger(&recAPI{}, 1, trap, onSon); !reflect.DeepEqual(got, engine.TrapResult{Cancel: true}) {
		t.Fatalf("on Son Tinh: %+v", got)
	}
}

// TestFiftyStaleStepResolvesToNextOccupied: when the asked slot is empty as its step opens, the
// step is asked of the next occupied slot (options and answer alike) instead of dropping the offer.
func TestFiftyStaleStepResolvesToNextOccupied(t *testing.T) {
	pool, r := loadReal(t)
	fifty := pool["fifty_mountains_fifty_sea"]
	api := &recAPI{turn: 5, step: "u:1", ownField: fiftyField(0, 2)}
	want := []engine.ChoiceOption{{ID: "up", Label: "UnitC (ô 3): Lên non", LabelEN: "UnitC (slot 3): Up the mountain", Card: "u"}, {ID: "sea", Label: "UnitC (ô 3): Xuống biển", LabelEN: "UnitC (slot 3): Down to the sea", Card: "u"}}
	if got := r.ChoiceOptions(api, 0, fifty, cards.TriggerCast); !reflect.DeepEqual(got, want) {
		t.Fatalf("options %+v, want %+v", got, want)
	}
	r.OnChoice(api, 0, fifty, cards.TriggerCast, "sea")
	if !slices.Equal(api.boosts, [][4]int{{2, 2, 0, 5}}) || len(api.offered) != 0 {
		t.Fatalf("boosts %v offers %+v, want slot 2 boosted and no next step", api.boosts, api.offered)
	}
	api.step = "u:3"
	if got := r.ChoiceOptions(api, 0, fifty, cards.TriggerCast); len(got) != 0 {
		t.Fatalf("options %+v with no occupied slot left, want the offer dropped", got)
	}
}

// fiftyTokenGame leaves seat 0 holding Fifty Up, Fifty Down and a Coconut Boy, with two Rubble
// tokens in slots 1 and 2 (slot 0 empty): seat 0's Stone Golem was destroyed by seat 1's Ogre.
func fiftyTokenGame(t *testing.T) *engine.Game {
	t.Helper()
	ogre := engine.Card{ID: "big_ogre", Name: "Big Ogre", ATK: 9, DEF: 9}
	g := spellDuel(t, shipped(t, "stone_golem", "coconut_boy", "fifty_mountains_fifty_sea"), []engine.Card{ogre})
	playHand(t, g, 0, "stone_golem", "summon:%d:0:attack")
	passTurn(t, g, 0)
	playHand(t, g, 1, "big_ogre", "summon:%d:0:attack")
	mustApply(t, g, 1, "to_battle")
	mustApply(t, g, 1, "attack:0:0")
	answerPlace(t, g, 0, 1, engine.StanceDefense)
	answerPlace(t, g, 0, 2, engine.StanceDefense)
	if d := g.View(0).Decision; d != nil {
		t.Fatalf("decision still open: %+v", d)
	}
	passTurn(t, g, 1)
	return g
}

// TestFiftyTokenGetsItsOwnStep: a token is asked like any unit, its choice applies, and a first
// occupied slot other than 0 is where the walk starts (real engine).
func TestFiftyTokenGetsItsOwnStep(t *testing.T) {
	g := fiftyTokenGame(t)
	f := g.View(0).Me.Field
	if f[0] != nil || f[1] == nil || !f[1].Card.Token || f[2] == nil || !f[2].Card.Token {
		t.Fatalf("field %+v %+v %+v", f[0], f[1], f[2])
	}
	playHand(t, g, 0, "fifty_mountains_fifty_sea", "cast:%d")
	d := g.View(0).Decision
	if d == nil || len(d.Options) != 2 || d.Options[0].Label != "Rubble (ô 2): Lên non" || d.Options[1].Label != "Rubble (ô 2): Xuống biển" {
		t.Fatalf("first step %+v, want the token in slot 2 (the empty slot 1 skipped)", d)
	}
	mustApply(t, g, 0, "choose:sea")
	d = g.View(0).Decision
	if d == nil || d.Options[0].Label != "Rubble (ô 3): Lên non" {
		t.Fatalf("second step %+v", d)
	}
	mustApply(t, g, 0, "choose:up")
	if g.View(0).Decision != nil {
		t.Fatalf("a third step %+v", g.View(0).Decision)
	}
	f = g.View(0).Me.Field
	if effATK(f[1]) != 2 || f[1].Stance != engine.StanceDefense || effDEF(f[2]) != 2+3 || f[2].Stance != engine.StanceDefense {
		t.Fatalf("tokens %+v %+v, want +2 ATK on slot 2 and +3 DEF on slot 3", f[1], f[2])
	}
}
