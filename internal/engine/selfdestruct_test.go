package engine

import (
	"reflect"
	"testing"
)

// sdCard is a plain 5/5 card with the given self-destruct conditions.
func sdCard(id string, conds ...string) Card {
	return Card{ID: id, Name: id, ATK: 5, DEF: 5, SelfDestruct: conds}
}

// sdUnit puts an sdCard on the field with the given ATK/DEF and stance, summoned on turn 1.
func sdUnit(id string, atk, def int, st Stance, conds ...string) *Unit {
	c := sdCard(id, conds...)
	c.ATK, c.DEF = atk, def
	return &Unit{Card: c, Stance: st, SummonedTurn: 1}
}

// selfDestructs lists "<player>:<card id>(<condition>)" for every self_destruct event, in order.
func selfDestructs(evs []Event) []string {
	var out []string
	for _, e := range evs {
		if e.Type == EvSelfDestruct {
			out = append(out, string(rune('0'+e.Player))+":"+e.Card.ID+"("+e.Detail+")")
		}
	}
	return out
}

// hookFake handles every card; onDestroyed, onGraveyard, onKill, onActivate, onChoice and onTurnEnd, when
// set, run inside the hooks; options answers ChoiceOptions.
type hookFake struct {
	onDestroyed func(api EffectAPI, owner PlayerID, c Card)
	onGraveyard func(api EffectAPI, owner PlayerID, c Card)
	onKill      func(api EffectAPI, owner PlayerID, c Card)
	onActivate  func(api EffectAPI, owner PlayerID, c Card)
	onChoice    func(api EffectAPI, owner PlayerID, c Card, id string)
	onTurnEnd   func(api EffectAPI, owner PlayerID, c Card)
	options     []ChoiceOption
	// canTriggerChain and onTriggerChain run opp_effect traps (RUL-018); nil = never fires / no result.
	canTriggerChain func(api EffectAPI, owner PlayerID, c Card, ev LinkInfo) bool
	onTriggerChain  func(api EffectAPI, owner PlayerID, c Card, ev LinkInfo) ChainTrapResult
}

func (f *hookFake) CanTriggerChain(api EffectAPI, owner PlayerID, c Card, ev LinkInfo) bool {
	return f.canTriggerChain != nil && f.canTriggerChain(api, owner, c, ev)
}

func (f *hookFake) OnTriggerChain(api EffectAPI, owner PlayerID, c Card, ev LinkInfo) ChainTrapResult {
	if f.onTriggerChain == nil {
		return ChainTrapResult{}
	}
	return f.onTriggerChain(api, owner, c, ev)
}

func (f *hookFake) OnAttack(EffectAPI, PlayerID, Card) AttackMod { return AttackMod{} }
func (f *hookFake) OnCast(EffectAPI, PlayerID, Card)             {}
func (f *hookFake) OnTurnEnd(api EffectAPI, owner PlayerID, c Card) {
	if f.onTurnEnd != nil {
		f.onTurnEnd(api, owner, c)
	}
}

func (f *hookFake) Handles(string) bool { return true }
func (f *hookFake) OnDestroyed(api EffectAPI, owner PlayerID, c Card) {
	if f.onDestroyed != nil {
		f.onDestroyed(api, owner, c)
	}
}
func (f *hookFake) OnGraveyard(api EffectAPI, owner PlayerID, c Card) {
	if f.onGraveyard != nil {
		f.onGraveyard(api, owner, c)
	}
}
func (f *hookFake) OnKill(api EffectAPI, owner PlayerID, c Card) {
	if f.onKill != nil {
		f.onKill(api, owner, c)
	}
}
func (f *hookFake) OnActivate(api EffectAPI, owner PlayerID, c Card, _ string) {
	if f.onActivate != nil {
		f.onActivate(api, owner, c)
	}
}
func (f *hookFake) ChoiceOptions(EffectAPI, PlayerID, Card, string) []ChoiceOption { return f.options }
func (f *hookFake) OnChoice(api EffectAPI, owner PlayerID, c Card, _ string, id string) {
	if f.onChoice != nil {
		f.onChoice(api, owner, c, id)
	}
}

