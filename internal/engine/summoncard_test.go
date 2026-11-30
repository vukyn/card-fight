package engine

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

var whelp = Card{ID: "whelp", Name: "Whelp", ATK: 7, DEF: 5}

// eggFake mirrors dragon_egg.lua with id "egg": a destroyed egg offers its owner a whelp
// from each zone that holds one, in attack stance in any free slot, or a skip.
type eggFake struct {
	summonID  string // the id on_choice summons; empty means whelp
	summonErr error
}

func (f *eggFake) Handles(cardID string) bool { return cardID == "egg" }

func (f *eggFake) OnDestroyed(api EffectAPI, _ PlayerID, _ Card) { api.Offer("", true) }

func (f *eggFake) OnGraveyard(EffectAPI, PlayerID, Card)        {}
func (f *eggFake) OnKill(EffectAPI, PlayerID, Card)             {}
func (f *eggFake) OnAttack(EffectAPI, PlayerID, Card) AttackMod { return AttackMod{} }
func (f *eggFake) OnCast(EffectAPI, PlayerID, Card)             {}
func (f *eggFake) OnTurnEnd(EffectAPI, PlayerID, Card)          {}
func (f *eggFake) OnActivate(EffectAPI, PlayerID, Card, string) {}

func (f *eggFake) ChoiceOptions(api EffectAPI, owner PlayerID, _ Card, _ string) []ChoiceOption {
	var opts []ChoiceOption
	for _, z := range []Zone{ZoneHand, ZoneDeck} {
		if !api.HasCard(z, whelp.ID) {
			continue
		}
		for _, s := range api.FreeSlots(owner) {
			id := fmt.Sprintf("%s:attack:%d", z, s)
			opts = append(opts, ChoiceOption{ID: id, Label: id, LabelEN: id})
		}
	}
	if len(opts) > 0 {
		opts = append(opts, ChoiceOption{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"})
	}
	return opts
}

func (f *eggFake) OnChoice(api EffectAPI, _ PlayerID, _ Card, _ string, id string) {
	parts := strings.Split(id, ":")
	if len(parts) != 3 {
		return
	}
	var slot int
	fmt.Sscan(parts[2], &slot)
	id = whelp.ID
	if f.summonID != "" {
		id = f.summonID
	}
	f.summonErr = api.SummonCard(Zone(parts[0]), id, slot, Stance(parts[1]))
}

func newEgg() *Unit {
	return &Unit{Card: Card{ID: "egg", Name: "Egg", ATK: 0, DEF: 6, Effects: []Effect{{Trigger: "destroyed"}}}, Stance: StanceAttack, SummonedTurn: 1}
}

// TestSummonedCardAttacksInItsOwnersBattle: the agent's egg dies attacking in the agent's own
// Battle; the whelp it hatches may attack in that same Battle but gets no stance change in Main 2.
func TestSummonedCardAttacksInItsOwnersBattle(t *testing.T) {
	f := &eggFake{}
	g := slimeDuel(t, f, []*Unit{newEgg()}, []*Unit{unit(6, 0, StanceAttack, 1)})
	g.hands[agent] = []Card{whelp}
	mustApply(t, g, agent, "attack:0:0")
	mustApply(t, g, agent, "choose:hand:attack:0")
	if f.summonErr != nil || g.fields[agent][0] == nil || g.fields[agent][0].Card.ID != "whelp" {
		t.Fatalf("err %v, slot 0 %+v", f.summonErr, g.fields[agent][0])
	}
	if !hasPrefixID(g, agent, "attack:0:") {
		t.Fatalf("whelp cannot attack in its owner's Battle: %v", legalIDs(g, agent))
	}
	mustApply(t, g, agent, "attack:0:0")
	mustApply(t, g, agent, "end_battle")
	if hasPrefixID(g, agent, "stance:0") {
		t.Fatalf("whelp can change stance the turn it appears: %v", legalIDs(g, agent))
	}
}

// TestEggOptionsOnlyItsOwnSlot: with the rest of the field full, the only free slot is the one
// the destroyed egg left, and the options name only that slot.
func TestEggOptionsOnlyItsOwnSlot(t *testing.T) {
	f := &eggFake{}
	g := slimeDuel(t, f, []*Unit{unit(7, 0, StanceAttack, 1)}, []*Unit{newEgg(), unit(1, 1, StanceDefense, 1), unit(1, 1, StanceDefense, 1)})
	g.hands[human] = []Card{whelp}
	mustApply(t, g, agent, "attack:0:0")
	if got := legalIDs(g, human); !reflect.DeepEqual(got, []string{"choose:hand:attack:0", "choose:skip"}) {
		t.Fatalf("human legal %v", got)
	}
}

// TestFailedSummonCardClosesDecision: when on_choice's summon is refused, nothing moves, the
// decision closes and play resumes.
func TestFailedSummonCardClosesDecision(t *testing.T) {
	f := &eggFake{summonID: "slime_token"}
	g := eggKilled(t, f, []Card{whelp}, []Card{whelp})
	mustApply(t, g, human, "choose:hand:attack:0")
	if !errors.Is(f.summonErr, ErrBadSummon) {
		t.Fatalf("err %v, want ErrBadSummon", f.summonErr)
	}
	if g.decision != nil || len(g.offers) != 0 {
		t.Fatalf("decision %+v offers %v after a refused summon", g.decision, g.offers)
	}
	if ids(g.hands[human])[0] != "whelp" || len(g.decks[human]) != 1 || occupied(g, human) != 0 {
		t.Fatalf("a refused summon moved a card: hand %v deck %d field %d", ids(g.hands[human]), len(g.decks[human]), occupied(g, human))
	}
	if len(g.LegalActions(agent)) == 0 {
		t.Fatal("play did not resume after a refused summon")
	}
}

// eggKilled: the agent's 7/0 attacker destroys the human's attacking 0/6 egg in slot 0 on
// turn 3. The human holds hand and deck before the attack.
func eggKilled(t *testing.T, f *eggFake, hand, deck []Card) *Game {
	t.Helper()
	egg := &Unit{Card: Card{ID: "egg", Name: "Egg", ATK: 0, DEF: 6, Effects: []Effect{{Trigger: "destroyed"}}}, Stance: StanceAttack, SummonedTurn: 1}
	g := slimeDuel(t, f, []*Unit{unit(7, 0, StanceAttack, 1)}, []*Unit{egg})
	g.hands[human] = slices.Clone(hand)
	g.decks[human] = slices.Clone(deck)
	mustApply(t, g, agent, "attack:0:0")
	return g
}

func ids(cs []Card) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.ID
	}
	return out
}

