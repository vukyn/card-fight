package effects

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

const sylvanSovereignText = "the opponent loses HP equal to the HP you just healed."

// sovereign is the shipped Sylvan Sovereign with its Hiến tế 2 swapped for an HP cost (0 = free),
// so a game reaches the scenario without two sacrifices first. The script is the shipped one.
func sovereign(pool map[string]engine.Card, hp int) engine.Card {
	c := pool["sylvan_sovereign"]
	c.Cost = engine.Cost{HP: hp}
	return c
}

// sovereignDamage sums the damage events whose source is Sylvan Sovereign.
func sovereignDamage(evs []engine.Event) (total int, events int) {
	for _, e := range evs {
		if e.Type == engine.EvDamage && e.Card != nil && e.Card.ID == "sylvan_sovereign" {
			total += e.Amount
			events++
		}
	}
	return total, events
}

// healEffects counts the effect events with detail heal.
func healEffects(evs []engine.Event) int {
	n := 0
	for _, e := range evs {
		if e.Type == engine.EvEffect && e.Detail == engine.TriggerHeal {
			n++
		}
	}
	return n
}

func TestSylvanSovereignTextMatchesData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	_, r := loadReal(t)
	c, ok := pool["sylvan_sovereign"]
	if !ok {
		t.Fatal("sylvan_sovereign missing from the pool")
	}
	m := meta["sylvan_sovereign"]
	if c.Name != "Sylvan Sovereign" || m.NameVI != "Thần Rừng" || m.No != 35 || m.Rarity != "legendary" || c.Faction != "forest" {
		t.Errorf("name %q vi %q no %d rarity %q faction %q", c.Name, m.NameVI, m.No, m.Rarity, c.Faction)
	}
	if c.ATK != 7 || c.DEF != 7 || c.Cost != (engine.Cost{Sacrifice: 2}) {
		t.Errorf("stats %d/%d cost %+v", c.ATK, c.DEF, c.Cost)
	}
	if !slices.Equal(c.Effects, []engine.Effect{{Trigger: cards.TriggerHeal, Text: sylvanSovereignText}}) || !r.Handles("sylvan_sovereign") {
		t.Errorf("effects %+v handled %v", c.Effects, r.Handles("sylvan_sovereign"))
	}
	if m.Effects == nil || m.Effects.Script != "sylvan_sovereign.lua" {
		t.Errorf("script %+v", m.Effects)
	}
	if len(m.Printings) != 3 || m.Printings[0] != (cards.Printing{Style: "normal", Image: "sylvan_sovereign.webp"}) || m.Printings[1] != (cards.Printing{Style: "foil", Image: "sylvan_sovereign.webp"}) || m.Printings[2] != (cards.Printing{Style: "fullart", Image: "sylvan_sovereign.webp"}) {
		t.Errorf("printings %+v, want normal, foil and fullart with sylvan_sovereign.webp", m.Printings)
	}
}

func TestSylvanSovereignChunksOver9(t *testing.T) {
	pool, r := loadReal(t)
	for heal, want := range map[int][]int{1: {1}, 9: {9}, 12: {9, 3}, 27: {9, 9, 9}} {
		api := &recAPI{}
		r.OnHeal(api, 0, pool["sylvan_sovereign"], heal)
		if !slices.Equal(api.damaged, want) {
			t.Errorf("heal %d: damaged %v, want %v", heal, api.damaged, want)
		}
	}
	// A real game: a DEF 12 unit sacrificed to Treant heals 12, and the opponent loses 12.
	l := &logs{}
	r.logf = l.logf
	wall := payer("wall", 12, 12)
	g := healGame(t, r, []engine.Card{wall, sovereign(pool, 0), pool["treant"]}, func(p *play) {
		p.summon(0, "wall", 0)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		p.summon(0, "sylvan_sovereign", 1)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		p.summon(0, "treant", 2)
	})
	if hpOf(g) != 18 {
		t.Fatalf("hp %d before, want 18", hpOf(g))
	}
	mustApply(t, g, 0, "activate:field:2")
	evs := mustApply(t, g, 0, "choose:slot:0")
	total, n := sovereignDamage(evs)
	if heal, _ := healAmount(evs); heal != 12 || total != 12 || n != 2 || g.View(1).Me.HP != 18 || l.text() != "" {
		t.Fatalf("heal %d, damage %d in %d events, opponent hp %d, log %q", heal, total, n, g.View(1).Me.HP, l.text())
	}
}

