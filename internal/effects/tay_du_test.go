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
			{cards.TriggerTurnEnd, "Nếu lượt này không tấn công, hồi 2 HP.", "If it did not attack this turn, heal 2 HP."}}},
		"sha_wujing": {"Sha Wujing", "Sa Tăng", "sha_wujing.lua", []eff{
			{cards.TriggerDestroyed, "Rút 1 lá.", "Draw 1 card."}}},
		"erlang_shen": {"Erlang Shen", "Nhị Lang Thần", "erlang_shen.lua", []eff{
			{cards.TriggerSummoned, "Đặt 1 token {card:celestial_hound_token} vào ô trống.", "Place 1 {card:celestial_hound_token} token on an empty slot."},
			{cards.TriggerAttack, "Quái bị tấn công −3 DEF trong trận đó.", "The attacked monster gets −3 DEF for that battle."}}},
		"nezha": {"Nezha", "Na Tra", "nezha.lua", []eff{
			{cards.TriggerPerTurn, "Trả 2 HP, đánh thêm 1 lần.", "Pay 2 HP to attack one more time."}}},
		"heavenly_soldier": {"Heavenly Soldier", "Thiên Binh", "heavenly_soldier.lua", []eff{
			{cards.TriggerGraveyard, "Lấy 1 lá Phe Tây Du (không phải {card:heavenly_soldier}) từ deck lên tay.",
				"Take 1 Journey West card (not {card:heavenly_soldier}) from your deck to your hand."}}},
		"five_elements_mountain": {"Five Elements Mountain", "Ngũ Hành Sơn", "five_elements_mountain.lua", []eff{
			{cards.TriggerCast, "Chọn 1 quái của đối thủ: nó không tấn công được trong lượt tới của đối thủ.",
				"Choose 1 of the opponent's monsters: it cannot attack during the opponent's next turn."}}},
		"peach_of_immortality": {"Peach of Immortality", "Bàn Đào", "peach_of_immortality.lua", []eff{
			{cards.TriggerCast, "Hồi 4 HP. Nếu {card:sun_wukong} có trên sân của bạn: rút 2 lá.", "Heal 4 HP. If {card:sun_wukong} is on your field: draw 2 cards."}}},
		"red_boy": {"Red Boy", "Hồng Hài Nhi", "red_boy.lua", []eff{
			{cards.TriggerKill, "Gây 2 sát thương cho đối thủ.", "Deal 2 damage to the opponent."}}},
		"jade_emperor": {"Jade Emperor", "Ngọc Hoàng", "jade_emperor.lua", []eff{
			{cards.TriggerSummoned, "có thể Triệu hồi ĐB {card:erlang_shen} hoặc {card:nezha} từ tay hoặc deck.", "you may Special Summon {card:erlang_shen} or {card:nezha} from your hand or deck."}}},
		"taishang_laojun": {"Taishang Laojun", "Thái Thượng Lão Quân", "taishang_laojun.lua", []eff{
			{cards.TriggerPerTurn, "hiến tế 1 quái khác của bạn, rút 2 lá.", "sacrifice 1 of your other monsters, draw 2 cards."},
			{cards.TriggerSummoned, "lấy {card:alchemy_furnace} từ deck lên tay.", "take {card:alchemy_furnace} from your deck to your hand."}}},
		"guanyin": {"Guanyin", "Quan Âm Bồ Tát", "guanyin.lua", []eff{
			{cards.TriggerPerTurn, "Triệu hồi ĐB 1 quái Phe Tây Du từ mộ của bạn.", "Special Summon 1 Journey West monster from your graveyard."}}},
		"white_bone_demon": {"White Bone Demon", "Bạch Cốt Tinh", "white_bone_demon.lua", []eff{
			{cards.TriggerDestroyed, "có thể Triệu hồi ĐB 1 {card:white_bone_demon} từ deck.", "you may Special Summon 1 {card:white_bone_demon} from your deck."}}},
		"flowing_sand_river": {"Flowing Sand River", "Lưu Sa Hà", "flowing_sand_river.lua", []eff{
			{cards.TriggerAttacked, "chuyển đòn sang {card:sha_wujing} của bạn.", "move the attack to your {card:sha_wujing}."}}},
		"heavens_net": {"Heaven's Net", "Thiên La Địa Võng", "heavens_net.lua", []eff{
			{cards.TriggerAttacked, "nếu đối thủ đánh thẳng vào bạn, huỷ đòn. Nếu quái tấn công có Bay, phá huỷ nó.",
				"if the opponent attacks you directly, cancel the attack. If the attacking monster has Flying, destroy it."}}},
		"seventy_two_transformations": {"72 Transformations", "72 Phép Thần Thông", "seventy_two_transformations.lua", []eff{
			{cards.TriggerAttacked, "nếu quái bị tấn công thuộc Phe Tây Du, huỷ đòn. Nếu đó là {card:sun_wukong}, đặt thêm 1 token {card:monkey_clone_token}.",
				"if the attacked monster is a Journey West monster, cancel the attack. If it is {card:sun_wukong}, also place 1 {card:monkey_clone_token} token."}}},
		"heavenly_palace": {"Heavenly Palace", "Thiên Đình", "heavenly_palace.lua", []eff{
			{cards.TriggerPerTurn, "Đặt 1 token {card:heavenly_guard_token} vào ô trống.", "Place 1 {card:heavenly_guard_token} token on an empty slot."}}},
		"flower_fruit_mountain": {"Flower-Fruit Mountain", "Hoa Quả Sơn", "flower_fruit_mountain.lua", []eff{
			{cards.TriggerPerTurn, "Hồi 2 HP.", "Heal 2 HP."}}},
		"flaming_mountains": {"Flaming Mountains", "Hoả Diệm Sơn", "flaming_mountains.lua", []eff{
			{cards.TriggerOppTurnStart, "Gây 1 sát thương cho đối thủ.", "Deal 1 damage to the opponent."}}},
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
	rules.DeckMin, rules.DeckMax = 10, 10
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
	// In a game, the effect event carries the modifier. A Wall in defense (DEF 8) beats Erlang Shen's
	// ATK 6 on its own; it is destroyed only because the attack takes 3 off its DEF.
	wall := engine.Card{ID: "wall", Name: "Wall", ATK: 1, DEF: 8}
	deck := append([]engine.Card{free(pool, "erlang_shen")}, cardsOf(ogre, 9)...)
	g := elfGame(t, r, deck, cardsOf(wall, 10), 30, func(p *play) {
		p.summon(0, "erlang_shen", 0)
		p.place(0, 1, engine.StanceAttack)
		p.do(0, "end_turn")
		p.summonAs(1, "wall", 0, engine.StanceDefense)
		p.do(1, "end_turn")
		p.do(0, "to_battle")
		p.do(0, "attack:0:0")
	}, func(g *engine.Game) bool { return g.View(1).Me.Field[0] == nil })
	if d := g.View(1).Me.Discard; len(d) != 1 || d[0].ID != "wall" {
		t.Fatalf("seat 1 graveyard %+v, want the destroyed Wall", d)
	}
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
	if d == nil || d.Private || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{{ID: "slot:0", Label: "Ogre (ô 1)", LabelEN: "Ogre (slot 1)", Card: "ogre"}}) {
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

// Task 4: the decision cards (Jade Emperor, Taishang Laojun, Guanyin, White Bone Demon).

// restOf is deck with the first copy of card in front and n copies of filler after it.
func restOf(card, filler engine.Card, n int) []engine.Card {
	return append([]engine.Card{card}, cardsOf(filler, n)...)
}

func optionIDs(g *engine.Game, seat engine.PlayerID) []string {
	var out []string
	for _, o := range options(g, seat) {
		out = append(out, o.ID)
	}
	return out
}

// Jade Emperor, Khi được Triệu hồi thường: a private step names each card (hand or deck) that holds Erlang Shen or Nezha.
func TestJadeEmperorSummonsFromHandOrDeck(t *testing.T) {
	pool, r := loadReal(t)
	jade := free(pool, "jade_emperor")
	// Only Nezha copies besides the Emperor: one in hand, one in the deck, no Erlang Shen anywhere.
	run := func(pick string) (*engine.Game, int, int) {
		var handBefore, deckBefore int
		g := elfGame(t, r, restOf(jade, pool["nezha"], 9), cardsOf(ogre, 10), 30, func(p *play) {
			p.summon(0, "jade_emperor", 0)
			handBefore, deckBefore = len(p.g.View(0).Me.Hand), p.g.View(0).Me.DeckCount
		}, func(g *engine.Game) bool { return g.View(0).Decision != nil })
		want := []engine.ChoiceOption{{ID: "hand:nezha", Label: "Nezha từ tay", LabelEN: "Nezha from hand", Card: "nezha"}, {ID: "deck:nezha", Label: "Nezha từ deck", LabelEN: "Nezha from deck", Card: "nezha"}, {ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}
		if d := g.View(0).Decision; !d.Private || d.Decider != 0 || d.Card.ID != "jade_emperor" || !reflect.DeepEqual(d.Options, want) {
			t.Fatalf("decision %+v, want the Emperor's private step %+v", d, want)
		}
		mustApply(t, g, 0, "choose:"+pick)
		if d := g.View(0).Decision; d == nil || d.Window != "place" || d.Card.ID != "nezha" {
			t.Fatalf("after %s: %+v, want the engine's placement of Nezha", pick, d)
		}
		answerPlace(t, g, 0, 1, engine.StanceAttack)
		if u := g.View(0).Me.Field[1]; u == nil || u.Card.ID != "nezha" || g.View(0).Decision != nil {
			t.Fatalf("slot 1 = %+v decision %+v, want Nezha placed", u, g.View(0).Decision)
		}
		return g, handBefore, deckBefore
	}
	g, handBefore, deckBefore := run("hand:nezha")
	if v := g.View(0); len(v.Me.Hand) != handBefore-1 || v.Me.DeckCount != deckBefore {
		t.Fatalf("from hand: hand %d deck %d, was %d / %d", len(v.Me.Hand), v.Me.DeckCount, handBefore, deckBefore)
	}
	g, handBefore, deckBefore = run("deck:nezha")
	if v := g.View(0); len(v.Me.Hand) != handBefore || v.Me.DeckCount != deckBefore-1 {
		t.Fatalf("from deck: hand %d deck %d, was %d / %d", len(v.Me.Hand), v.Me.DeckCount, handBefore, deckBefore)
	}

	// Both targets in both zones: four picks and a skip; skip places nothing.
	mixed := append([]engine.Card{jade}, append(cardsOf(pool["erlang_shen"], 4), cardsOf(pool["nezha"], 5)...)...)
	g = elfGame(t, r, mixed, cardsOf(ogre, 10), 30, func(p *play) { p.summon(0, "jade_emperor", 0) },
		func(g *engine.Game) bool { return len(optionIDs(g, 0)) == 5 })
	want := []string{"hand:erlang_shen", "deck:erlang_shen", "hand:nezha", "deck:nezha", "skip"}
	if got := optionIDs(g, 0); !slices.Equal(got, want) {
		t.Fatalf("options %v, want %v", got, want)
	}
	mustApply(t, g, 0, "choose:skip")
	if g.View(0).Decision != nil || g.View(0).Me.Field[1] != nil {
		t.Fatalf("skip left decision %+v / slot 1 %+v", g.View(0).Decision, g.View(0).Me.Field[1])
	}
}

// Ruling 4: Erlang Shen placed by the Emperor is a Special Summon, so no Celestial Hound appears.
func TestJadeEmperorErlangShenBringsNoHound(t *testing.T) {
	pool, r := loadReal(t)
	g := elfGame(t, r, restOf(free(pool, "jade_emperor"), pool["erlang_shen"], 9), cardsOf(ogre, 10), 30, func(p *play) {
		p.summon(0, "jade_emperor", 0)
		p.do(0, "choose:hand:erlang_shen")
		p.place(0, 1, engine.StanceAttack)
	}, func(g *engine.Game) bool { return true })
	units := 0
	for i, u := range g.View(0).Me.Field {
		if u == nil {
			continue
		}
		units++
		if u.Card.Token {
			t.Errorf("slot %d holds token %s", i, u.Card.ID)
		}
	}
	if u := g.View(0).Me.Field[1]; units != 2 || u == nil || u.Card.ID != "erlang_shen" || g.View(0).Decision != nil {
		t.Fatalf("units %d slot 1 %+v decision %+v, want the Emperor and Erlang Shen only", units, u, g.View(0).Decision)
	}
}

// Review Focus 2: with no Erlang Shen or Nezha anywhere the step still opens, with Bỏ qua alone.
func TestJadeEmperorNoTargetOnlySkip(t *testing.T) {
	pool, r := loadReal(t)
	g := elfGame(t, r, restOf(free(pool, "jade_emperor"), ogre, 9), cardsOf(ogre, 10), 30, func(p *play) {
		p.summon(0, "jade_emperor", 0)
	}, func(g *engine.Game) bool { return g.View(0).Decision != nil })
	if d := g.View(0).Decision; !d.Private || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}) {
		t.Fatalf("decision %+v, want a private step holding only skip", d)
	}
	mustApply(t, g, 0, "choose:skip")
	if g.View(0).Decision != nil {
		t.Fatal("decision still open after skip")
	}
}