func TestSummonCardFromHand(t *testing.T) {
	f := &eggFake{}
	x := Card{ID: "x", Name: "X", ATK: 1, DEF: 1}
	g := eggKilled(t, f, []Card{x, whelp, whelp}, []Card{x})
	if got := legalIDs(g, human); !reflect.DeepEqual(got, []string{"choose:hand:attack:0", "choose:hand:attack:1", "choose:hand:attack:2", "choose:skip"}) {
		t.Fatalf("human legal %v", got)
	}
	summoned := g.summoned
	evts := mustApply(t, g, human, "choose:hand:attack:0")
	if f.summonErr != nil {
		t.Fatal(f.summonErr)
	}
	u := g.fields[human][0]
	if u == nil || u.Card.ID != "whelp" || u.Stance != StanceAttack || u.Attacked || !u.StanceChanged || u.SummonedTurn != g.turn {
		t.Fatalf("slot 0 = %+v", u)
	}
	if got := ids(g.hands[human]); !reflect.DeepEqual(got, []string{"x", "whelp"}) {
		t.Fatalf("hand %v, want [x whelp]", got)
	}
	if g.summoned != summoned {
		t.Fatal("the effect summon used the turn's summon")
	}
	var sum *Event
	for i := range evts {
		if evts[i].Type == EvSummon {
			sum = &evts[i]
		}
	}
	if sum == nil || sum.Player != human || sum.Slot == nil || *sum.Slot != 0 || sum.Detail != "attack" || sum.Card.ID != "whelp" {
		t.Fatalf("summon event %+v", sum)
	}
}

// choiceAPI is the API on_choice gets for owner.
func choiceAPI(g *Game, owner PlayerID) effectAPI {
	return effectAPI{g: g, hook: hookChoice, owner: owner, slot: -1}
}

