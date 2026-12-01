package engine

import (
	"reflect"
	"slices"
	"testing"
)

// EFX-070: trap results that act after the trap fires (token, lock_attacker, summon, sleep).

// brickToken is the token a trap result names, as the effects layer hands it over.
func brickToken() Card {
	return Card{ID: "brick_token", Name: "Brick", ATK: 0, DEF: 2, Printing: "foil"}
}

// pigCard is the monster a summoning trap brings out: a 1/9 wall the 8 ATK striker never breaks.
func pigCard() Card { return Card{ID: "pig", Name: "Pig", ATK: 1, DEF: 9} }

// fillerDeck is a deck without the pig.
func fillerDeck() []Card {
	return []Card{{ID: "f1", Name: "F1", ATK: 1, DEF: 1}, {ID: "f2", Name: "F2", ATK: 1, DEF: 1}, {ID: "f3", Name: "F3", ATK: 1, DEF: 1}}
}

// summonGame is trapGame whose trap summons the pig; hand and deck say where copies are.
func summonGame(t *testing.T, inHand, inDeck bool) (*Game, *trapFake) {
	t.Helper()
	g, f := trapGame(t, true, 0)
	f.after.Summon = "pig"
	g.hands[1] = nil
	if inHand {
		g.hands[1] = []Card{{ID: "f0", Name: "F0", ATK: 1, DEF: 1}, pigCard()}
	}
	g.decks[1] = fillerDeck()
	if inDeck {
		g.decks[1] = append(g.decks[1], pigCard())
	}
	return g, f
}

// answerSource checks the private source step lists exactly ids for the owner and nothing for the
// attacker, then picks pick.
func answerSource(t *testing.T, g *Game, pick string, ids ...string) {
	t.Helper()
	d := g.decision
	if d == nil || d.Window != summonSourceWindow || !d.Private || d.Decider != 1 || d.Card.ID != "oath" {
		t.Fatalf("decision %+v, want the private source step", d)
	}
	var got []string
	for _, o := range g.View(1).Decision.Options {
		got = append(got, o.ID)
	}
	if !reflect.DeepEqual(got, ids) {
		t.Fatalf("owner's options %v, want %v", got, ids)
	}
	if v := g.View(0).Decision; v == nil || v.Options == nil || len(v.Options) != 0 || !v.Private || v.Window != summonSourceWindow {
		t.Fatalf("attacker's view %+v, want the decision with options: []", v)
	}
	if len(g.LegalActions(0)) != 0 {
		t.Fatalf("the attacker can act: %v", g.LegalActions(0))
	}
	apply(t, g, 1, "choose:"+pick)
}

func TestTrapTokenPlacedAfterCancel(t *testing.T) {
	g, f := trapGame(t, true, 0)
	f.cancel = true
	f.after.Token, f.after.TokenCard = "brick_token", brickToken()
	apply(t, g, 0, "attack:0:1")
	evs := apply(t, g, 1, "choose:trap:0")
	if len(eventsOf(evs, EvAttackCancel)) != 1 || len(eventsOf(evs, EvAttack)) != 0 {
		t.Fatalf("attack not cancelled: %+v", evs)
	}
	d := g.decision
	if d == nil || d.Window != placeWindow || d.Decider != 1 || d.Private || d.Card.ID != "brick_token" {
		t.Fatalf("decision %+v, want the token's placement", d)
	}
	want := []ChoiceOption{{ID: "slot:0", Label: "Ô 1", LabelEN: "Slot 1"}, {ID: "slot:2", Label: "Ô 3", LabelEN: "Slot 3"}}
	if !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("options %+v", d.Options)
	}
	apply(t, g, 1, "choose:slot:2")
	if g.decision == nil || g.decision.Window != placeWindow || g.decision.Options[0].ID != "attack" {
		t.Fatalf("no stance step: %+v", g.decision)
	}
	evs = apply(t, g, 1, "choose:defense")
	u := g.fields[1][2]
	if u == nil || !u.Card.Token || u.Card.ID != "brick_token" || u.Card.Name != "Brick" || u.Card.DEF != 2 || u.Card.Printing != "foil" || u.Stance != StanceDefense {
		t.Fatalf("token %+v", u)
	}
	if len(eventsOf(evs, EvSummon)) != 1 || g.decision != nil {
		t.Fatalf("events %+v, decision %+v", evs, g.decision)
	}
}

