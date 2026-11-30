package effects

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// CRD-016, the first Tây Du wave, task 3: the plain cards, run through the real Lua runner.

// free is the shipped card without its summon cost, so a duel can put it on an empty field; the
// cost is pinned by TestTayDuWaveData and TestShippedCardPrices.
func free(pool map[string]engine.Card, id string) engine.Card {
	c := pool[id]
	c.Cost = engine.Cost{}
	return c
}

// summonAs plays seat's first hand card with this id into slot, in the given stance.
func (p *play) summonAs(seat engine.PlayerID, id string, slot int, stance engine.Stance) {
	i := slices.IndexFunc(p.g.View(seat).Me.Hand, func(c engine.Card) bool { return c.ID == id })
	if i < 0 && p.err == nil {
		p.err = fmt.Errorf("no %s in seat %d's hand", id, seat)
	}
	p.do(seat, fmt.Sprintf("summon:%d:%d:%s", i, slot, stance))
}

func TestTayDuTextMatchesData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	_, r := loadReal(t)
	type eff struct{ trigger, vi, en string }
	type want struct {
		name, nameVI string
		script       string
		effects      []eff
	}
	cases := map[string]want{
		"sun_wukong": {"Sun Wukong", "Tôn Ngộ Không", "sun_wukong.lua", []eff{
			{cards.TriggerPerTurn, "Đặt 1 token {card:monkey_clone_token} vào ô trống.", "Place 1 {card:monkey_clone_token} token on an empty slot."}}},
		"zhu_bajie": {"Zhu Bajie", "Trư Bát Giới", "zhu_bajie.lua", []eff{
			{cards.TriggerTurnEnd, "Nếu quái này không tấn công lượt này, hồi 2 HP.", "If this monster did not attack this turn, heal 2 HP."}}},
		"sha_wujing": {"Sha Wujing", "Sa Tăng", "sha_wujing.lua", []eff{
			{cards.TriggerDestroyed, "Rút 1 lá.", "Draw 1 card."}}},
		"erlang_shen": {"Erlang Shen", "Nhị Lang Thần", "erlang_shen.lua", []eff{
			{cards.TriggerSummoned, "Đặt 1 token {card:celestial_hound_token} vào ô trống.", "Place 1 {card:celestial_hound_token} token on an empty slot."},
			{cards.TriggerAttack, "Quái bị tấn công −3 DEF trong trận đó.", "The attacked monster gets −3 DEF for that battle."}}},
		"nezha": {"Nezha", "Na Tra", "nezha.lua", []eff{
			{cards.TriggerPerTurn, "Trả 2 HP, đánh thêm 1 lần.", "Pay 2 HP to attack one more time."}}},
		"heavenly_soldier": {"Heavenly Soldier", "Thiên Binh", "", nil},
		"five_elements_mountain": {"Five Elements Mountain", "Ngũ Hành Sơn", "five_elements_mountain.lua", []eff{
			{cards.TriggerCast, "Chọn 1 quái của đối thủ: nó không tấn công được trong lượt tới của đối thủ.",
				"Choose 1 of the opponent's monsters: it cannot attack during the opponent's next turn."}}},
		"peach_of_immortality": {"Peach of Immortality", "Bàn Đào", "peach_of_immortality.lua", []eff{
			{cards.TriggerCast, "Hồi 4 HP. Nếu {card:sun_wukong} có trên sân của bạn: rút 2 lá.", "Heal 4 HP. If {card:sun_wukong} is on your field: draw 2 cards."}}},
		"red_boy": {"Red Boy", "Hồng Hài Nhi", "red_boy.lua", []eff{
			{cards.TriggerKill, "Gây 2 sát thương cho đối thủ.", "Deal 2 damage to the opponent."}}},
		"minor_demon": {"Minor Demon", "Tiểu Yêu", "minor_demon.lua", []eff{
			{cards.TriggerGraveyard, "Rút 1 lá.", "Draw 1 card."}}},
	}
	for id, w := range cases {
		c, m := pool[id], meta[id]
		if c.Name != w.name || m.NameVI != w.nameVI || c.Faction != "tay_du" || r.Handles(id) != (w.script != "") {
			t.Errorf("%s identity: %q %q faction %q handled %v", id, c.Name, m.NameVI, c.Faction, r.Handles(id))
		}
		if len(c.Effects) != len(w.effects) || len(m.Loc.Effects) != len(w.effects) {
			t.Errorf("%s effects %+v loc %+v", id, c.Effects, m.Loc.Effects)
			continue
		}
		for i, e := range w.effects {
			if c.Effects[i].Trigger != e.trigger || m.Loc.Effects[i].VI != e.vi || m.Loc.Effects[i].EN != e.en || m.Effects.Script != w.script {
				t.Errorf("%s effect %d: %+v loc %+v meta %+v", id, i, c.Effects[i], m.Loc.Effects[i], m.Effects)
			}
		}
	}
}

