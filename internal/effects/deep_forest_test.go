package effects

import (
	"reflect"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// CRD-011 section 1 (Rừng sâu): Sói Già, Thợ Săn, Bà Ngoại, Cô Bé, the pig chain and Khu Rừng Tối.

var (
	forestBite = engine.Card{ID: "bite", Name: "Bite", ATK: 2, DEF: 2}
	wallHigh   = engine.Card{ID: "wall_high", Name: "Wall High", ATK: 1, DEF: 9}
	wallLow    = engine.Card{ID: "wall_low", Name: "Wall Low", ATK: 1, DEF: 3}
)

// effectMod is the mod the attack effect event carries ("" when the attack raised none).
func effectMod(evs []engine.Event) string {
	for _, e := range evs {
		if e.Type == engine.EvEffect && e.Detail == engine.TriggerAttack {
			return e.Mod
		}
	}
	return ""
}

func wolfGame(t *testing.T, d1 []engine.Card, moves func(p *play)) *engine.Game {
	t.Helper()
	pool, r := loadReal(t)
	d0 := append([]engine.Card{free(pool, "big_bad_wolf")}, cardsOf(ogre, 9)...)
	return elfGame(t, r, d0, d1, 30, func(p *play) {
		needHand(p, "big_bad_wolf")
		moves(p)
	}, always)
}

func TestBigBadWolfBreaksDefenseWalls(t *testing.T) {
	for _, tc := range []struct {
		wall engine.Card
		mod  string
	}{{wallHigh, "0/-4"}, {wallLow, "0/-4"}} {
		t.Run(tc.wall.ID, func(t *testing.T) {
			d1 := append([]engine.Card{tc.wall}, cardsOf(brute, 9)...)
			g := wolfGame(t, d1, func(p *play) {
				p.do(0, "end_turn")
				p.summonAs(1, tc.wall.ID, 0, engine.StanceDefense)
				p.do(1, "end_turn")
				p.summon(0, "big_bad_wolf", 0)
			})
			hp0, hp1 := g.View(0).Me.HP, g.View(0).Opponent.HP
			mustApply(t, g, 0, "to_battle")
			evs := mustApply(t, g, 0, "attack:0:0")
			v := g.View(0)
			// 7 ATK against 9-4 = 5 (or 3 floored at 0): the wolf wins, and a win over a Defense monster costs no HP.
			if got := effectMod(evs); got != tc.mod || v.Opponent.Field[0] != nil || v.Me.Field[0] == nil || v.Me.HP != hp0 || v.Opponent.HP != hp1 {
				t.Fatalf("mod %q, wall left %v, wolf left %v, hp %d/%d -> %d/%d", got, v.Opponent.Field[0] != nil, v.Me.Field[0] != nil, hp0, hp1, v.Me.HP, v.Opponent.HP)
			}
		})
	}
}

func TestBigBadWolfNothingOnDirectAttack(t *testing.T) {
	g := wolfGame(t, cardsOf(brute, 10), func(p *play) {
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		p.summon(0, "big_bad_wolf", 0)
	})
	hp1 := g.View(0).Opponent.HP
	mustApply(t, g, 0, "to_battle")
	evs := mustApply(t, g, 0, "attack:0:direct")
	if got := effectMod(evs); got != "" || g.View(0).Opponent.HP != hp1-7 {
		t.Fatalf("mod %q, opponent hp %d -> %d, want no mod and -7", got, hp1, g.View(0).Opponent.HP)
	}
}

// The heal fires on a kill the wolf survives, once.
func TestBigBadWolfHealsOnSurvivedKill(t *testing.T) {
	g := wolfGame(t, append([]engine.Card{forestBite}, cardsOf(brute, 9)...), func(p *play) {
		p.do(0, "end_turn")
		p.summon(1, "bite", 0)
		p.do(1, "to_battle")
		p.do(1, "attack:0:direct")
		p.do(1, "end_turn")
		p.summon(0, "big_bad_wolf", 0)
	})
	if hpOf(g) != 28 {
		t.Fatalf("hp %d, want 28 after the Bite", hpOf(g))
	}
	mustApply(t, g, 0, "to_battle")
	evs := mustApply(t, g, 0, "attack:0:0")
	if n, ok := healAmount(evs); !ok || n != 2 || hpOf(g) != 30 || g.View(0).Opponent.Field[0] != nil {
		t.Fatalf("heal %d (%v), hp %d, want a heal of 2 to 30 and the Bite destroyed", n, ok, hpOf(g))
	}
}

// No heal when the wolf is the one destroyed.
func TestBigBadWolfNoHealWhenItDies(t *testing.T) {
	g := wolfGame(t, cardsOf(brute, 10), func(p *play) {
		p.do(0, "end_turn")
		p.summon(1, "brute", 0)
		p.do(1, "end_turn")
		p.summon(0, "big_bad_wolf", 0)
	})
	mustApply(t, g, 0, "to_battle")
	evs := mustApply(t, g, 0, "attack:0:0")
	if _, ok := healAmount(evs); ok || g.View(0).Me.Field[0] != nil {
		t.Fatalf("heal fired (%v) or the wolf lives (%v) in %v", ok, g.View(0).Me.Field[0] != nil, eventTypes(evs))
	}
}

func TestHuntsmanWeakensTarget(t *testing.T) {
	pool, r := loadReal(t)
	d0 := append([]engine.Card{pool["huntsman"]}, cardsOf(ogre, 9)...)
	g := elfGame(t, r, d0, cardsOf(ogre, 10), 30, func(p *play) {
		needHand(p, "huntsman")
		p.summon(0, "huntsman", 0)
		p.do(0, "end_turn")
		p.summon(1, "ogre", 0)
		p.do(1, "end_turn")
	}, always)
	mustApply(t, g, 0, "to_battle")
	evs := mustApply(t, g, 0, "attack:0:0")
	// 4 ATK against 5-2 = 3: the Huntsman wins; without the effect (4 < 5) it would have lost.
	if got := effectMod(evs); got != "-2/-2" || g.View(0).Opponent.Field[0] != nil || g.View(0).Me.Field[0] == nil {
		t.Fatalf("mod %q, ogre left %v, huntsman left %v", got, g.View(0).Opponent.Field[0] != nil, g.View(0).Me.Field[0] != nil)
	}
}

func TestGrandmotherHeals3OnDestroy(t *testing.T) {
	pool, r := loadReal(t)
	d0 := append([]engine.Card{pool["grandmother"]}, cardsOf(ogre, 9)...)
	g := elfGame(t, r, d0, cardsOf(brute, 10), 30, func(p *play) {
		needHand(p, "grandmother")
		p.summon(0, "grandmother", 0)
		p.do(0, "end_turn")
		p.summon(1, "brute", 0)
		p.do(1, "to_battle")
	}, always)
	evs := mustApply(t, g, 1, "attack:0:0")
	if n, ok := healAmount(evs); !ok || n != 3 || g.View(0).Me.Field[0] != nil {
		t.Fatalf("heal %d (%v), grandmother left %v, want a heal of 3", n, ok, g.View(0).Me.Field[0] != nil)
	}
}

// ---- the Bị phá steps ----

var (
	forestSkip = engine.ChoiceOption{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}
	huntHand   = engine.ChoiceOption{ID: "hand", Label: "Từ tay", LabelEN: "From hand", Card: "huntsman"}
	huntDeck   = engine.ChoiceOption{ID: "deck", Label: "Từ deck", LabelEN: "From deck", Card: "huntsman"}
)

// forestDuel starts a game (seat 0 first, 20-card deck, 9 in hand) whose seat 0 holds the cards of
// hand in its opening hand, deck on top of them, then pads; seat 1 plays Bruisers (9/9). ok picks the
// seed (for instance "the Huntsman is not in hand").
func forestDuel(t *testing.T, hand, deck []string, startHP int, ok func(g *engine.Game) bool) *engine.Game {
	t.Helper()
	_, r := loadReal(t)
	const deckSize = 20
	rules := engine.DefaultRuleset()
	rules.StartHand = 9
	rules.MaxHand = 12
	rules.DeckMin, rules.DeckMax = deckSize, deckSize
	if startHP > 0 {
		rules.StartHP = startHP
	}
	d0 := shipped(t, append(slices.Clone(hand), deck...)...)
	d0 = append(d0, slices.Repeat([]engine.Card{pad}, deckSize-len(d0))...)
	d1 := slices.Repeat([]engine.Card{bruiser}, deckSize)
	for seed := int64(1); seed < 30000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{d0, d1}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		good := true
		for _, id := range hand {
			good = good && handOf(g, 0, id) >= 0
		}
		if good && (ok == nil || ok(g)) {
			return g
		}
	}
	t.Fatalf("no seed with hand %v deck %v", hand, deck)
	return nil
}