func TestTrapTokenDropsOnFullField(t *testing.T) {
	g, f := trapGame(t, true, 0)
	f.cancel = true
	f.after.Token, f.after.TokenCard = "brick_token", brickToken()
	g.fields[1][0] = knightUnit("Lancelot")
	g.fields[1][2] = knightUnit("Gawain")
	apply(t, g, 0, "attack:0:1")
	evs := apply(t, g, 1, "choose:trap:0")
	if len(eventsOf(evs, EvAttackCancel)) != 1 {
		t.Fatalf("no cancel: %+v", evs)
	}
	if g.decision != nil || len(g.offers) != 0 || len(eventsOf(evs, EvSummon)) != 0 {
		t.Fatalf("token not dropped: decision %+v offers %v", g.decision, g.offers)
	}
}

func TestTrapTokenWrongCardIgnoresResult(t *testing.T) {
	g, f := trapGame(t, true, 0)
	f.cancel = true
	f.after.Token, f.after.TokenCard = "brick_token", Card{ID: "other_token", Name: "Other"}
	apply(t, g, 0, "attack:0:1")
	evs := apply(t, g, 1, "choose:trap:0")
	if len(eventsOf(evs, EvAttackCancel)) != 0 || len(eventsOf(evs, EvAttack)) != 1 || g.decision != nil {
		t.Fatalf("an invalid token must void the whole result: %+v", evs)
	}
}

// lockedThrough checks player 0's unit in slot 0 cannot attack in turn T+2 (5) and can in T+4 (7).
func lockedThrough(t *testing.T, g *Game) {
	t.Helper()
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "to_battle")
	if got := actionIDs(g, 0, "attack:0:"); len(got) != 0 {
		t.Fatalf("turn %d: locked unit attacks %v", g.turn, got)
	}
	if !g.View(0).Me.Field[0].AttackLocked || !g.View(1).Opponent.Field[0].AttackLocked {
		t.Fatal("views miss attack_locked")
	}
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "to_battle")
	if got := actionIDs(g, 0, "attack:0:"); len(got) == 0 {
		t.Fatalf("turn %d: unit still locked", g.turn)
	}
}

func TestTrapLockAttackerThroughNextTurn(t *testing.T) {
	g, f := trapGame(t, true, 0)
	f.cancel = true
	f.after.LockAttacker = true
	apply(t, g, 0, "attack:0:1")
	evs := apply(t, g, 1, "choose:trap:0")
	locks := eventsOf(evs, EvLock)
	if len(locks) != 1 || locks[0].Player != 0 || locks[0].Slot == nil || *locks[0].Slot != 0 || locks[0].Detail != "attack" || locks[0].Card.ID != "striker" {
		t.Fatalf("lock events %+v", locks)
	}
	// The lock comes after the cancel.
	if i, j := slices.IndexFunc(evs, func(e Event) bool { return e.Type == EvAttackCancel }), slices.IndexFunc(evs, func(e Event) bool { return e.Type == EvLock }); i < 0 || j < i {
		t.Fatalf("order: cancel %d, lock %d", i, j)
	}
	if u := g.fields[0][0]; u.AttackLockTurn != 5 {
		t.Fatalf("lock turn %d, want 5", u.AttackLockTurn)
	}
	lockedThrough(t, g)
}

