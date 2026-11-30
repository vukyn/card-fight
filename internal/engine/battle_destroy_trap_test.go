package engine

import (
	"reflect"
	"slices"
	"testing"
)

// EFX-064: a trap window when an own monster is destroyed in battle, and trap results that destroy
// a monster by effect.

// battleDestroyFake is a castFake that runs ally_battle_destroyed traps: its gate answers gate and
// OnTriggerBattleDestroyed returns destroyKiller. It records the infos it saw and, in order, the
// trap, Bị phá, Xuống mộ and Tiêu diệt calls ("trap", "destroyed:<id>", "graveyard:<id>",
// "kill:<id>").
type battleDestroyFake struct {
	*castFake
	gate          bool
	destroyKiller bool
	gates, fires  []BattleDestroyInfo
	order         []string
}

func (f *battleDestroyFake) CanTriggerBattleDestroyed(_ EffectAPI, _ PlayerID, _ Card, ev BattleDestroyInfo) bool {
	f.gates = append(f.gates, ev)
	return f.gate
}

func (f *battleDestroyFake) OnTriggerBattleDestroyed(_ EffectAPI, _ PlayerID, _ Card, ev BattleDestroyInfo) BattleDestroyResult {
	f.fires = append(f.fires, ev)
	f.order = append(f.order, "trap")
	return BattleDestroyResult{DestroyKiller: f.destroyKiller}
}

func (f *battleDestroyFake) OnDestroyed(_ EffectAPI, _ PlayerID, c Card) {
	f.order = append(f.order, "destroyed:"+c.ID)
}

func (f *battleDestroyFake) OnGraveyard(_ EffectAPI, _ PlayerID, c Card) {
	f.order = append(f.order, "graveyard:"+c.ID)
}

func (f *battleDestroyFake) OnKill(_ EffectAPI, _ PlayerID, c Card) {
	f.order = append(f.order, "kill:"+c.ID)
}

func promiseCard() Card {
	return Card{ID: "promise", Name: "Promise", Type: CardTypeTrap, Faction: "lac_hong", Effects: []Effect{{Trigger: TriggerAllyBattleDestroyed, Text: "x"}}}
}

// bdMonster is an attack-stance monster with Bị phá and Tiêu diệt effects.
func bdMonster(id string, atk, def int) *Unit {
	return &Unit{Card: Card{ID: id, Name: id, ATK: atk, DEF: def, Faction: "goblin", Effects: []Effect{{Trigger: "destroyed", Text: "x"}, {Trigger: "kill", Text: "x"}}}, Stance: StanceAttack, SummonedTurn: 1}
}

// battleDestroyGame is player 0's battle phase on turn 3: player 0 has an 8/1 Striker in slot 0,
// player 1 a 3/3 Victim in attack stance in slot 1 and Promise set face down in zone 0 on turn 2.
func battleDestroyGame(t *testing.T, gate, destroyKiller bool) (*Game, *battleDestroyFake) {
	t.Helper()
	g := setup(t)
	f := &battleDestroyFake{castFake: newCastFake("promise", "striker", "victim", "weak", "brute"), gate: gate, destroyKiller: destroyKiller}
	g.effects = f
	g.setField(0, bdMonster("striker", 8, 1))
	g.setField(1, nil, bdMonster("victim", 3, 3))
	g.spells[1][0] = &SpellSlot{Card: promiseCard(), EquipTo: -1, FaceDown: true, SetTurn: 2}
	g.forcePhase(PhaseBattle)
	return g, f
}

// ownTurnGame is player 0's battle phase on turn 3: player 0 has a 3/3 Weak in slot 0, a second
// attacker in slot 1 and Promise set in zone 0 on turn 2; player 1 an 8/1 Brute in attack stance.
func ownTurnGame(t *testing.T, gate, destroyKiller bool) (*Game, *battleDestroyFake) {
	t.Helper()
	g := setup(t)
	f := &battleDestroyFake{castFake: newCastFake("promise", "weak", "brute"), gate: gate, destroyKiller: destroyKiller}
	g.effects = f
	g.setField(0, bdMonster("weak", 3, 3), named("other"))
	g.setField(1, bdMonster("brute", 8, 1))
	g.spells[0][0] = &SpellSlot{Card: promiseCard(), EquipTo: -1, FaceDown: true, SetTurn: 2}
	g.forcePhase(PhaseBattle)
	return g, f
}

