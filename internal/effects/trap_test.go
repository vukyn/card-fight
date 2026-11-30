package effects

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

var trapCard = engine.Card{ID: "probe", Name: "Probe Trap", Type: engine.CardTypeTrap, Effects: []engine.Effect{{Trigger: cards.TriggerAttacked}}}

// trapEvent is a declared attack on a monster; trapDirect has no target.
var (
	trapEvent = engine.AttackInfo{
		Attacker: engine.AttackSide{Slot: 1, ID: "atk_id", Name: "Raider", Faction: "goblin", ATK: 5},
		Target:   &engine.AttackSide{Slot: 2, ID: "def_id", Name: "Wall", ATK: 1},
	}
	trapDirect = engine.AttackInfo{Attacker: trapEvent.Attacker}
)

func loadTrap(t *testing.T, src string, triggers ...string) (*Runner, *logs) {
	t.Helper()
	if len(triggers) == 0 {
		triggers = []string{cards.TriggerAttacked}
	}
	meta := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: triggers}}}
	r, err := Load(writeScript(t, "s.lua", src), meta, probeTokens)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	l := &logs{}
	r.logf = l.logf
	return r, l
}

func TestTrapHooksLoad(t *testing.T) {
	loadTrap(t, "function on_trigger(ctx) return {} end")
	loadTrap(t, "function can_trigger(ctx) return true end\nfunction on_trigger(ctx) return {} end")
	for name, c := range map[string]struct {
		src      string
		triggers []string
		want     string
	}{
		"gate without attacked": {"function can_trigger(ctx) return true end\nfunction on_destroyed(ctx) end", []string{cards.TriggerDestroyed}, "can_trigger"},
		"hook missing":          {"function can_trigger(ctx) return true end\nfunction on_destroyed(ctx) end", []string{cards.TriggerAttacked}, "on_trigger"},
		"gate not a function":   {"can_trigger = 1\nfunction on_trigger(ctx) end", []string{cards.TriggerAttacked}, "can_trigger must be a function"},
	} {
		meta := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: c.triggers}}}
		_, err := Load(writeScript(t, "s.lua", c.src), meta, nil)
		if err == nil || !strings.Contains(err.Error(), "s.lua") || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%s: err %v, want one naming s.lua and %q", name, err, c.want)
		}
	}
}

func TestCtxEventOnlyInTrapHooks(t *testing.T) {
	const check = `local e = ctx.event
  if e == nil then error("no event") end
  if e.attacker.slot ~= 1 or e.attacker.id ~= "atk_id" or e.attacker.name ~= "Raider" or e.attacker.faction ~= "goblin" or e.attacker.atk ~= 5 then error("attacker") end
  if e.target == nil or e.target.slot ~= 2 or e.target.id ~= "def_id" or e.target.name ~= "Wall" or e.target.atk ~= nil then error("target") end`
	r, l := loadTrap(t, "function can_trigger(ctx)\n  "+check+"\n  return true\nend\nfunction on_trigger(ctx)\n  "+check+"\n  return {attacker_atk = -1}\nend")
	if !r.CanTrigger(&recAPI{}, 0, trapCard, trapEvent) || r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent).AttackerATK != -1 || l.text() != "" {
		t.Fatalf("event fields wrong: log %q", l.text())
	}
	// A direct attack has no target.
	r, l = loadTrap(t, "function on_trigger(ctx)\n  if ctx.event.target ~= nil then error('target') end\n  return {attacker_atk = -2}\nend")
	if got := r.OnTrigger(&recAPI{}, 0, trapCard, trapDirect); got.AttackerATK != -2 || l.text() != "" {
		t.Fatalf("direct: %+v log %q", got, l.text())
	}
	// Nil in every other hook.
	r2, l2 := loadAttack(t, attackScript(`if ctx.event ~= nil then error("event") end return {}`))
	r2.OnAttack(&recAPI{}, 0, attackCard)
	if l2.text() != "" {
		t.Fatalf("ctx.event visible in on_attack: %s", l2.text())
	}
	r3, l3 := load(t, writeScript(t, "d.lua", "function on_destroyed(ctx)\n if ctx.event ~= nil then error('event') end\nend"), "d.lua")
	r3.OnDestroyed(&recAPI{}, 0, probe)
	if l3.text() != "" {
		t.Fatalf("ctx.event visible in on_destroyed: %s", l3.text())
	}
}