func TestTrapLockAttackerWithoutCancel(t *testing.T) {
	g, f := trapGame(t, true, 0)
	f.after.LockAttacker = true
	apply(t, g, 0, "attack:0:1")
	evs := apply(t, g, 1, "choose:trap:0")
	if len(eventsOf(evs, EvAttack)) != 1 || len(eventsOf(evs, EvLock)) != 1 || g.fields[0][0].AttackLockTurn != 5 {
		t.Fatalf("the attack goes on and the attacker is locked: %+v", evs)
	}
}

func TestTrapLockAttackerOnExtraAttack(t *testing.T) {
	g, f := trapGame(t, true, 0)
	f.cancel = true
	f.after.LockAttacker = true
	striker := g.fields[0][0]
	striker.Attacked, striker.ExtraAttacks = true, 1
	apply(t, g, 0, "attack:0:1")
	apply(t, g, 1, "choose:trap:0")
	if !striker.Attacked || striker.ExtraAttacks != 0 || striker.AttackLockTurn != 5 {
		t.Fatalf("striker %+v: the extra attack is spent and the lock holds through turn 5", striker)
	}
	if got := actionIDs(g, 0, "attack:0:"); len(got) != 0 {
		t.Fatalf("attacks left %v", got)
	}
	lockedThrough(t, g)
}

func TestTrapLockInvalidWithRecallOrDestroy(t *testing.T) {
	for _, tc := range []struct {
		name string
		set  func(f *trapFake)
	}{
		{"recall", func(f *trapFake) { f.attackerTo = RecallHand }},
		{"destroy", func(f *trapFake) { f.destroyAttacker = true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, f := trapGame(t, true, 0)
			f.after.LockAttacker = true
			tc.set(f)
			striker := g.fields[0][0]
			apply(t, g, 0, "attack:0:1")
			evs := apply(t, g, 1, "choose:trap:0")
			if g.fields[0][0] != striker || striker.AttackLockTurn != 0 || len(eventsOf(evs, EvLock)) != 0 {
				t.Fatalf("whole result must be ignored: striker %+v events %+v", g.fields[0][0], evs)
			}
			if len(eventsOf(evs, EvAttack)) != 1 {
				t.Fatalf("the attack resolves as if the trap returned {}: %+v", evs)
			}
		})
	}
}

func TestTrapSummonRedirectsFromHand(t *testing.T) {
	g, _ := summonGame(t, true, false)
	wall := g.fields[1][1]
	apply(t, g, 0, "attack:0:1")
	evs := apply(t, g, 1, "choose:trap:0")
	if len(eventsOf(evs, EvAttack)) != 0 {
		t.Fatalf("the attack resolved before the summon: %+v", evs)
	}
	answerSource(t, g, "hand", "hand")
	d := g.decision
	if d == nil || d.Window != placeWindow || d.Decider != 1 || d.Private || d.Card.ID != "pig" || g.pendingAttack == nil {
		t.Fatalf("decision %+v, want the pig's slot step with the attack paused", d)
	}
	if len(g.LegalActions(0)) != 0 {
		t.Fatalf("the attacker can act: %v", g.LegalActions(0))
	}
	apply(t, g, 1, "choose:slot:2")
	evs = apply(t, g, 1, "choose:defense")
	sum := eventsOf(evs, EvSummon)
	if len(sum) != 1 || sum[0].Card.ID != "pig" || sum[0].From != "" {
		t.Fatalf("summon %+v", sum)
	}
	if got := attackTarget(t, evs); got != "Pig" {
		t.Fatalf("attack hit %s, want Pig", got)
	}
	if u := g.fields[1][2]; u == nil || u.Card.ID != "pig" || u.Stance != StanceDefense {
		t.Fatalf("pig %+v", u)
	}
	if g.fields[1][1] != wall || countID(g.hands[1], "pig") != 0 || g.decision != nil || g.pendingAttack != nil {
		t.Fatal("wall touched, pig still in hand or still pending")
	}
}

