package engine

import (
	"reflect"
	"slices"
	"testing"
)

// orderFake handles the ids in handles and runs the hook funcs that are set.
type orderFake struct {
	handles   map[string]bool
	activate  func(api EffectAPI, card Card)
	destroyed func(api EffectAPI, card Card)
	graveyard func(api EffectAPI, card Card)
	equip     func(api EffectAPI, card Card)
	heal      func(api EffectAPI, card Card, amount int)
	attack    func(api EffectAPI, card Card) AttackMod
}

var (
	_ HealEffects  = (*orderFake)(nil)
	_ EquipEffects = (*orderFake)(nil)
)

func newOrderFake(ids ...string) *orderFake {
	f := &orderFake{handles: map[string]bool{}}
	for _, id := range ids {
		f.handles[id] = true
	}
	return f
}

func (f *orderFake) Handles(id string) bool { return f.handles[id] }
func (f *orderFake) OnDestroyed(api EffectAPI, _ PlayerID, c Card) {
	if f.destroyed != nil {
		f.destroyed(api, c)
	}
}
func (f *orderFake) OnGraveyard(api EffectAPI, _ PlayerID, c Card) {
	if f.graveyard != nil {
		f.graveyard(api, c)
	}
}
func (f *orderFake) OnKill(EffectAPI, PlayerID, Card) {}
func (f *orderFake) OnActivate(api EffectAPI, _ PlayerID, c Card, _ string) {
	if f.activate != nil {
		f.activate(api, c)
	}
}
func (f *orderFake) ChoiceOptions(EffectAPI, PlayerID, Card, string) []ChoiceOption { return nil }
func (f *orderFake) OnChoice(EffectAPI, PlayerID, Card, string, string)             {}
func (f *orderFake) OnTurnEnd(EffectAPI, PlayerID, Card)                            {}
func (f *orderFake) OnAttack(api EffectAPI, _ PlayerID, c Card) AttackMod {
	if f.attack != nil {
		return f.attack(api, c)
	}
	return AttackMod{}
}
func (f *orderFake) OnCast(EffectAPI, PlayerID, Card) {}
func (f *orderFake) OnHeal(api EffectAPI, _ PlayerID, c Card, amount int) {
	if f.heal != nil {
		f.heal(api, c, amount)
	}
}
func (f *orderFake) OnEquipDestroyed(api EffectAPI, _ PlayerID, c Card) {
	if f.equip != nil {
		f.equip(api, c)
	}
}

func effUnit(id string, atk, def int, triggers ...string) *Unit {
	c := Card{ID: id, Name: id, ATK: atk, DEF: def}
	for _, t := range triggers {
		c.Effects = append(c.Effects, Effect{Trigger: t, Text: "x"})
	}
	return &Unit{Card: c, Stance: StanceAttack, SummonedTurn: 1}
}

func TestAdvanceStopsOnDecisionAndResumes(t *testing.T) {
	g := setup(t)
	var ran []string
	g.pending = []step{
		func(*Game) { ran = append(ran, "a") },
		func(g *Game) { ran = append(ran, "b"); g.decision = &Decision{Decider: 0} },
		func(*Game) { ran = append(ran, "c") },
	}
	g.advance()
	if !slices.Equal(ran, []string{"a", "b"}) || len(g.pending) != 1 {
		t.Fatalf("ran %v pending %d, want a, b and c left", ran, len(g.pending))
	}
	g.decision = nil
	g.advance()
	g.advance()
	if !slices.Equal(ran, []string{"a", "b", "c"}) || len(g.pending) != 0 {
		t.Fatalf("ran %v pending %d, want c once", ran, len(g.pending))
	}
}

func TestTriggersRaisedInAChainGoFirst(t *testing.T) {
	g := setup(t)
	var order []string
	mk := func(name string, inner ...*link) *link {
		return &link{kind: linkTrigger, slot: -1, zone: -1, resolve: func(g *Game) {
			order = append(order, name)
			for _, l := range inner {
				g.raise(l)
			}
		}}
	}
	s1 := mk("S1")
	r1, r2 := mk("R1", s1), mk("R2")
	g.raise(mk("T1", r1, r2))
	g.raise(mk("T2"))
	g.then(stepCheckpoint)
	g.advance()
	if want := []string{"T1", "R1", "S1", "R2", "T2"}; !slices.Equal(order, want) {
		t.Fatalf("order %v, want %v", order, want)
	}
	if len(g.triggers) != 0 || len(g.chain) != 0 || g.collect != nil || len(g.pending) != 0 {
		t.Fatalf("left: triggers %d chain %d collect %v pending %d", len(g.triggers), len(g.chain), g.collect, len(g.pending))
	}
}