// Review Focus 2: a full field opens no step at all, even with targets in hand and deck.
func TestJadeEmperorNoSlotNoStep(t *testing.T) {
	pool, r := loadReal(t)
	g := elfGame(t, r, restOf(free(pool, "jade_emperor"), pool["nezha"], 9), cardsOf(ogre, 10), 30, func(p *play) {
		p.summon(0, "nezha", 0)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		p.summon(0, "nezha", 1)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		p.summon(0, "jade_emperor", 2)
	}, func(g *engine.Game) bool { return true })
	v := g.View(0)
	if v.Decision != nil || v.Me.Field[2] == nil || v.Me.Field[2].Card.ID != "jade_emperor" {
		t.Fatalf("decision %+v slot 2 %+v, want a full field and no step", v.Decision, v.Me.Field[2])
	}
}

// Taishang Laojun, Mỗi lượt: a public pick over every other own unit (a token counts) then skip; the unit goes, 2 cards are drawn.
func TestTaishangLaojunSacrificesAndDraws2(t *testing.T) {
	pool, r := loadReal(t)
	laojun := pool["taishang_laojun"]

	// A Celestial Hound token (from a free Erlang Shen) is a valid victim.
	erlang := free(pool, "erlang_shen")
	var handBefore int
	g := elfGame(t, r, append([]engine.Card{laojun}, cardsOf(erlang, 9)...), cardsOf(ogre, 10), 30, func(p *play) {
		p.summon(0, "erlang_shen", 0)
		p.place(0, 1, engine.StanceDefense)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		p.summon(0, "taishang_laojun", 2)
		p.do(0, "choose:skip") // EFX-058: the summon search step
		handBefore = len(p.g.View(0).Me.Hand)
		p.do(0, "activate:field:2")
	}, func(g *engine.Game) bool { return g.View(0).Decision != nil })
	d := g.View(0).Decision
	want := []string{"slot:0", "slot:1", "skip"}
	if d.Private || d.Decider != 0 || d.Card.ID != "taishang_laojun" || !slices.Equal(optionIDs(g, 0), want) {
		t.Fatalf("decision %+v options %v, want a public pick %v (no slot:2, the Laojun itself)", d, optionIDs(g, 0), want)
	}
	// Labels carry the slot, so several units of one name stay distinguishable.
	for i, suffix := range []string{" (ô 1)", " (ô 2)"} {
		if !strings.HasSuffix(d.Options[i].Label, suffix) {
			t.Fatalf("option %d label %q, want the suffix %q", i, d.Options[i].Label, suffix)
		}
	}
	mustApply(t, g, 0, "choose:slot:1")
	v := g.View(0)
	if v.Me.Field[1] != nil || v.Me.Field[0] == nil || len(v.Me.Hand) != handBefore+2 || len(v.Me.Discard) != 0 {
		t.Fatalf("slot 1 %+v slot 0 %+v hand %d (was %d) discard %d, want the token gone, 2 drawn, no graveyard card",
			v.Me.Field[1], v.Me.Field[0], len(v.Me.Hand), handBefore, len(v.Me.Discard))
	}
	if legalHas(g, "activate:field:2") {
		t.Fatal("Taishang Laojun activates twice in a turn")
	}

	// A sacrificed Minor Demon's Xuống mộ draws too: 2 + 1.
	g = elfGame(t, r, append([]engine.Card{laojun}, cardsOf(pool["minor_demon"], 9)...), cardsOf(ogre, 10), 30, func(p *play) {
		p.summon(0, "minor_demon", 0)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		p.summon(0, "taishang_laojun", 1)
		p.do(0, "choose:skip") // EFX-058: the summon search step
		handBefore = len(p.g.View(0).Me.Hand)
		p.do(0, "activate:field:1")
		p.do(0, "choose:slot:0")
	}, func(g *engine.Game) bool { return true })
	if v := g.View(0); len(v.Me.Hand) != handBefore+3 || len(v.Me.Discard) != 1 || v.Decision != nil {
		t.Fatalf("hand %d (was %d) discard %d decision %+v, want 3 drawn and the Demon in the graveyard", len(v.Me.Hand), handBefore, len(v.Me.Discard), v.Decision)
	}
}

