package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-061, Lua API v54: the equip trigger equip_attached (on_attached) and ctx.equipped().

func TestOnAttachedPermissionsAndEquipped(t *testing.T) {
	src := `function on_attached(ctx)
  if ctx.trigger ~= "equip_attached" then error("trigger " .. tostring(ctx.trigger)) end
  local u = ctx.equipped()
  if u == nil or u.id ~= "son_tinh" or u.name ~= "Son Tinh" or u.faction ~= "lac_hong" or u.slot ~= 2 then
    error("equipped " .. tostring(u))
  end
  ctx.heal(4)
  ctx.draw(ctx.owner, 1)
  ctx.damage(1)
  ctx.offer{ private = true }
end
function choice_options(ctx) return {} end
function on_choice(ctx, id) end
`
	r, l := loadTriggers(t, src, cards.TriggerEquipAttached)
	api := &recAPI{equipped: &engine.FieldUnit{Slot: 2, ID: "son_tinh", Name: "Son Tinh", Faction: "lac_hong"}}
	r.OnEquipAttached(api, 0, equipProbe())
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
	if len(api.healed) != 1 || len(api.offered) != 1 || len(api.damaged) != 1 {
		t.Fatalf("api %+v", api)
	}
}

func TestEquippedNilWhenTheUnitLeft(t *testing.T) {
	src := `function on_attached(ctx)
  if ctx.equipped() ~= nil then error("not nil") end
end
`
	r, l := loadTriggers(t, src, cards.TriggerEquipAttached)
	r.OnEquipAttached(&recAPI{}, 0, equipProbe())
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

func TestEquippedInTheChoiceHooksAndOtherHooks(t *testing.T) {
	src := `function on_attached(ctx) ctx.offer() end
function choice_options(ctx)
  local u = ctx.equipped()
  if u == nil then return {} end
  return { { id = "pick:" .. u.id, label = "x", label_en = "x" } }
end
function on_choice(ctx, id)
  local u = ctx.equipped()
  if u == nil or u.slot ~= 1 then error("on_choice equipped") end
  ctx.summon_card("hand", "mi_nuong")
end
`
	r, l := loadTriggers(t, src, cards.TriggerEquipAttached)
	api := &recAPI{equipped: &engine.FieldUnit{Slot: 1, ID: "thuy_tinh", Name: "Thuy Tinh"}}
	opts := r.ChoiceOptions(api, 0, equipProbe(), cards.TriggerEquipAttached)
	if len(opts) != 1 || opts[0].ID != "pick:thuy_tinh" {
		t.Fatalf("options %+v", opts)
	}
	r.OnChoice(api, 0, equipProbe(), cards.TriggerEquipAttached, "pick:thuy_tinh")
	if l.text() != "" || len(api.placed) != 1 || api.placed[0] != "card:hand:mi_nuong:" {
		t.Fatalf("log %q placed %v", l.text(), api.placed)
	}
	// Every other hook asks the engine too, and the engine answers nil there: the call itself is
	// not an error.
	r2, l2 := loadTriggers(t, "function on_kill(ctx) if ctx.equipped() ~= nil then error('x') end end\n", cards.TriggerKill)
	r2.OnKill(&recAPI{}, 0, probeAs(cards.TriggerKill))
	if l2.text() != "" {
		t.Fatalf("on_kill: %q", l2.text())
	}
}

func TestEquippedArgsAndOnAttachedRefusals(t *testing.T) {
	r, l := loadTriggers(t, "function on_attached(ctx) ctx.equipped(1) end\n", cards.TriggerEquipAttached)
	r.OnEquipAttached(&recAPI{}, 0, equipProbe())
	if !strings.Contains(l.text(), "equipped()") {
		t.Fatalf("log %q", l.text())
	}
	for _, call := range []string{"ctx.add_atk(1)", "ctx.pay_hp(1)", "ctx.lock_attack(0)", "ctx.sacrifice_self()"} {
		r, l := loadTriggers(t, "function on_attached(ctx) "+call+" end\n", cards.TriggerEquipAttached)
		r.OnEquipAttached(&recAPI{}, 0, equipProbe())
		if got := l.text(); got == "" || !strings.Contains(got, "not in on_attached") {
			t.Errorf("%s: log %q, want a refusal naming on_attached", call, got)
		}
	}
}

func TestOnAttachedLoadRules(t *testing.T) {
	for name, tc := range map[string]struct {
		src      string
		triggers []string
		want     string
	}{
		"trigger needs the hook": {"function on_destroyed(ctx) end\n", []string{cards.TriggerDestroyed, cards.TriggerEquipAttached}, `card trigger "equip_attached" needs hook on_attached`},
		"hook without trigger":   {"function on_destroyed(ctx) end\nfunction on_attached(ctx) end\n", []string{cards.TriggerDestroyed}, "script defines on_attached but the card lists no trigger for it"},
	} {
		t.Run(name, func(t *testing.T) {
			meta := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: tc.triggers}}}
			_, err := Load(writeScript(t, "s.lua", tc.src), meta, nil)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err %v, want %q", err, tc.want)
			}
		})
	}
	r, _ := loadTriggers(t, "function on_attached(ctx) end\n", cards.TriggerEquipAttached)
	if !r.Handles("probe") {
		t.Fatal("an equip with on_attached is not handled")
	}
}

func TestGraveCardsExposeSummonByTag(t *testing.T) {
	src := `function on_destroyed(ctx)
  local g = ctx.grave_cards{}
  if g[1].summon_by_tag ~= "offering" or g[2].summon_by_tag ~= "" then error("tag " .. tostring(g[1].summon_by_tag) .. "/" .. tostring(g[2].summon_by_tag)) end
end
`
	r, l := loadTriggers(t, src, cards.TriggerDestroyed)
	api := &recAPI{graveCards: []engine.Card{{ID: "mi", Name: "Mi", SummonByTag: "offering"}, {ID: "b", Name: "B"}}}
	r.OnDestroyed(api, 0, probeAs(cards.TriggerDestroyed))
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}
