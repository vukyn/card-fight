package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// The Runner implements the engine's optional ControllerTurnStartEffects (EFX-077).
var _ engine.ControllerTurnStartEffects = (*Runner)(nil)

func TestControllerTurnStartHookLoseHP(t *testing.T) {
	r, l := loadTriggers(t, "function on_controller_turn_start(ctx) ctx.lose_hp(2) end\n", cards.TriggerControllerTurnStart)
	api := &recAPI{}
	r.OnControllerTurnStart(api, 0, probeAs(cards.TriggerControllerTurnStart))
	if len(api.lost) != 1 || api.lost[0] != 2 || l.text() != "" {
		t.Fatalf("lost %v, log %q", api.lost, l.text())
	}
}

func TestControllerTurnStartHookLoadErrors(t *testing.T) {
	meta := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: []string{cards.TriggerControllerTurnStart}}}}
	if _, err := Load(writeScript(t, "s.lua", "function on_turn_start(ctx) end\n"), meta, nil); err == nil || !strings.Contains(err.Error(), "on_controller_turn_start") {
		t.Fatalf("missing hook: err %v", err)
	}
}

// TestLoseHPOnlyInControllerTurnStart: ctx.lose_hp raises in every other hook, and takes 1-9.
func TestLoseHPOnlyInControllerTurnStart(t *testing.T) {
	r, l := loadTriggers(t, "function on_turn_start(ctx) ctx.lose_hp(2) end\n", cards.TriggerTurnStart)
	r.OnTurnStart(&recAPI{}, 0, probeAs(cards.TriggerTurnStart))
	if !strings.Contains(l.text(), "lose_hp") {
		t.Fatalf("lose_hp in on_turn_start: log %q", l.text())
	}
	r, l = loadTriggers(t, "function on_controller_turn_start(ctx) ctx.lose_hp(10) end\n", cards.TriggerControllerTurnStart)
	r.OnControllerTurnStart(&recAPI{}, 0, probeAs(cards.TriggerControllerTurnStart))
	if !strings.Contains(l.text(), "lose_hp") {
		t.Fatalf("lose_hp(10): log %q", l.text())
	}
}