func TestTrapSummonFromDeckShuffles(t *testing.T) {
	g, _ := summonGame(t, false, true)
	g.fields[1][0] = knightUnit("Lancelot") // one free slot left: only the stance step
	apply(t, g, 0, "attack:0:1")
	apply(t, g, 1, "choose:trap:0")
	answerSource(t, g, "deck", "deck")
	if d := g.decision; d == nil || d.Window != placeWindow || d.Options[0].ID != "attack" {
		t.Fatalf("decision %+v, want the stance step", d)
	}
	evs := apply(t, g, 1, "choose:defense")
	sum := eventsOf(evs, EvSummon)
	if len(sum) != 1 || sum[0].From != "deck" || len(eventsOf(evs, EvShuffle)) != 1 {
		t.Fatalf("summon %+v, events %+v", sum, evs)
	}
	if got := attackTarget(t, evs); got != "Pig" {
		t.Fatalf("attack hit %s", got)
	}
	if countID(g.decks[1], "pig") != 0 || len(g.decks[1]) != 3 {
		t.Fatalf("deck %v", g.decks[1])
	}
}

func TestTrapSummonDirectAttackBecomesBattle(t *testing.T) {
	g, _ := summonGame(t, true, false)
	g.setField(1)
	apply(t, g, 0, "attack:0:direct")
	apply(t, g, 1, "choose:trap:0")
	answerSource(t, g, "hand", "hand")
	apply(t, g, 1, "choose:slot:0")
	evs := apply(t, g, 1, "choose:defense")
	if got := attackTarget(t, evs); got != "Pig" {
		t.Fatalf("attack hit %s", got)
	}
	if g.hp[1] != 30 || g.fields[1][0] == nil {
		t.Fatalf("hp %v, pig %+v: a battle, not a direct hit", g.hp, g.fields[1][0])
	}
}

func TestTrapSummonKeepsAttackerMod(t *testing.T) {
	g, f := summonGame(t, true, false)
	f.mod = -3
	f.targetDEF = 2
	g.fields[0][0].Card.ATK = 14                             // 14-3 = 11 beats the Pig's DEF 9, ties DEF 9+2
	g.setField(1, nil, g.fields[1][1], knightUnit("Gawain")) // one free slot
	apply(t, g, 0, "attack:0:1")
	apply(t, g, 1, "choose:trap:0")
	answerSource(t, g, "hand", "hand")
	evs := apply(t, g, 1, "choose:defense")
	att := eventsOf(evs, EvAttack)
	if len(att) != 1 || att[0].Target.Name != "Pig" || att[0].AttackerMod != -3 {
		t.Fatalf("attack %+v", att)
	}
	// The trap's +2 DEF was for the old target: the Pig fights on its own DEF 9, so 11 beats it
	// (with +2 it would tie and stay); a won Defense battle deals no HP damage (RUL-026).
	if g.hp[1] != 30 || g.fields[1][0] != nil {
		t.Fatalf("hp %v, pig %+v: the Pig must not carry the trap's target_def", g.hp, g.fields[1][0])
	}
}

func TestTrapSummonSourceStepPrivate(t *testing.T) {
	g, _ := summonGame(t, true, true)
	apply(t, g, 0, "attack:0:1")
	apply(t, g, 1, "choose:trap:0")
	want := []ChoiceOption{{ID: "hand", Label: "Từ tay", LabelEN: "From hand"}, {ID: "deck", Label: "Từ deck", LabelEN: "From deck"}}
	if v := g.View(1).Decision; v == nil || !reflect.DeepEqual(v.Options, want) {
		t.Fatalf("owner's view %+v", v)
	}
	answerSource(t, g, "deck", "hand", "deck")
	if d := g.decision; d == nil || d.Window != placeWindow || d.Private {
		t.Fatalf("decision %+v, want the public slot step", d)
	}
	apply(t, g, 1, "choose:slot:0")
	evs := apply(t, g, 1, "choose:attack")
	if sum := eventsOf(evs, EvSummon); len(sum) != 1 || sum[0].From != "deck" {
		t.Fatalf("summon %+v", sum)
	}
	if countID(g.hands[1], "pig") != 1 || countID(g.decks[1], "pig") != 0 {
		t.Fatal("the deck copy must be the one taken")
	}
	if got := attackTarget(t, evs); got != "Pig" {
		t.Fatalf("attack hit %s", got)
	}
}

