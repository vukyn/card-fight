package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// Lua API v35 (WEB-023): the short forms queue an engine placement instead of naming a slot.
func TestShortFormsQueuePlacements(t *testing.T) {
	src := `function on_cast(ctx)
  ctx.summon_card("deck", "x")
  ctx.summon_card("hand", "y", { stance = "defense" })
  ctx.summon_token(ctx.owner, { id = "probe_token" })
  ctx.summon_token(ctx.owner, { id = "probe_token" }, { stance = "attack" })
end
`
	r, l := loadTriggers(t, src, cards.TriggerCast)
	r.tokens = map[string]cards.Token{"probe_token": {ID: "probe_token", Name: "Tok", ATK: 1, DEF: 1}}
	api := &recAPI{}
	r.OnCast(api, 0, spellCard())
	want := []string{"card:deck:x:", "card:hand:y:defense", "token:probe_token:", "token:probe_token:attack"}
	if l.text() != "" || strings.Join(api.placed, "|") != strings.Join(want, "|") {
		t.Fatalf("placed %v (want %v) log %q", api.placed, want, l.text())
	}
}

func TestShortFormSummonSelf(t *testing.T) {
	src := "function on_activate(ctx) ctx.summon_self({ stance = \"defense\" }) end\n"
	r, l := loadTriggers(t, src, cards.TriggerFromGraveyard)
	api := &recAPI{}
	r.OnActivate(api, 0, probeAs(cards.TriggerFromGraveyard), cards.TriggerFromGraveyard)
	if l.text() != "" || len(api.placed) != 1 || api.placed[0] != "self:defense" {
		t.Fatalf("placed %v log %q", api.placed, l.text())
	}
}

func TestShortFormOptionsValidated(t *testing.T) {
	for name, call := range map[string]string{
		"bad stance":   `ctx.summon_card("deck", "x", { stance = "sideways" })`,
		"unknown key":  `ctx.summon_card("deck", "x", { slot = 1 })`,
		"not a table":  `ctx.summon_card("deck", "x", "defense")`,
		"token bad id": `ctx.summon_token(ctx.owner, { id = "nope_token" })`,
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, "function on_cast(ctx) "+call+" end\n", cards.TriggerCast)
			api := &recAPI{}
			r.OnCast(api, 0, spellCard())
			if len(api.placed) != 0 || !strings.Contains(l.text(), "summon_") {
				t.Fatalf("placed %v log %q", api.placed, l.text())
			}
		})
	}
}

// An engine refusal is a script error naming the call.
func TestShortFormEngineRefusal(t *testing.T) {
	r, l := loadTriggers(t, "function on_cast(ctx) ctx.summon_card(\"deck\", \"x\") end\n", cards.TriggerCast)
	api := &recAPI{placeErr: engine.ErrBadSummon}
	r.OnCast(api, 0, spellCard())
	if !strings.Contains(l.text(), "summon_card") {
		t.Fatalf("log %q", l.text())
	}
}
