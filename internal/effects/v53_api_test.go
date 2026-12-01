package effects

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
)

// EFX-066 (Lua API v53): ctx.grave_to_deck(id), only in on_choice of a per_turn decision.

const graveToDeckTail = "function choice_options(ctx) return {{id = \"x\", label = \"X\", label_en = \"X\"}} end\nfunction on_choice(ctx, id) ctx.grave_to_deck(\"c\") end\n"

func TestGraveToDeckInPerTurnChoice(t *testing.T) {
	r, l := loadTriggers(t, "function on_activate(ctx) ctx.offer{} end\n"+graveToDeckTail, cards.TriggerPerTurn)
	api := &recAPI{}
	r.OnChoice(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn, "x")
	if !slices.Equal(api.toDeck, []string{"c"}) || l.text() != "" {
		t.Fatalf("moved %v log %q", api.toDeck, l.text())
	}
}

func TestGraveToDeckRefusedInOtherTriggers(t *testing.T) {
	for _, trig := range []string{cards.TriggerCast, cards.TriggerDestroyed, cards.TriggerGraveyard, cards.TriggerSummoned} {
		head, _ := searchChoiceScript(trig)
		r, l := loadTriggers(t, strings.Replace(head, "{ private = true }", "{}", 1)+graveToDeckTail, trig)
		api := &recAPI{}
		r.OnChoice(api, 0, probeAs(trig), trig, "x")
		if len(api.toDeck) != 0 || !strings.Contains(l.text(), "grave_to_deck is only allowed") {
			t.Errorf("%s: moved %v log %q", trig, api.toDeck, l.text())
		}
	}
	// on_activate itself is not a choice.
	r, l := loadTriggers(t, "function on_activate(ctx) ctx.grave_to_deck(\"c\") end\n", cards.TriggerPerTurn)
	api := &recAPI{}
	r.OnActivate(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn)
	if len(api.toDeck) != 0 || !strings.Contains(l.text(), "grave_to_deck is only allowed") {
		t.Fatalf("on_activate: moved %v log %q", api.toDeck, l.text())
	}
}

func TestGraveToDeckArgsValidated(t *testing.T) {
	for _, call := range []string{`ctx.grave_to_deck()`, `ctx.grave_to_deck("")`, `ctx.grave_to_deck(3)`, `ctx.grave_to_deck("c", "d")`} {
		src := "function on_activate(ctx) ctx.offer{} end\n" + strings.Replace(graveToDeckTail, `ctx.grave_to_deck("c")`, call, 1)
		r, l := loadTriggers(t, src, cards.TriggerPerTurn)
		api := &recAPI{}
		r.OnChoice(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn, "x")
		if len(api.toDeck) != 0 || !strings.Contains(l.text(), "grave_to_deck") {
			t.Errorf("%s: moved %v log %q", call, api.toDeck, l.text())
		}
	}
	// An engine refusal is a script error too.
	r, l := loadTriggers(t, "function on_activate(ctx) ctx.offer{} end\n"+graveToDeckTail, cards.TriggerPerTurn)
	api := &recAPI{deckErr: errors.New("no monster")}
	r.OnChoice(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn, "x")
	if !strings.Contains(l.text(), "grave_to_deck: no monster") {
		t.Fatalf("log %q", l.text())
	}
}