func TestBattleDestroyWindowOpensForDefenderOwner(t *testing.T) {
	g, f := battleDestroyGame(t, true, true)
	evs := apply(t, g, 0, "attack:0:1")
	last := evs[len(evs)-1]
	if last.Type != EvDecision || last.Player != 1 || last.Detail != "open" || last.Trigger != TriggerAllyBattleDestroyed || last.Card == nil || !reflect.DeepEqual(*last.Card, blankTrap()) {
		t.Fatalf("last event %+v", last)
	}
	if len(eventsOf(evs, EvDamage)) != 1 || len(eventsOf(evs, EvDestroy)) != 1 || len(eventsOf(evs, EvDeclare)) != 0 {
		t.Fatalf("events %+v", evs)
	}
	d := g.decision
	if d == nil || d.Decider != 1 || d.Window != "trap" || !d.Private || d.Trigger != TriggerAllyBattleDestroyed {
		t.Fatalf("decision %+v", d)
	}
	if want := []ChoiceOption{{ID: "trap:0", Label: "Promise", LabelEN: "Promise"}, {ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}; !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("options %+v", d.Options)
	}
	if g.fields[1][1] != nil || len(g.discard[1]) != 1 || g.discard[1][0].ID != "victim" {
		t.Fatalf("the victim is not in the graveyard: field %+v discard %+v", g.fields[1][1], g.discard[1])
	}
	if len(f.order) != 0 {
		t.Fatalf("effects ran before the window: %v", f.order)
	}
	want := BattleDestroyInfo{
		Destroyed: AttackSide{Slot: 1, ID: "victim", Name: "victim", Faction: "goblin"},
		Killer:    AttackSide{Slot: 0, ID: "striker", Name: "striker", Faction: "goblin", ATK: 8},
	}
	if len(f.gates) != 1 || f.gates[0] != want {
		t.Fatalf("gate saw %+v", f.gates)
	}
	if len(g.LegalActions(0)) != 0 {
		t.Fatalf("the attacker can act: %v", g.LegalActions(0))
	}
}

func TestBattleDestroyWindowOpensInOwnTurnForDeadAttacker(t *testing.T) {
	g, f := ownTurnGame(t, true, false)
	apply(t, g, 0, "attack:0:0")
	d := g.decision
	if d == nil || d.Decider != 0 || d.Trigger != TriggerAllyBattleDestroyed || !d.Private {
		t.Fatalf("decision %+v", d)
	}
	want := BattleDestroyInfo{
		Destroyed: AttackSide{Slot: 0, ID: "weak", Name: "weak", Faction: "goblin"},
		Killer:    AttackSide{Slot: 0, ID: "brute", Name: "brute", Faction: "goblin", ATK: 8},
	}
	if len(f.gates) != 1 || f.gates[0] != want {
		t.Fatalf("gate saw %+v", f.gates)
	}
	if !hasActionID(g, 0, "choose:trap:0") || len(g.LegalActions(1)) != 0 {
		t.Fatalf("legal 0 %v legal 1 %v", g.LegalActions(0), g.LegalActions(1))
	}
}

func TestBattleDestroyNoWindowOnTie(t *testing.T) {
	g, f := battleDestroyGame(t, true, true)
	g.fields[0][0] = bdMonster("striker", 3, 3)
	apply(t, g, 0, "attack:0:1")
	if g.decision != nil || len(f.gates) != 0 {
		t.Fatalf("decision %+v gates %v", g.decision, f.gates)
	}
	if g.fields[0][0] != nil || g.fields[1][1] != nil {
		t.Fatal("a tie left a monster")
	}
}

func TestBattleDestroyTieWithSaveOpensForTheDead(t *testing.T) {
	g, f := battleDestroyGame(t, true, true)
	g.fields[0][0] = bdMonster("striker", 3, 3)
	g.fields[1][1].Card.Undying = 1 // the victim survives the tie; the striker does not
	g.spells[1][0] = nil
	g.spells[0][0] = &SpellSlot{Card: promiseCard(), EquipTo: -1, FaceDown: true, SetTurn: 2}
	apply(t, g, 0, "attack:0:1")
	if d := g.decision; d == nil || d.Decider != 0 || len(f.gates) != 1 || f.gates[0].Killer.ID != "victim" {
		t.Fatalf("decision %+v gates %+v", d, f.gates)
	}
}

