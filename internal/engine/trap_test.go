package engine

import (
	"fmt"
	"reflect"
	"testing"
)

func trapCard() Card {
	return Card{ID: "snare", Name: "Snare", Type: CardTypeTrap, Printing: "normal", Faction: "forest", Text: "secret"}
}

func hasSet(g *Game, p PlayerID, h int) bool {
	return hasActionID(g, p, fmt.Sprintf("set:%d", h))
}

func TestSetLegalOnlyInMain(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{trapCard(), swordCard(), {ID: "m", Name: "M", ATK: 1, DEF: 1}}
	for _, ph := range []Phase{PhaseMain1, PhaseMain2} {
		g.forcePhase(ph)
		if !hasSet(g, 0, 0) {
			t.Fatalf("set not legal in %s", ph)
		}
		if hasSet(g, 0, 1) || hasSet(g, 0, 2) {
			t.Fatalf("set listed for a spell or monster in %s", ph)
		}
	}
	for _, ph := range []Phase{PhaseBattle, PhaseEnd} {
		g.forcePhase(ph)
		if hasSet(g, 0, 0) {
			t.Fatalf("set legal in %s", ph)
		}
	}
	g.forcePhase(PhaseMain1)
	g.hands[1] = []Card{trapCard()}
	if hasSet(g, 1, 0) {
		t.Fatal("set legal for the non-actor")
	}
	if got := g.setActions(1); len(got) == 0 {
		// setActions itself is owner-agnostic; the actor gate lives in LegalActions.
		t.Fatal("setActions should list the hand trap")
	}
	g.QueueOfferForTest(0, Card{ID: "x"})
	if hasSet(g, 0, 0) || len(g.setActions(0)) != 0 {
		t.Fatal("set legal while a decision is queued")
	}
	g.offers = nil
	g.decision = &Decision{Decider: 0, Options: []ChoiceOption{{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}}
	if hasSet(g, 0, 0) || len(g.setActions(0)) != 0 {
		t.Fatal("set legal while a decision is open")
	}
	g.decision = nil
	for z := range g.spells[0] {
		g.spells[0][z] = &SpellSlot{Card: swordCard(), EquipTo: -1}
	}
	if hasSet(g, 0, 0) {
		t.Fatal("set legal with every zone full")
	}
}

func TestSetTakesLowestFreeZone(t *testing.T) {
	g := setup(t)
	g.spells[0][0] = &SpellSlot{Card: swordCard(), EquipTo: -1}
	g.spells[0][2] = &SpellSlot{Card: swordCard(), EquipTo: -1}
	g.hands[0] = []Card{trapCard(), {ID: "m", Name: "M"}}
	evs, err := g.Apply(0, "set:0")
	if err != nil {
		t.Fatal(err)
	}
	s := g.spells[0][1]
	if s == nil || !s.FaceDown || s.SetTurn != g.turn || s.EquipTo != -1 || s.Card.ID != "snare" {
		t.Fatalf("slot 1 = %+v", s)
	}
	if len(g.hands[0]) != 1 {
		t.Fatalf("hand %d", len(g.hands[0]))
	}
	var found bool
	for _, e := range evs {
		if e.Type == EvSet {
			found = true
			if e.Player != 0 || e.Card == nil || e.Card.ID != "snare" || e.Zone != "1" {
				t.Fatalf("set event %+v", e)
			}
		}
	}
	if !found {
		t.Fatal("no set event")
	}
}

func TestFaceDownHiddenFromOpponent(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{trapCard()}
	evs, err := g.Apply(0, "set:0")
	if err != nil {
		t.Fatal(err)
	}
	own := g.View(0).Me.Spells[0]
	if own == nil || !own.FaceDown || own.Card.ID != "snare" {
		t.Fatalf("owner view %+v", own)
	}
	opp := g.View(1).Opponent.Spells[0]
	if opp == nil || !opp.FaceDown || !reflect.DeepEqual(opp.Card, Card{Type: CardTypeTrap}) {
		t.Fatalf("opponent view %+v", opp)
	}
	var ownEv, oppEv *Event
	for _, e := range ViewEvents(evs, 0) {
		if e.Type == EvSet {
			e := e
			ownEv = &e
		}
	}
	for _, e := range ViewEvents(evs, 1) {
		if e.Type == EvSet {
			e := e
			oppEv = &e
		}
	}
	if ownEv == nil || ownEv.Card == nil || ownEv.Card.ID != "snare" {
		t.Fatalf("owner event %+v", ownEv)
	}
	if oppEv == nil || oppEv.Card == nil || !reflect.DeepEqual(*oppEv.Card, Card{Type: CardTypeTrap}) || oppEv.Zone != "0" {
		t.Fatalf("opponent event %+v", oppEv)
	}
	// The real game state and log keep the real card.
	if g.spells[0][0].Card.ID != "snare" {
		t.Fatal("view blanking changed the game")
	}
}

func TestSpellCardsBlankFaceDown(t *testing.T) {
	g := setup(t)
	g.spells[0][0] = &SpellSlot{Card: trapCard(), EquipTo: -1, FaceDown: true}
	g.spells[1][1] = &SpellSlot{Card: trapCard(), EquipTo: -1, FaceDown: true}
	g.spells[1][0] = &SpellSlot{Card: swordCard(), EquipTo: -1}
	refs := effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerCast}.SpellCards()
	if len(refs) != 3 {
		t.Fatalf("refs %+v", refs)
	}
	for _, r := range refs {
		down := (r.Player == 0 && r.Zone == "0") || (r.Player == 1 && r.Zone == "1")
		if down && (r.ID != "" || r.Name != "" || !r.FaceDown) {
			t.Fatalf("face-down ref %+v", r)
		}
		if !down && (r.ID != "iron_sword" || r.Name != "Iron Sword" || r.FaceDown) {
			t.Fatalf("spell ref %+v", r)
		}
	}
}