// bruiserKills: seat 0 summons id in slot 0 (attack), ends its turn; seat 1 summons its Bruiser and attacks it.
func bruiserKills(t *testing.T, g *engine.Game, id string) {
	t.Helper()
	playHand(t, g, 0, id, "summon:%d:0:attack")
	searchEndTurn(t, g, 0)
	mustApply(t, g, 1, "summon:0:0:attack")
	mustApply(t, g, 1, "to_battle")
	mustApply(t, g, 1, "attack:0:0")
}

func notInHand(id string) func(g *engine.Game) bool {
	return func(g *engine.Game) bool { return handOf(g, 0, id) < 0 }
}

func TestRedRidingHoodStepOffersWhatIsHeld(t *testing.T) {
	cases := map[string]struct {
		hand, deck []string
		ok         func(g *engine.Game) bool
		want       []engine.ChoiceOption
	}{
		"hand and deck": {[]string{"little_red_riding_hood", "huntsman"}, []string{"huntsman"}, func(g *engine.Game) bool { return countID(g.View(0).Me.Hand, "huntsman") == 1 }, []engine.ChoiceOption{huntHand, huntDeck, forestSkip}},
		"hand only":     {[]string{"little_red_riding_hood", "huntsman"}, nil, nil, []engine.ChoiceOption{huntHand, forestSkip}},
		"deck only":     {[]string{"little_red_riding_hood"}, []string{"huntsman"}, notInHand("huntsman"), []engine.ChoiceOption{huntDeck, forestSkip}},
		"no huntsman":   {[]string{"little_red_riding_hood"}, nil, nil, []engine.ChoiceOption{forestSkip}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			g := forestDuel(t, tc.hand, tc.deck, 0, tc.ok)
			bruiserKills(t, g, "little_red_riding_hood")
			d := g.View(0).Decision
			if d == nil || !d.Private || d.Decider != 0 || d.Card.ID != "little_red_riding_hood" || !reflect.DeepEqual(d.Options, tc.want) {
				t.Fatalf("decision %+v, want a private step with %v", d, tc.want)
			}
			if o := g.View(1).Decision; o == nil || !o.Private || o.Options == nil || len(o.Options) != 0 {
				t.Fatalf("the opponent's view: %+v, want a private decision with options []", o)
			}
		})
	}
}