// The step opens with a single source too, so its opening says nothing about hand or deck.
func TestTrapSummonSourceStepOpensWithOneSource(t *testing.T) {
	for _, tc := range []struct {
		name           string
		inHand, inDeck bool
		want           string
	}{
		{"hand only", true, false, "hand"},
		{"deck only", false, true, "deck"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, _ := summonGame(t, tc.inHand, tc.inDeck)
			apply(t, g, 0, "attack:0:1")
			apply(t, g, 1, "choose:trap:0")
			answerSource(t, g, tc.want, tc.want)
			apply(t, g, 1, "choose:slot:0")
			evs := apply(t, g, 1, "choose:attack")
			if got := attackTarget(t, evs); got != "Pig" {
				t.Fatalf("attack hit %s", got)
			}
		})
	}
}

func TestTrapSummonWithToken(t *testing.T) {
	g, f := summonGame(t, true, false)
	f.after.Token, f.after.TokenCard = "brick_token", brickToken()
	g.setField(1) // three free slots: the pig takes one, the token another
	apply(t, g, 0, "attack:0:direct")
	apply(t, g, 1, "choose:trap:0")
	answerSource(t, g, "hand", "hand")
	if d := g.decision; d == nil || d.Card.ID != "pig" {
		t.Fatalf("decision %+v: the summon's steps come before the token's", d)
	}
	apply(t, g, 1, "choose:slot:0")
	evs := apply(t, g, 1, "choose:defense")
	if got := attackTarget(t, evs); got != "Pig" {
		t.Fatalf("attack hit %s", got)
	}
	ia := slices.IndexFunc(evs, func(e Event) bool { return e.Type == EvAttack })
	io := slices.IndexFunc(evs, func(e Event) bool { return e.Type == EvDecision && e.Detail == "open" && e.Card.ID == "brick_token" })
	if io < 0 || io < ia {
		t.Fatalf("token step must open after the attack: attack %d, open %d", ia, io)
	}
	d := g.decision
	if d == nil || d.Window != placeWindow || d.Card.ID != "brick_token" || g.pendingAttack != nil {
		t.Fatalf("decision %+v, want the token's placement", d)
	}
	want := []ChoiceOption{{ID: "slot:1", Label: "Ô 2", LabelEN: "Slot 2"}, {ID: "slot:2", Label: "Ô 3", LabelEN: "Slot 3"}}
	if !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("options %+v", d.Options)
	}
	apply(t, g, 1, "choose:slot:1")
	apply(t, g, 1, "choose:attack")
	if u := g.fields[1][1]; u == nil || u.Card.ID != "brick_token" || g.fields[1][0] == nil || g.fields[1][0].Card.ID != "pig" {
		t.Fatalf("field %+v", g.fields[1])
	}
}

func TestTrapSummonNothingLeftResumes(t *testing.T) {
	for _, tc := range []struct {
		name   string
		inHand bool
		full   bool
	}{
		{"no copy", false, false},
		{"full field", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, _ := summonGame(t, tc.inHand, false)
			if tc.full {
				g.fields[1][0] = knightUnit("Lancelot")
				g.fields[1][2] = knightUnit("Gawain")
			}
			hand := slices.Clone(g.hands[1])
			apply(t, g, 0, "attack:0:1")
			evs := apply(t, g, 1, "choose:trap:0")
			if got := attackTarget(t, evs); got != "Wall" {
				t.Fatalf("attack hit %s, want the original Wall", got)
			}
			if len(eventsOf(evs, EvSummon)) != 0 || g.decision != nil || g.pendingAttack != nil || !reflect.DeepEqual(g.hands[1], hand) {
				t.Fatalf("something moved: %+v", evs)
			}
		})
	}
}