func TestDestroyFaceDownRevealsInDestroyEvent(t *testing.T) {
	g := setup(t)
	g.spells[1][0] = &SpellSlot{Card: trapCard(), EquipTo: -1, FaceDown: true}
	start := len(g.log)
	api := effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerCast}
	if err := api.DestroySpell(1, "0"); err != nil {
		t.Fatal(err)
	}
	var ev *Event
	for _, e := range g.log[start:] {
		if e.Type == EvDestroy {
			e := e
			ev = &e
		}
	}
	if ev == nil || ev.Card == nil || ev.Card.ID != "snare" || ev.Zone != "0" {
		t.Fatalf("destroy event %+v", ev)
	}
	if g.spells[1][0] != nil || len(g.discard[1]) != 1 || g.discard[1][0].ID != "snare" {
		t.Fatalf("spells %v discard %v", g.spells[1], g.discard[1])
	}
	// The destroy event is public: the other seat sees the real card too.
	for _, e := range ViewEvents(g.log[start:], 0) {
		if e.Type == EvDestroy && (e.Card == nil || e.Card.ID != "snare") {
			t.Fatal("destroy event blanked")
		}
	}
}

func TestTrapUntouchedByLeaveField(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(2, 2, StanceAttack, 1))
	g.spells[0][0] = &SpellSlot{Card: trapCard(), EquipTo: -1, FaceDown: true}
	g.equipOn(0, 1, 0, swordCard())
	g.leaveField(0, 0, func() {}, nil)
	if g.spells[0][0] == nil || !g.spells[0][0].FaceDown {
		t.Fatal("set trap moved when a monster left")
	}
	if g.spells[0][1] != nil {
		t.Fatal("equip stayed")
	}
}

// trapFake is a castFake that also runs traps: its gate answers gate and OnTrigger returns an
// attacker modifier of mod. It records every event it was asked about.
type trapFake struct {
	*castFake
	gate     bool
	mod      int
	redirect []int
	// cancel and stance are what OnTrigger returns for a cancelling trap (EFX-034); attacks
	// counts the Khi tấn công calls the engine made.
	cancel bool
	stance Stance
	// targetDEF is the TrapResult.TargetDEF OnTrigger returns (EFX-059).
	targetDEF int
	// destroyAttacker is the TrapResult.DestroyAttacker OnTrigger returns (EFX-064).
	destroyAttacker bool
	// ward is the TrapResult.Ward OnTrigger returns (EFX-055).
	ward string
	// attackerTo and draw are the TrapResult.AttackerTo / Draw OnTrigger returns (EFX-060, EFX-073).
	attackerTo RecallTo
	draw       int
	// after holds the EFX-070 keys OnTrigger returns (Token, TokenCard, LockAttacker, Summon).
	after   TrapResult
	attacks int
	gates   []AttackInfo
	fires   []AttackInfo
}