// Sun Wukong, Mỗi lượt: the engine asks where the Monkey Clone goes, and the token lands there.
func TestSunWukongPlacesMonkeyClone(t *testing.T) {
	pool, r := loadReal(t)
	wukong := free(pool, "sun_wukong")
	g := elfGame(t, r, append([]engine.Card{wukong}, cardsOf(ogre, 9)...), cardsOf(ogre, 10), 30, func(p *play) {
		p.summon(0, "sun_wukong", 0)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		p.do(0, "activate:field:0")
	}, func(g *engine.Game) bool { return g.View(0).Decision != nil })
	if d := g.View(0).Decision; d.Window != "place" || d.Card.ID != "monkey_clone_token" {
		t.Fatalf("decision %+v, want the Monkey Clone's placement", d)
	}
	answerPlace(t, g, 0, 1, engine.StanceAttack)
	u := g.View(0).Me.Field[1]
	if u == nil || u.Card.ID != "monkey_clone_token" || !u.Card.Token || u.Card.ATK != 2 || u.Card.DEF != 1 || u.Stance != engine.StanceAttack {
		t.Fatalf("slot 1 = %+v, want a Monkey Clone 2/1 in attack", u)
	}
	if u := g.View(0).Me.Field[0]; u == nil || u.Card.ID != "sun_wukong" {
		t.Fatalf("slot 0 = %+v, want Sun Wukong", u)
	}
	// Once per turn.
	if legalHas(g, "activate:field:0") {
		t.Fatal("Sun Wukong activates twice in a turn")
	}
}

// Review Focus 3: with a full field (Sun Wukong counts) the activation is not listed, so a use is never wasted.
func TestSunWukongFullFieldNotActivatable(t *testing.T) {
	pool, r := loadReal(t)
	wukong := free(pool, "sun_wukong")
	g := elfGame(t, r, append([]engine.Card{wukong}, cardsOf(ogre, 9)...), cardsOf(ogre, 10), 30, func(p *play) {
		p.summon(0, "sun_wukong", 0)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		p.summon(0, "ogre", 1)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		p.summon(0, "ogre", 2)
	}, func(g *engine.Game) bool { return true })
	for slot, u := range g.View(0).Me.Field {
		if u == nil {
			t.Fatalf("slot %d empty, want a full field", slot)
		}
	}
	if legalHas(g, "activate:field:0") {
		t.Fatal("activation legal with a full field")
	}
	// The gate itself, with a free slot.
	card := pool["sun_wukong"]
	if !r.CanActivate(&recAPI{maxField: 3, ownField: make([]engine.FieldUnit, 2)}, 0, card) {
		t.Fatal("gate closed with a free slot")
	}
	if r.CanActivate(&recAPI{maxField: 3, ownField: make([]engine.FieldUnit, 3)}, 0, card) {
		t.Fatal("gate open with a full field")
	}
}