func TestRedRidingHoodSummonsHuntsmanWhereAsked(t *testing.T) {
	for _, zone := range []string{"hand", "deck"} {
		t.Run(zone, func(t *testing.T) {
			hand, deck, ok := []string{"little_red_riding_hood", "huntsman"}, []string(nil), func(*engine.Game) bool { return true }
			if zone == "deck" {
				hand, deck, ok = []string{"little_red_riding_hood"}, []string{"huntsman"}, notInHand("huntsman")
			}
			g := forestDuel(t, hand, deck, 0, ok)
			bruiserKills(t, g, "little_red_riding_hood")
			held := len(g.View(0).Me.Hand)
			deckCount := g.View(0).Me.DeckCount
			mustApply(t, g, 0, "choose:"+zone)
			answerPlace(t, g, 0, 2, engine.StanceDefense)
			v := g.View(0)
			u := v.Me.Field[2]
			if v.Decision != nil || u == nil || u.Card.ID != "huntsman" || u.Stance != engine.StanceDefense {
				t.Fatalf("decision %+v slot 2 %+v, want the Huntsman in defense", v.Decision, u)
			}
			if zone == "hand" && len(v.Me.Hand) != held-1 || zone == "deck" && v.Me.DeckCount != deckCount-1 {
				t.Fatalf("hand %d (was %d) deck %d (was %d)", len(v.Me.Hand), held, v.Me.DeckCount, deckCount)
			}
		})
	}
}

func TestRedRidingHoodSkip(t *testing.T) {
	g := forestDuel(t, []string{"little_red_riding_hood", "huntsman"}, nil, 0, nil)
	bruiserKills(t, g, "little_red_riding_hood")
	mustApply(t, g, 0, "choose:skip")
	if v := g.View(0); v.Decision != nil || v.Me.Field[0] != nil || v.Me.Field[1] != nil || v.Me.Field[2] != nil {
		t.Fatalf("decision %+v field %+v, want nothing placed", v.Decision, v.Me.Field)
	}
}

// A lethal battle destroying Cô Bé opens no Bị phá step.
func TestRedRidingHoodLethalBattleOpensNothing(t *testing.T) {
	g := forestDuel(t, []string{"little_red_riding_hood", "huntsman"}, nil, 6, nil)
	bruiserKills(t, g, "little_red_riding_hood")
	if v := g.View(0); v.Decision != nil || g.View(1).Decision != nil || v.Me.HP > 0 {
		t.Fatalf("decision %+v hp %d, want game over and no step", v.Decision, v.Me.HP)
	}
}