func (f *trapFake) CanTrigger(_ EffectAPI, _ PlayerID, _ Card, ev AttackInfo) bool {
	f.gates = append(f.gates, ev)
	return f.gate
}

func (f *trapFake) OnTrigger(_ EffectAPI, _ PlayerID, _ Card, ev AttackInfo) TrapResult {
	f.fires = append(f.fires, ev)
	return TrapResult{AttackerATK: f.mod, Redirect: f.redirect, Cancel: f.cancel, AttackerStance: f.stance, TargetDEF: f.targetDEF, DestroyAttacker: f.destroyAttacker, Ward: f.ward, AttackerTo: f.attackerTo, Draw: f.draw,
		Token: f.after.Token, TokenCard: f.after.TokenCard, LockAttacker: f.after.LockAttacker, Summon: f.after.Summon}
}

func (f *trapFake) OnAttack(EffectAPI, PlayerID, Card) AttackMod {
	f.attacks++
	return AttackMod{}
}

// oathCard is a trap with an attacked effect.
func oathCard() Card {
	return Card{ID: "oath", Name: "Oath", Type: CardTypeTrap, Faction: "dragon", Effects: []Effect{{Trigger: TriggerAttacked, Text: "x"}}}
}

// trapGame is player 0's battle phase on turn 3: player 0 has an 8/1 attacker in slot 0, player 1
// a 0/6 defender in defense in slot 1 and Oath set face down in zone 0 on turn 2.
func trapGame(t *testing.T, gate bool, mod int) (*Game, *trapFake) {
	t.Helper()
	g := setup(t)
	f := &trapFake{castFake: newCastFake("oath"), gate: gate, mod: mod}
	g.effects = f
	g.setField(0, &Unit{Card: Card{ID: "striker", Name: "Striker", ATK: 8, DEF: 1, Faction: "goblin"}, Stance: StanceAttack, SummonedTurn: 1})
	g.setField(1, nil, &Unit{Card: Card{ID: "wall", Name: "Wall", ATK: 0, DEF: 6, Faction: "dragon"}, Stance: StanceDefense, SummonedTurn: 1})
	g.spells[1][0] = &SpellSlot{Card: oathCard(), EquipTo: -1, FaceDown: true, SetTurn: 2}
	g.forcePhase(PhaseBattle)
	return g, f
}

func apply(t *testing.T, g *Game, p PlayerID, id string) []Event {
	t.Helper()
	evs, err := g.Apply(p, id)
	if err != nil {
		t.Fatalf("%s: %v", id, err)
	}
	return evs
}

func eventsOf(evs []Event, typ EventType) []Event {
	var out []Event
	for _, e := range evs {
		if e.Type == typ {
			out = append(out, e)
		}
	}
	return out
}