func TestBattleDestroyNoWindowOnUndyingSave(t *testing.T) {
	g, f := battleDestroyGame(t, true, true)
	g.fields[1][1].Card.Undying = 1
	apply(t, g, 0, "attack:0:1")
	if g.decision != nil || len(f.gates) != 0 || g.fields[1][1] == nil {
		t.Fatalf("decision %+v gates %v", g.decision, f.gates)
	}
}

func TestBattleDestroyNoWindowOnLethalDamage(t *testing.T) {
	g, f := battleDestroyGame(t, true, true)
	g.hp[1] = 5
	apply(t, g, 0, "attack:0:1")
	if !g.over || g.decision != nil || len(f.gates) != 0 {
		t.Fatalf("over %v decision %+v gates %v", g.over, g.decision, f.gates)
	}
}

func TestBattleDestroyNoWindowInSetTurn(t *testing.T) {
	g, f := battleDestroyGame(t, true, true)
	g.spells[1][0].SetTurn = 3
	apply(t, g, 0, "attack:0:1")
	if g.decision != nil || len(f.gates) != 0 {
		t.Fatalf("decision %+v gates %v", g.decision, f.gates)
	}
	if !slices.Equal(f.order, []string{"destroyed:victim", "kill:striker"}) {
		t.Fatalf("order %v", f.order)
	}
	// A closed gate opens nothing either.
	g2, f2 := battleDestroyGame(t, false, true)
	apply(t, g2, 0, "attack:0:1")
	if g2.decision != nil || len(f2.gates) != 1 {
		t.Fatalf("closed gate: decision %+v gates %v", g2.decision, f2.gates)
	}
}