func TestTrapHooksReadOnly(t *testing.T) {
	calls := map[string]string{
		"draw":           `ctx.draw(0, 1)`,
		"offer":          `ctx.offer{}`,
		"summon_token":   `ctx.summon_token(0, 0, "attack", {id = "probe_token"})`,
		"summon_card":    `ctx.summon_card("hand", "x", 0, "attack")`,
		"summon_self":    `ctx.summon_self(0, "attack")`,
		"add_atk":        `ctx.add_atk(1)`,
		"add_counter":    `ctx.add_counter("growth")`,
		"add_counter2":   `ctx.add_counter("growth", 0)`,
		"heal":           `ctx.heal(1)`,
		"damage":         `ctx.damage(1)`,
		"pay_hp":         `ctx.pay_hp(1)`,
		"sacrifice":      `ctx.sacrifice(0)`,
		"sacrifice_self": `ctx.sacrifice_self()`,
		"destroy_spell":  `ctx.destroy_spell(0, "0")`,
		"discard":        `ctx.discard("x")`,
		"extra":          `ctx.grant_extra_attack()`,
		"end_attacks":    `ctx.end_attacks()`,
	}
	for name, call := range calls {
		r, l := loadTrap(t, "function can_trigger(ctx)\n  "+call+"\n  return true\nend\nfunction on_trigger(ctx)\n  "+call+"\n  return {attacker_atk = -4}\nend")
		api := &recAPI{}
		if r.CanTrigger(api, 0, trapCard, trapEvent) {
			t.Fatalf("%s: can_trigger returned true after a raise", name)
		}
		if got := r.OnTrigger(api, 0, trapCard, trapEvent); got.AttackerATK != 0 {
			t.Fatalf("%s: on_trigger returned %+v after a raise", name, got)
		}
		if !strings.Contains(l.text(), "probe") || len(api.calls) != 0 || api.offers != 0 || len(api.healed) != 0 || len(api.damaged) != 0 || len(api.paid) != 0 {
			t.Fatalf("%s: not refused cleanly: log %q api %+v", name, l.text(), api)
		}
	}
}

func TestTrapHooksGettersAnswer(t *testing.T) {
	const body = `local n = ctx.owner_hp() + ctx.max_hp() + ctx.max_field() + #ctx.spell_cards() + ctx.hand_count()
  if n ~= 7 + 30 + 4 + 1 + 2 then error("sum " .. n) end
  if pcall(ctx.hand_cards, {}) then error("hand_cards answered") end`
	// v47 (EFX-070): has_card answers in can_trigger only; on_trigger still refuses it.
	const gate = body + "\n  if not pcall(ctx.has_card, \"hand\", \"x\") then error(\"has_card refused\") end"
	const hook = body + "\n  if pcall(ctx.has_card, \"hand\", \"x\") then error(\"has_card answered\") end"
	r, l := loadTrap(t, "function can_trigger(ctx)\n  "+gate+"\n  return true\nend\nfunction on_trigger(ctx)\n  "+hook+"\n  return {attacker_atk = -1}\nend")
	api := &recAPI{hp: 7, maxHP: 30, maxField: 4, hand: []engine.Card{{}, {}},
		spellCards: []engine.SpellRef{{Player: 1, Zone: "0", FaceDown: true}}}
	if !r.CanTrigger(api, 0, trapCard, trapEvent) || r.OnTrigger(api, 0, trapCard, trapEvent).AttackerATK != -1 || l.text() != "" {
		t.Fatalf("getters: log %q", l.text())
	}
}

