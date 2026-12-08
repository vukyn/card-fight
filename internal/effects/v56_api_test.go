package effects

import (
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

func (a *zoneAPI) Retire() error {
	a.calls = append(a.calls, "retire")
	return nil
}

var wukongDestroyed = engine.AttackSide{Slot: 2, ID: "sun_wukong", Name: "Sun Wukong", Faction: "tay_du"}

// Lua API v56 (EFX-069): on_ally_destroyed runs on a continuous spell with ctx.event.destroyed, the
// zone calls, draw and ctx.retire().
func TestAllyDestroyedHook(t *testing.T) {
	r, l := loadTriggers(t, `
function on_ally_destroyed(ctx)
  local d = ctx.event.destroyed
  assert(ctx.trigger == "ally_destroyed" and ctx.zone == 1)
  assert(d.slot == 2 and d.id == "sun_wukong" and d.name == "Sun Wukong" and d.faction == "tay_du")
  ctx.add_counter("tribulation")
  ctx.draw(ctx.owner, 3)
  ctx.retire()
end`, cards.TriggerAllyDestroyed)
	api := newZoneAPI(1)
	r.OnAllyDestroyed(api, 0, probe, 1, wukongDestroyed)
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
	if !slices.Equal(api.calls, []string{"add:tribulation", "retire"}) || len(api.recAPI.calls) != 1 || api.recAPI.calls[0] != [2]int{0, 3} {
		t.Fatalf("zone calls %v, draws %v", api.calls, api.recAPI.calls)
	}
}

// ctx.retire works only in on_ally_destroyed and (v73, EFX-094) a zone's on_turn_start; offer is not
// allowed in on_ally_destroyed.
func TestRetireAndOfferRules(t *testing.T) {
	api := newZoneAPI(1)
	if log := runZoneHook(t, "on_turn_start", "ctx.retire()", api); log != "" || !slices.Contains(api.calls, "retire") {
		t.Fatalf("retire in on_turn_start: log %q calls %v", log, api.calls)
	}
	api = newZoneAPI(1)
	if log := runZoneHook(t, "on_turn_end", "ctx.retire()", api); !strings.Contains(log, "retire") || slices.Contains(api.calls, "retire") {
		t.Fatalf("retire in on_turn_end: log %q calls %v", log, api.calls)
	}
	r, l := loadTriggers(t, `function on_ally_destroyed(ctx) ctx.offer() end`, cards.TriggerAllyDestroyed)
	r.OnAllyDestroyed(newZoneAPI(0), 0, probe, 0, wukongDestroyed)
	if !strings.Contains(l.text(), "offer") {
		t.Fatalf("offer in on_ally_destroyed: log %q", l.text())
	}
	r, l = loadTriggers(t, `function on_ally_destroyed(ctx) ctx.retire(1) end`, cards.TriggerAllyDestroyed)
	r.OnAllyDestroyed(newZoneAPI(0), 0, probe, 0, wukongDestroyed)
	if !strings.Contains(l.text(), "retire") {
		t.Fatalf("retire with an argument: log %q", l.text())
	}
}

// A card listing ally_destroyed needs on_ally_destroyed, and the hook needs the trigger.
func TestAllyDestroyedLoadRules(t *testing.T) {
	meta := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: []string{cards.TriggerAllyDestroyed}}}}
	if _, err := Load(writeScript(t, "s.lua", "function on_turn_end(ctx) end"), meta, nil); err == nil {
		t.Error("ally_destroyed without on_ally_destroyed loaded")
	}
	meta["probe"] = cards.CardMeta{Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: []string{cards.TriggerTurnEnd}}}
	if _, err := Load(writeScript(t, "s.lua", "function on_turn_end(ctx) end\nfunction on_ally_destroyed(ctx) end"), meta, nil); err == nil {
		t.Error("on_ally_destroyed without its trigger loaded")
	}
}