func TestSummonCardTakesFirstMatch(t *testing.T) {
	g := setup(t)
	a, b := Card{ID: "a", Name: "A"}, Card{ID: "b", Name: "B"}
	g.decks[human] = []Card{a, whelp, b, whelp}
	if err := choiceAPI(g, human).SummonCard(ZoneDeck, "whelp", 1, StanceDefense); err != nil {
		t.Fatal(err)
	}
	got := ids(g.decks[human])
	slices.Sort(got)
	if !reflect.DeepEqual(got, []string{"a", "b", "whelp"}) {
		t.Fatalf("deck %v, want a, b and one whelp", got)
	}
	g.hands[human] = []Card{a, whelp, b, whelp}
	if err := choiceAPI(g, human).SummonCard(ZoneHand, "whelp", 2, StanceAttack); err != nil {
		t.Fatal(err)
	}
	if got := ids(g.hands[human]); !reflect.DeepEqual(got, []string{"a", "b", "whelp"}) {
		t.Fatalf("hand %v, want the lowest-index whelp taken", got)
	}
}

func TestSummonCardFromDeckShuffles(t *testing.T) {
	deck := func() []Card {
		d := []Card{whelp}
		for i := range 19 {
			d = append(d, Card{ID: fmt.Sprintf("c%02d", i), Name: "C"})
		}
		return d
	}
	take := func(seed int64) []string {
		g := newDefault(t, seed)
		g.forceState(human, 3)
		g.decks[human] = deck()
		if err := choiceAPI(g, human).SummonCard(ZoneDeck, "whelp", 0, StanceAttack); err != nil {
			t.Fatal(err)
		}
		return ids(g.decks[human])
	}
	if a, b := take(7), take(7); !reflect.DeepEqual(a, b) {
		t.Fatalf("same seed, different decks:\n%v\n%v", a, b)
	}
	unshuffled := ids(deck()[1:])
	for seed := int64(1); seed <= 5; seed++ {
		if !reflect.DeepEqual(take(seed), unshuffled) {
			return
		}
	}
	t.Fatal("the deck kept its order after a deck take for every seed")
}

// lastTypes returns the types of the last n events of g's log.
func lastTypes(g *Game, n int) []EventType {
	log := g.Log()
	var out []EventType
	for _, e := range log[max(0, len(log)-n):] {
		out = append(out, e.Type)
	}
	return out
}

func TestSummonCardFromDeckEmitsShuffle(t *testing.T) {
	g := setup(t)
	g.decks[human] = []Card{{ID: "a", Name: "A"}, whelp}
	if err := choiceAPI(g, human).SummonCard(ZoneDeck, "whelp", 0, StanceAttack); err != nil {
		t.Fatal(err)
	}
	if got := lastTypes(g, 2); !slices.Equal(got, []EventType{EvSummon, EvShuffle}) {
		t.Fatalf("last events %v, want summon then shuffle", got)
	}
	last := g.Log()[len(g.Log())-1]
	if last.Player != human || last.Card != nil {
		t.Fatalf("shuffle event %+v", last)
	}
}

func TestSummonCardFromHandNoShuffle(t *testing.T) {
	g := setup(t)
	g.hands[human] = []Card{whelp}
	if err := choiceAPI(g, human).SummonCard(ZoneHand, "whelp", 0, StanceAttack); err != nil {
		t.Fatal(err)
	}
	if got := lastTypes(g, 1); !slices.Equal(got, []EventType{EvSummon}) {
		t.Fatalf("last event %v, want summon", got)
	}
}

func TestSummonCardIgnoresCost(t *testing.T) {
	g := setup(t)
	costly := whelp
	costly.Cost = Cost{Sacrifice: 2, HP: 5, Presence: &Presence{Name: "Nobody"}}
	g.hands[human] = []Card{costly}
	before := len(g.log)
	if err := choiceAPI(g, human).SummonCard(ZoneHand, "whelp", 0, StanceAttack); err != nil {
		t.Fatal(err)
	}
	if g.hp[human] != g.rules.StartHP || g.fields[human][0] == nil {
		t.Fatalf("hp %d, slot 0 %+v", g.hp[human], g.fields[human][0])
	}
	if got := typesOf(g.log[before:], EvCost, EvSacrifice); len(got) != 0 {
		t.Fatalf("cost events %v", got)
	}
}

func TestSummonCardErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		hook   hookKind
		zone   Zone
		id     string
		slot   int
		stance Stance
		prep   func(g *Game)
	}{
		{"card not in zone", hookChoice, ZoneDeck, "whelp", 0, StanceAttack, nil},
		{"unknown zone", hookChoice, Zone("grave"), "whelp", 0, StanceAttack, nil},
		{"slot occupied", hookChoice, ZoneHand, "whelp", 0, StanceAttack, func(g *Game) { g.setField(human, unit(1, 1, StanceAttack, 1)) }},
		{"slot out of range", hookChoice, ZoneHand, "whelp", 3, StanceAttack, nil},
		{"bad stance", hookChoice, ZoneHand, "whelp", 0, Stance("sideways"), nil},
		{"token id", hookChoice, ZoneHand, "slime_token", 0, StanceAttack, nil},
		{"game over", hookChoice, ZoneHand, "whelp", 0, StanceAttack, func(g *Game) { g.over = true }},
		{"while listing options", hookOptions, ZoneHand, "whelp", 0, StanceAttack, nil},
		{"in a trigger hook", hookDestroyed, ZoneHand, "whelp", 0, StanceAttack, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := setup(t)
			g.hands[human] = []Card{whelp, {ID: "slime_token", Name: "Baby Slime", Token: true}}
			g.decks[human] = []Card{{ID: "a", Name: "A"}}
			if tc.prep != nil {
				tc.prep(g)
			}
			hand, deck, field := slices.Clone(g.hands[human]), slices.Clone(g.decks[human]), slices.Clone(g.fields[human])
			api := effectAPI{g: g, hook: tc.hook, owner: human, slot: -1}
			err := api.SummonCard(tc.zone, tc.id, tc.slot, tc.stance)
			if !errors.Is(err, ErrBadSummon) {
				t.Fatalf("err = %v, want ErrBadSummon", err)
			}
			if !reflect.DeepEqual(g.hands[human], hand) || !reflect.DeepEqual(g.decks[human], deck) || !reflect.DeepEqual(g.fields[human], field) {
				t.Fatal("a refused summon moved a card")
			}
		})
	}
}

func TestHasCardOwnerOnly(t *testing.T) {
	g := setup(t)
	g.hands[agent] = []Card{whelp}
	g.decks[agent] = []Card{whelp}
	g.decks[human] = []Card{{ID: "a", Name: "A"}}
	api := effectAPI{g: g, hook: hookOptions, owner: human, slot: -1, private: true}
	if api.HasCard(ZoneHand, "whelp") || api.HasCard(ZoneDeck, "whelp") {
		t.Fatal("HasCard saw the opponent's cards")
	}
	if api.HasCard(Zone("grave"), "a") || !api.HasCard(ZoneDeck, "a") {
		t.Fatal("HasCard zone handling")
	}
	f := &eggFake{}
	g = eggKilled(t, f, nil, []Card{{ID: "a", Name: "A"}})
	if g.decision != nil {
		t.Fatalf("decision %+v with no whelp of the owner's", g.decision)
	}
}

// TestSummonCardEventNamesDeck: a deck take marks its summon event from "deck" so the UI flies
// the card from the deck pile; a hand take and a token leave it empty. A deck take's summon is
// followed by the deck's shuffle event.
func TestSummonCardEventNamesDeck(t *testing.T) {
	for _, tc := range []struct {
		zone   Zone
		want   string
		events int
	}{{ZoneDeck, "deck", 2}, {ZoneHand, "", 1}} {
		g := setup(t)
		g.hands[human] = []Card{whelp}
		g.decks[human] = []Card{whelp}
		before := len(g.log)
		if err := choiceAPI(g, human).SummonCard(tc.zone, "whelp", 0, StanceAttack); err != nil {
			t.Fatal(err)
		}
		if e := g.log[before]; len(g.log) != before+tc.events || e.Type != EvSummon || e.From != tc.want {
			t.Fatalf("%s: event %+v (%d new), want summon from %q", tc.zone, e, len(g.log)-before, tc.want)
		}
	}
	g := setup(t)
	if err := choiceAPI(g, human).SummonToken(human, 0, StanceAttack, Card{ID: "slime_token", Name: "Baby Slime", ATK: 1, DEF: 1}); err != nil {
		t.Fatal(err)
	}
	if e := g.log[len(g.log)-1]; e.From != "" {
		t.Fatalf("token summon from %q", e.From)
	}
}
