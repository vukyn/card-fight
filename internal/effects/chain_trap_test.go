package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

var chainTrapProbe = engine.Card{ID: "probe", Name: "Probe Trap", Type: engine.CardTypeTrap, Effects: []engine.Effect{{Trigger: cards.TriggerOppEffect}}}

var chainLink = engine.LinkInfo{Kind: "activate", Trigger: "per_turn", Controller: 1, Card: engine.LinkCard{ID: "pup", Name: "Pup", Type: "monster", Faction: ""}}

// TestEventLinkInChainTrapHooks: both hooks read every field of ctx.event.link (RUL-018).
func TestEventLinkInChainTrapHooks(t *testing.T) {
	const check = `if ctx.trigger ~= "opp_effect" then error("trigger " .. tostring(ctx.trigger)) end
  local l = ctx.event.link
  if l == nil or l.kind ~= "activate" or l.trigger ~= "per_turn" or l.controller ~= 1 then error("link") end
  local c = l.card
  if c.id ~= "pup" or c.name ~= "Pup" or c.type ~= "monster" or c.faction ~= "" then error("card") end`
	r, l := loadTrap(t, "function can_trigger(ctx)\n  "+check+"\n  return true\nend\nfunction on_trigger(ctx)\n  "+check+"\n  return { negate = true }\nend", cards.TriggerOppEffect)
	if !r.CanTriggerChain(&recAPI{}, 0, chainTrapProbe, chainLink) {
		t.Fatalf("gate closed: log %q", l.text())
	}
	if got := r.OnTriggerChain(&recAPI{}, 0, chainTrapProbe, chainLink); !got.Negate || l.text() != "" {
		t.Fatalf("result %+v log %q", got, l.text())
	}
}

// TestEventLinkNilElsewhere: an attack trap's event has no link, and a chain trap's has no attacker.
func TestEventLinkNilElsewhere(t *testing.T) {
	r, l := loadTrap(t, `function on_trigger(ctx) if ctx.event.link ~= nil then error("link") end return {} end`)
	r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent)
	if l.text() != "" {
		t.Fatalf("attack trap sees a link: %q", l.text())
	}
	r, l = loadTrap(t, `function on_trigger(ctx) if ctx.event.attacker ~= nil or ctx.event.summoned ~= nil then error("other") end return {} end`, cards.TriggerOppEffect)
	r.OnTriggerChain(&recAPI{}, 0, chainTrapProbe, chainLink)
	if l.text() != "" {
		t.Fatalf("chain trap sees another event: %q", l.text())
	}
}

// TestChainTrapHooksReadOnly: acting calls raise in both hooks; the public getters answer.
func TestChainTrapHooksReadOnly(t *testing.T) {
	// Valid arguments, so only the hook refusal can raise, and the error must be that refusal.
	const body = `local calls = {
    draw = function() ctx.draw(0, 1) end,
    offer = function() ctx.offer() end,
    damage = function() ctx.damage(1) end,
    heal = function() ctx.heal(1) end,
    pay_hp = function() ctx.pay_hp(1) end,
  }
  for _, name in ipairs({"draw", "offer", "damage", "heal", "pay_hp"}) do
    local ok, err = pcall(calls[name])
    if ok then error(name .. " did not raise") end
    if not string.find(tostring(err), name .. " is ", 1, true) or not string.find(tostring(err), "allowed", 1, true) then
      error(name .. " raised something else: " .. tostring(err))
    end
  end
  ctx.own_field()
  ctx.opp_field()
  ctx.owner_hp()`
	r, l := loadTrap(t, "function can_trigger(ctx)\n  "+body+"\n  return true\nend\nfunction on_trigger(ctx)\n  "+body+"\n  return {}\nend", cards.TriggerOppEffect)
	if !r.CanTriggerChain(&recAPI{}, 0, chainTrapProbe, chainLink) {
		t.Fatalf("gate: log %q", l.text())
	}
	r.OnTriggerChain(&recAPI{}, 0, chainTrapProbe, chainLink)
	if l.text() != "" {
		t.Fatalf("on_trigger: log %q", l.text())
	}
}

func TestNegateResultParsed(t *testing.T) {
	for body, want := range map[string]bool{`return { negate = true }`: true, `return {}`: false} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+body+" end", cards.TriggerOppEffect)
		if got := r.OnTriggerChain(&recAPI{}, 0, chainTrapProbe, chainLink); got.Negate != want || l.text() != "" {
			t.Errorf("%s: %+v log %q", body, got, l.text())
		}
	}
	for _, body := range []string{`return { negate = 1 }`, `return { foo = true }`, `return "negate"`, `return { negate = false }`, `return { negate = true, foo = 1 }`, `error("boom")`} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+body+" end", cards.TriggerOppEffect)
		if got := r.OnTriggerChain(&recAPI{}, 0, chainTrapProbe, chainLink); got.Negate || !strings.Contains(l.text(), "probe") {
			t.Errorf("%s: %+v log %q, want zero and a log line", body, got, l.text())
		}
	}
}

func TestCanTriggerChainNonBoolIsFalse(t *testing.T) {
	r, l := loadTrap(t, "function can_trigger(ctx) return 1 end\nfunction on_trigger(ctx) return {} end", cards.TriggerOppEffect)
	if r.CanTriggerChain(&recAPI{}, 0, chainTrapProbe, chainLink) || !strings.Contains(l.text(), "probe") {
		t.Fatalf("a non-boolean gate opened: log %q", l.text())
	}
	r, _ = loadTrap(t, "function on_trigger(ctx) return {} end", cards.TriggerOppEffect)
	if !r.CanTriggerChain(&recAPI{}, 0, chainTrapProbe, chainLink) {
		t.Fatal("a trap without can_trigger is closed")
	}
}

// TestOnTriggerOnlyNegatesInOppEffect: other trap triggers cannot return negate.
func TestOnTriggerOnlyNegatesInOppEffect(t *testing.T) {
	r, l := loadTrap(t, `function on_trigger(ctx) return { negate = true } end`)
	if got := r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent); got.AttackerATK != 0 || !strings.Contains(l.text(), "probe") {
		t.Fatalf("attacked: %+v log %q", got, l.text())
	}
	r, l = loadTrap(t, `function on_trigger(ctx) return { negate = true } end`, cards.TriggerOppSummon)
	if got := r.OnTriggerSummon(&recAPI{}, 0, summonTrapCard, oppSummonEvent); got.Action != "" || !strings.Contains(l.text(), "probe") {
		t.Fatalf("opp_summon: %+v log %q", got, l.text())
	}
}
