package engine

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// pendingSummon is a Triệu hồi thường paused while the opponent answers a summon trap window
// (EFX-033): the summoner, the slot and the unit placed there, and what the traps were shown.
// The summon itself is done (cost paid, sacrifices in the graveyard, the turn's summon used);
// only the summoned monster's Khi được Triệu hồi thường waits for the answer.
type pendingSummon struct {
	player PlayerID
	// field is the player whose field the unit stands on: player, except for a monster that
	// summons onto the opponent's field (RUL-021), where the summoner's opponent controls it.
	field PlayerID
	slot  int
	unit  *Unit
	info  SummonInfo
}

// firableSummonTraps lists, in ascending zone order, the owner's set traps that may answer the
// opponent's Triệu hồi thường: face down, set in an earlier turn, with a loaded opp_summon effect
// whose gate is open. Nothing fires after game over or without SummonTrapEffects.
func (g *Game) firableSummonTraps(owner PlayerID, info SummonInfo) []int {
	te, ok := g.effects.(SummonTrapEffects)
	if !ok || g.over {
		return nil
	}
	var zones []int
	for z, s := range g.spells[owner] {
		if s == nil || !s.FaceDown || s.SetTurn == g.turn || !s.Card.HasTrigger(TriggerOppSummon) || !g.effects.Handles(s.Card.ID) {
			continue
		}
		api := effectAPI{g: g, hook: hookTrapGate, owner: owner, card: s.Card, slot: -1, trigger: TriggerOppSummon}
		if te.CanTriggerSummon(api, owner, s.Card, info) {
			zones = append(zones, z)
		}
	}
	return zones
}

// openSummonWindow pauses p's Triệu hồi thường of the unit u (in slot of field fp: p's own field,
// or the opponent's for a summon-to-opponent card, RUL-021) when the opponent has a firable summon
// trap; the summoner's opponent answers either way (it was their opponent's summon): it opens a private decision for the opponent (window "trap", as an
// attack's) and reports whether it did. The answer resumes it (answerSummonTrap).
func (g *Game) openSummonWindow(p, fp PlayerID, slot int, u *Unit) bool {
	if g.over || g.fields[fp][slot] != u {
		return false
	}
	opp := other(p)
	info := SummonInfo{Summoned: g.attackSide(fp, slot)}
	info.Summoned.ATK = g.effectiveATK(fp, slot)
	zones := g.firableSummonTraps(opp, info)
	if len(zones) == 0 {
		return false
	}
	opts := make([]ChoiceOption, 0, len(zones)+1)
	for _, z := range zones {
		opts = append(opts, ChoiceOption{ID: fmt.Sprintf("trap:%d", z), Label: g.spells[opp][z].Card.Name, LabelEN: g.spells[opp][z].Card.Name})
	}
	opts = append(opts, ChoiceOption{ID: "skip", Label: skipLabel, LabelEN: skipLabelEN})
	g.pendingSummon = &pendingSummon{player: p, field: fp, slot: slot, unit: u, info: info}
	g.decision = &Decision{Decider: opp, Card: blankTrap(), Trigger: TriggerOppSummon, Options: opts, Private: true, Window: trapWindow}
	blank := blankTrap()
	g.emit(Event{Player: opp, Type: EvDecision, Card: &blank, Detail: "open", Trigger: TriggerOppSummon})
	return true
}

