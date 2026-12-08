package effects

import (
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-092 (Lua API v72): ctx.grave_to_hand(id), grave_cards{kind}, grave_to_deck in a cast
// decision and ctx.event.destroyed.owner.

func v72ChoiceScript(trig, call string) string {
	head, _ := searchChoiceScript(trig)
	return head + "function choice_options(ctx) return {{id = \"x\", label = \"X\", label_en = \"X\"}} end\nfunction on_choice(ctx, id) " + call + " end\n"
}

func runChoice(t *testing.T, trig, call string) (*recAPI, string) {
	t.Helper()
	r, l := loadTriggers(t, v72ChoiceScript(trig, call), trig)
	api := &recAPI{}
	r.OnChoice(api, 0, probeAs(trig), trig, "x")
	return api, l.text()
}

func TestV72GraveToHandInChoice(t *testing.T) {
	for _, trig := range []string{cards.TriggerCast, cards.TriggerDestroyed, cards.TriggerGraveyard, cards.TriggerSummoned, cards.TriggerPerTurn} {
		api, log := runChoice(t, trig, `ctx.grave_to_hand("c")`)
		if !slices.Equal(api.toHand, []string{"c"}) || log != "" {
			t.Errorf("%s: moved %v log %q", trig, api.toHand, log)
		}
	}
}

// An instant's on_cast may take a card with no step (Turtle Claw takes the Divine Crossbow).
func TestV72GraveToHandInCast(t *testing.T) {
	r, l := loadTriggers(t, "function on_cast(ctx) ctx.grave_to_hand(\"c\") end\n", cards.TriggerCast)
	api := &recAPI{}
	r.OnCast(api, 0, probeAs(cards.TriggerCast))
	if !slices.Equal(api.toHand, []string{"c"}) || l.text() != "" {
		t.Fatalf("on_cast: moved %v log %q", api.toHand, l.text())
	}
}

func TestV72GraveToHandRefused(t *testing.T) {
	r, l := loadTriggers(t, "function on_destroyed(ctx) ctx.grave_to_hand(\"c\") end\n", cards.TriggerDestroyed)
	api := &recAPI{}
	r.OnDestroyed(api, 0, probeAs(cards.TriggerDestroyed))
	if len(api.toHand) != 0 || !strings.Contains(l.text(), "grave_to_hand is only allowed") || !strings.Contains(l.text(), "on_choice") ||
		!strings.Contains(l.text(), "on_cast") || !strings.Contains(l.text(), "on_ally_destroyed") {
		t.Fatalf("on_destroyed: moved %v log %q", api.toHand, l.text())
	}
	for _, call := range []string{`ctx.grave_to_hand()`, `ctx.grave_to_hand("")`, `ctx.grave_to_hand(3)`} {
		api, log := runChoice(t, cards.TriggerCast, call)
		if len(api.toHand) != 0 || !strings.Contains(log, "grave_to_hand") {
			t.Errorf("%s: moved %v log %q", call, api.toHand, log)
		}
	}
}

func TestV72GraveToDeckInCastChoice(t *testing.T) {
	api, log := runChoice(t, cards.TriggerCast, `ctx.grave_to_deck("c")`)
	if !slices.Equal(api.toDeck, []string{"c"}) || log != "" {
		t.Fatalf("moved %v log %q", api.toDeck, log)
	}
}

func TestV72GraveCardsKind(t *testing.T) {
	r, l := loadTriggers(t, `function on_activate(ctx) local n = #ctx.grave_cards{kind = "spell"}; ctx.grave_cards{}; ctx.grave_cards{kind = "trap", faction = "goblin"} end`, cards.TriggerPerTurn)
	api := &recAPI{}
	r.OnActivate(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn)
	if l.text() != "" || !slices.Equal(api.graveKind, []string{"spell", "", "trap"}) {
		t.Fatalf("kinds %v log %q", api.graveKind, l.text())
	}
	if api.graveMatch[2].Faction != "goblin" {
		t.Fatalf("match %+v", api.graveMatch[2])
	}
	for _, call := range []string{`{kind = "weird"}`, `{kind = 3}`, `{kind = "spell", name = "X", faction = "goblin"}`, `{kind = "spell", name = "X", contains = "Y"}`} {
		r, l := loadTriggers(t, "function on_activate(ctx) ctx.grave_cards"+call+" end", cards.TriggerPerTurn)
		api := &recAPI{}
		r.OnActivate(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn)
		if len(api.graveKind) != 0 || !strings.Contains(l.text(), "grave_cards") {
			t.Errorf("%s: calls %v log %q", call, api.graveKind, l.text())
		}
	}
}

func TestV72AllyDestroyedOwnerAndGraveToHand(t *testing.T) {
	r, l := loadTriggers(t, `
function on_ally_destroyed(ctx)
  assert(ctx.event.destroyed.owner == 1)
  ctx.grave_to_hand(ctx.event.destroyed.id)
end`, cards.TriggerAllyDestroyed)
	api := newZoneAPI(1)
	r.OnAllyDestroyed(api, 0, probe, 1, engine.AttackSide{Slot: 2, ID: "wk", Name: "W", Faction: "tay_du", Owner: 1})
	if l.text() != "" || !slices.Equal(api.toHand, []string{"wk"}) {
		t.Fatalf("moved %v log %q", api.toHand, l.text())
	}
}

// Each grave_cards entry folds the copies of one id into a count (Gleaning's gate counts copies).
func TestV72GraveCardsCount(t *testing.T) {
	r, l := loadTriggers(t, `
function on_activate(ctx)
  local list = ctx.grave_cards{}
  assert(#list == 2, "entries " .. #list)
  assert(list[1].id == "a" and list[1].count == 2, "a count " .. tostring(list[1].count))
  assert(list[2].id == "b" and list[2].count == 1, "b count " .. tostring(list[2].count))
  ctx.draw(ctx.owner, 1)
end`, cards.TriggerPerTurn)
	api := &recAPI{graveCards: []engine.Card{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}, {ID: "a", Name: "A"}}}
	r.OnActivate(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn)
	if l.text() != "" || len(api.calls) != 1 {
		t.Fatalf("calls %v log %q", api.calls, l.text())
	}
}
