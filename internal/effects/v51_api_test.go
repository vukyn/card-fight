package effects

import (
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-058 (Lua API v49): filtered ctx.deck_cards, ctx.search of any card from more choices.

func TestDeckCardsFilterKeys(t *testing.T) {
	for _, c := range []struct {
		call string
		kind string
		want engine.DeckFilter
	}{
		{`{ kind = "spell" }`, "spell", engine.DeckFilter{}},
		{`{ kind = "trap" }`, "trap", engine.DeckFilter{}},
		{`{ kind = "card" }`, "card", engine.DeckFilter{}},
		{`{ kind = "monster", name = "Goblin Scout" }`, "monster", engine.DeckFilter{Name: "Goblin Scout"}},
		{`{ kind = "spell", contains = "Rite" }`, "spell", engine.DeckFilter{Contains: "Rite"}},
		{`{ faction = "goblin" }`, "card", engine.DeckFilter{Faction: "goblin"}},
		{`{ tag = "offering" }`, "card", engine.DeckFilter{Tag: "offering"}},
		{`{ kind = "trap", tag = "offering" }`, "trap", engine.DeckFilter{Tag: "offering"}},
	} {
		r, l := loadTriggers(t, "function on_cast(ctx) end\nfunction can_cast(ctx) ctx.deck_cards"+c.call+" return true end\n", cards.TriggerCast)
		api := &recAPI{}
		if !r.CanCast(api, 0, spellCard()) || l.text() != "" {
			t.Errorf("%s: log %q", c.call, l.text())
			continue
		}
		if !slices.Equal(api.deckKinds, []string{c.kind}) || api.deckFilters[0] != c.want {
			t.Errorf("%s: got kinds %v filters %v", c.call, api.deckKinds, api.deckFilters)
		}
	}
}

func TestDeckCardsFilterErrors(t *testing.T) {
	long := strings.Repeat("x", 41)
	for _, call := range []string{
		`{}`,
		`{ kind = "monster", bogus = 1 }`,
		`{ kind = "monster", name = "a", contains = "b" }`,
		`{ name = "a", faction = "goblin" }`,
		`{ tag = "offering", faction = "goblin" }`,
		`{ tag = "nope" }`,
		`{ faction = "nope" }`,
		`{ contains = "" }`,
		`{ contains = "` + long + `" }`,
		`{ name = 3 }`,
		`{ kind = "boss" }`,
		`{ kind = 3 }`,
	} {
		r, l := loadTriggers(t, "function on_cast(ctx) end\nfunction can_cast(ctx) ctx.deck_cards"+call+" return true end\n", cards.TriggerCast)
		api := &recAPI{}
		if r.CanCast(api, 0, spellCard()) || len(api.deckKinds) != 0 || !strings.Contains(l.text(), "deck_cards") {
			t.Errorf("%s: kinds %v log %q", call, api.deckKinds, l.text())
		}
	}
}

func TestDeckCardsInCanActivate(t *testing.T) {
	src := "function on_activate(ctx) end\nfunction can_activate(ctx) return #ctx.deck_cards{ tag = \"offering\" } == 1 end\n"
	r, l := loadTriggers(t, src, cards.TriggerPerTurn)
	api := &recAPI{deck: []engine.Card{{ID: "a", Name: "A"}}}
	if !r.CanActivate(api, 0, probeAs(cards.TriggerPerTurn)) || l.text() != "" {
		t.Fatalf("can_activate: log %q", l.text())
	}
}

func TestDeckCardsRefusedInOtherHooks(t *testing.T) {
	// on_cast, a public on_choice and a plain choice-less hook cannot read the deck.
	r, l := loadTriggers(t, "function on_cast(ctx) ctx.deck_cards{ kind = \"card\" } end\n", cards.TriggerCast)
	api := &recAPI{}
	r.OnCast(api, 0, spellCard())
	if len(api.deckKinds) != 0 || !strings.Contains(l.text(), "deck_cards is only allowed") {
		t.Fatalf("on_cast: kinds %v log %q", api.deckKinds, l.text())
	}
	// A public on_choice (the recorder's decision is not private) is refused too.
	src := "function on_cast(ctx) ctx.offer{} end\nfunction choice_options(ctx) return {{id = \"x\", label = \"X\", label_en = \"X\"}} end\nfunction on_choice(ctx, id) ctx.deck_cards{ kind = \"card\" } end\n"
	r, l = loadTriggers(t, src, cards.TriggerCast)
	api = &recAPI{private: false}
	r.OnChoice(api, 0, probeAs(cards.TriggerCast), cards.TriggerCast, "x")
	if len(api.deckKinds) != 0 || !strings.Contains(l.text(), "deck_cards is only allowed") {
		t.Fatalf("public on_choice: kinds %v log %q", api.deckKinds, l.text())
	}
}

func TestDeckCardsFilterLengthCountsRunes(t *testing.T) {
	ok := strings.Repeat("ệ", 30) // 90 bytes, 30 characters
	over := strings.Repeat("ệ", 41)
	for _, key := range []string{"name", "contains"} {
		r, l := loadTriggers(t, "function on_cast(ctx) end\nfunction can_cast(ctx) ctx.deck_cards{ "+key+` = "`+ok+"\" } return true end\n", cards.TriggerCast)
		api := &recAPI{}
		if !r.CanCast(api, 0, spellCard()) || l.text() != "" {
			t.Errorf("%s 30 chars refused: log %q", key, l.text())
		}
		r, l = loadTriggers(t, "function on_cast(ctx) end\nfunction can_cast(ctx) ctx.deck_cards{ "+key+` = "`+over+"\" } return true end\n", cards.TriggerCast)
		api = &recAPI{}
		if r.CanCast(api, 0, spellCard()) || !strings.Contains(l.text(), "characters") {
			t.Errorf("%s 41 chars accepted: log %q", key, l.text())
		}
	}
}

func searchChoiceScript(trigger string) (string, string) {
	switch trigger {
	case cards.TriggerDestroyed:
		return "function on_destroyed(ctx) ctx.offer{ private = true } end\n", trigger
	case cards.TriggerGraveyard:
		return "function on_graveyard(ctx) ctx.offer{ private = true } end\n", trigger
	case cards.TriggerSummoned:
		return "function on_summoned(ctx) ctx.offer{ private = true } end\n", trigger
	case cards.TriggerPerTurn:
		return "function on_activate(ctx) ctx.offer{ private = true } end\n", trigger
	}
	return "function on_cast(ctx) ctx.offer{ private = true } end\n", trigger
}

func TestSearchAllowedInChoiceOfEachTrigger(t *testing.T) {
	tail := "function choice_options(ctx) return {{id = \"x\", label = \"X\", label_en = \"X\"}} end\nfunction on_choice(ctx, id) ctx.search(\"c\") end\n"
	for _, trig := range []string{cards.TriggerCast, cards.TriggerDestroyed, cards.TriggerGraveyard, cards.TriggerSummoned, cards.TriggerPerTurn} {
		head, _ := searchChoiceScript(trig)
		r, l := loadTriggers(t, head+tail, trig)
		api := &recAPI{}
		r.OnChoice(api, 0, probeAs(trig), trig, "x")
		if !slices.Equal(api.searched, []string{"c"}) || l.text() != "" {
			t.Errorf("%s: searched %v log %q", trig, api.searched, l.text())
		}
		// mill stays a cast-only monster move.
		src := strings.Replace(head+tail, `ctx.search("c")`, `ctx.mill("c")`, 1)
		r, l = loadTriggers(t, src, trig)
		api = &recAPI{}
		r.OnChoice(api, 0, probeAs(trig), trig, "x")
		if (trig == cards.TriggerCast) != (len(api.milled) == 1) {
			t.Errorf("%s: milled %v log %q", trig, api.milled, l.text())
		}
	}
}

func TestSearchRefusedInOtherHooks(t *testing.T) {
	// from_graveyard is a trigger that may offer, but is not in the search list.
	src := "function on_activate(ctx) ctx.offer{ private = true } end\nfunction choice_options(ctx) return {{id = \"x\", label = \"X\", label_en = \"X\"}} end\nfunction on_choice(ctx, id) ctx.search(\"c\") end\n"
	r, l := loadTriggers(t, src, cards.TriggerFromGraveyard)
	api := &recAPI{}
	r.OnChoice(api, 0, probeAs(cards.TriggerFromGraveyard), cards.TriggerFromGraveyard, "x")
	if len(api.searched) != 0 || !strings.Contains(l.text(), "search is only allowed") {
		t.Fatalf("from_graveyard: searched %v log %q", api.searched, l.text())
	}
	for _, trig := range []string{cards.TriggerDestroyed, cards.TriggerSummoned} {
		r, l := loadTriggers(t, "function on_"+trig+"(ctx) ctx.search(\"c\") end\n", trig)
		api := &recAPI{}
		if trig == cards.TriggerDestroyed {
			r.OnDestroyed(api, 0, probeAs(trig))
		} else {
			r.OnSummoned(api, 0, probeAs(trig))
		}
		if len(api.searched) != 0 || !strings.Contains(l.text(), "search is only allowed") {
			t.Errorf("%s hook: searched %v log %q", trig, api.searched, l.text())
		}
	}
}