// answerSummonTrap closes the open summon window with the trap owner's answer id ("trap:<zone>"
// or "skip"). A fired trap is revealed (it stays in its zone face up) and enters a chain as link 1
// (RUL-018), which the summoner may answer. When its link resolves it runs its hook and goes to
// the graveyard (as an attack trap does); a negated one only goes to the graveyard, and the summon
// goes on as if skipped. Its result then applies to the summoned unit if that same unit is still
// in its slot and the game is not over: "return" sends it to a random position of its owner's
// hand (as Thu hồi), "destroy" destroys it (Bị phá, graveyard, Xuống mộ; Bất tử does not stop
// it), "sleep" (EFX-070) puts it to Phòng thủ and locks its attacks through its owner's next turn.
// A unit still on the field afterwards gets its Khi được Triệu hồi thường.
func (g *Game) answerSummonTrap(id string) {
	ps := g.pendingSummon
	g.pendingSummon = nil
	g.decision = nil
	owner := other(ps.player)
	result := SummonTrapResult{}
	g.then(func(g *Game) { g.resumeSummon(ps, result) })
	zs, ok := strings.CutPrefix(id, "trap:")
	if !ok {
		return
	}
	z, _ := strconv.Atoi(zs)
	s := g.spells[owner][z]
	s.FaceDown = false
	c := s.Card
	g.emit(Event{Player: owner, Type: EvTrap, Card: &c, Zone: zs})
	g.startChain(&link{kind: linkTrap, controller: owner, card: c, trigger: TriggerOppSummon, slot: -1, zone: z,
		resolve: func(g *Game) {
			g.emit(Event{Player: owner, Type: EvEffect, Card: &c, Detail: TriggerOppSummon})
			if te, ok := g.effects.(SummonTrapEffects); ok {
				result = te.OnTriggerSummon(effectAPI{g: g, hook: hookTrap, owner: owner, card: c, slot: -1, trigger: TriggerOppSummon}, owner, c, ps.info)
			}
			g.spendFiredTrap(owner, z, s)
		},
		onNegate: func(g *Game) { g.spendFiredTrap(owner, z, s) },
	})
}

// resumeSummon is the rest of a paused Triệu hồi thường, run as a step after the window's answer:
// the trap's result applies to the summoned unit if it is still in its slot and the game is not
// over, its effects resolve (checkpoint), and a unit still on the field gets its Khi được Triệu
// hồi thường.
func (g *Game) resumeSummon(ps *pendingSummon, result SummonTrapResult) {
	if !g.over && result.Action == SummonTrapRevealSets {
		g.showSets(ps.field)
	}
	if !g.over && g.fields[ps.field][ps.slot] == ps.unit {
		switch result.Action {
		case SummonTrapReturn:
			g.recall(ps.field, ps.slot, RecallHand)
		case SummonTrapDestroy:
			g.destroyByEffect(ps.field, ps.slot)
		case SummonTrapSleep:
			g.sleepUnit(ps.field, ps.slot)
		}
	}
	g.then(stepCheckpoint, func(g *Game) { g.fireSummoned(ps.field, ps.slot, ps.unit) })
}

// sleepUnit puts p's unit in slot to Phòng thủ (change_stance with detail effect, none when it is
// already there; StanceChanged is not set) and locks it out of attacking through the end of its
// owner's next turn (EFX-070). A summon trap answers in the summoner's turn, so that is turn+2.
func (g *Game) sleepUnit(p PlayerID, slot int) {
	u := g.fields[p][slot]
	if u.Stance != StanceDefense {
		u.Stance = StanceDefense
		c, s := u.Card, slot
		g.emit(Event{Player: p, Type: EvChangeStance, Card: &c, Slot: &s, Detail: "effect"})
	}
	g.lockUnit(p, slot, g.turn+2)
}

// insertInHand puts c at a random position of p's hand, drawn with the match RNG, and returns
// that index; the rest of the hand keeps its order. A card that becomes known while it enters the
// hand lands this way, so the opponent cannot track it by position (EFX-021).
func (g *Game) insertInHand(p PlayerID, c Card) int {
	handIdx := g.rng.IntN(len(g.hands[p]) + 1)
	g.hands[p] = slices.Insert(g.hands[p], handIdx, c)
	return handIdx
}

// returnToHand sends p's unit in slot to a random position of p's hand: not a destroy (no Bị
// phá, no Xuống mộ) and what it gained on the field is lost. Only cards come here (recall
// routes a token elsewhere). The return event carries the insert index,
// which only the owner sees (ViewEvents).
func (g *Game) returnToHand(p PlayerID, slot int) {
	if home := g.homeOf(p, g.fields[p][slot]); home != p {
		g.recallForeign(p, slot, home, RecallHand) // a foreign unit returns to its owner's hand (RUL-021)
		return
	}
	c := g.fields[p][slot].Card
	mat := g.fields[p][slot].Material
	g.leaveField(p, slot, func() {
		// The index is drawn after the slot empties and before the insert; the rest of the hand
		// keeps its order.
		handIdx := g.insertInHand(p, c)
		g.emit(Event{Player: p, Type: EvReturn, Card: &c, Slot: &slot, HandIdx: &handIdx})
		g.materialHome(p, slot, mat, RecallHand)
	}, nil)
}