func TestTrapWindowOpensOnAttack(t *testing.T) {
	g, f := trapGame(t, true, -3)
	evs := apply(t, g, 0, "attack:0:1")
	if len(evs) < 2 || evs[len(evs)-2].Type != EvDeclare || evs[len(evs)-1].Type != EvDecision {
		t.Fatalf("events %+v", evs)
	}
	dec := evs[len(evs)-2]
	if dec.Player != 0 || dec.Card == nil || dec.Card.ID != "striker" || dec.Slot == nil || *dec.Slot != 0 ||
		dec.Target == nil || dec.Target.ID != "wall" || dec.TargetSlot == nil || *dec.TargetSlot != 1 || dec.Detail != "" {
		t.Fatalf("declare %+v", dec)
	}
	open := evs[len(evs)-1]
	if open.Player != 1 || open.Detail != "open" || open.Trigger != TriggerAttacked || open.Card == nil || !reflect.DeepEqual(*open.Card, blankTrap()) {
		t.Fatalf("open %+v", open)
	}
	d := g.decision
	if d == nil || d.Decider != 1 || d.Window != "trap" || !d.Private || d.Trigger != TriggerAttacked || !reflect.DeepEqual(d.Card, blankTrap()) {
		t.Fatalf("decision %+v", d)
	}
	want := []ChoiceOption{{ID: "trap:0", Label: "Oath", LabelEN: "Oath"}, {ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}
	if !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("options %+v", d.Options)
	}
	if len(g.LegalActions(0)) != 0 {
		t.Fatalf("attacker can act: %v", g.LegalActions(0))
	}
	if g.fields[0][0].Attacked {
		t.Fatal("attacker marked attacked while paused")
	}
	if len(eventsOf(evs, EvAttack)) != 0 || g.fields[1][1] == nil {
		t.Fatal("the attack resolved while paused")
	}
	if len(f.gates) != 1 || f.gates[0].Attacker != (AttackSide{Slot: 0, ID: "striker", Name: "Striker", Faction: "goblin", ATK: 8}) ||
		f.gates[0].Target == nil || f.gates[0].Target.Slot != 1 || f.gates[0].Target.ID != "wall" || f.gates[0].Target.Faction != "dragon" {
		t.Fatalf("gate saw %+v", f.gates)
	}
}

func TestTrapWindowNotInSetTurn(t *testing.T) {
	g, f := trapGame(t, true, -3)
	g.spells[1][0].SetTurn = g.turn
	evs := apply(t, g, 0, "attack:0:1")
	if g.decision != nil || len(eventsOf(evs, EvDeclare)) != 0 || len(eventsOf(evs, EvAttack)) != 1 {
		t.Fatalf("window opened in the set turn: %+v", evs)
	}
	if len(f.gates) != 0 {
		t.Fatal("gate asked for a trap set this turn")
	}
}

func TestTrapWindowNeedsGate(t *testing.T) {
	g, _ := trapGame(t, false, -3)
	evs := apply(t, g, 0, "attack:0:1")
	if g.decision != nil || len(eventsOf(evs, EvAttack)) != 1 {
		t.Fatalf("window opened with a closed gate: %+v", evs)
	}

	g, _ = trapGame(t, true, -3)
	g.effects = newCastFake("oath") // no TrapEffects
	evs = apply(t, g, 0, "attack:0:1")
	if g.decision != nil || len(eventsOf(evs, EvAttack)) != 1 {
		t.Fatalf("window opened without TrapEffects: %+v", evs)
	}

	g, f := trapGame(t, true, -3)
	f.handled = map[string]bool{} // no loaded script
	evs = apply(t, g, 0, "attack:0:1")
	if g.decision != nil || len(eventsOf(evs, EvAttack)) != 1 {
		t.Fatalf("window opened for an unhandled trap: %+v", evs)
	}

	g, _ = trapGame(t, true, -3)
	g.spells[1][0].FaceDown = false
	evs = apply(t, g, 0, "attack:0:1")
	if g.decision != nil || len(eventsOf(evs, EvAttack)) != 1 {
		t.Fatalf("window opened for a face-up card: %+v", evs)
	}
}

func TestTrapWindowDirectAttack(t *testing.T) {
	g, f := trapGame(t, true, -3)
	g.setField(1)
	evs := apply(t, g, 0, "attack:0:direct")
	decl := eventsOf(evs, EvDeclare)
	if g.decision == nil || len(decl) != 1 || decl[0].Detail != "direct" || decl[0].Target != nil || decl[0].TargetSlot != nil {
		t.Fatalf("declare %+v decision %+v", decl, g.decision)
	}
	if len(f.gates) != 1 || f.gates[0].Target != nil {
		t.Fatalf("gate saw %+v", f.gates)
	}
}