// Taishang Laojun alone on the field cannot activate: the once-per-turn use is never wasted.
func TestTaishangLaojunAloneNotActivatable(t *testing.T) {
	pool, r := loadReal(t)
	g := elfGame(t, r, restOf(pool["taishang_laojun"], ogre, 9), cardsOf(ogre, 10), 30, func(p *play) {
		p.summon(0, "taishang_laojun", 0)
		p.do(0, "choose:skip") // EFX-058: the summon search step
		p.do(0, "end_turn")
		p.do(1, "end_turn")
	}, func(g *engine.Game) bool { return true })
	if legalHas(g, "activate:field:0") {
		t.Fatal("a lone Taishang Laojun can activate")
	}
}

// Guanyin, Mỗi lượt: a public pick, one option per distinct Phe Tây Du id in the graveyard, no skip; the engine places it.
func TestGuanyinRevivesTayDu(t *testing.T) {
	pool, r := loadReal(t)
	g := elfGame(t, r, restOf(free(pool, "guanyin"), pool["nezha"], 9), cardsOf(ogre, 10), 30, func(p *play) {
		p.summon(0, "nezha", 0)
		p.do(0, "end_turn")
		p.summon(1, "ogre", 0)
		p.do(1, "to_battle")
		p.do(1, "attack:0:0") // Nezha 4/2 dies
		p.do(1, "end_turn")
		p.summon(0, "guanyin", 1)
		p.do(0, "activate:field:1")
	}, func(g *engine.Game) bool { return g.View(0).Decision != nil })
	d := g.View(0).Decision
	want := []engine.ChoiceOption{{ID: "nezha", Label: "Nezha", LabelEN: "Nezha", Card: "nezha"}}
	if d.Private || d.Decider != 0 || d.Card.ID != "guanyin" || !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("decision %+v, want a public pick %+v with no skip", d, want)
	}
	mustApply(t, g, 0, "choose:nezha")
	if d := g.View(0).Decision; d == nil || d.Window != "place" || d.Card.ID != "nezha" {
		t.Fatalf("after the pick: %+v, want the engine's placement of Nezha", d)
	}
	answerPlace(t, g, 0, 2, engine.StanceAttack)
	v := g.View(0)
	if u := v.Me.Field[2]; u == nil || u.Card.ID != "nezha" || len(v.Me.Discard) != 0 || v.Decision != nil {
		t.Fatalf("slot 2 %+v graveyard %d decision %+v, want Nezha revived from the graveyard", u, len(v.Me.Discard), v.Decision)
	}
	if legalHas(g, "activate:field:1") {
		t.Fatal("Guanyin activates twice in a turn")
	}
}