func TestZhuBajieHealsOnlyWhenItDidNotAttack(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["zhu_bajie"]
	idle := &recAPI{}
	r.OnTurnEnd(idle, 0, card)
	if !slices.Equal(idle.healed, []int{2}) {
		t.Fatalf("idle healed %v, want [2]", idle.healed)
	}
	fought := &recAPI{attacked: true}
	r.OnTurnEnd(fought, 0, card)
	if len(fought.healed) != 0 {
		t.Fatalf("healed %v after attacking, want none", fought.healed)
	}
}

func TestShaWujingDrawsWhenDestroyed(t *testing.T) {
	pool, r := loadReal(t)
	api := &recAPI{}
	r.OnDestroyed(api, 1, pool["sha_wujing"])
	if !slices.Equal(api.calls, [][2]int{{1, 1}}) {
		t.Fatalf("draws %v, want [[1 1]]", api.calls)
	}
	var handBefore int
	g := elfGame(t, r, append([]engine.Card{pool["sha_wujing"]}, cardsOf(ogre, 9)...), cardsOf(ogre, 10), 30, func(p *play) {
		p.summon(0, "sha_wujing", 0)
		p.do(0, "end_turn")
		p.summon(1, "ogre", 0)
		handBefore = len(p.g.View(0).Me.Hand)
		p.do(1, "to_battle")
		p.do(1, "attack:0:0")
	}, func(g *engine.Game) bool { return len(g.View(0).Me.Discard) == 1 })
	if got := len(g.View(0).Me.Hand); got != handBefore+1 {
		t.Fatalf("hand %d, want %d", got, handBefore+1)
	}
}

// Minor Demon, Xuống mộ: drawn when destroyed on the field and when discarded in the End phase.
func TestMinorDemonDrawsOnGraveyard(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["minor_demon"]
	api := &recAPI{}
	r.OnGraveyard(api, 0, card)
	if !slices.Equal(api.calls, [][2]int{{0, 1}}) {
		t.Fatalf("draws %v, want [[0 1]]", api.calls)
	}

	// Destroyed by an Ogre.
	var handBefore int
	g := elfGame(t, r, append([]engine.Card{card}, cardsOf(ogre, 9)...), cardsOf(ogre, 10), 30, func(p *play) {
		p.summon(0, "minor_demon", 0)
		p.do(0, "end_turn")
		p.summon(1, "ogre", 0)
		handBefore = len(p.g.View(0).Me.Hand)
		p.do(1, "to_battle")
		p.do(1, "attack:0:0")
	}, func(g *engine.Game) bool { return len(g.View(0).Me.Discard) == 1 })
	if got := len(g.View(0).Me.Hand); got != handBefore+1 {
		t.Fatalf("destroyed: hand %d, want %d", got, handBefore+1)
	}

	// Discarded: hand limit 2 with 3 cards, so the End phase discards one; pick the Demon.
	rules := engine.DefaultRuleset()
	rules.StartHand = 3
	rules.MaxHand = 2
	rules.DeckSize = 10
	deck := append([]engine.Card{card}, cardsOf(ogre, 9)...)
	for seed := int64(1); seed < 5000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{deck, cardsOf(ogre, 10)}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 || handOf(g, 0, "minor_demon") < 0 {
			continue
		}
		mustApply(t, g, 0, "end_turn")
		evs := mustApply(t, g, 0, fmt.Sprintf("discard:%d", handOf(g, 0, "minor_demon")))
		if n := drawsAfterEffect(t, evs); n != [2]int{1, 0} {
			t.Fatalf("discard draws %v, want one for the owner", n)
		}
		return
	}
	t.Fatal("no seed puts a Minor Demon in the opening hand")
}

