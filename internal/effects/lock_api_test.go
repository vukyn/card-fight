package effects

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// oppUnits is a recAPI answer for OppField: a locked unit in slot 1 and an unlocked token in slot 2.
var oppUnits = []engine.FieldUnit{
	{Slot: 1, ID: "ogre", Name: "Ogre", DEF: 5, Faction: "goblin", AttackLocked: true},
	{Slot: 2, ID: "slime_token", Name: "Baby Slime", DEF: 1},
}

func TestOppFieldInChoiceAndGates(t *testing.T) {
	check := `local f = ctx.opp_field()
  if not (#f == 2 and f[1].slot == 1 and f[1].id == "ogre" and f[1].name == "Ogre" and f[1].def == 5
    and f[1].faction == "goblin" and f[1].attack_locked == true and f[2].faction == "" and f[2].attack_locked == false) then
    error("opp_field entries")
  end`
	src := "function on_activate(ctx) end\nfunction can_activate(ctx)\n  " + check + "\n  return true\nend\n" +
		"function choice_options(ctx)\n  " + check + "\n  return {}\nend\n" +
		"function on_choice(ctx, id)\n  " + check + "\nend\n"
	r, l := loadTriggers(t, src, cards.TriggerPerTurn)
	api := &recAPI{oppField: oppUnits}
	if !r.CanActivate(api, 0, probeAs(cards.TriggerPerTurn)) {
		t.Fatalf("gate false, log %q", l.text())
	}
	r.ChoiceOptions(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn)
	r.OnChoice(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn, "x")
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}

	rc, lc := loadTriggers(t, "function on_cast(ctx) end\nfunction can_cast(ctx)\n  "+check+"\n  return true\nend\n", cards.TriggerCast)
	if !rc.CanCast(&recAPI{oppField: oppUnits}, 0, spellCard()) || lc.text() != "" {
		t.Fatalf("can_cast: log %q", lc.text())
	}

	call := "ctx.opp_field()"
	for name, tc := range map[string]struct {
		src      string
		triggers []string
		run      func(r *Runner, api *recAPI)
	}{
		"on_cast": {"function on_cast(ctx) " + call + " end\n", []string{cards.TriggerCast},
			func(r *Runner, api *recAPI) { r.OnCast(api, 0, spellCard()) }},
		"on_destroyed": {"function on_destroyed(ctx) " + call + " end\n", []string{cards.TriggerDestroyed},
			func(r *Runner, api *recAPI) { r.OnDestroyed(api, 0, probeAs(cards.TriggerDestroyed)) }},
		"on_field": {"function on_field(ctx) " + call + " return 0 end\n", []string{cards.TriggerOnField},
			func(r *Runner, api *recAPI) { r.OnField(api, 0, probeAs(cards.TriggerOnField)) }},
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, tc.src, tc.triggers...)
			tc.run(r, &recAPI{oppField: oppUnits})
			if !strings.Contains(l.text(), "opp_field is only allowed") {
				t.Fatalf("log %q", l.text())
			}
		})
	}
}

func TestOwnFieldCarriesAttackLocked(t *testing.T) {
	src := `function on_activate(ctx) end
function can_activate(ctx)
  local f = ctx.own_field()
  return #f == 2 and f[1].attack_locked == true and f[2].attack_locked == false
end
`
	r, l := loadTriggers(t, src, cards.TriggerPerTurn)
	if !r.CanActivate(&recAPI{ownField: oppUnits}, 0, probeAs(cards.TriggerPerTurn)) {
		t.Fatalf("gate false, log %q", l.text())
	}
}

// lockScript casts with a public decision whose answer locks the slot it carries.
const lockScript = `function on_cast(ctx) ctx.offer{} end
function choice_options(ctx) return {{id = "x", label = "X"}} end
function on_choice(ctx, id) ctx.lock_attack(1) end
`

func TestLockAttackOnlyInCastChoice(t *testing.T) {
	r, l := loadTriggers(t, lockScript, cards.TriggerCast)
	api := &recAPI{}
	r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
	if !slices.Equal(api.locked, []int{1}) || l.text() != "" {
		t.Fatalf("locked %v log %q", api.locked, l.text())
	}

	rc, lc := loadTriggers(t, "function on_cast(ctx) ctx.lock_attack(1) end\n", cards.TriggerCast)
	apic := &recAPI{}
	rc.OnCast(apic, 0, spellCard())
	if len(apic.locked) != 0 || !strings.Contains(lc.text(), "lock_attack is only allowed") {
		t.Fatalf("on_cast: locked %v log %q", apic.locked, lc.text())
	}

	src := "function on_activate(ctx) ctx.offer{} end\nfunction choice_options(ctx) return {{id = \"x\", label = \"X\"}} end\nfunction on_choice(ctx, id) ctx.lock_attack(1) end\n"
	rp, lp := loadTriggers(t, src, cards.TriggerPerTurn)
	apip := &recAPI{}
	rp.OnChoice(apip, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn, "x")
	if len(apip.locked) != 0 || !strings.Contains(lp.text(), "lock_attack is only allowed") {
		t.Fatalf("per_turn choice: locked %v log %q", apip.locked, lp.text())
	}
}

func TestLockAttackArgsValidated(t *testing.T) {
	for _, call := range []string{`ctx.lock_attack()`, `ctx.lock_attack("1")`, `ctx.lock_attack(1.5)`, `ctx.lock_attack(-1)`, `ctx.lock_attack(1, 2)`} {
		src := strings.Replace(lockScript, "ctx.lock_attack(1)", call, 1)
		r, l := loadTriggers(t, src, cards.TriggerCast)
		api := &recAPI{}
		r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
		if len(api.locked) != 0 || !strings.Contains(l.text(), "lock_attack") {
			t.Errorf("%s: locked %v log %q", call, api.locked, l.text())
		}
	}

	r, l := loadTriggers(t, lockScript, cards.TriggerCast)
	api := &recAPI{lockErr: errors.New("no opponent unit in slot 1")}
	r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
	if !strings.Contains(l.text(), "no opponent unit in slot 1") {
		t.Fatalf("engine error not raised: log %q", l.text())
	}
}
