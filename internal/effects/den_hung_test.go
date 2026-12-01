package effects

import (
	"errors"
	"slices"
	"strconv"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// Hung Temple / Đền Hùng (EFX-066): +1 DEF to Phe Lạc Hồng (engine data); Mỗi lượt: shuffle one
// Lạc Hồng monster of the own graveyard into the deck (a public pick, no skip), then heal 2 HP.

func TestDenHungData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	c, m := pool["den_hung"], meta["den_hung"]
	if c.Name != "Hung Temple" || m.NameVI != "Đền Hùng" || m.No != 60 || m.Rarity != "epic" || c.Faction != "lac_hong" || c.Spell != engine.SpellEnvironment {
		t.Errorf("identity: %q %q no %d %q %q %q", c.Name, m.NameVI, m.No, m.Rarity, c.Faction, c.Spell)
	}
	if c.Environment != (engine.EnvStats{DEF: 1, Faction: "lac_hong"}) {
		t.Errorf("environment %+v", c.Environment)
	}
	if m.ViResolved.Text != "+1 DEF cho quái Phe Lạc Hồng. Mỗi lượt: xáo 1 quái Phe Lạc Hồng trong mộ của bạn vào deck, rồi hồi 2 HP." {
		t.Errorf("text %q", m.ViResolved.Text)
	}
	if len(c.Effects) != 1 || c.Effects[0].Trigger != cards.TriggerPerTurn || m.Effects == nil || m.Effects.Script != "den_hung.lua" {
		t.Errorf("effects %+v meta %+v", c.Effects, m.Effects)
	}
}

// The gate needs a Phe Lạc Hồng monster in the own graveyard: never an activation only to heal.
func TestDenHungGate(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["den_hung"]
	empty := &recAPI{hp: 20, maxHP: 30}
	if r.CanActivate(empty, 0, card) {
		t.Fatal("activatable with no Lạc Hồng monster in the graveyard")
	}
	if len(empty.graveMatch) != 1 || empty.graveMatch[0] != (engine.Presence{Faction: "lac_hong"}) {
		t.Fatalf("filter %+v", empty.graveMatch)
	}
	ready := &recAPI{hp: 30, maxHP: 30, graveCards: []engine.Card{{ID: "mai_an_tiem", Name: "Mai An Tiem"}}}
	if !r.CanActivate(ready, 0, card) {
		t.Fatal("not activatable with a Lạc Hồng monster in the graveyard (full HP included)")
	}
}

func TestDenHungStepsAndChoice(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["den_hung"]
	api := &recAPI{}
	r.OnActivate(api, 0, card, cards.TriggerPerTurn)
	if len(api.offered) != 1 || api.offered[0].private || api.offered[0].step != "card" {
		t.Fatalf("offered %+v, want one public card step", api.offered)
	}
	var grave []engine.Card
	for i := range 20 {
		id := "m" + strconv.Itoa(i)
		grave = append(grave, engine.Card{ID: id, Name: "M" + strconv.Itoa(i)})
	}
	opts := r.ChoiceOptions(&recAPI{step: "card", graveCards: grave}, 0, card, cards.TriggerPerTurn)
	if len(opts) != 16 || opts[0].ID != "m0" || opts[0].Card != "m0" || opts[0].Label != "M0" || slices.ContainsFunc(opts, func(o engine.ChoiceOption) bool { return o.ID == "skip" }) {
		t.Fatalf("options %+v", opts)
	}
	api = &recAPI{}
	r.OnChoice(api, 0, card, cards.TriggerPerTurn, "m3")
	if !slices.Equal(api.toDeck, []string{"m3"}) || !slices.Equal(api.healed, []int{2}) {
		t.Fatalf("to deck %v healed %v", api.toDeck, api.healed)
	}
	// The heal follows the shuffle: a refused move heals nothing.
	api = &recAPI{deckErr: errors.New("gone")}
	r.OnChoice(api, 0, card, cards.TriggerPerTurn, "m3")
	if len(api.healed) != 0 {
		t.Fatalf("healed %v after a refused move", api.healed)
	}
}

// In a game: Mai An Tiem dies in defense (no HP lost), then Đền Hùng shuffles it back; at full HP
// the heal gains nothing (no heal event) but the move still happens.
func TestDenHungInGame(t *testing.T) {
	pool, r := loadReal(t)
	d0 := append([]engine.Card{pool["den_hung"], free(pool, "mai_an_tiem")}, cardsOf(ogre, 10)...)
	d1 := append([]engine.Card{brute}, cardsOf(ogre, 11)...)
	setUp := func(p *play) {
		needHand(p, "den_hung", "mai_an_tiem")
		p.summonAs(0, "mai_an_tiem", 0, engine.StanceDefense)
		p.cast(0, "den_hung")
	}
	g := elfGame(t, r, d0, d1, 30, setUp, always)
	if legalHas(g, "activate:env") {
		t.Fatal("activation legal with an empty graveyard")
	}
	if u := g.View(0).Me.Field[0]; u == nil || u.DEFAura != 1 {
		t.Fatalf("Mai An Tiem %+v, want def_aura 1", u)
	}
	if u := g.View(1).Opponent.Field[0]; u == nil || u.DEFAura != 1 {
		t.Fatalf("opponent's view %+v, want def_aura 1", u)
	}
	g = elfGame(t, r, d0, d1, 30, func(p *play) {
		setUp(p)
		p.do(0, "end_turn")
		p.summon(1, "brute", 0)
		p.do(1, "to_battle")
		p.do(1, "attack:0:0")
		p.do(1, "end_turn")
	}, always)
	v := g.View(0)
	if len(v.Me.Discard) != 1 || v.Me.Discard[0].ID != "mai_an_tiem" || v.Me.HP != 30 {
		t.Fatalf("discard %v hp %d", v.Me.Discard, v.Me.HP)
	}
	deck := v.Me.DeckCount
	mustApply(t, g, 0, "activate:env")
	d := g.View(0).Decision
	if d == nil || d.Private || d.Card.ID != "den_hung" || len(d.Options) != 1 || d.Options[0].ID != "mai_an_tiem" || d.Options[0].Card != "mai_an_tiem" {
		t.Fatalf("decision %+v", d)
	}
	if od := g.View(1).Decision; od == nil || len(od.Options) != 1 {
		t.Fatalf("opponent's decision %+v, want the public options", od)
	}
	evs := mustApply(t, g, 0, "choose:mai_an_tiem")
	types := eventTypes(evs)
	i := slices.Index(types, engine.EvGraveToDeck)
	if i < 0 || i+1 >= len(types) || types[i+1] != engine.EvShuffle {
		t.Fatalf("events %v", types)
	}
	if _, healed := healAmount(evs); healed {
		t.Fatal("a heal event at full HP")
	}
	v = g.View(0)
	if len(v.Me.Discard) != 0 || v.Me.DeckCount != deck+1 || v.Me.HP != 30 {
		t.Fatalf("discard %v deck %d (was %d) hp %d", v.Me.Discard, v.Me.DeckCount, deck, v.Me.HP)
	}
	if legalHas(g, "activate:env") {
		t.Fatal("activation legal twice in a turn")
	}
}