func TestSylvanSovereignDamagesEqualToHeal(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	g := healGame(t, r, []engine.Card{sovereign(pool, 5), pool["forest_cleric"]}, afterPayer("sylvan_sovereign", "forest_cleric"))
	if hpOf(g) != 25 {
		t.Fatalf("hp %d before, want 25", hpOf(g))
	}
	evs := mustApply(t, g, 0, "activate:field:1")
	// heal -> effect heal -> damage, in that order.
	var order []string
	for _, e := range evs {
		switch {
		case e.Type == engine.EvHeal:
			order = append(order, "heal")
		case e.Type == engine.EvEffect && e.Detail == engine.TriggerHeal:
			order = append(order, "effect:heal")
		case e.Type == engine.EvDamage:
			order = append(order, fmt.Sprintf("damage:%d", e.Amount))
		}
	}
	if !slices.Equal(order, []string{"heal", "effect:heal", "damage:2"}) {
		t.Fatalf("events %v", order)
	}
	if hpOf(g) != 27 || g.View(1).Me.HP != 28 || l.text() != "" {
		t.Fatalf("hp %d, opponent %d, log %q", hpOf(g), g.View(1).Me.HP, l.text())
	}
}

func TestTwoSovereignsAddUp(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	d0 := []engine.Card{sovereign(pool, 5), sovereign(pool, 0), pool["forest_rain"]}
	g := healGame(t, r, d0, func(p *play) {
		afterPayer("sylvan_sovereign", "sylvan_sovereign")(p)
		needHand(p, "forest_rain")
	})
	evs := mustApply(t, g, 0, fmt.Sprintf("cast:%d", handIndex(g, "forest_rain")))
	total, n := sovereignDamage(evs)
	if heal, _ := healAmount(evs); heal != 4 || total != 8 || n != 2 || healEffects(evs) != 2 {
		t.Fatalf("heal %d, damage %d in %d events, %d heal effects", heal, total, n, healEffects(evs))
	}
	if g.View(1).Me.HP != 22 || l.text() != "" {
		t.Fatalf("opponent hp %d, log %q", g.View(1).Me.HP, l.text())
	}
}

func TestSovereignStopsAtGameOver(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	// Seat 1 pays 6 of its 10 HP on turn 2, so the first Sovereign's 4 ends the game.
	d0 := []engine.Card{sovereign(pool, 5), sovereign(pool, 0), pool["forest_rain"]}
	for len(d0) < 10 {
		d0 = append(d0, ogre)
	}
	d1 := cardsOf(payer("payer", 1, 6), 10)
	g := elfGame(t, r, d0, d1, 10, func(p *play) {
		p.summon(0, "sylvan_sovereign", 0)
		p.do(0, "end_turn")
		p.summon(1, "payer", 0)
		p.do(1, "end_turn")
		p.summon(0, "sylvan_sovereign", 1)
		needHand(p, "forest_rain")
	}, always)
	if hpOf(g) != 5 || g.View(1).Me.HP != 4 {
		t.Fatalf("hp %d / %d before, want 5 / 4", hpOf(g), g.View(1).Me.HP)
	}
	evs := mustApply(t, g, 0, fmt.Sprintf("cast:%d", handIndex(g, "forest_rain")))
	total, n := sovereignDamage(evs)
	winner, over := g.Winner()
	if total != 4 || n != 1 || healEffects(evs) != 1 || g.View(1).Me.HP != 0 || !over || winner != 0 || l.text() != "" {
		t.Fatalf("damage %d in %d events, %d heal effects, opponent hp %d, over %v winner %d, log %q", total, n, healEffects(evs), g.View(1).Me.HP, over, winner, l.text())
	}
}

