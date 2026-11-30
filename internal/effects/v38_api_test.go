package effects

import (
	"reflect"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

var destroyedTrapProbe = engine.Card{ID: "probe", Name: "Probe Trap", Type: engine.CardTypeTrap, Effects: []engine.Effect{{Trigger: cards.TriggerAllyBattleDestroyed}}}

var destroyedEvent = engine.BattleDestroyInfo{
	Destroyed: engine.AttackSide{Slot: 0, ID: "pup", Name: "Pup", Faction: "lac_hong", Flying: true},
	Killer:    engine.AttackSide{Slot: 2, ID: "ogre", Name: "Ogre", Faction: "", ATK: 7, Flying: true},
}

// TestBattleDestroyedEventFields: both hooks read every field of ctx.event for the new trigger
// (EFX-064), and the table has nothing else (no flying, no attacker).
func TestBattleDestroyedEventFields(t *testing.T) {
	const check = `if ctx.trigger ~= "ally_battle_destroyed" then error("trigger " .. tostring(ctx.trigger)) end
  local e = ctx.event
  local d, k = e.destroyed, e.killer
  if d.slot ~= 0 or d.id ~= "pup" or d.name ~= "Pup" or d.faction ~= "lac_hong" or d.atk ~= nil or d.flying ~= nil then error("destroyed") end
  if k.slot ~= 2 or k.id ~= "ogre" or k.name ~= "Ogre" or k.faction ~= "" or k.atk ~= 7 or k.flying ~= nil then error("killer") end
  if e.attacker ~= nil or e.target ~= nil or e.summoned ~= nil or e.link ~= nil then error("other keys") end`
	r, l := loadTrap(t, "function can_trigger(ctx)\n  "+check+"\n  return true\nend\nfunction on_trigger(ctx)\n  "+check+"\n  return { destroy = \"killer\" }\nend", cards.TriggerAllyBattleDestroyed)
	if !r.CanTriggerBattleDestroyed(&recAPI{}, 0, destroyedTrapProbe, destroyedEvent) {
		t.Fatalf("gate closed: log %q", l.text())
	}
	if got := r.OnTriggerBattleDestroyed(&recAPI{}, 0, destroyedTrapProbe, destroyedEvent); !got.DestroyKiller || l.text() != "" {
		t.Fatalf("result %+v log %q", got, l.text())
	}
}

// TestBattleDestroyedGate: no gate is open; a non-boolean or an error is closed.
func TestBattleDestroyedGate(t *testing.T) {
	r, _ := loadTrap(t, `function on_trigger(ctx) return {} end`, cards.TriggerAllyBattleDestroyed)
	if !r.CanTriggerBattleDestroyed(&recAPI{}, 0, destroyedTrapProbe, destroyedEvent) {
		t.Fatal("no gate must be open")
	}
	for _, body := range []string{`return 1`, `error("x")`, `return false`} {
		r, _ := loadTrap(t, "function can_trigger(ctx) "+body+" end\nfunction on_trigger(ctx) return {} end", cards.TriggerAllyBattleDestroyed)
		if r.CanTriggerBattleDestroyed(&recAPI{}, 0, destroyedTrapProbe, destroyedEvent) {
			t.Fatalf("%s: gate open", body)
		}
	}
}

// TestBattleDestroyedResult: destroy = "killer" or {} only; anything else is logged and counts as {}.
func TestBattleDestroyedResult(t *testing.T) {
	for body, want := range map[string]bool{
		`return { destroy = "killer" }`: true,
		`return {}`:                     false,
	} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+body+" end", cards.TriggerAllyBattleDestroyed)
		if got := r.OnTriggerBattleDestroyed(&recAPI{}, 0, destroyedTrapProbe, destroyedEvent); got.DestroyKiller != want || l.text() != "" {
			t.Fatalf("%s: %+v log %q", body, got, l.text())
		}
	}
	for name, body := range map[string]string{
		"non-table":       `return 1`,
		"nothing":         `return`,
		"attacker":        `return { destroy = "attacker" }`,
		"number":          `return { destroy = 1 }`,
		"extra key":       `return { destroy = "killer", cancel = true }`,
		"attacker_atk":    `return { attacker_atk = -1 }`,
		"other key alone": `return { cancel = true }`,
		"summoned":        `return { summoned = "destroy" }`,
	} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+body+" end", cards.TriggerAllyBattleDestroyed)
		if got := r.OnTriggerBattleDestroyed(&recAPI{}, 0, destroyedTrapProbe, destroyedEvent); got.DestroyKiller || !strings.Contains(l.text(), "probe") {
			t.Fatalf("%s: %+v log %q", name, got, l.text())
		}
	}
}