func TestRedBoyKillDamage(t *testing.T) {
	pool, r := loadReal(t)
	api := &recAPI{}
	r.OnKill(api, 0, pool["red_boy"])
	if !slices.Equal(api.damaged, []int{2}) {
		t.Fatalf("damage %v, want [2]", api.damaged)
	}
	boyDamage := func(g *engine.Game) (n int) {
		for _, e := range g.Log() {
			if e.Type == engine.EvDamage && e.Card != nil && e.Card.ID == "red_boy" {
				n += e.Amount
			}
		}
		return n
	}
	deck := append([]engine.Card{pool["red_boy"]}, cardsOf(ogre, 9)...)
	// A kill: Red Boy attacks the Victim.
	g := elfGame(t, r, deck, cardsOf(victim, 10), 30, func(p *play) {
		p.summon(0, "red_boy", 0)
		p.do(0, "end_turn")
		p.summon(1, "victim", 0)
		p.do(1, "end_turn")
		p.do(0, "to_battle")
		p.do(0, "attack:0:0")
	}, func(g *engine.Game) bool { return true })
	if n := boyDamage(g); n != 2 {
		t.Fatalf("damage from Red Boy on a kill: %d, want 2", n)
	}
	// A direct attack kills nothing: no effect damage.
	g = elfGame(t, r, deck, cardsOf(victim, 10), 30, func(p *play) {
		p.summon(0, "red_boy", 0)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		p.do(0, "to_battle")
		p.do(0, "attack:0:direct")
	}, func(g *engine.Game) bool { return true })
	if n := boyDamage(g); n != 0 {
		t.Fatalf("damage from Red Boy on a direct attack: %d, want 0", n)
	}
	if hp := g.View(1).Me.HP; hp != 26 {
		t.Fatalf("seat 1 HP %d after a direct 4, want 26", hp)
	}
}

// Erlang Shen, Khi được Triệu hồi thường: one Celestial Hound where the owner says; an effect placement gives none.
func TestErlangShenHoundOnNormalSummon(t *testing.T) {
	pool, r := loadReal(t)
	erlang := free(pool, "erlang_shen")
	g := elfGame(t, r, append([]engine.Card{erlang}, cardsOf(ogre, 9)...), cardsOf(ogre, 10), 30, func(p *play) {
		p.summon(0, "erlang_shen", 0)
	}, func(g *engine.Game) bool { return g.View(0).Decision != nil })
	if d := g.View(0).Decision; d.Window != "place" || d.Card.ID != "celestial_hound_token" {
		t.Fatalf("decision %+v, want the hound's placement", d)
	}
	answerPlace(t, g, 0, 2, engine.StanceDefense)
	u := g.View(0).Me.Field[2]
	if u == nil || u.Card.ID != "celestial_hound_token" || !u.Card.Token || u.Card.ATK != 2 || u.Card.DEF != 1 || u.Stance != engine.StanceDefense {
		t.Fatalf("slot 2 = %+v, want a Celestial Hound 2/1 in defense", u)
	}

	// Route for "none when placed by an effect": Blood Resurrection revives Erlang Shen from the
	// graveyard through the engine's placement (summon_card), which never raises Khi được Triệu hồi thường.
	deck := append([]engine.Card{erlang, pool["blood_resurrection"]}, cardsOf(ogre, 8)...)
	g = elfGame(t, r, deck, cardsOf(ogre, 10), 30, func(p *play) {
		p.summonAs(0, "erlang_shen", 0, engine.StanceDefense)
		p.place(0, 1, engine.StanceAttack) // the hound
		p.do(0, "end_turn")
		p.summon(1, "ogre", 0)
		p.do(1, "to_battle")
		p.do(1, "attack:0:0") // 5 against DEF 4: Erlang Shen goes to the graveyard
		p.do(1, "end_turn")
		p.do(0, fmt.Sprintf("cast:%d", handOf(p.g, 0, "blood_resurrection")))
		p.do(0, "choose:erlang_shen")
		p.place(0, 0, engine.StanceDefense)
	}, func(g *engine.Game) bool {
		u := g.View(0).Me.Field[0]
		return u != nil && u.Card.ID == "erlang_shen"
	})
	hounds, units := 0, 0
	for _, u := range g.View(0).Me.Field {
		if u != nil {
			units++
			if u.Card.ID == "celestial_hound_token" {
				hounds++
			}
		}
	}
	if hounds != 1 || units != 2 || g.View(0).Decision != nil {
		t.Fatalf("after the revival: %d hounds, %d units, decision %+v; want the first hound only", hounds, units, g.View(0).Decision)
	}
}