func TestSovereignOpponentHealNothing(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	d0 := cardsOf(sovereign(pool, 0), 10)
	d1 := []engine.Card{payer("payer", 1, 5), pool["forest_rain"]}
	for len(d1) < 10 {
		d1 = append(d1, brute)
	}
	g := elfGame(t, r, d0, d1, 30, func(p *play) {
		p.summon(0, "sylvan_sovereign", 0)
		p.do(0, "end_turn")
		p.summon(1, "payer", 0)
		p.cast(1, "forest_rain")
	}, always)
	if g.View(1).Me.HP != 29 || hpOf(g) != 30 {
		t.Fatalf("hp %d / %d, want the opponent healed to 29 and seat 0 untouched", hpOf(g), g.View(1).Me.HP)
	}
	for _, e := range g.Log() {
		if (e.Type == engine.EvEffect && e.Detail == engine.TriggerHeal) || e.Type == engine.EvDamage {
			t.Fatalf("event %+v after the opponent's heal", e)
		}
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

func TestOnHealAllowList(t *testing.T) {
	refused := map[string]string{
		"heal":           `ctx.heal(1)`,
		"offer":          `ctx.offer{}`,
		"draw":           `ctx.draw(0, 1)`,
		"summon_token":   `ctx.summon_token(0, 0, "attack", {id = "probe_token"})`,
		"summon_card":    `ctx.summon_card("hand", "x", 0, "attack")`,
		"summon_self":    `ctx.summon_self(0, "attack")`,
		"add_atk":        `ctx.add_atk(1)`,
		"add_counter":    `ctx.add_counter("growth")`,
		"add_counter2":   `ctx.add_counter("growth", 0)`,
		"pay_hp":         `ctx.pay_hp(1)`,
		"sacrifice":      `ctx.sacrifice(0)`,
		"sacrifice_self": `ctx.sacrifice_self()`,
		"destroy_spell":  `ctx.destroy_spell(0, "0")`,
		"discard":        `ctx.discard("x")`,
		"extra":          `ctx.grant_extra_attack()`,
		"end_attacks":    `ctx.end_attacks()`,
	}
	for name, call := range refused {
		r, l := loadTriggers(t, "function on_heal(ctx, amount)\n  "+call+"\n  ctx.damage(1)\nend\n", cards.TriggerHeal)
		api := &recAPI{}
		r.OnHeal(api, 0, probeAs(cards.TriggerHeal), 3)
		if !strings.Contains(l.text(), "probe") || len(api.calls) != 0 || api.offers != 0 || len(api.healed) != 0 || len(api.damaged) != 0 || len(api.paid) != 0 || api.extra != 0 || api.ended != 0 {
			t.Fatalf("%s: not refused cleanly: log %q api %+v", name, l.text(), api)
		}
	}
	// damage acts, the getters answer, and amount is an integer.
	const body = `if #ctx.free_slots(0) ~= 2 then error("free_slots") end
	local n = ctx.owner_hp() + ctx.max_hp() + ctx.max_field() + #ctx.spell_cards() + ctx.hand_count() + ctx.counter("growth")
  if n ~= 7 + 30 + 4 + 0 + 0 + 0 then error("sum " .. n) end
  if math.type and math.type(amount) ~= "integer" then error("amount " .. tostring(amount)) end
  if amount ~= math.floor(amount) then error("amount " .. tostring(amount)) end
  ctx.damage(amount)`
	r, l := loadTriggers(t, "function on_heal(ctx, amount)\n  "+body+"\nend\n", cards.TriggerHeal)
	api := &recAPI{hp: 7, maxHP: 30, maxField: 4, free: []int{1, 3}}
	r.OnHeal(api, 0, probeAs(cards.TriggerHeal), 3)
	if !slices.Equal(api.damaged, []int{3}) || l.text() != "" {
		t.Fatalf("damaged %v, log %q", api.damaged, l.text())
	}
}

func TestOnHealLoadRules(t *testing.T) {
	for name, tc := range map[string]struct {
		src      string
		triggers []string
		want     string
	}{
		"heal needs on_heal":   {"function on_destroyed(ctx) end\n", []string{cards.TriggerDestroyed, cards.TriggerHeal}, `card trigger "heal" needs hook on_heal`},
		"on_heal without heal": {"function on_destroyed(ctx) end\nfunction on_heal(ctx, amount) end\n", []string{cards.TriggerDestroyed}, "script defines on_heal but the card lists no trigger for it"},
	} {
		t.Run(name, func(t *testing.T) {
			meta := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: tc.triggers}}}
			_, err := Load(writeScript(t, "s.lua", tc.src), meta, nil)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err %v, want %q", err, tc.want)
			}
		})
	}
	r, _ := loadTriggers(t, "function on_heal(ctx, amount) end\n", cards.TriggerHeal)
	if !r.Handles("probe") {
		t.Fatal("a heal card with on_heal is not handled")
	}
}