// OC1: a hook finishes before the triggers it caused.
func TestHookFinishesBeforeItsTriggers(t *testing.T) {
	g := setup(t)
	f := newOrderFake("act", "ht")
	f.activate = func(api EffectAPI, _ Card) {
		api.Heal(2)
		api.Draw(0, 1)
	}
	g.effects = f
	g.setField(0, effUnit("act", 1, 1, TriggerPerTurn), effUnit("ht", 1, 1, TriggerHeal))
	g.hp[0] = 20
	evs := mustApply(t, g, 0, "activate:field:0")
	got := typesOf(evs, EvActivate, EvEffect, EvHeal, EvDraw)
	if want := []string{"activate", "effect(per_turn)", "heal", "draw", "effect(heal)"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
}

// OC5: a destroyed monster and its equips finish moving before any of their effects run.
func TestDestroyMovesCardBeforeEffects(t *testing.T) {
	victim := effUnit("victim", 0, 1, "destroyed", "graveyard")
	victim.Stance = StanceDefense
	f := newOrderFake("victim", "eq")
	g := effectDuel(t, f, unit(9, 9, StanceAttack, 1), victim)
	g.spells[1][0] = &SpellSlot{Card: seedCard("eq"), EquipTo: 0}
	inGrave := func(where string) {
		d := g.discard[1]
		if len(d) == 0 || d[len(d)-1].ID != "victim" {
			t.Errorf("%s: victim not last in the graveyard: %v", where, d)
		}
	}
	f.equip = func(EffectAPI, Card) { inGrave("equip_destroyed") }
	f.destroyed = func(EffectAPI, Card) { inGrave("destroyed") }
	evs := mustApply(t, g, 0, "attack:0:0")
	var got []string
	for _, e := range evs {
		switch e.Type {
		case EvDestroy:
			got = append(got, "destroy:"+e.Card.ID+":"+e.Zone)
		case EvEffect:
			got = append(got, "effect:"+e.Card.ID+":"+e.Detail)
		}
	}
	want := []string{"destroy:victim:", "destroy:eq:0", "effect:eq:equip_destroyed", "effect:victim:destroyed", "effect:victim:graveyard"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
}

// OC3: in a tie both monsters leave before either's effects; the defender's resolve first.
func TestTieBothLeaveBeforeEffects(t *testing.T) {
	f := newOrderFake("atk", "def")
	g := effectDuel(t, f, effUnit("atk", 4, 0, "destroyed"), effUnit("def", 4, 0, "destroyed"))
	var order []string
	f.destroyed = func(_ EffectAPI, c Card) {
		order = append(order, c.ID)
		if c.ID == "def" && g.fields[0][0] != nil {
			t.Error("attacker still on the field while the defender's Bị phá runs")
		}
	}
	mustApply(t, g, 0, "attack:0:0")
	if !slices.Equal(order, []string{"def", "atk"}) {
		t.Fatalf("order %v, want def then atk", order)
	}
}

// OC4 / Ruling 5: the Khi tấn công modifier rides on its effect event, which follows the attack
// event, and the battle uses it.
func TestAttackModOnEffectEvent(t *testing.T) {
	f := newOrderFake("dk")
	f.attack = func(EffectAPI, Card) AttackMod { return AttackMod{TargetATK: -2, TargetDEF: -2} }
	g := effectDuel(t, f, effUnit("dk", 4, 4, TriggerAttack), unit(5, 5, StanceAttack, 1))
	evs := mustApply(t, g, 0, "attack:0:0")
	ai := slices.IndexFunc(evs, func(e Event) bool { return e.Type == EvAttack })
	if ai < 0 || ai+1 >= len(evs) {
		t.Fatalf("no attack event: %v", typesOf(evs))
	}
	if evs[ai].Mod != "" {
		t.Fatalf("attack event carries mod %q", evs[ai].Mod)
	}
	if e := evs[ai+1]; e.Type != EvEffect || e.Detail != TriggerAttack || e.Mod != "-2/-2" {
		t.Fatalf("after attack: %+v, want effect(attack) with mod -2/-2", e)
	}
	// 4 against 5-2 = 3: the defender is destroyed and takes 1.
	if g.hp[1] != g.rules.StartHP-1 || g.fields[1][0] != nil {
		t.Fatalf("hp %d defender %v, want the -2 ATK applied", g.hp[1], g.fields[1][0])
	}
}

func TestDiscardGraveyardDrainsBeforeTurnPasses(t *testing.T) {
	g := setup(t)
	f := newOrderFake("gy")
	f.graveyard = func(api EffectAPI, _ Card) { api.Draw(0, 1) }
	g.effects = f
	g.forcePhase(PhaseMain2)
	gy := Card{ID: "gy", Name: "gy", ATK: 1, DEF: 1, Effects: []Effect{{Trigger: "graveyard", Text: "x"}}}
	g.hands[0] = []Card{gy}
	for len(g.hands[0]) <= g.rules.MaxHand {
		g.hands[0] = append(g.hands[0], Card{ID: "x", Name: "x", ATK: 1, DEF: 1})
	}
	turn := g.turn
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 0, "discard:0")
	if g.turn != turn || g.phase != PhaseEnd || len(g.hands[0]) != g.rules.MaxHand+1 {
		t.Fatalf("turn %d phase %s hand %d, want the turn held for another discard", g.turn, g.phase, len(g.hands[0]))
	}
	if !hasPrefixID(g, 0, "discard:") {
		t.Fatal("discard not legal again")
	}
}

// TestHandEmptyCheckAfterSummonWindow (RUL-018 Order change 6): the end-of-action hand_empty
// check is a step of the action, so it runs once the action's window has been answered, after
// the summon's own Khi được Triệu hồi thường, never while the window is open.
func TestHandEmptyCheckAfterSummonWindow(t *testing.T) {
	g, f := summonTrapGame(t, true, "")
	last := pup()
	last.SelfDestruct = []string{SDHandEmpty}
	g.hands[0] = []Card{last}
	evs := mustApply(t, g, 0, "summon:0:0:attack")
	if g.decision == nil || g.decision.Window != trapWindow {
		t.Fatalf("decision %+v, want the summon trap window", g.decision)
	}
	if got := typesOf(evs, EvSelfDestruct, EvDestroy); len(got) != 0 {
		t.Fatalf("while the window is open: %v", got)
	}
	evs = mustApply(t, g, 1, "choose:skip")
	got := typesOf(evs, EvEffect, EvSelfDestruct, EvDestroy)
	if want := []string{"effect(summoned)", "self_destruct(hand_empty)", "destroy"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("after the answer %v, want %v", got, want)
	}
	if !slices.Equal(f.summoned, []string{"pup"}) || g.fields[0][0] != nil {
		t.Fatalf("summoned %v field %+v", f.summoned, g.fields[0][0])
	}
}