func TestAfterAttackSelfDestructs(t *testing.T) {
	// A surviving attacker goes after the battle: self_destruct, then destroy.
	g := effectDuel(t, nil, sdUnit("kamikaze", 7, 0, StanceAttack, SDAfterAttack), unit(1, 1, StanceDefense, 1))
	evs := mustApply(t, g, 0, "attack:0:0")
	if g.fields[0][0] != nil {
		t.Fatalf("attacker still on the field: %+v", g.fields[0][0])
	}
	if got := selfDestructs(evs); !reflect.DeepEqual(got, []string{"0:kamikaze(after_attack)"}) {
		t.Fatalf("self_destructs %v", got)
	}
	n := len(evs)
	if n < 2 || evs[n-2].Type != EvSelfDestruct || evs[n-1].Type != EvDestroy || evs[n-1].Card.ID != "kamikaze" {
		t.Fatalf("tail %v", typesOf(evs))
	}
	if len(g.discard[0]) != 1 || g.discard[0][0].ID != "kamikaze" {
		t.Fatalf("discard %+v", g.discard[0])
	}

	// A direct attack triggers it too.
	g = effectDuel(t, nil, sdUnit("kamikaze", 3, 0, StanceAttack, SDAfterAttack), nil)
	g.setField(1)
	evs = mustApply(t, g, 0, "attack:0:direct")
	if g.fields[0][0] != nil || g.hp[1] != g.rules.StartHP-3 {
		t.Fatalf("direct: field %+v hp %d", g.fields[0][0], g.hp[1])
	}
	if got := selfDestructs(evs); !reflect.DeepEqual(got, []string{"0:kamikaze(after_attack)"}) {
		t.Fatalf("direct: self_destructs %v", got)
	}

	// An attacker destroyed in the battle does not self-destruct.
	g = effectDuel(t, nil, sdUnit("kamikaze", 2, 0, StanceAttack, SDAfterAttack), unit(5, 0, StanceAttack, 1))
	evs = mustApply(t, g, 0, "attack:0:0")
	if got := selfDestructs(evs); got != nil {
		t.Fatalf("destroyed attacker: self_destructs %v", got)
	}
}

func TestTargetedSelfDestructs(t *testing.T) {
	g := effectDuel(t, nil, unit(7, 0, StanceAttack, 1), sdUnit("decoy", 1, 1, StanceAttack, SDTargeted))
	evs := mustApply(t, g, 0, "attack:0:0")
	if g.fields[1][0] != nil {
		t.Fatalf("target still on the field: %+v", g.fields[1][0])
	}
	if u := g.fields[0][0]; u == nil || !u.Attacked {
		t.Fatalf("attacker %+v, want on the field with Attacked", u)
	}
	for _, e := range evs {
		if e.Type == EvDamage {
			t.Fatalf("damage event %+v", e)
		}
	}
	if g.hp[0] != g.rules.StartHP || g.hp[1] != g.rules.StartHP {
		t.Fatalf("hp %v", g.hp)
	}
	if got := typesOf(evs, EvAttack, EvSelfDestruct, EvDestroy); !reflect.DeepEqual(got, []string{"attack", "self_destruct(targeted)", "destroy"}) {
		t.Fatalf("events %v", got)
	}
	if len(g.discard[1]) != 1 || g.discard[1][0].ID != "decoy" {
		t.Fatalf("discard %+v", g.discard[1])
	}
}

func TestTargetedAlsoAfterAttackGoesOnce(t *testing.T) {
	g := effectDuel(t, nil, sdUnit("kamikaze", 7, 0, StanceAttack, SDAfterAttack), sdUnit("decoy", 1, 1, StanceAttack, SDTargeted))
	evs := mustApply(t, g, 0, "attack:0:0")
	if got := selfDestructs(evs); !reflect.DeepEqual(got, []string{"1:decoy(targeted)", "0:kamikaze(after_attack)"}) {
		t.Fatalf("self_destructs %v", got)
	}
	if g.fields[0][0] != nil || g.fields[1][0] != nil {
		t.Fatalf("fields %+v %+v", g.fields[0][0], g.fields[1][0])
	}
}

