package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
)

// Lua API v71 (EFX-093): ctx.sacrifice in on_choice of a cast, ctx.has_card in can_cast.

func TestSacrificeSlotInCastChoice(t *testing.T) {
	src := "function on_cast(ctx) end\nfunction choice_options(ctx) return {} end\nfunction on_choice(ctx, id) local def = ctx.sacrifice(2) if def ~= 4 then error('def') end end\n"
	r, l := loadTriggers(t, src, cards.TriggerCast)
	api := &recAPI{sacrificeDEF: 4}
	r.OnChoice(api, 0, probeAs(cards.TriggerCast), cards.TriggerCast, "x")
	if l.text() != "" || len(api.slotSacrificed) != 1 || api.slotSacrificed[0] != 2 {
		t.Fatalf("log %q sacrificed %v", l.text(), api.slotSacrificed)
	}
	// on_cast itself and can_cast still refuse it.
	for name, src := range map[string]string{
		"on_cast":  "function on_cast(ctx) ctx.sacrifice(1) end\n",
		"can_cast": "function on_cast(ctx) end\nfunction can_cast(ctx) ctx.sacrifice(1) return true end\n",
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, src, cards.TriggerCast)
			api := &recAPI{}
			if name == "on_cast" {
				r.OnCast(api, 0, probeAs(cards.TriggerCast))
			} else {
				r.CanCast(api, 0, probeAs(cards.TriggerCast))
			}
			if !strings.Contains(l.text(), "sacrifice is only allowed") || len(api.slotSacrificed) != 0 {
				t.Fatalf("log %q sacrificed %v", l.text(), api.slotSacrificed)
			}
		})
	}
}

func TestHasCardInCanCast(t *testing.T) {
	src := "function on_cast(ctx) end\nfunction can_cast(ctx) return ctx.has_card(\"hand\", \"a\") and ctx.has_card(\"deck\", \"b\") end\n"
	r, l := loadTriggers(t, src, cards.TriggerCast)
	api := &recAPI{has: map[string]bool{"hand:a": true, "deck:b": true}}
	if !r.CanCast(api, 0, probeAs(cards.TriggerCast)) || l.text() != "" {
		t.Fatalf("can_cast false, log %q", l.text())
	}
	api = &recAPI{has: map[string]bool{"hand:a": true}}
	if r.CanCast(api, 0, probeAs(cards.TriggerCast)) {
		t.Fatal("can_cast true without the deck card")
	}
	// on_cast (not private) still refuses it.
	r, l = loadTriggers(t, "function on_cast(ctx) ctx.has_card(\"hand\", \"a\") end\n", cards.TriggerCast)
	r.OnCast(&recAPI{}, 0, probeAs(cards.TriggerCast))
	if !strings.Contains(l.text(), "has_card is only allowed") {
		t.Fatalf("log %q", l.text())
	}
}