func pigOption(card, name, nameEN string) engine.ChoiceOption {
	return engine.ChoiceOption{ID: "card:" + card, Label: "Lấy " + name, LabelEN: "Take " + nameEN, Card: card}
}

var (
	takeWood  = pigOption("wood_house_pig", "Heo Nhà Gỗ", "Wood House Pig")
	takeBrick = pigOption("brick_house_pig", "Heo Nhà Gạch", "Brick House Pig")
)

// The chain: Heo Rơm takes Heo Gỗ, Heo Gỗ takes Heo Gạch; each step is private and skippable.
func TestPigChainStrawToWoodToBrick(t *testing.T) {
	g := forestDuel(t, []string{"straw_house_pig"}, []string{"wood_house_pig", "brick_house_pig"}, 0, notInHand("wood_house_pig"))
	bruiserKills(t, g, "straw_house_pig")
	d := g.View(0).Decision
	if d == nil || !d.Private || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{takeWood, forestSkip}) {
		t.Fatalf("straw step %+v", d)
	}
	if o := g.View(1).Decision; o == nil || !o.Private || len(o.Options) != 0 {
		t.Fatalf("the opponent's view: %+v", o)
	}
	mustApply(t, g, 0, "choose:card:wood_house_pig")
	answerPlace(t, g, 0, 0, engine.StanceDefense)
	if u := g.View(0).Me.Field[0]; u == nil || u.Card.ID != "wood_house_pig" || u.Stance != engine.StanceDefense {
		t.Fatalf("slot 0 %+v, want a Wood House Pig in defense", u)
	}
	// Seat 1's Bruiser attacks again two turns on.
	searchEndTurn(t, g, 1)
	searchEndTurn(t, g, 0)
	mustApply(t, g, 1, "to_battle")
	mustApply(t, g, 1, "attack:0:0")
	d = g.View(0).Decision
	if d == nil || !d.Private || d.Card.ID != "wood_house_pig" || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{takeBrick, forestSkip}) {
		t.Fatalf("wood step %+v", d)
	}
	mustApply(t, g, 0, "choose:card:brick_house_pig")
	answerPlace(t, g, 0, 0, engine.StanceDefense)
	if u := g.View(0).Me.Field[0]; u == nil || u.Card.ID != "brick_house_pig" || !u.Card.Taunt {
		t.Fatalf("slot 0 %+v, want a Brick House Pig", u)
	}
}

func TestPigStepsSkipAndAbsent(t *testing.T) {
	for _, tc := range []struct{ pig, next string }{{"straw_house_pig", "wood_house_pig"}, {"wood_house_pig", "brick_house_pig"}} {
		t.Run(tc.pig+" skip", func(t *testing.T) {
			g := forestDuel(t, []string{tc.pig}, []string{tc.next}, 0, nil)
			bruiserKills(t, g, tc.pig)
			deck := g.View(0).Me.DeckCount
			mustApply(t, g, 0, "choose:skip")
			if v := g.View(0); v.Decision != nil || v.Me.Field[0] != nil || v.Me.DeckCount != deck {
				t.Fatalf("decision %+v slot 0 %+v deck %d (was %d), want nothing taken", v.Decision, v.Me.Field[0], v.Me.DeckCount, deck)
			}
		})
		t.Run(tc.pig+" absent", func(t *testing.T) {
			g := forestDuel(t, []string{tc.pig}, nil, 0, nil)
			bruiserKills(t, g, tc.pig)
			d := g.View(0).Decision
			if d == nil || !d.Private || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{forestSkip}) {
				t.Fatalf("decision %+v, want a private step holding only skip", d)
			}
			if o := g.View(1).Decision; o == nil || !o.Private || o.Options == nil || len(o.Options) != 0 {
				t.Fatalf("the opponent's view: %+v", o)
			}
		})
	}
}

func TestPigLethalBattleOpensNothing(t *testing.T) {
	g := forestDuel(t, []string{"straw_house_pig"}, []string{"wood_house_pig"}, 6, nil)
	bruiserKills(t, g, "straw_house_pig")
	if v := g.View(0); v.Decision != nil || g.View(1).Decision != nil || v.Me.HP > 0 {
		t.Fatalf("decision %+v hp %d, want game over and no step", v.Decision, v.Me.HP)
	}
}

// ---- Khu Rừng Tối ----

