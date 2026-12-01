package engine

import (
	"slices"
	"testing"
)

// EFX-058: filtered deck reads and searches of any non-token card.

var (
	srchMon  = Card{ID: "m_gob", Name: "Goblin Scout", Faction: "goblin", Tags: []string{"offering"}, ATK: 1, DEF: 1}
	srchMon2 = Card{ID: "m_drg", Name: "Dragon Pup", Faction: "dragon", ATK: 1, DEF: 1}
	srchSpl  = Card{ID: "s_off", Name: "Goblin Rite", Type: CardTypeSpell, Spell: SpellInstant, Faction: "goblin", Tags: []string{"offering"}}
	srchTrp  = Card{ID: "t_snr", Name: "Dragon Snare", Type: CardTypeTrap, Faction: "dragon"}
	srchTok  = Card{ID: "tok", Name: "Goblin Token", Token: true}
)

func srchGame(t *testing.T) *Game {
	t.Helper()
	g := setup(t)
	g.decks[0] = []Card{srchTrp, srchMon, srchSpl, srchMon2, srchTok, srchMon}
	return g
}

func gate(g *Game) effectAPI {
	return effectAPI{g: g, hook: hookCastGate, owner: 0, slot: -1, trigger: TriggerCast}
}

func TestDeckCardsKindsSpellTrapCard(t *testing.T) {
	g := srchGame(t)
	api := gate(g)
	for kind, want := range map[string][]string{
		"spell": {"s_off"},
		"trap":  {"t_snr"},
		"card":  {"m_drg", "t_snr", "s_off", "m_gob"}, // sorted by name; no token, no duplicates
	} {
		if got := ids(api.DeckCards(kind, DeckFilter{})); !slices.Equal(got, want) {
			t.Errorf("kind %s: got %v, want %v", kind, got, want)
		}
	}
}

func TestDeckCardsFilters(t *testing.T) {
	g := srchGame(t)
	api := gate(g)
	for _, c := range []struct {
		name string
		kind string
		f    DeckFilter
		want []string
	}{
		{"name monster", "monster", DeckFilter{Name: "Goblin Scout"}, []string{"m_gob"}},
		{"name spell", "card", DeckFilter{Name: "Goblin Rite"}, []string{"s_off"}},
		{"contains card", "card", DeckFilter{Contains: "Dragon"}, []string{"m_drg", "t_snr"}},
		{"contains trap", "trap", DeckFilter{Contains: "Snare"}, []string{"t_snr"}},
		{"faction card", "card", DeckFilter{Faction: "goblin"}, []string{"s_off", "m_gob"}},
		{"faction monster", "monster", DeckFilter{Faction: "dragon"}, []string{"m_drg"}},
		{"tag card", "card", DeckFilter{Tag: "offering"}, []string{"s_off", "m_gob"}},
		{"tag spell", "spell", DeckFilter{Tag: "offering"}, []string{"s_off"}},
		{"tag trap none", "trap", DeckFilter{Tag: "offering"}, []string{}},
	} {
		if got := ids(api.DeckCards(c.kind, c.f)); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
	if api.DeckCards("card", DeckFilter{Tag: "nope"}) != nil {
		t.Error("an unknown tag must answer nil")
	}
}

func TestDeckCardsCanActivateGate(t *testing.T) {
	g := srchGame(t)
	own := effectAPI{g: g, hook: hookGate, owner: 0, slot: -1, trigger: TriggerPerTurn}
	if got := ids(own.DeckCards("card", DeckFilter{Tag: "offering"})); !slices.Equal(got, []string{"s_off", "m_gob"}) {
		t.Errorf("can_activate: got %v", got)
	}
	for _, h := range []hookKind{hookDestroyed, hookCast, hookAttack, hookTrapGate, hookTurnEnd} {
		if (effectAPI{g: g, hook: h, owner: 0, slot: -1, trigger: TriggerCast}).DeckCards("card", DeckFilter{}) != nil {
			t.Errorf("hook %v must answer nil", h)
		}
	}
}

func TestSearchAnyCardFromChoiceOfEachTrigger(t *testing.T) {
	for _, trig := range []string{TriggerCast, "destroyed", "graveyard", TriggerSummoned, TriggerPerTurn} {
		for _, id := range []string{"m_gob", "s_off", "t_snr"} {
			g := srchGame(t)
			api := effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: trig, private: true}
			if err := api.Search(id); err != nil {
				t.Fatalf("%s/%s: %v", trig, id, err)
			}
			if countID(g.hands[0], id) != 1 {
				t.Errorf("%s/%s: not in hand", trig, id)
			}
		}
	}
}

func TestSearchRefusedElsewhereAndForTokens(t *testing.T) {
	g := srchGame(t)
	for _, c := range []effectAPI{
		{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerTurnEnd},
		{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerAttacked},
		{g: g, hook: hookCast, owner: 0, slot: -1, trigger: TriggerCast},
		{g: g, hook: hookDestroyed, owner: 0, slot: -1, trigger: "destroyed"},
		{g: g, hook: hookOptions, owner: 0, slot: -1, trigger: TriggerCast},
	} {
		if err := c.Search("m_gob"); err == nil {
			t.Errorf("hook %v trigger %s: search must be refused", c.hook, c.trigger)
		}
	}
	ok := effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerCast}
	if err := ok.Search("tok"); err == nil {
		t.Error("a token must not be searchable")
	}
	if len(g.decks[0]) != 6 {
		t.Error("a refused search moved a card")
	}
}

func TestMillStillCastMonsterOnly(t *testing.T) {
	g := srchGame(t)
	if err := (effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerPerTurn}).Mill("m_gob"); err == nil {
		t.Error("mill outside cast must be refused")
	}
	if err := (effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerCast}).Mill("s_off"); err == nil {
		t.Error("mill of a spell must be refused")
	}
}
