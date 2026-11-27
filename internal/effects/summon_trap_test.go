package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

var summonTrapCard = engine.Card{ID: "probe", Name: "Probe Trap", Type: engine.CardTypeTrap, Effects: []engine.Effect{{Trigger: cards.TriggerOppSummon}}}

var oppSummonEvent = engine.SummonInfo{Summoned: engine.AttackSide{Slot: 2, ID: "pup", Name: "Pup", Faction: "goblin", ATK: 3}}

// TestSummonTrapEvent: an opp_summon trap's hooks see ctx.event.summoned and ctx.trigger, not an
// attacker (EFX-033).
func TestSummonTrapEvent(t *testing.T) {
	const check = `if ctx.trigger ~= "opp_summon" then error("trigger " .. tostring(ctx.trigger)) end
  local s = ctx.event.summoned
  if s == nil or s.slot ~= 2 or s.id ~= "pup" or s.name ~= "Pup" or s.faction ~= "goblin" or s.atk ~= 3 then error("summoned") end
  if ctx.event.attacker ~= nil then error("attacker") end`
	r, l := loadTrap(t, "function can_trigger(ctx)\n  "+check+"\n  return true\nend\nfunction on_trigger(ctx)\n  "+check+"\n  return { summoned = \"return\" }\nend", cards.TriggerOppSummon)
	if !r.CanTriggerSummon(&recAPI{}, 0, summonTrapCard, oppSummonEvent) {
		t.Fatalf("gate closed: log %q", l.text())
	}
	if got := r.OnTriggerSummon(&recAPI{}, 0, summonTrapCard, oppSummonEvent); got.Action != engine.SummonTrapReturn || l.text() != "" {
		t.Fatalf("result %+v log %q", got, l.text())
	}
}

func TestSummonTrapResult(t *testing.T) {
	for body, want := range map[string]string{
		`return { summoned = "return" }`:  engine.SummonTrapReturn,
		`return { summoned = "destroy" }`: engine.SummonTrapDestroy,
		`return {}`:                       "",
	} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+body+" end", cards.TriggerOppSummon)
		if got := r.OnTriggerSummon(&recAPI{}, 0, summonTrapCard, oppSummonEvent); got.Action != want || l.text() != "" {
			t.Errorf("%s: %+v log %q, want %q", body, got, l.text(), want)
		}
	}
	for _, body := range []string{
		`return { summoned = "banish" }`,
		`return { summoned = 1 }`,
		`return { attacker_atk = -1 }`,
		`return { summoned = "return", extra = 1 }`,
		`return 1`,
		`error("boom")`,
	} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+body+" end", cards.TriggerOppSummon)
		if got := r.OnTriggerSummon(&recAPI{}, 0, summonTrapCard, oppSummonEvent); got.Action != "" || !strings.Contains(l.text(), "probe") {
			t.Errorf("%s: %+v log %q, want nothing and a log line", body, got, l.text())
		}
	}
}

func TestSummonTrapGateErrorIsFalse(t *testing.T) {
	r, l := loadTrap(t, "function can_trigger(ctx) error('boom') end\nfunction on_trigger(ctx) return {} end", cards.TriggerOppSummon)
	if r.CanTriggerSummon(&recAPI{}, 0, summonTrapCard, oppSummonEvent) || !strings.Contains(l.text(), "probe") {
		t.Fatalf("an erroring gate opened: log %q", l.text())
	}
	// No can_trigger: the gate is open.
	r, _ = loadTrap(t, "function on_trigger(ctx) return {} end", cards.TriggerOppSummon)
	if !r.CanTriggerSummon(&recAPI{}, 0, summonTrapCard, oppSummonEvent) {
		t.Fatal("a trap without can_trigger is closed")
	}
}

// TestTrapHooksReadField: own_field and opp_field answer in both trap hooks, for either trigger:
// the field is public (Goblin Trap reads its owner's Goblins, EFX-033).
func TestTrapHooksReadField(t *testing.T) {
	const body = `if #ctx.own_field() ~= 1 or ctx.own_field()[1].faction ~= "goblin" or #ctx.opp_field() ~= 0 then error("field") end`
	api := func() *recAPI {
		return &recAPI{ownField: []engine.FieldUnit{{Slot: 0, ID: "g", Name: "G", Faction: "goblin"}}}
	}
	r, l := loadTrap(t, "function can_trigger(ctx)\n  "+body+"\n  return true\nend\nfunction on_trigger(ctx)\n  "+body+"\n  return {}\nend", cards.TriggerOppSummon)
	if !r.CanTriggerSummon(api(), 0, summonTrapCard, oppSummonEvent) || r.OnTriggerSummon(api(), 0, summonTrapCard, oppSummonEvent).Action != "" || l.text() != "" {
		t.Fatalf("summon trap: log %q", l.text())
	}
	r, l = loadTrap(t, "function can_trigger(ctx)\n  "+body+"\n  return true\nend\nfunction on_trigger(ctx)\n  "+body+"\n  return {attacker_atk = -1}\nend")
	if !r.CanTrigger(api(), 0, trapCard, trapEvent) || r.OnTrigger(api(), 0, trapCard, trapEvent).AttackerATK != -1 || l.text() != "" {
		t.Fatalf("attack trap: log %q", l.text())
	}
}