// Review Focus 5: no activation for nothing, with a non-Tây Du monster alone in the graveyard, or with a full field.
func TestGuanyinGateNeedsTayDuInGrave(t *testing.T) {
	pool, r := loadReal(t)
	guanyin := free(pool, "guanyin")

	// An Ogre (no faction) in the graveyard is no target: both Ogres die in the tie.
	g := elfGame(t, r, restOf(guanyin, ogre, 9), cardsOf(ogre, 10), 30, func(p *play) {
		p.summon(0, "ogre", 0)
		p.do(0, "end_turn")
		p.summon(1, "ogre", 0)
		p.do(1, "to_battle")
		p.do(1, "attack:0:0")
		p.do(1, "end_turn")
		p.summon(0, "guanyin", 1)
	}, func(g *engine.Game) bool { return len(g.View(0).Me.Discard) == 1 })
	if legalHas(g, "activate:field:1") {
		t.Fatal("Guanyin activates with only a non-Tây Du monster in the graveyard")
	}

	// A Nezha in the graveyard but every slot taken (two Nezha and Guanyin).
	g = elfGame(t, r, restOf(guanyin, pool["nezha"], 9), cardsOf(ogre, 10), 30, func(p *play) {
		p.summon(0, "nezha", 0)
		p.do(0, "end_turn")
		p.summon(1, "ogre", 0)
		p.do(1, "to_battle")
		p.do(1, "attack:0:0") // the first Nezha dies
		p.do(1, "end_turn")
		p.summon(0, "nezha", 0)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		p.summon(0, "nezha", 1)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		p.summon(0, "guanyin", 2)
	}, func(g *engine.Game) bool { return len(g.View(0).Me.Discard) == 1 })
	if legalHas(g, "activate:field:2") {
		t.Fatal("Guanyin activates with a full field")
	}
}