func TestTrapFireLowersAttacker(t *testing.T) {
	g, f := trapGame(t, true, -3)
	g.fields[0][0].ExtraAttacks = 1 // so it can attack again below
	apply(t, g, 0, "attack:0:1")
	evs := apply(t, g, 1, "choose:trap:0")
	var types []EventType
	for _, e := range evs {
		types = append(types, e.Type)
	}
	if len(evs) < 4 || evs[0].Type != EvDecision || evs[0].Label != "Oath" ||
		evs[1].Type != EvTrap || evs[2].Type != EvEffect || evs[3].Type != EvAttack {
		t.Fatalf("events %v", types)
	}
	if tr := evs[1]; tr.Player != 1 || tr.Card == nil || tr.Card.ID != "oath" || tr.Zone != "0" {
		t.Fatalf("trap event %+v", tr)
	}
	if ef := evs[2]; ef.Player != 1 || ef.Card == nil || ef.Card.ID != "oath" || ef.Detail != TriggerAttacked {
		t.Fatalf("effect event %+v", ef)
	}
	if evs[3].AttackerMod != -3 {
		t.Fatalf("attack event %+v", evs[3])
	}
	// 8-3 = 5 against DEF 6: player 0 takes 1, nothing is destroyed.
	if g.hp[0] != g.rules.StartHP-1 || g.fields[1][1] == nil || g.fields[0][0] == nil {
		t.Fatalf("hp %v fields %v %v", g.hp, g.fields[0], g.fields[1])
	}
	if g.spells[1][0] != nil || len(g.discard[1]) != 1 || g.discard[1][0].ID != "oath" {
		t.Fatalf("zone %+v discard %+v", g.spells[1][0], g.discard[1])
	}
	if len(eventsOf(evs, EvDestroy)) != 0 || len(eventsOf(evs, EvDiscard)) != 0 {
		t.Fatal("trap left with a destroy or discard event")
	}
	if len(f.fires) != 1 || f.fires[0].Target == nil || f.fires[0].Target.ID != "wall" {
		t.Fatalf("fires %+v", f.fires)
	}
	if g.pendingAttack != nil || g.decision != nil {
		t.Fatal("window still pending")
	}
	// The modifier is not stored: the next attack fights at full ATK and breaks the wall.
	evs = apply(t, g, 0, "attack:0:1")
	att := eventsOf(evs, EvAttack)
	if len(att) != 1 || att[0].AttackerMod != 0 || g.fields[1][1] != nil {
		t.Fatalf("second attack %+v field %v", att, g.fields[1])
	}
}

func TestTrapFireDirectDamageLowered(t *testing.T) {
	g, _ := trapGame(t, true, -3)
	g.setField(1)
	apply(t, g, 0, "attack:0:direct")
	evs := apply(t, g, 1, "choose:trap:0")
	att := eventsOf(evs, EvAttack)
	if len(att) != 1 || att[0].AttackerMod != -3 || att[0].Detail != "direct" {
		t.Fatalf("attack %+v", att)
	}
	if g.hp[1] != g.rules.StartHP-5 {
		t.Fatalf("hp %v", g.hp)
	}
}

func TestTrapSkipResolvesNormally(t *testing.T) {
	g, f := trapGame(t, true, -3)
	apply(t, g, 0, "attack:0:1")
	evs := apply(t, g, 1, "choose:skip")
	if evs[0].Type != EvDecision || evs[0].Label != "Bỏ qua" || evs[0].Detail != "skip" {
		t.Fatalf("answer %+v", evs[0])
	}
	att := eventsOf(evs, EvAttack)
	if len(att) != 1 || att[0].AttackerMod != 0 || g.fields[1][1] != nil || g.hp[0] != g.rules.StartHP {
		t.Fatalf("attack %+v field %v hp %v", att, g.fields[1], g.hp)
	}
	if s := g.spells[1][0]; s == nil || !s.FaceDown || s.Card.ID != "oath" || len(f.fires) != 0 || len(eventsOf(evs, EvTrap)) != 0 {
		t.Fatalf("trap %+v fires %d", s, len(f.fires))
	}
}