func TestOwnTurnEnd(t *testing.T) {
	g := setup(t)
	hand := []Card{sdCard("mayfly", SDOwnTurnEnd)}
	for range g.rules.MaxHand + 1 {
		hand = append(hand, Card{ID: "filler", Name: "Filler", ATK: 1, DEF: 1})
	}
	g.hands[0] = hand
	mustApply(t, g, 0, "summon:0:0:attack")
	if g.fields[0][0] == nil {
		t.Fatal("mayfly not summoned")
	}
	evs := mustApply(t, g, 0, "end_turn")
	if g.fields[0][0] != nil {
		t.Fatalf("mayfly still on the field: %+v", g.fields[0][0])
	}
	if got := selfDestructs(evs); !reflect.DeepEqual(got, []string{"0:mayfly(own_turn_end)"}) {
		t.Fatalf("self_destructs %v", got)
	}
	if got := typesOf(evs, EvPhaseStart, EvSelfDestruct, EvDiscard); !reflect.DeepEqual(got, []string{"phase_start(end)", "self_destruct(own_turn_end)"}) {
		t.Fatalf("events %v", got)
	}
	if g.Phase() != PhaseEnd || !g.mustDiscard() || g.Turn() != 3 {
		t.Fatalf("phase %s mustDiscard %v turn %d, want End waiting for a discard", g.Phase(), g.mustDiscard(), g.Turn())
	}
}

func TestOpponentTurnEnd(t *testing.T) {
	g := setup(t)
	g.setField(0, sdUnit("guest", 1, 1, StanceDefense, SDOpponentTurnEnd))
	evs := mustApply(t, g, 0, "end_turn")
	if g.fields[0][0] == nil || selfDestructs(evs) != nil {
		t.Fatalf("gone at its owner's End phase: %v", selfDestructs(evs))
	}
	if g.Turn() != 4 || g.Actor() != 1 {
		t.Fatalf("turn %d actor %d", g.Turn(), g.Actor())
	}
	evs = mustApply(t, g, 1, "end_turn")
	if g.fields[0][0] != nil {
		t.Fatalf("still on the field after the opponent's End phase: %+v", g.fields[0][0])
	}
	if got := selfDestructs(evs); !reflect.DeepEqual(got, []string{"0:guest(opponent_turn_end)"}) {
		t.Fatalf("self_destructs %v", got)
	}
}

func TestHandEmptyOnLastCardSummon(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{sdCard("loner", SDHandEmpty)}
	evs := mustApply(t, g, 0, "summon:0:0:attack")
	if g.fields[0][0] != nil {
		t.Fatalf("loner still on the field: %+v", g.fields[0][0])
	}
	if got := typesOf(evs, EvSummon, EvSelfDestruct, EvDestroy); !reflect.DeepEqual(got, []string{"summon(attack)", "self_destruct(hand_empty)", "destroy"}) {
		t.Fatalf("events %v", got)
	}
}

func TestHandEmptySavedByStep5Draw(t *testing.T) {
	g := setup(t)
	g.effects = &hookFake{onGraveyard: func(api EffectAPI, owner PlayerID, c Card) {
		if c.ID == "goblin_g" {
			api.Draw(owner, 1)
		}
	}}
	loner := costCard("loner", 1, 0)
	loner.SelfDestruct = []string{SDHandEmpty}
	g.hands[0] = []Card{loner}
	g.setField(0, trigUnit("goblin_g", "graveyard", 1, 1))
	evs := mustApply(t, g, 0, "summon:0:0:attack:0")
	if u := g.fields[0][0]; u == nil || u.Card.ID != "loner" {
		t.Fatalf("slot 0 %+v, want loner kept", u)
	}
	if len(g.hands[0]) != 1 || selfDestructs(evs) != nil {
		t.Fatalf("hand %d self_destructs %v", len(g.hands[0]), selfDestructs(evs))
	}
}

