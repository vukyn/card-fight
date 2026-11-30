package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-055: ctx.destroy_all_monsters() only in on_cast; it returns the engine's count.
func TestDestroyAllMonstersOnlyInOnCast(t *testing.T) {
	r, l := loadTriggers(t, `function on_cast(ctx) n = ctx.destroy_all_monsters(); if n ~= 3 then error("got " .. tostring(n)) end end`, cards.TriggerCast)
	api := &recAPI{}
	r.OnCast(api, 0, spellCard())
	if api.destroyAll != 1 || l.text() != "" {
		t.Fatalf("on_cast: calls %d log %q", api.destroyAll, l.text())
	}

	src := "function on_cast(ctx) ctx.offer() end\nfunction choice_options(ctx) return {{id = \"x\", label = \"X\", label_en = \"X\"}} end\nfunction on_choice(ctx, id) ctx.destroy_all_monsters() end\n"
	rc, lc := loadTriggers(t, src, cards.TriggerCast)
	apic := &recAPI{}
	rc.OnChoice(apic, 0, spellCard(), cards.TriggerCast, "x")
	if apic.destroyAll != 0 || !strings.Contains(lc.text(), "destroy_all_monsters is only allowed") {
		t.Fatalf("cast choice: calls %d log %q", apic.destroyAll, lc.text())
	}

	ra, la := loadTriggers(t, "function on_activate(ctx) ctx.destroy_all_monsters() end\n", cards.TriggerPerTurn)
	apia := &recAPI{}
	ra.OnActivate(apia, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn)
	if apia.destroyAll != 0 || !strings.Contains(la.text(), "destroy_all_monsters is only allowed") {
		t.Fatalf("on_activate: calls %d log %q", apia.destroyAll, la.text())
	}

	rx, lx := loadTriggers(t, "function on_cast(ctx) ctx.destroy_all_monsters(1) end\n", cards.TriggerCast)
	rx.OnCast(&recAPI{}, 0, spellCard())
	if !strings.Contains(lx.text(), "destroy_all_monsters") {
		t.Fatalf("an argument must be a script error: %q", lx.text())
	}
}

// own_field / opp_field entries carry effect_immune (EFX-055), so Cataclysm's gate can skip warded units.
func TestFieldEntriesCarryEffectImmune(t *testing.T) {
	r, _ := loadTriggers(t, `function on_cast(ctx) end
function can_cast(ctx)
  local f = ctx.opp_field()
  return f[1].effect_immune == true and f[2].effect_immune == false
end`, cards.TriggerCast)
	api := &recAPI{oppField: []engine.FieldUnit{{Slot: 0, ID: "a", EffectImmune: true}, {Slot: 1, ID: "b"}}}
	if !r.CanCast(api, 0, spellCard()) {
		t.Fatal("opp_field entries lack effect_immune")
	}
}