func TestOnTriggerResult(t *testing.T) {
	for body, want := range map[string]int{
		`return {attacker_atk = -3}`: -3,
		`return {attacker_atk = -9}`: -9,
		`return {attacker_atk = 0}`:  0,
		`return {}`:                  0,
	} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+body+" end")
		if got := r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent); got.AttackerATK != want || l.text() != "" {
			t.Fatalf("%s: %+v log %q", body, got, l.text())
		}
	}
	for name, body := range map[string]string{
		"non-table":  `return -3`,
		"nothing":    `return`,
		"positive":   `return {attacker_atk = 2}`,
		"below min":  `return {attacker_atk = -10}`,
		"fraction":   `return {attacker_atk = -1.5}`,
		"string":     `return {attacker_atk = "-1"}`,
		"other key":  `return {attacker_atk = -1, target_atk = -1}`,
		"only other": `return {target_atk = -1}`,
		// EFX-035: redirect is an array of integer slots.
		"redirect not a table":  `return {redirect = 1}`,
		"redirect fraction":     `return {redirect = {0.5}}`,
		"redirect string":       `return {redirect = {"0"}}`,
		"redirect keyed":        `return {redirect = {a = 1}}`,
		"redirect with bad atk": `return {redirect = {0}, attacker_atk = 3}`,
		// EFX-034: cancel is only true; attacker_stance is only "defense" and needs cancel; cancel
		// takes neither an ATK change nor a redirect.
		"cancel false":         `return {cancel = false}`,
		"cancel string":        `return {cancel = "yes"}`,
		"stance alone":         `return {attacker_stance = "defense"}`,
		"stance attack":        `return {cancel = true, attacker_stance = "attack"}`,
		"stance number":        `return {cancel = true, attacker_stance = 1}`,
		"cancel with atk":      `return {cancel = true, attacker_atk = -3}`,
		"cancel with redirect": `return {cancel = true, redirect = {0}}`,
	} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+body+" end")
		if got := r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent); got.AttackerATK != 0 || got.Redirect != nil || got.Cancel || got.AttackerStance != "" || !strings.Contains(l.text(), "probe") {
			t.Fatalf("%s: %+v log %q", name, got, l.text())
		}
	}
	// redirect passes its slots through in order; the engine filters them. Empty = no redirect.
	r, l := loadTrap(t, "function on_trigger(ctx) return {redirect = {2, 0}, attacker_atk = -1} end")
	if got := r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent); got.AttackerATK != -1 || !slices.Equal(got.Redirect, []int{2, 0}) || l.text() != "" {
		t.Fatalf("redirect: %+v log %q", got, l.text())
	}
	r, l = loadTrap(t, "function on_trigger(ctx) return {redirect = {}} end")
	if got := r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent); len(got.Redirect) != 0 || l.text() != "" {
		t.Fatalf("empty redirect: %+v log %q", got, l.text())
	}
	// EFX-034: cancel, alone or with attacker_stance = "defense"; attacker_atk = 0 is no change.
	for body, want := range map[string]engine.TrapResult{
		`return {cancel = true}`:                              {Cancel: true},
		`return {cancel = true, attacker_stance = "defense"}`: {Cancel: true, AttackerStance: engine.StanceDefense},
		`return {cancel = true, attacker_atk = 0}`:            {Cancel: true},
		// EFX-054: an empty redirect is no redirect, so it does not void the cancel.
		`return {cancel = true, redirect = {}}`: {Cancel: true},
	} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+body+" end")
		if got := r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent); !reflect.DeepEqual(got, want) || l.text() != "" {
			t.Fatalf("%s: %+v log %q", body, got, l.text())
		}
	}
	// Logged at most once per card per minute.
	r, l = loadTrap(t, "function on_trigger(ctx) return 1 end")
	r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent)
	r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent)
	if n := strings.Count(l.text(), "probe"); n != 1 {
		t.Fatalf("logged %d times, want 1: %q", n, l.text())
	}
}

func TestCanTriggerErrorIsFalse(t *testing.T) {
	for name, body := range map[string]string{
		"error": `error("x")`, "number": `return 1`, "nil": `return nil`, "string": `return "yes"`,
	} {
		r, l := loadTrap(t, "function can_trigger(ctx) "+body+" end\nfunction on_trigger(ctx) return {} end")
		if r.CanTrigger(&recAPI{}, 0, trapCard, trapEvent) || !strings.Contains(l.text(), "probe") {
			t.Fatalf("%s: must be false and logged, log %q", name, l.text())
		}
	}
	// No gate: always open.
	r, _ := loadTrap(t, "function on_trigger(ctx) return {} end")
	if !r.CanTrigger(&recAPI{}, 0, trapCard, trapEvent) {
		t.Fatal("a trap without can_trigger must be open")
	}
	r, _ = loadTrap(t, "function can_trigger(ctx) return false end\nfunction on_trigger(ctx) return {} end")
	if r.CanTrigger(&recAPI{}, 0, trapCard, trapEvent) {
		t.Fatal("can_trigger false must close the gate")
	}
}

func TestSpellCardsFaceDownField(t *testing.T) {
	r, l := load(t, writeScript(t, "s.lua", `function on_destroyed(ctx)
  local c = ctx.spell_cards()
  if #c ~= 2 then error("count " .. #c) end
  if c[1].face_down ~= true or c[1].id ~= "" or c[1].name ~= "" or c[1].zone ~= "1" or c[1].player ~= 1 then error("down") end
  if c[2].face_down ~= false or c[2].id ~= "iron_sword" or c[2].name ~= "Iron Sword" then error("up") end
end`), "s.lua")
	api := &recAPI{spellCards: []engine.SpellRef{
		{Player: 1, Zone: "1", FaceDown: true},
		{Player: 0, Zone: "0", ID: "iron_sword", Name: "Iron Sword"},
	}}
	r.OnDestroyed(api, 0, probe)
	if l.text() != "" {
		t.Fatal(l.text())
	}
}