// A graveyard monster that refuses a Triệu hồi ĐB is no target: Guanyin's gate stays closed while it
// is the only one, and opens for the same game with the plain card (the control).
func TestGuanyinSkipsNoSpecialSummonMonster(t *testing.T) {
	pool, r := loadReal(t)
	guanyin := free(pool, "guanyin")
	for _, refuses := range []bool{true, false} {
		nezha := pool["nezha"]
		nezha.NoSpecialSummon = refuses
		g := elfGame(t, r, restOf(guanyin, nezha, 9), cardsOf(ogre, 10), 30, func(p *play) {
			p.summon(0, "nezha", 0)
			p.do(0, "end_turn")
			p.summon(1, "ogre", 0)
			p.do(1, "to_battle")
			p.do(1, "attack:0:0") // Nezha 4/2 dies
			p.do(1, "end_turn")
			p.summon(0, "guanyin", 1)
		}, func(g *engine.Game) bool { return len(g.View(0).Me.Discard) == 1 })
		if got := legalHas(g, "activate:field:1"); got == refuses {
			t.Fatalf("refuses=%v: Guanyin activatable = %v", refuses, got)
		}
	}
}

// White Bone Demon, Bị phá: Wolf Pup's private summon / skip step; the copy comes from the deck.
func TestWhiteBoneDemonSummonsCopyFromDeck(t *testing.T) {
	pool, r := loadReal(t)
	g := pupGame(t, r, deckOf(pool["white_bone_demon"]))
	killLast(t, g, 0)
	v := g.View(0)
	want := []engine.ChoiceOption{{ID: "summon", Label: "Triệu hồi White Bone Demon từ deck", LabelEN: "Summon White Bone Demon from deck"}, {ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}
	if d := v.Decision; d == nil || !d.Private || d.Decider != 0 || d.Card.ID != "white_bone_demon" || !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("decision %+v, want the private step %+v", d, want)
	}
	deckBefore := v.Me.DeckCount
	mustApply(t, g, 0, "choose:summon")
	evs := answerPlace(t, g, 0, 0, engine.StanceDefense)
	after := g.View(0)
	if u := after.Me.Field[0]; u == nil || u.Card.ID != "white_bone_demon" || u.Stance != engine.StanceDefense || after.Me.DeckCount != deckBefore-1 {
		t.Fatalf("slot 0 %+v deck %d (was %d), want a Demon from the deck", after.Me.Field[0], after.Me.DeckCount, deckBefore)
	}
	if i := slices.IndexFunc(evs, func(e engine.Event) bool { return e.Type == engine.EvSummon }); i < 0 || evs[i].From != "deck" {
		t.Fatalf("events %+v, want a summon from the deck", evs)
	}
}