func TestErlangShenAttackLowersDEF(t *testing.T) {
	pool, r := loadReal(t)
	mod := r.OnAttack(&recAPI{}, 0, pool["erlang_shen"])
	if mod != (engine.AttackMod{TargetDEF: -3}) {
		t.Fatalf("mod %+v, want TargetDEF -3 only", mod)
	}
	// In a game, the effect event carries the modifier and the Victim (DEF 1, floored at 0) dies.
	deck := append([]engine.Card{free(pool, "erlang_shen")}, cardsOf(ogre, 9)...)
	g := elfGame(t, r, deck, cardsOf(victim, 10), 30, func(p *play) {
		p.summon(0, "erlang_shen", 0)
		p.place(0, 1, engine.StanceAttack)
		p.do(0, "end_turn")
		p.summonAs(1, "victim", 0, engine.StanceDefense)
		p.do(1, "end_turn")
		p.do(0, "to_battle")
		p.do(0, "attack:0:0")
	}, func(g *engine.Game) bool { return g.View(1).Me.Field[0] == nil })
	found := false
	for _, e := range g.Log() {
		if e.Type == engine.EvEffect && e.Detail == cards.TriggerAttack && strings.Contains(e.Mod, "-3") {
			found = true
		}
	}
	if !found {
		t.Fatalf("no Khi tấn công effect event with a -3 modifier in the log")
	}
}

// Nezha, Mỗi lượt: pay 2 HP (only while HP stays above 2) for one more attack.
func TestNezhaExtraAttackCostsTwoHP(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["nezha"]
	if r.CanActivate(&recAPI{hp: 2}, 0, card) || !r.CanActivate(&recAPI{hp: 3}, 0, card) {
		t.Fatal("gate: want closed at 2 HP and open at 3")
	}
	api := &recAPI{}
	if !r.Cost(api, 0, card, cards.TriggerPerTurn) || !slices.Equal(api.paid, []int{2}) {
		t.Fatalf("cost paid %v, want [2]", api.paid)
	}
	r.OnActivate(api, 0, card, cards.TriggerPerTurn)
	if api.extra != 1 {
		t.Fatalf("extra attacks granted %d, want 1", api.extra)
	}

	// In a game: 2 HP less, and two direct attacks in one turn (Bay on an empty enemy field is direct anyway).
	deck := append([]engine.Card{card}, cardsOf(ogre, 9)...)
	g := elfGame(t, r, deck, cardsOf(ogre, 10), 30, func(p *play) {
		p.summon(0, "nezha", 0)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		p.do(0, "activate:field:0")
		p.do(0, "to_battle")
		p.do(0, "attack:0:direct")
		p.do(0, "attack:0:direct")
	}, func(g *engine.Game) bool { return true })
	if hp, opp := g.View(0).Me.HP, g.View(1).Me.HP; hp != 28 || opp != 22 {
		t.Fatalf("HP %d / opponent %d, want 28 / 22 (paid 2, two attacks of 4)", hp, opp)
	}
}