func TestTrapSummonInvalidCombos(t *testing.T) {
	for _, tc := range []struct {
		name string
		set  func(g *Game, f *trapFake)
	}{
		{"cancel", func(_ *Game, f *trapFake) { f.cancel = true }},
		{"redirect", func(g *Game, f *trapFake) { g.fields[1][0] = knightUnit("Lancelot"); f.redirect = []int{0} }},
		{"attacker", func(_ *Game, f *trapFake) { f.attackerTo = RecallHand }},
		{"destroy", func(_ *Game, f *trapFake) { f.destroyAttacker = true }},
		{"ward", func(_ *Game, f *trapFake) { f.ward = WardDamage }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, f := summonGame(t, true, false)
			tc.set(g, f)
			striker := g.fields[0][0]
			apply(t, g, 0, "attack:0:1")
			evs := apply(t, g, 1, "choose:trap:0")
			if got := attackTarget(t, evs); got != "Wall" {
				t.Fatalf("attack hit %s: the whole result must be ignored", got)
			}
			if g.fields[0][0] != striker || len(eventsOf(evs, EvAttackCancel)) != 0 || len(eventsOf(evs, EvSummon)) != 0 || countID(g.hands[1], "pig") != 1 || g.decision != nil {
				t.Fatalf("something of the result applied: %+v", evs)
			}
			if g.wardDamage[1] != 0 {
				t.Fatal("ward set")
			}
		})
	}
}

func TestSummonTrapSleep(t *testing.T) {
	g, f := summonTrapGame(t, true, SummonTrapSleep)
	apply(t, g, 0, "summon:0:1:attack")
	evs := apply(t, g, 1, "choose:trap:0")
	u := g.fields[0][1]
	if u == nil || u.Card.ID != "pup" || u.Stance != StanceDefense || u.StanceChanged || u.AttackLockTurn != 5 {
		t.Fatalf("pup %+v", u)
	}
	cs := eventsOf(evs, EvChangeStance)
	if len(cs) != 1 || cs[0].Detail != "effect" || cs[0].Player != 0 || cs[0].Slot == nil || *cs[0].Slot != 1 {
		t.Fatalf("change_stance %+v", cs)
	}
	if l := eventsOf(evs, EvLock); len(l) != 1 || l[0].Player != 0 || *l[0].Slot != 1 {
		t.Fatalf("lock %+v", l)
	}
	if !reflect.DeepEqual(f.summoned, []string{"pup"}) {
		t.Fatalf("Khi được Triệu hồi thường calls %v", f.summoned)
	}
	// Locked through turn 5, the summoner's next turn; free again in turn 7.
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn")
	if !g.attackLocked(u) {
		t.Fatal("turn 5: not locked")
	}
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn")
	if g.attackLocked(u) {
		t.Fatal("turn 7: still locked")
	}
}

func TestSummonTrapSleepAlreadyDefense(t *testing.T) {
	g, _ := summonTrapGame(t, true, SummonTrapSleep)
	apply(t, g, 0, "summon:0:1:defense")
	evs := apply(t, g, 1, "choose:trap:0")
	if len(eventsOf(evs, EvChangeStance)) != 0 || len(eventsOf(evs, EvLock)) != 1 {
		t.Fatalf("events %+v: no stance event when already in defense, the lock still applies", evs)
	}
}

// summonChainFake lets the summoner answer a summon trap with a negating chain trap.
type summonChainFake struct{ *summonTrapFake }

func (f *summonChainFake) CanTriggerChain(_ EffectAPI, _ PlayerID, c Card, _ LinkInfo) bool {
	return c.HasTrigger(TriggerOppEffect)
}

func (f *summonChainFake) OnTriggerChain(EffectAPI, PlayerID, Card, LinkInfo) ChainTrapResult {
	return ChainTrapResult{Negate: true}
}