// With no copy left in the deck the step still opens, holding only Bỏ qua.
func TestWhiteBoneDemonNoCopyOnlySkip(t *testing.T) {
	pool, r := loadReal(t)
	d := deckOf(ogre)
	d[7] = pool["white_bone_demon"]
	var g *engine.Game
	for seed := int64(1); seed < 2000 && g == nil; seed++ {
		cand, err := engine.New(engine.DefaultRuleset(), [2][]engine.Card{d, deckOf(ogre)}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, cand)
		if cand.Current() == 0 && handIndex(cand, "white_bone_demon") >= 0 {
			g = cand
		}
	}
	if g == nil {
		t.Fatal("no seed with seat 0 first holding the Demon")
	}
	mustApply(t, g, 0, fmt.Sprintf("summon:%d:0:attack", handIndex(g, "white_bone_demon")))
	settle(t, g, 0)
	mustApply(t, g, 1, "summon:0:0:attack")
	mustApply(t, g, 1, "to_battle")
	mustApply(t, g, 1, "attack:0:0")
	if dec := g.View(0).Decision; dec == nil || !dec.Private || !reflect.DeepEqual(dec.Options, []engine.ChoiceOption{{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}) {
		t.Fatalf("decision %+v, want a private step holding only skip", dec)
	}
	mustApply(t, g, 0, "choose:skip")
	if g.View(0).Decision != nil {
		t.Fatal("decision still open after skip")
	}
}

// ---- Environments (task 6) ----

// TestHeavenlyPalaceAuraAndToken: +1 ATK to both sides' Tây Du monsters (never a token), and Mỗi lượt
// places a Heavenly Guard through the engine's placement steps; the token wears the environment's printing.
func TestHeavenlyPalaceAuraAndToken(t *testing.T) {
	pool, r := loadReal(t)
	for _, tc := range []struct{ printing, want string }{{"fullart", "fullart"}, {"foil", "normal"}, {"normal", "normal"}} {
		t.Run(tc.printing, func(t *testing.T) {
			palace := pool["heavenly_palace"]
			palace.Printing = tc.printing
			soldier := free(pool, "heavenly_soldier")
			g := elfGame(t, r, append([]engine.Card{palace, soldier}, cardsOf(ogre, 10)...), append([]engine.Card{free(pool, "red_boy")}, cardsOf(ogre, 11)...), 30, func(p *play) {
				needHand(p, "heavenly_palace", "heavenly_soldier")
				p.summon(0, "heavenly_soldier", 0)
				p.cast(0, "heavenly_palace")
				p.do(0, "end_turn")
				p.summon(1, "red_boy", 0)
				p.do(1, "end_turn")
			}, always)
			v := g.View(0)
			if u := v.Me.Field[0]; u == nil || u.ATKAura != 1 {
				t.Fatalf("own Tây Du soldier %+v, want aura 1", u)
			}
			if u := v.Opponent.Field[0]; u == nil || u.ATKAura != 1 {
				t.Fatalf("opponent's Red Boy %+v, want aura 1", u)
			}
			mustApply(t, g, 0, "activate:env")
			if d := g.View(0).Decision; d == nil || d.Window != "place" || d.Card.ID != "heavenly_guard_token" {
				t.Fatalf("decision %+v, want the Heavenly Guard's placement", g.View(0).Decision)
			}
			answerPlace(t, g, 0, 2, engine.StanceDefense)
			u := g.View(0).Me.Field[2]
			if u == nil || u.Card.ID != "heavenly_guard_token" || !u.Card.Token || u.Card.ATK != 1 || u.Card.DEF != 2 ||
				u.Stance != engine.StanceDefense || u.ATKAura != 0 || u.Card.Printing != tc.want {
				t.Fatalf("slot 2 = %+v, want a Heavenly Guard 1/2 in defense, no aura, printing %q", u, tc.want)
			}
			if legalHas(g, "activate:env") || !g.View(0).Me.EnvActivated {
				t.Fatal("the Palace activates twice in a turn")
			}
		})
	}
}

// Review Focus 3: with a full field the activation is not listed, so a use is never wasted.
func TestHeavenlyPalaceFullFieldNotActivatable(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["heavenly_palace"]
	if !r.CanActivate(&recAPI{maxField: 3, ownField: make([]engine.FieldUnit, 2)}, 0, card) {
		t.Fatal("gate closed with a free slot")
	}
	if r.CanActivate(&recAPI{maxField: 3, ownField: make([]engine.FieldUnit, 3)}, 0, card) {
		t.Fatal("gate open with a full field")
	}
	g := elfGame(t, r, append([]engine.Card{pool["heavenly_palace"]}, cardsOf(ogre, 10)...), cardsOf(ogre, 11), 30, func(p *play) {
		needHand(p, "heavenly_palace")
		p.summon(0, "ogre", 0)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		p.summon(0, "ogre", 1)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		p.summon(0, "ogre", 2)
		p.cast(0, "heavenly_palace")
	}, always)
	if legalHas(g, "activate:env") {
		t.Fatal("activation legal with a full field")
	}
}

func TestFlowerFruitMountainHeals2(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["flower_fruit_mountain"]
	api := &recAPI{}
	r.OnActivate(api, 0, card, "per_turn")
	if !slices.Equal(api.healed, []int{2}) || api.offers != 0 {
		t.Fatalf("healed %v offers %d, want [2] and no decision", api.healed, api.offers)
	}
	g := elfGame(t, r, append([]engine.Card{pool["flower_fruit_mountain"]}, cardsOf(ogre, 10)...), append([]engine.Card{brute}, cardsOf(ogre, 10)...), 30, func(p *play) {
		needHand(p, "flower_fruit_mountain")
		p.do(0, "end_turn")
		p.summon(1, "brute", 0)
		p.do(1, "to_battle")
		p.do(1, "attack:0:direct")
		p.do(1, "end_turn")
		p.cast(0, "flower_fruit_mountain")
	}, always)
	hp := hpOf(g)
	if hp >= 30 {
		t.Fatalf("hp %d, want a wounded seat", hp)
	}
	evs := mustApply(t, g, 0, "activate:env")
	if n, ok := healAmount(evs); !ok || n != 2 || hpOf(g) != hp+2 || g.View(0).Decision != nil {
		t.Fatalf("heal %d (%v), hp %d from %d, decision %+v", n, ok, hpOf(g), hp, g.View(0).Decision)
	}
}

// The gate: at full HP the activation is not listed (a use is never wasted).
func TestFlowerFruitMountainGateAtFullHP(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["flower_fruit_mountain"]
	if r.CanActivate(&recAPI{hp: 30, maxHP: 30}, 0, card) || !r.CanActivate(&recAPI{hp: 29, maxHP: 30}, 0, card) {
		t.Fatal("gate must be closed at full HP and open with 1 HP missing")
	}
	g := elfGame(t, r, append([]engine.Card{pool["flower_fruit_mountain"]}, cardsOf(ogre, 10)...), cardsOf(ogre, 11), 30, func(p *play) {
		needHand(p, "flower_fruit_mountain")
		p.cast(0, "flower_fruit_mountain")
	}, always)
	if legalHas(g, "activate:env") {
		t.Fatal("activation listed at full HP")
	}
}

// Flaming Mountains (EFX-071): cast in seat 0's turn 1, it burns seat 1 for 1 at the start of each
// of seat 1's turns, never seat 0 at its own.
func TestFlamingMountainsBurnsAtOpponentsTurnStart(t *testing.T) {
	pool, r := loadReal(t)
	g := elfGame(t, r, append([]engine.Card{pool["flaming_mountains"]}, cardsOf(ogre, 10)...), cardsOf(ogre, 11), 30, func(p *play) {
		needHand(p, "flaming_mountains")
		p.cast(0, "flaming_mountains")
	}, always)
	evs := mustApply(t, g, 0, "end_turn")
	if hp := g.View(1).Me.HP; hp != 29 {
		t.Fatalf("seat 1 hp %d at its turn start, want 29", hp)
	}
	var burned bool
	for _, e := range evs {
		if e.Type == engine.EvEffect && e.Detail == cards.TriggerOppTurnStart && e.Zone == engine.ZoneEnv && e.Player == 0 && e.Card != nil && e.Card.ID == "flaming_mountains" {
			burned = true
		}
	}
	if !burned {
		t.Fatalf("no opp_turn_start effect event: %+v", evs)
	}
	mustApply(t, g, 1, "end_turn")
	if hp0, hp1 := g.View(0).Me.HP, g.View(1).Me.HP; hp0 != 30 || hp1 != 29 {
		t.Fatalf("after seat 0's own turn start hp %d/%d, want 30/29", hp0, hp1)
	}
	mustApply(t, g, 0, "end_turn")
	if hp := g.View(1).Me.HP; hp != 28 {
		t.Fatalf("seat 1 hp %d at its second turn start, want 28", hp)
	}
}