// Five Elements Mountain is Binding Roots' body under another name: seat 0 locks seat 1's Ogre in
// turn 3, the Ogre has no attack in turn 4 and attacks again in turn 6.
func TestFiveElementsMountainLocks(t *testing.T) {
	g := spellDuel(t, shipped(t, "five_elements_mountain", "five_elements_mountain"), []engine.Card{ogre})
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "ogre", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")

	playHand(t, g, 0, "five_elements_mountain", "cast:%d")
	d := g.View(0).Decision
	if d == nil || d.Private || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{{ID: "slot:0", Label: "Ogre (ô 1)"}}) {
		t.Fatalf("decision %+v", d)
	}
	evs := mustApply(t, g, 0, "choose:slot:0")
	if !slices.ContainsFunc(evs, func(e engine.Event) bool {
		return e.Type == engine.EvLock && e.Player == 1 && e.Slot != nil && *e.Slot == 0 && e.Card != nil && e.Card.ID == "ogre"
	}) {
		t.Fatalf("no lock event in %+v", evs)
	}
	second := handOf(g, 0, "five_elements_mountain")
	if second < 0 || legalHasPrefix(g, "cast:"+strconv.Itoa(second)) {
		t.Fatalf("the second copy (hand %d) is castable with the only Ogre locked: %v", second, actionIDs(g.LegalActions(0)))
	}
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "to_battle")
	if ids := attackIDs(g, 1); len(ids) != 0 {
		t.Fatalf("turn 4: the locked Ogre attacks %v", ids)
	}
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "to_battle")
	if ids := attackIDs(g, 1); len(ids) == 0 {
		t.Fatal("turn 6: the Ogre still cannot attack")
	}
}

func TestPeachHealsWithoutWukong(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["peach_of_immortality"]
	api := &recAPI{ownField: []engine.FieldUnit{{Slot: 0, ID: "red_boy", Name: "Red Boy"}}}
	r.OnCast(api, 0, card)
	if !slices.Equal(api.healed, []int{4}) || len(api.calls) != 0 {
		t.Fatalf("healed %v draws %v, want [4] and none", api.healed, api.calls)
	}
}

func TestPeachDrawsWithWukong(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["peach_of_immortality"]
	api := &recAPI{ownField: []engine.FieldUnit{{Slot: 1, ID: "sun_wukong", Name: "Sun Wukong"}}}
	r.OnCast(api, 0, card)
	if !slices.Equal(api.healed, []int{4}) || !slices.Equal(api.calls, [][2]int{{0, 2}}) {
		t.Fatalf("healed %v draws %v, want [4] and [[0 2]]", api.healed, api.calls)
	}
}

// Review Focus 4: full HP without Wukong the Peach is not castable; with Wukong it is, heals
// nothing (no heal event) and draws 2.
func TestPeachGate(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["peach_of_immortality"]
	wukongField := []engine.FieldUnit{{Slot: 0, ID: "sun_wukong", Name: "Sun Wukong"}}
	for _, tc := range []struct {
		name string
		api  *recAPI
		want bool
	}{
		{"full HP, no Wukong", &recAPI{hp: 30, maxHP: 30}, false},
		{"missing HP, no Wukong", &recAPI{hp: 29, maxHP: 30}, true},
		{"full HP, Wukong", &recAPI{hp: 30, maxHP: 30, ownField: wukongField}, true},
	} {
		if got := r.CanCast(tc.api, 0, card); got != tc.want {
			t.Errorf("%s: CanCast %v, want %v", tc.name, got, tc.want)
		}
	}

	wukong := free(pool, "sun_wukong")
	g := spellDuel(t, []engine.Card{pool["peach_of_immortality"], wukong}, nil)
	peach := handOf(g, 0, "peach_of_immortality")
	if legalHasPrefix(g, "cast:"+strconv.Itoa(peach)) {
		t.Fatal("Peach castable at full HP with no Wukong")
	}
	playHand(t, g, 0, "sun_wukong", "summon:%d:0:attack")
	peach = handOf(g, 0, "peach_of_immortality")
	if !legalHasPrefix(g, "cast:"+strconv.Itoa(peach)) {
		t.Fatalf("Peach not castable at full HP with Wukong: %v", actionIDs(g.LegalActions(0)))
	}
	evs := mustApply(t, g, 0, "cast:"+strconv.Itoa(peach))
	draws := 0
	for _, e := range evs {
		switch e.Type {
		case engine.EvHeal:
			t.Fatalf("heal event %+v at full HP", e)
		case engine.EvDraw:
			if e.Player == 0 {
				draws++
			}
		}
	}
	if draws != 2 {
		t.Fatalf("draws %d, want 2", draws)
	}
}