func TestNegatedAftermathAppliesNothing(t *testing.T) {
	t.Run("attacked", func(t *testing.T) {
		g, tf := summonGame(t, true, false)
		tf.cancel = false
		tf.after.Token, tf.after.TokenCard = "brick_token", brickToken()
		tf.handled["seal"] = true
		g.effects = &windowChainFake{trapFake: tf, negate: true}
		setChainTrap(g, 0, 0, chainTrap("seal"))
		g.setField(1)
		apply(t, g, 0, "attack:0:direct")
		apply(t, g, 1, "choose:trap:0")
		evs := apply(t, g, 0, "choose:trap:0")
		if len(eventsOf(evs, EvNegate)) != 1 || len(eventsOf(evs, EvSummon)) != 0 || len(eventsOf(evs, EvLock)) != 0 {
			t.Fatalf("events %+v", evs)
		}
		if g.decision != nil || len(g.offers) != 0 || countID(g.hands[1], "pig") != 1 || g.hp[1] != 30-8 {
			t.Fatalf("something applied: decision %+v hp %v", g.decision, g.hp)
		}
	})
	t.Run("lock and token", func(t *testing.T) {
		g, tf := trapGame(t, true, 0)
		tf.cancel = true
		tf.after.LockAttacker = true
		tf.after.Token, tf.after.TokenCard = "brick_token", brickToken()
		tf.handled["seal"] = true
		g.effects = &windowChainFake{trapFake: tf, negate: true}
		setChainTrap(g, 0, 0, chainTrap("seal"))
		apply(t, g, 0, "attack:0:1")
		apply(t, g, 1, "choose:trap:0")
		evs := apply(t, g, 0, "choose:trap:0")
		if len(eventsOf(evs, EvAttackCancel)) != 0 || len(eventsOf(evs, EvLock)) != 0 || g.fields[0][0].AttackLockTurn != 0 || g.decision != nil {
			t.Fatalf("something applied: %+v", evs)
		}
	})
	t.Run("sleep", func(t *testing.T) {
		g, sf := summonTrapGame(t, true, SummonTrapSleep)
		sf.handled["seal"] = true
		g.effects = &summonChainFake{sf}
		setChainTrap(g, 0, 0, chainTrap("seal"))
		apply(t, g, 0, "summon:0:1:attack")
		apply(t, g, 1, "choose:trap:0")
		evs := apply(t, g, 0, "choose:trap:0")
		u := g.fields[0][1]
		if len(eventsOf(evs, EvNegate)) != 1 || u == nil || u.Stance != StanceAttack || u.AttackLockTurn != 0 {
			t.Fatalf("pup %+v events %+v", u, evs)
		}
	})
}

func TestHasCardInTrapGate(t *testing.T) {
	g := setup(t)
	g.hands[1] = []Card{pigCard()}
	g.decks[1] = fillerDeck()
	gate := effectAPI{g: g, hook: hookTrapGate, owner: 1, slot: -1, trigger: TriggerAttacked}
	if !gate.HasCard(ZoneHand, "pig") || gate.HasCard(ZoneDeck, "pig") {
		t.Fatal("the trap gate reads its owner's own zones")
	}
	if (effectAPI{g: g, hook: hookTrapGate, owner: 0}).HasCard(ZoneHand, "pig") {
		t.Fatal("the gate read the other side's hand")
	}
	if (effectAPI{g: g, hook: hookTrap, owner: 1}).HasCard(ZoneHand, "pig") {
		t.Fatal("on_trigger is not a private decision: HasCard answers false")
	}
}

// A shorter lock never replaces a longer one already on the unit.
func TestLockUnitKeepsLongerLock(t *testing.T) {
	g, _ := summonGame(t, false, false)
	u := g.fields[1][1]
	g.lockUnit(1, 1, g.turn+2)
	g.lockUnit(1, 1, g.turn+1)
	if u.AttackLockTurn != g.turn+2 {
		t.Fatalf("lock through %d, want %d", u.AttackLockTurn, g.turn+2)
	}
}
