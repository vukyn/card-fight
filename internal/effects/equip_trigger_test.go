package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// equipProbe is a card with the equip_destroyed trigger, for the runner's hook.
func equipProbe() engine.Card {
	c := probeAs(cards.TriggerEquipDestroyed)
	c.Type, c.Spell = engine.CardTypeSpell, engine.SpellEquip
	return c
}

func TestOnEquipDestroyedAllowsLikeOnDestroyed(t *testing.T) {
	src := `function on_equip_destroyed(ctx)
  if ctx.trigger ~= "equip_destroyed" then error("trigger " .. tostring(ctx.trigger)) end
  ctx.heal(4)
  ctx.draw(ctx.owner, 1)
  ctx.damage(1)
  ctx.offer{}
end
function choice_options(ctx) return {} end
function on_choice(ctx, id) end
`
	r, l := loadTriggers(t, src, cards.TriggerEquipDestroyed)
	api := &recAPI{}
	r.OnEquipDestroyed(api, 0, equipProbe())
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
	if len(api.healed) != 1 || api.healed[0] != 4 || len(api.calls) != 1 || len(api.damaged) != 1 || len(api.offered) != 1 {
		t.Fatalf("api %+v", api)
	}
}

func TestOnEquipDestroyedRefusesOthers(t *testing.T) {
	for _, call := range []string{"ctx.add_atk(1)", "ctx.pay_hp(1)", "ctx.lock_attack(0)", "ctx.sacrifice_self()", "ctx.add_counter(\"good\")"} {
		r, l := loadTriggers(t, "function on_equip_destroyed(ctx) "+call+" end\n", cards.TriggerEquipDestroyed)
		r.OnEquipDestroyed(&recAPI{}, 0, equipProbe())
		if l.text() == "" {
			t.Errorf("%s: no error logged", call)
		}
	}
}

// TestOnEquipDestroyedErrorsNameTheHook (EFX-053): the hook runs with on_destroyed's permissions,
// but a refused call names on_equip_destroyed, the function the script defines.
func TestOnEquipDestroyedErrorsNameTheHook(t *testing.T) {
	r, l := loadTriggers(t, "function on_equip_destroyed(ctx) ctx.add_atk(1) end\n", cards.TriggerEquipDestroyed)
	r.OnEquipDestroyed(&recAPI{}, 0, equipProbe())
	if got := l.text(); !strings.Contains(got, "not in on_equip_destroyed") || strings.Contains(got, "not in on_destroyed") {
		t.Fatalf("log %q, want the refusal to name on_equip_destroyed", got)
	}
}

// TestOfferRefusalListsEquipTrigger (EFX-053): offer is allowed for an equip_destroyed effect, so
// its refusal text lists that trigger and hook too.
func TestOfferRefusalListsEquipTrigger(t *testing.T) {
	r, l := loadTriggers(t, "function on_kill(ctx) ctx.offer() end\n", cards.TriggerKill)
	r.OnKill(&recAPI{}, 0, equipProbe())
	if got := l.text(); !strings.Contains(got, "equip_destroyed effect") || !strings.Contains(got, "on_equip_destroyed") {
		t.Fatalf("log %q, want equip_destroyed and on_equip_destroyed in the allowed list", got)
	}
}

func TestOnEquipDestroyedLoadRules(t *testing.T) {
	for name, tc := range map[string]struct {
		src      string
		triggers []string
		want     string
	}{
		"trigger needs the hook": {"function on_destroyed(ctx) end\n", []string{cards.TriggerDestroyed, cards.TriggerEquipDestroyed}, `card trigger "equip_destroyed" needs hook on_equip_destroyed`},
		"hook without trigger":   {"function on_destroyed(ctx) end\nfunction on_equip_destroyed(ctx) end\n", []string{cards.TriggerDestroyed}, "script defines on_equip_destroyed but the card lists no trigger for it"},
	} {
		t.Run(name, func(t *testing.T) {
			meta := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: tc.triggers}}}
			_, err := Load(writeScript(t, "s.lua", tc.src), meta, nil)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err %v, want %q", err, tc.want)
			}
		})
	}
	r, _ := loadTriggers(t, "function on_equip_destroyed(ctx) end\n", cards.TriggerEquipDestroyed)
	if !r.Handles("probe") {
		t.Fatal("an equip with on_equip_destroyed is not handled")
	}
}