func forestEnvGame(t *testing.T, moves func(p *play)) *engine.Game {
	t.Helper()
	pool, r := loadReal(t)
	d0 := append([]engine.Card{pool["dark_forest"]}, cardsOf(ogre, 9)...)
	return elfGame(t, r, d0, cardsOf(ogre, 10), 30, func(p *play) {
		needHand(p, "dark_forest")
		moves(p)
	}, always)
}

func TestDarkForestPlacesWolfCubOncePerTurn(t *testing.T) {
	g := forestEnvGame(t, func(p *play) {
		p.summon(0, "ogre", 0)
		p.cast(0, "dark_forest")
	})
	v := g.View(0)
	// No aura: the environment gives no ATK or DEF to anyone.
	if u := v.Me.Field[0]; u == nil || u.ATKAura != 0 || u.DEFAura != 0 {
		t.Fatalf("slot 0 %+v, want no aura", u)
	}
	if v.Me.Env == nil || v.Me.Env.Environment != (engine.EnvStats{}) {
		t.Fatalf("environment %+v, want no aura data", v.Me.Env)
	}
	if !legalHas(g, "activate:env") {
		t.Fatal("activate:env is not listed with free slots")
	}
	mustApply(t, g, 0, "activate:env")
	if d := g.View(0).Decision; d == nil || d.Window != "place" || d.Card.ID != "wolf_cub_token" {
		t.Fatalf("decision %+v, want the Wolf Cub's placement", g.View(0).Decision)
	}
	answerPlace(t, g, 0, 2, engine.StanceDefense)
	u := g.View(0).Me.Field[2]
	if u == nil || u.Card.ID != "wolf_cub_token" || !u.Card.Token || u.Card.ATK != 2 || u.Card.DEF != 1 || u.Stance != engine.StanceDefense || u.ATKAura != 0 {
		t.Fatalf("slot 2 = %+v, want a Wolf Cub 2/1 in defense", u)
	}
	if legalHas(g, "activate:env") || !g.View(0).Me.EnvActivated {
		t.Fatal("the Dark Forest activates twice in a turn")
	}
	// A new turn re-opens it.
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn")
	if !legalHas(g, "activate:env") {
		t.Fatal("the Dark Forest is not activatable the next turn")
	}
}

func TestDarkForestNotListedWithFullField(t *testing.T) {
	g := forestEnvGame(t, func(p *play) {
		p.summon(0, "ogre", 0)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		p.summon(0, "ogre", 1)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		p.summon(0, "ogre", 2)
		p.cast(0, "dark_forest")
	})
	if legalHas(g, "activate:env") {
		t.Fatal("activation legal with a full field")
	}
}

func TestDeepForestCardData(t *testing.T) {
	_, meta, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	for no, c := range []struct{ id, name, vi, rarity string }{
		{"big_bad_wolf", "Big Bad Wolf", "Sói Già", "legendary"},
		{"little_red_riding_hood", "Little Red Riding Hood", "Cô Bé Quàng Khăn Đỏ", "rare"},
		{"huntsman", "The Huntsman", "Người Thợ Săn", "rare"},
		{"grandmother", "Grandmother", "Bà Ngoại", "common"},
		{"straw_house_pig", "Straw House Pig", "Heo Nhà Rơm", "common"},
		{"wood_house_pig", "Wood House Pig", "Heo Nhà Gỗ", "common"},
		{"dark_forest", "Dark Forest", "Khu Rừng Tối", "epic"},
	} {
		card, m := pool[c.id], meta[c.id]
		if card.Name != c.name || m.NameVI != c.vi || m.Rarity != c.rarity || m.No != 72+no || card.Faction != "fairy_tale" || !r.Handles(c.id) {
			t.Errorf("%s: card %+v meta %+v", c.id, card, m)
		}
	}
	wolf, forest := pool["big_bad_wolf"], pool["dark_forest"]
	if wolf.ATK != 7 || wolf.DEF != 4 || wolf.Cost != (engine.Cost{Sacrifice: 2}) {
		t.Errorf("wolf %d/%d cost %+v", wolf.ATK, wolf.DEF, wolf.Cost)
	}
	if forest.Spell != engine.SpellEnvironment || forest.Environment != (engine.EnvStats{}) {
		t.Errorf("dark forest %q %+v, want an environment with no aura", forest.Spell, forest.Environment)
	}
	cub := tokens["wolf_cub_token"]
	if cub.Name != "Wolf Cub" || cub.ATK != 2 || cub.DEF != 1 {
		t.Errorf("wolf cub %+v", cub)
	}
}