func TestHandEmptySnapshot(t *testing.T) {
	g := setup(t)
	g.effects = &fakeEffects{} // a destroyed goblin_scout draws 1
	scout := goblin(1, 1, StanceAttack)
	scout.Card.SelfDestruct = []string{SDHandEmpty}
	g.setField(0, scout, sdUnit("loner", 1, 1, StanceAttack, SDHandEmpty))
	evs := mustApply(t, g, 0, "to_battle")
	if got := selfDestructs(evs); !reflect.DeepEqual(got, []string{"0:goblin_scout(hand_empty)", "0:loner(hand_empty)"}) {
		t.Fatalf("self_destructs %v", got)
	}
	if occupied(g, 0) != 0 || len(g.hands[0]) != 1 {
		t.Fatalf("occupied %d hand %d", occupied(g, 0), len(g.hands[0]))
	}
}

func TestEndPhaseWaitsForSelfDestructDecision(t *testing.T) {
	for _, tc := range []struct {
		cond  string
		owner PlayerID
	}{{SDOwnTurnEnd, 0}, {SDOpponentTurnEnd, 1}} {
		t.Run(tc.cond, func(t *testing.T) {
			g := setup(t)
			g.effects = &slimeFake{}
			s := slimeUnit(2, 2, StanceDefense)
			s.Card.SelfDestruct = []string{tc.cond}
			g.setField(tc.owner, s)
			evs := mustApply(t, g, 0, "end_turn")
			if got := selfDestructs(evs); len(got) != 1 {
				t.Fatalf("self_destructs %v", got)
			}
			if g.Turn() != 3 || g.Phase() != PhaseEnd {
				t.Fatalf("turn %d phase %s, want paused End on turn 3", g.Turn(), g.Phase())
			}
			if g.decision == nil || g.decision.Decider != tc.owner || g.Actor() != tc.owner {
				t.Fatalf("decision %+v actor %d, want decider %d", g.decision, g.Actor(), tc.owner)
			}
			mustApply(t, g, tc.owner, "choose:skip")
			if g.Turn() != 4 || g.current != 1 {
				t.Fatalf("turn %d current %d after the answer", g.Turn(), g.current)
			}
		})
	}
}

func TestSelfDestructOrder(t *testing.T) {
	g := setup(t)
	g.setField(0, sdUnit("a0", 1, 1, StanceAttack, SDOwnTurnEnd), nil, sdUnit("a2", 1, 1, StanceAttack, SDOwnTurnEnd))
	g.setField(1, nil, sdUnit("b1", 1, 1, StanceAttack, SDOpponentTurnEnd))
	evs := mustApply(t, g, 0, "end_turn")
	want := []string{"0:a0(own_turn_end)", "0:a2(own_turn_end)", "1:b1(opponent_turn_end)"}
	if got := selfDestructs(evs); !reflect.DeepEqual(got, want) {
		t.Fatalf("self_destructs %v, want %v", got, want)
	}
}

func TestSelfDestructStopsOnGameOver(t *testing.T) {
	g := setup(t)
	g.effects = &hookFake{onDestroyed: func(_ EffectAPI, _ PlayerID, c Card) {
		if c.ID == "doom" {
			g.ForceGameOverForTest(1)
		}
	}}
	doom := sdUnit("doom", 1, 1, StanceAttack, SDOwnTurnEnd)
	doom.Card.Effects = []Effect{{Trigger: "destroyed"}}
	g.setField(0, doom, sdUnit("next", 1, 1, StanceAttack, SDOwnTurnEnd))
	g.setField(1, sdUnit("guest", 1, 1, StanceAttack, SDOpponentTurnEnd))
	evs := mustApply(t, g, 0, "end_turn")
	if got := selfDestructs(evs); !reflect.DeepEqual(got, []string{"0:doom(own_turn_end)"}) {
		t.Fatalf("self_destructs %v", got)
	}
	if g.fields[0][1] == nil || g.fields[1][0] == nil {
		t.Fatalf("remaining monsters gone: %+v %+v", g.fields[0][1], g.fields[1][0])
	}
	if g.Turn() != 3 {
		t.Fatalf("turn %d, want 3", g.Turn())
	}
}
