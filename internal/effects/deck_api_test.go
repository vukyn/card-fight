package effects

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-055 (Lua API v31): ctx.deck_cards, ctx.mill, ctx.search.

func TestDeckCardsLuaShape(t *testing.T) {
	r, l := loadTriggers(t, `function on_cast(ctx) end
function can_cast(ctx)
  local d = ctx.deck_cards{ kind = "monster" }
  return #d == 2 and d[1].id == "a" and d[1].name == "A" and d[2].id == "b"
end`, cards.TriggerCast)
	api := &recAPI{deck: []engine.Card{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}}}
	if !r.CanCast(api, 0, spellCard()) || !slices.Equal(api.deckKinds, []string{"monster"}) || l.text() != "" {
		t.Fatalf("kinds %v log %q", api.deckKinds, l.text())
	}
}

func TestDeckCardsArgsValidated(t *testing.T) {
	for _, call := range []string{`ctx.deck_cards()`, `ctx.deck_cards{}`, `ctx.deck_cards{ kind = "bogus" }`, `ctx.deck_cards{ kind = "monster", name = "x", tag = "offering" }`, `ctx.deck_cards("monster")`} {
		r, l := loadTriggers(t, "function on_cast(ctx) end\nfunction can_cast(ctx) "+call+" return true end\n", cards.TriggerCast)
		api := &recAPI{}
		if r.CanCast(api, 0, spellCard()) || len(api.deckKinds) != 0 || !strings.Contains(l.text(), "deck_cards") {
			t.Errorf("%s: kinds %v log %q", call, api.deckKinds, l.text())
		}
	}
}

const deckMoveScript = "function on_cast(ctx) ctx.offer{ private = true } end\nfunction choice_options(ctx) return {{id = \"x\", label = \"X\", label_en = \"X\"}} end\nfunction on_choice(ctx, id) ctx.mill(\"m\") ctx.search(\"e\") end\n"

func TestMillSearchOnlyInCastChoice(t *testing.T) {
	r, l := loadTriggers(t, deckMoveScript, cards.TriggerCast)
	api := &recAPI{}
	r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
	if !slices.Equal(api.milled, []string{"m"}) || !slices.Equal(api.searched, []string{"e"}) || l.text() != "" {
		t.Fatalf("milled %v searched %v log %q", api.milled, api.searched, l.text())
	}
	// An engine refusal is a script error.
	l.lines = nil
	api = &recAPI{deckErr: errors.New("gone")}
	r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
	if !strings.Contains(l.text(), "mill: gone") {
		t.Fatalf("log %q", l.text())
	}

	for _, src := range []string{
		"function on_cast(ctx) ctx.mill(\"m\") end\n",
		"function on_cast(ctx) ctx.search(\"e\") end\n",
	} {
		rc, lc := loadTriggers(t, src, cards.TriggerCast)
		apic := &recAPI{}
		rc.OnCast(apic, 0, spellCard())
		if len(apic.milled)+len(apic.searched) != 0 || !strings.Contains(lc.text(), "is only allowed") {
			t.Errorf("%q: milled %v searched %v log %q", src, apic.milled, apic.searched, lc.text())
		}
	}
	rp, lp := loadTriggers(t, strings.Replace(deckMoveScript, "on_cast(ctx) ctx.offer", "on_activate(ctx) ctx.offer", 1), cards.TriggerPerTurn)
	apip := &recAPI{}
	rp.OnChoice(apip, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn, "x")
	if len(apip.milled) != 0 || !strings.Contains(lp.text(), "mill is only allowed") {
		t.Fatalf("per_turn choice: milled %v log %q", apip.milled, lp.text())
	}
}

func TestMillSearchArgsValidated(t *testing.T) {
	for _, call := range []string{`ctx.mill()`, `ctx.mill(1)`, `ctx.mill("")`, `ctx.mill("a", "b")`, `ctx.search()`, `ctx.search(2)`} {
		src := strings.Replace(deckMoveScript, `ctx.mill("m") ctx.search("e")`, call, 1)
		r, l := loadTriggers(t, src, cards.TriggerCast)
		api := &recAPI{}
		r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
		if len(api.milled)+len(api.searched) != 0 || l.text() == "" {
			t.Errorf("%s: milled %v searched %v log %q", call, api.milled, api.searched, l.text())
		}
	}
}