func TestTrapModClamped(t *testing.T) {
	g, _ := trapGame(t, true, -12)
	apply(t, g, 0, "attack:0:1")
	evs := apply(t, g, 1, "choose:trap:0")
	att := eventsOf(evs, EvAttack)
	// -12 clamps to -9: 8-9 floors at 0 against DEF 6, player 0 takes 6.
	if len(att) != 1 || att[0].AttackerMod != MinAttackMod || g.hp[0] != g.rules.StartHP-6 {
		t.Fatalf("attack %+v hp %v", att, g.hp)
	}

	g, _ = trapGame(t, true, 5)
	apply(t, g, 0, "attack:0:1")
	evs = apply(t, g, 1, "choose:trap:0")
	att = eventsOf(evs, EvAttack)
	if len(att) != 1 || att[0].AttackerMod != 0 || g.fields[1][1] != nil {
		t.Fatalf("a positive modifier counted: %+v", att)
	}
}

func TestTrapResumeOnce(t *testing.T) {
	g, _ := trapGame(t, true, -3)
	g.fields[1][1].Card.DEF = 20 // the wall survives every attack
	u := g.fields[0][0]
	u.ExtraAttacks = 1
	apply(t, g, 0, "attack:0:1")
	if u.Attacked || u.ExtraAttacks != 1 {
		t.Fatalf("paused: attacked %v extra %d", u.Attacked, u.ExtraAttacks)
	}
	apply(t, g, 1, "choose:skip")
	if !u.Attacked || u.ExtraAttacks != 1 {
		t.Fatalf("first attack: attacked %v extra %d", u.Attacked, u.ExtraAttacks)
	}
	apply(t, g, 0, "attack:0:1")
	if u.ExtraAttacks != 1 || g.decision == nil {
		t.Fatalf("second pause: extra %d decision %+v", u.ExtraAttacks, g.decision)
	}
	apply(t, g, 1, "choose:skip")
	if !u.Attacked || u.ExtraAttacks != 0 {
		t.Fatalf("second attack: attacked %v extra %d", u.Attacked, u.ExtraAttacks)
	}
}

func TestTrapWindowHiddenFromAttacker(t *testing.T) {
	g, _ := trapGame(t, true, -3)
	evs := apply(t, g, 0, "attack:0:1")
	v := g.View(0).Decision
	if v == nil || len(v.Options) != 0 || !reflect.DeepEqual(v.Card, blankTrap()) || v.Window != "trap" {
		t.Fatalf("attacker view %+v", v)
	}
	if own := g.View(1).Decision; own == nil || len(own.Options) != 2 {
		t.Fatalf("defender view %+v", own)
	}
	ans := apply(t, g, 1, "choose:skip")
	for _, e := range eventsOf(ViewEvents(append(evs, ans...), 0), EvDecision) {
		if e.Card == nil || !reflect.DeepEqual(*e.Card, blankTrap()) {
			t.Fatalf("decision event card %+v", e.Card)
		}
	}
	if ans[0].Label != "Bỏ qua" {
		t.Fatalf("skip label %q", ans[0].Label)
	}
}

func TestTrapNoWindowAfterGameOver(t *testing.T) {
	g, f := trapGame(t, true, -3)
	g.over = true
	info := AttackInfo{Attacker: AttackSide{Slot: 0, ID: "striker"}}
	if z := g.firableTraps(1, info); len(z) != 0 || len(f.gates) != 0 {
		t.Fatalf("firable after game over: %v", z)
	}
}

func TestDeclareEventCopiesTargetSlot(t *testing.T) {
	g, _ := trapGame(t, true, -3)
	evs := apply(t, g, 0, "attack:0:1")
	decl := eventsOf(evs, EvDeclare)
	if len(decl) != 1 || decl[0].TargetSlot == nil {
		t.Fatalf("declare %+v", decl)
	}
	*decl[0].TargetSlot = 99
	for _, e := range ViewEvents(g.Log(), 1) {
		if e.Type == EvDeclare {
			*e.TargetSlot = 98
		}
	}
	for _, e := range g.Log() {
		if e.Type == EvDeclare && (e.TargetSlot == nil || *e.TargetSlot != 1) {
			t.Fatalf("log target_slot changed through a copy: %v", e.TargetSlot)
		}
	}
}