// TestBattleDestroyedHooksReadOnly: acting calls raise in both hooks.
func TestBattleDestroyedHooksReadOnly(t *testing.T) {
	for _, call := range []string{`ctx.draw(0, 1)`, `ctx.offer{}`, `ctx.damage(1)`, `ctx.heal(1)`, `ctx.pay_hp(1)`, `ctx.sacrifice(0)`, `ctx.destroy_spell(0, "0")`, `ctx.add_atk(1)`} {
		r, l := loadTrap(t, "function can_trigger(ctx)\n  "+call+"\n  return true\nend\nfunction on_trigger(ctx)\n  "+call+"\n  return { destroy = \"killer\" }\nend", cards.TriggerAllyBattleDestroyed)
		api := &recAPI{}
		if r.CanTriggerBattleDestroyed(api, 0, destroyedTrapProbe, destroyedEvent) {
			t.Fatalf("%s: gate true after a raise", call)
		}
		if got := r.OnTriggerBattleDestroyed(api, 0, destroyedTrapProbe, destroyedEvent); got.DestroyKiller {
			t.Fatalf("%s: result %+v after a raise", call, got)
		}
		if !strings.Contains(l.text(), "probe") || len(api.calls) != 0 || api.offers != 0 || len(api.healed) != 0 || len(api.damaged) != 0 || len(api.paid) != 0 {
			t.Fatalf("%s: not refused cleanly: log %q api %+v", call, l.text(), api)
		}
	}
	// The public getters answer.
	const body = `ctx.own_field()
  ctx.opp_field()
  ctx.owner_hp()
  ctx.max_field()
  ctx.spell_cards()`
	r, l := loadTrap(t, "function can_trigger(ctx)\n  "+body+"\n  return true\nend\nfunction on_trigger(ctx)\n  "+body+"\n  return {}\nend", cards.TriggerAllyBattleDestroyed)
	if !r.CanTriggerBattleDestroyed(&recAPI{}, 0, destroyedTrapProbe, destroyedEvent) || l.text() != "" {
		t.Fatalf("getters: log %q", l.text())
	}
	r.OnTriggerBattleDestroyed(&recAPI{}, 0, destroyedTrapProbe, destroyedEvent)
	if l.text() != "" {
		t.Fatalf("getters on_trigger: log %q", l.text())
	}
}

// TestAttackedDestroyAttackerResult: destroy = "attacker" alone or with cancel (and a stance); a
// non-empty redirect, a non-zero attacker_atk or a target_def voids the whole result.
func TestAttackedDestroyAttackerResult(t *testing.T) {
	for body, want := range map[string]engine.TrapResult{
		`return { destroy = "attacker" }`:                                             {DestroyAttacker: true},
		`return { destroy = "attacker", cancel = true }`:                              {DestroyAttacker: true, Cancel: true},
		`return { destroy = "attacker", cancel = true, attacker_stance = "defense" }`: {DestroyAttacker: true, Cancel: true, AttackerStance: engine.StanceDefense},
		`return { destroy = "attacker", attacker_atk = 0 }`:                           {DestroyAttacker: true},
		`return { destroy = "attacker", redirect = {} }`:                              {DestroyAttacker: true},
	} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+body+" end")
		if got := r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent); !reflect.DeepEqual(got, want) || l.text() != "" {
			t.Fatalf("%s: %+v log %q", body, got, l.text())
		}
	}
	for name, body := range map[string]string{
		"redirect":          `return { destroy = "attacker", redirect = {0} }`,
		"attacker_atk":      `return { destroy = "attacker", attacker_atk = -2 }`,
		"target_def":        `return { destroy = "attacker", target_def = 3 }`,
		"stance alone":      `return { destroy = "attacker", attacker_stance = "defense" }`,
		"killer":            `return { destroy = "killer" }`,
		"number":            `return { destroy = 1 }`,
		"cancel false":      `return { destroy = "attacker", cancel = false }`,
		"redirect+cancel":   `return { destroy = "attacker", cancel = true, redirect = {1} }`,
		"target_def+cancel": `return { destroy = "attacker", cancel = true, target_def = 2 }`,
	} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+body+" end")
		if got := r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent); !reflect.DeepEqual(got, engine.TrapResult{}) || !strings.Contains(l.text(), "probe") {
			t.Fatalf("%s: %+v log %q", name, got, l.text())
		}
	}
}

// TestAttackerFlyingInEvent: ctx.event.attacker.flying is a boolean in attacked hooks; the target
// carries no flying key.
func TestAttackerFlyingInEvent(t *testing.T) {
	const check = `if type(ctx.event.attacker.flying) ~= "boolean" then error("type") end
  if ctx.event.attacker.flying ~= %s then error("value") end
  if ctx.event.target ~= nil and ctx.event.target.flying ~= nil then error("target flying") end`
	for _, flying := range []bool{true, false} {
		want := "false"
		if flying {
			want = "true"
		}
		src := strings.ReplaceAll(check, "%s", want)
		r, l := loadTrap(t, "function can_trigger(ctx)\n  "+src+"\n  return true\nend\nfunction on_trigger(ctx)\n  "+src+"\n  return {}\nend")
		ev := trapEvent
		ev.Attacker.Flying = flying
		if !r.CanTrigger(&recAPI{}, 0, trapCard, ev) {
			t.Fatalf("flying=%v gate: log %q", flying, l.text())
		}
		r.OnTrigger(&recAPI{}, 0, trapCard, ev)
		if l.text() != "" {
			t.Fatalf("flying=%v on_trigger: log %q", flying, l.text())
		}
		// A direct attack has no target but still names flying.
		d := trapDirect
		d.Attacker.Flying = flying
		r.OnTrigger(&recAPI{}, 0, trapCard, d)
		if l.text() != "" {
			t.Fatalf("flying=%v direct: log %q", flying, l.text())
		}
	}
}

// TestSummonEventHasNoFlying: only the attacker's side exposes flying.
func TestSummonEventHasNoFlying(t *testing.T) {
	r, l := loadTrap(t, `function on_trigger(ctx) if ctx.event.summoned.flying ~= nil then error("flying") end return {} end`, cards.TriggerOppSummon)
	r.OnTriggerSummon(&recAPI{}, 0, trapCard, engine.SummonInfo{Summoned: engine.AttackSide{ID: "x", Flying: true}})
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}