func TestBattleDestroyTrapRunsBeforeBiPha(t *testing.T) {
	g, f := battleDestroyGame(t, true, true)
	apply(t, g, 0, "attack:0:1")
	evs := apply(t, g, 1, "choose:trap:0")
	var got []string
	for _, e := range evs {
		switch e.Type {
		case EvTrap, EvDestroy:
			got = append(got, string(e.Type)+":"+e.Card.ID)
		case EvEffect:
			got = append(got, "effect:"+e.Card.ID+":"+e.Detail)
		}
	}
	want := []string{"trap:promise", "effect:promise:" + TriggerAllyBattleDestroyed, "destroy:striker", "effect:striker:destroyed", "effect:victim:destroyed"}
	if !slices.Equal(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
	if !slices.Equal(f.order, []string{"trap", "destroyed:striker", "destroyed:victim"}) {
		t.Fatalf("order %v (the dead killer's Tiêu diệt must not run)", f.order)
	}
	if g.spells[1][0] != nil || g.fields[0][0] != nil {
		t.Fatalf("trap zone %+v killer slot %+v", g.spells[1][0], g.fields[0][0])
	}
	if ids := []string{g.discard[1][0].ID, g.discard[1][1].ID}; !slices.Equal(ids, []string{"victim", "promise"}) {
		t.Fatalf("graveyard %v", ids)
	}
	if len(f.fires) != 1 || f.fires[0].Killer.ID != "striker" {
		t.Fatalf("fires %+v", f.fires)
	}
}

func TestBattleDestroyKillerByEffect(t *testing.T) {
	g, _ := battleDestroyGame(t, true, true)
	g.fields[0][0].Card.Undying = 1 // Bất tử never saves from an effect destroy
	apply(t, g, 0, "attack:0:1")
	evs := apply(t, g, 1, "choose:trap:0")
	if g.fields[0][0] != nil || len(eventsOf(evs, EvProtect)) != 0 {
		t.Fatalf("killer %+v events %+v", g.fields[0][0], evs)
	}
	if len(g.discard[0]) != 1 || g.discard[0][0].ID != "striker" {
		t.Fatalf("graveyard %+v", g.discard[0])
	}
}

func TestBattleDestroyKillerWarded(t *testing.T) {
	g, f := battleDestroyGame(t, true, true)
	g.spells[0][0] = &SpellSlot{Card: wardEquip(), EquipTo: 0}
	apply(t, g, 0, "attack:0:1")
	evs := apply(t, g, 1, "choose:trap:0")
	if w := eventsOf(evs, EvWard); len(w) != 1 || w[0].Card.ID != "striker" {
		t.Fatalf("ward events %+v", w)
	}
	if g.fields[0][0] == nil || g.spells[1][0] != nil {
		t.Fatalf("killer %+v trap zone %+v", g.fields[0][0], g.spells[1][0])
	}
	if !slices.Equal(f.order, []string{"trap", "destroyed:victim", "kill:striker"}) {
		t.Fatalf("order %v", f.order)
	}
}

func TestBattleDestroySkipContinuesTurn(t *testing.T) {
	g, f := ownTurnGame(t, true, true)
	apply(t, g, 0, "attack:0:0")
	apply(t, g, 0, "choose:skip")
	if g.decision != nil || g.phase != PhaseBattle || g.current != 0 {
		t.Fatalf("decision %+v phase %s current %d", g.decision, g.phase, g.current)
	}
	if !slices.Equal(f.order, []string{"destroyed:weak"}) {
		t.Fatalf("order %v", f.order)
	}
	if len(f.fires) != 0 || g.spells[0][0] == nil {
		t.Fatalf("skipped trap fired %v or left %+v", f.fires, g.spells[0][0])
	}
	if !hasActionID(g, 0, "attack:1:0") || !hasActionID(g, 0, "end_turn") {
		t.Fatalf("battle actions gone: %v", g.LegalActions(0))
	}
}

func TestBattleDestroyWindowPrivate(t *testing.T) {
	g, _ := battleDestroyGame(t, true, true)
	apply(t, g, 0, "attack:0:1")
	other := g.View(0).Decision
	if other == nil || len(other.Options) != 0 || !reflect.DeepEqual(other.Card, blankTrap()) || other.Decider != 1 {
		t.Fatalf("attacker's view %+v", other)
	}
	own := g.View(1).Decision
	if own == nil || len(own.Options) != 2 {
		t.Fatalf("owner's view %+v", own)
	}
	for _, e := range ViewEvents(g.log, 0) {
		if e.Card != nil && e.Card.ID == "promise" {
			t.Fatalf("the trap leaked to the other seat: %+v", e)
		}
	}
}

func TestTrapDestroyAttacker(t *testing.T) {
	g, f := trapGame(t, true, 0)
	f.destroyAttacker = true
	apply(t, g, 0, "attack:0:1")
	evs := apply(t, g, 1, "choose:trap:0")
	if len(eventsOf(evs, EvAttack)) != 0 || len(eventsOf(evs, EvDamage)) != 0 {
		t.Fatalf("the attack resolved: %+v", evs)
	}
	if d := monsterDestroys(evs); !slices.Equal(d, []string{"0:striker"}) {
		t.Fatalf("destroys %v", d)
	}
	if g.fields[0][0] != nil || g.fields[1][1] == nil || g.spells[1][0] != nil {
		t.Fatalf("attacker %+v wall %+v trap %+v", g.fields[0][0], g.fields[1][1], g.spells[1][0])
	}
}

func TestTrapDestroyAttackerWithCancel(t *testing.T) {
	g, f := trapGame(t, true, 0)
	f.destroyAttacker, f.cancel, f.stance = true, true, StanceDefense
	apply(t, g, 0, "attack:0:1")
	evs := apply(t, g, 1, "choose:trap:0")
	var got []EventType
	for _, e := range evs {
		if e.Type == EvAttackCancel || e.Type == EvDestroy || e.Type == EvAttack {
			got = append(got, e.Type)
		}
	}
	if !slices.Equal(got, []EventType{EvAttackCancel, EvDestroy}) {
		t.Fatalf("events %v", got)
	}
	if g.fields[0][0] != nil {
		t.Fatal("the attacker stayed")
	}
}

func TestTrapDestroyAttackerInvalidCombos(t *testing.T) {
	for name, set := range map[string]func(f *trapFake){
		"attacker_atk": func(f *trapFake) { f.mod = -3 },
		"redirect":     func(f *trapFake) { f.redirect = []int{0} },
		"target_def":   func(f *trapFake) { f.targetDEF = 3 },
	} {
		t.Run(name, func(t *testing.T) {
			g, f := trapGame(t, true, 0)
			g.fields[1][0] = named("spare")
			f.destroyAttacker = true
			set(f)
			apply(t, g, 0, "attack:0:1")
			evs := apply(t, g, 1, "choose:trap:0")
			if g.fields[0][0] == nil || g.fields[0][0].Card.ID != "striker" {
				t.Fatal("an invalid result destroyed the attacker")
			}
			a := eventsOf(evs, EvAttack)
			if len(a) != 1 || a[0].AttackerMod != 0 || a[0].Target == nil || a[0].Target.ID != "wall" {
				t.Fatalf("attack %+v, want the plain attack on the wall", a)
			}
		})
	}
}

func TestAttackSideFlying(t *testing.T) {
	g, f := trapGame(t, true, 0)
	g.fields[0][0].Card.Flying = true
	apply(t, g, 0, "attack:0:1")
	if len(f.gates) != 1 || !f.gates[0].Attacker.Flying {
		t.Fatalf("gate saw %+v", f.gates)
	}
	g2, f2 := trapGame(t, true, 0)
	apply(t, g2, 0, "attack:0:1")
	if len(f2.gates) != 1 || f2.gates[0].Attacker.Flying {
		t.Fatalf("non-flying gate saw %+v", f2.gates)
	}
}

// negatingBattleDestroyFake also runs opp_effect traps: every one may answer any link and negates it.
type negatingBattleDestroyFake struct {
	*battleDestroyFake
	answered []LinkInfo
}

func (f *negatingBattleDestroyFake) CanTriggerChain(EffectAPI, PlayerID, Card, LinkInfo) bool {
	return true
}

func (f *negatingBattleDestroyFake) OnTriggerChain(_ EffectAPI, _ PlayerID, _ Card, ev LinkInfo) ChainTrapResult {
	f.answered = append(f.answered, ev)
	return ChainTrapResult{Negate: true}
}

func TestBattleDestroyTrapLinkCanBeNegated(t *testing.T) {
	g, inner := battleDestroyGame(t, true, true)
	inner.handled["rune"] = true
	f := &negatingBattleDestroyFake{battleDestroyFake: inner}
	g.effects = f
	g.spells[0][1] = &SpellSlot{Card: Card{ID: "rune", Name: "Rune", Type: CardTypeTrap, Effects: []Effect{{Trigger: TriggerOppEffect, Text: "x"}}}, EquipTo: -1, FaceDown: true, SetTurn: 2}
	apply(t, g, 0, "attack:0:1")
	apply(t, g, 1, "choose:trap:0")
	if d := g.decision; d == nil || d.Decider != 0 || d.Window != chainWindow {
		t.Fatalf("chain window %+v", d)
	}
	evs := apply(t, g, 0, "choose:trap:1")
	if len(f.answered) != 1 || f.answered[0].Kind != "trap" || f.answered[0].Trigger != TriggerAllyBattleDestroyed || f.answered[0].Card.ID != "promise" {
		t.Fatalf("answered %+v", f.answered)
	}
	if len(eventsOf(evs, EvNegate)) != 1 || len(inner.fires) != 0 {
		t.Fatalf("negate events %+v fires %v", eventsOf(evs, EvNegate), inner.fires)
	}
	if g.fields[0][0] == nil || g.spells[1][0] != nil {
		t.Fatalf("killer %+v promise zone %+v", g.fields[0][0], g.spells[1][0])
	}
	if !slices.Equal(inner.order, []string{"destroyed:victim", "kill:striker"}) {
		t.Fatalf("order %v", inner.order)
	}
}

// withGraveyard adds a Xuống mộ effect to u's card.
func withGraveyard(u *Unit) *Unit {
	u.Card.Effects = append(u.Card.Effects, Effect{Trigger: "graveyard", Text: "x"})
	return u
}

func TestBattleDestroyTrapXuongMoOrder(t *testing.T) {
	g, f := battleDestroyGame(t, true, true)
	withGraveyard(g.fields[0][0])
	withGraveyard(g.fields[1][1])
	apply(t, g, 0, "attack:0:1")
	apply(t, g, 1, "choose:trap:0")
	want := []string{"trap", "destroyed:striker", "graveyard:striker", "destroyed:victim", "graveyard:victim"}
	if !slices.Equal(f.order, want) {
		t.Fatalf("order %v, want %v", f.order, want)
	}
}

func TestBattleDestroyMirrorTieWithSaveOpensForDefender(t *testing.T) {
	g, f := battleDestroyGame(t, true, true)
	g.fields[0][0] = bdMonster("striker", 3, 3)
	g.fields[0][0].Card.Undying = 1 // the attacker survives the tie; the victim does not
	apply(t, g, 0, "attack:0:1")
	if d := g.decision; d == nil || d.Decider != 1 || len(f.gates) != 1 || f.gates[0].Killer.ID != "striker" || f.gates[0].Destroyed.ID != "victim" {
		t.Fatalf("decision %+v gates %+v", d, f.gates)
	}
}

func TestTrapDestroyAttackerWarded(t *testing.T) {
	g, f := trapGame(t, true, 0)
	f.destroyAttacker = true
	g.spells[0][0] = &SpellSlot{Card: wardEquip(), EquipTo: 0}
	apply(t, g, 0, "attack:0:1")
	evs := apply(t, g, 1, "choose:trap:0")
	if w := eventsOf(evs, EvWard); len(w) != 1 || w[0].Card.ID != "striker" {
		t.Fatalf("ward events %+v", w)
	}
	if g.fields[0][0] == nil || g.spells[1][0] != nil {
		t.Fatalf("attacker %+v trap zone %+v", g.fields[0][0], g.spells[1][0])
	}
	if a := eventsOf(evs, EvAttack); len(a) != 1 || a[0].Target == nil || a[0].Target.ID != "wall" {
		t.Fatalf("attack %+v, want the warded attacker's attack to resolve", a)
	}
}

func TestTrapDestroyAttackerRunsBiPha(t *testing.T) {
	g, f := trapGame(t, true, 0)
	f.destroyAttacker = true
	f.handled["striker"] = true
	g.fields[0][0].Card.Effects = []Effect{{Trigger: "destroyed", Text: "x"}}
	apply(t, g, 0, "attack:0:1")
	evs := apply(t, g, 1, "choose:trap:0")
	var got []string
	for _, e := range evs {
		if e.Type == EvDestroy || e.Type == EvEffect {
			got = append(got, string(e.Type)+":"+e.Card.ID+":"+e.Detail)
		}
	}
	want := []string{"effect:oath:attacked", "destroy:striker:", "effect:striker:destroyed"}
	if !slices.Equal(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
	if len(g.discard[0]) != 1 || g.discard[0][0].ID != "striker" {
		t.Fatalf("graveyard %+v", g.discard[0])
	}
}

func TestBattleDestroySkipStillRunsAfterAttack(t *testing.T) {
	g, f := battleDestroyGame(t, true, true)
	g.fields[0][0].Card.SelfDestruct = []string{SDAfterAttack}
	apply(t, g, 0, "attack:0:1")
	evs := apply(t, g, 1, "choose:skip")
	if sd := eventsOf(evs, EvSelfDestruct); len(sd) != 1 || sd[0].Detail != SDAfterAttack || g.fields[0][0] != nil {
		t.Fatalf("self-destruct %+v slot %+v", sd, g.fields[0][0])
	}
	if !slices.Equal(f.order, []string{"destroyed:victim", "kill:striker", "destroyed:striker"}) {
		t.Fatalf("order %v", f.order)
	}
}

func TestBattleDestroySkipStillRunsRecall(t *testing.T) {
	g, f := battleDestroyGame(t, true, true)
	g.fields[0][0].Card.Recall = true
	apply(t, g, 0, "attack:0:1")
	evs := apply(t, g, 1, "choose:skip")
	if r := eventsOf(evs, EvReturn); len(r) != 1 || g.fields[0][0] != nil || len(g.hands[0]) != 1 || g.hands[0][0].ID != "striker" {
		t.Fatalf("return %+v slot %+v hand %+v", r, g.fields[0][0], g.hands[0])
	}
	if !slices.Equal(f.order, []string{"destroyed:victim", "kill:striker"}) {
		t.Fatalf("order %v", f.order)
	}
}
