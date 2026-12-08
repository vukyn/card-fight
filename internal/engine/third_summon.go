package engine

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The third-summon window (EFX-078). Every unit the turn player lands counts 1 (countSummon); the
// first time the count reaches 3 in a turn the window is due, once per turn. settle opens it for
// the other player once nothing is left to resolve (no chain, decision, trigger or step), on public
// facts only, as the RUL-030 chain window: a firable opp_third_summon trap, or a non-empty hand and
// an unused hand-trap mark. An answer starts a new chain, which the turn player may answer through
// the ordinary chain window; the engine applies the link's result keys (ThirdSummonResult).

// thirdSummonAt is the summon count that makes the window due.
const thirdSummonAt = 3

// SummonCount is how many units p landed during p's own turn this turn (EFX-078).
func (g *Game) SummonCount(p PlayerID) int {
	if !validPlayer(p) {
		return 0
	}
	return g.summons[p]
}

// countSummon counts one unit p landed. Only the turn player's summons count; the first time the
// count reaches thirdSummonAt in a turn, the third-summon window is due.
func (g *Game) countSummon(p PlayerID) {
	if g.over || !validPlayer(p) || p != g.current {
		return
	}
	g.summons[p]++
	if g.summons[p] >= thirdSummonAt && !g.thirdSummonDone {
		g.thirdSummonDone = true
		g.thirdSummonDue = true
	}
}

// thirdSummonInfo is the window as a card answering it reads it (ctx.event).
func (g *Game) thirdSummonInfo() LinkInfo {
	return LinkInfo{Window: ThirdSummonWindow, Controller: g.current, Count: g.summons[g.current]}
}

// firableThirdSummonTraps lists, in ascending zone order, answerer's set traps that may answer the
// window: face down, set in an earlier turn, with a loaded opp_third_summon effect whose gate is
// open.
func (g *Game) firableThirdSummonTraps(te ThirdSummonEffects, answerer PlayerID, info LinkInfo) []int {
	var zones []int
	for z, s := range g.spells[answerer] {
		if s == nil || !s.FaceDown || s.SetTurn == g.turn || !s.Card.HasTrigger(TriggerOppThirdSummon) || !g.effects.Handles(s.Card.ID) {
			continue
		}
		api := effectAPI{g: g, hook: hookTrapGate, owner: answerer, card: s.Card, slot: -1, trigger: TriggerOppThirdSummon}
		if te.CanTriggerThirdSummon(api, answerer, s.Card, info) {
			zones = append(zones, z)
		}
	}
	return zones
}

// openThirdSummon opens the due third-summon window for the non-turn player and reports whether
// it did. It runs only when nothing else is left (no chain, decision, trigger or step) and the game
// goes on; trying clears the due flag, so the window is tried once per turn. Options: "trap:<zone>"
// per firable trap, "hand:<idx>" per hand card whose gate opens (one per card id), then "skip";
// private, so the turn player sees no options.
func (g *Game) openThirdSummon() bool {
	if !g.thirdSummonDue || g.over || len(g.chain) > 0 || g.decision != nil || len(g.triggers) > 0 || len(g.pending) > 0 {
		return false
	}
	g.thirdSummonDue = false
	te, ok := g.effects.(ThirdSummonEffects)
	if !ok {
		return false
	}
	answerer := other(g.current)
	info := g.thirdSummonInfo()
	zones := g.firableThirdSummonTraps(te, answerer, info)
	hand := len(g.hands[answerer]) > 0 && !g.handTrapUsed[answerer]
	if len(zones) == 0 && !hand {
		return false
	}
	var idxs []int
	if hand {
		idxs = g.handTrapOptions(answerer, func(api EffectAPI, c Card) bool { return te.CanTriggerThirdSummon(api, answerer, c, info) })
	}
	opts := make([]ChoiceOption, 0, len(zones)+len(idxs)+1)
	for _, z := range zones {
		n := g.spells[answerer][z].Card.Name
		opts = append(opts, ChoiceOption{ID: fmt.Sprintf("trap:%d", z), Label: n, LabelEN: n})
	}
	for _, i := range idxs {
		c := g.hands[answerer][i]
		opts = append(opts, ChoiceOption{ID: fmt.Sprintf("hand:%d", i), Label: c.Name, LabelEN: c.Name, Card: c.ID})
	}
	opts = append(opts, ChoiceOption{ID: "skip", Label: skipLabel, LabelEN: skipLabelEN})
	g.decision = &Decision{Decider: answerer, Card: blankTrap(), Trigger: TriggerOppThirdSummon, Options: opts, Private: true, Window: ThirdSummonWindow}
	blank := blankTrap()
	g.emit(Event{Player: answerer, Type: EvDecision, Card: &blank, Detail: "open", Trigger: TriggerOppThirdSummon})
	return true
}

// answerThirdSummon closes the window with the answer id. "skip" does nothing. "trap:<zone>"
// reveals that trap (trap event) and starts a chain on it; when its link resolves it emits effect,
// applies its result and goes to the graveyard (negated: only the graveyard). "hand:<idx>" answers
// from the hand (answerThirdSummonHand).
func (g *Game) answerThirdSummon(id string) {
	answerer := g.decision.Decider
	g.decision = nil
	if is, ok := strings.CutPrefix(id, "hand:"); ok {
		g.answerThirdSummonHand(answerer, is)
		return
	}
	zs, ok := strings.CutPrefix(id, "trap:")
	if !ok {
		return
	}
	z, err := strconv.Atoi(zs)
	if err != nil || z < 0 || z >= len(g.spells[answerer]) || g.spells[answerer][z] == nil {
		return
	}
	s := g.spells[answerer][z]
	s.FaceDown = false
	c := s.Card
	g.emit(Event{Player: answerer, Type: EvTrap, Card: &c, Zone: zs})
	g.startChain(&link{kind: linkTrap, controller: answerer, card: c, trigger: TriggerOppThirdSummon, slot: -1, zone: z,
		resolve: func(g *Game) {
			g.emit(Event{Player: answerer, Type: EvEffect, Card: &c, Detail: TriggerOppThirdSummon})
			g.runThirdSummon(answerer, c, TriggerOppThirdSummon, nil)
			g.spendFiredTrap(answerer, z, s)
		},
		onNegate: func(g *Game) { g.spendFiredTrap(answerer, z, s) },
	})
}

// answerThirdSummonHand answers the window from answerer's hand index is, as answerHand does in a
// chain window: the card goes to the graveyard (its Xuống mộ raised), a public hand_trap event names
// it, the once-per-turn hand-trap mark is set, and the card starts a chain the turn player may
// answer. When its link resolves it emits effect (detail from_hand) and applies its result;
// negated, it does nothing. An index that no longer holds a Từ tay monster does nothing.
// The card is remembered by its graveyard index (a Dưới mộ source, kept aligned by dropGraveMark
// while the link holds it), so summon_self revives exactly this copy.
func (g *Game) answerThirdSummonHand(answerer PlayerID, is string) {
	i, err := strconv.Atoi(is)
	hand := g.hands[answerer]
	if err != nil || i < 0 || i >= len(hand) || !hand[i].IsMonster() || !hand[i].HasTrigger(TriggerFromHand) {
		return
	}
	c := hand[i]
	g.hands[answerer] = slices.Delete(slices.Clone(hand), i, i+1)
	// -1 when the card vanished on the way (a created card): summon_self then finds nothing.
	gs := &graveSource{owner: answerer, idx: -1, card: c}
	if !c.Created {
		gs.idx = len(g.discard[answerer])
	}
	g.graveSrcs = append(g.liveGraveSrcs(), gs)
	g.toGraveyard(answerer, c)
	g.emit(Event{Player: answerer, Type: EvHandTrap, Card: &c})
	g.handTrapUsed[answerer] = true
	g.startChain(&link{kind: linkHand, controller: answerer, card: c, trigger: TriggerFromHand, slot: -1, zone: -1, grave: gs,
		resolve: func(g *Game) {
			g.emit(Event{Player: answerer, Type: EvEffect, Card: &c, Detail: TriggerFromHand})
			g.runThirdSummon(answerer, c, TriggerFromHand, gs)
		},
	})
}

// runThirdSummon runs owner's card c's third-summon hook and applies its result: for a hand card
// (grave, its graveyard copy, is set) sacrifice_board, then summon_self, then opp_token; for a trap
// sacrifice_board, then destroy_summoned. An error, or a key the card's kind may not return
// (destroy_summoned on a hand card, summon_self or opp_token on a trap), refuses the whole result:
// nothing applies.
func (g *Game) runThirdSummon(owner PlayerID, c Card, trigger string, grave *graveSource) {
	te, ok := g.effects.(ThirdSummonEffects)
	if !ok || g.over {
		return
	}
	api := effectAPI{g: g, hook: hookTrap, owner: owner, card: c, slot: -1, trigger: trigger}
	res, err := te.OnTriggerThirdSummon(api, owner, c, g.thirdSummonInfo())
	hand := grave != nil
	if err != nil || (hand && res.DestroySummoned) || (!hand && (res.SummonSelf || res.OppToken != "")) {
		return
	}
	if res.SacrificeBoard {
		g.sacrificeBoard(owner)
	}
	if hand {
		if res.SummonSelf {
			g.summonFromGrave(grave)
		}
		if res.OppToken != "" {
			g.giveOppToken(owner, res.OppToken, res.OppTokenCard)
		}
		return
	}
	if res.DestroySummoned {
		g.destroySummoned()
	}
}

// boardUnit is one unit a board-wide effect snapshots before it acts.
type boardUnit struct {
	p    PlayerID
	slot int
	u    *Unit
}

// snapshotUnits lists every unit on each of ps's fields, in that order, slot order, keeping those
// keep accepts (nil = all).
func (g *Game) snapshotUnits(keep func(p PlayerID, u *Unit) bool, ps ...PlayerID) []boardUnit {
	var out []boardUnit
	for _, p := range ps {
		for slot, u := range g.fields[p] {
			if u != nil && (keep == nil || keep(p, u)) {
				out = append(out, boardUnit{p, slot, u})
			}
		}
	}
	return out
}

// sacrificeBoard (EFX-079) sacrifices every unit on both fields, owner's first, slot order, each
// re-checked before it leaves: sacrificeToGraveyard (sacrifice event, no Bị phá, Bất tử does not
// save, Xuống mộ raised, tokens and created cards vanish, equips go to their owners' graveyards, a
// foreign unit goes to its owner's). It stops on game over.
func (g *Game) sacrificeBoard(owner PlayerID) {
	for _, t := range g.snapshotUnits(nil, owner, other(owner)) {
		if g.over {
			return
		}
		if g.fields[t.p][t.slot] == t.u {
			g.sacrificeToGraveyard(t.p, t.slot)
		}
	}
}

// summonFromGrave Special Summons the graveyard card gs names to its owner's first free slot in
// attack stance. Nothing happens when that copy is no longer there, the field is full or the card
// may not be special-summoned there.
func (g *Game) summonFromGrave(gs *graveSource) {
	owner, i := gs.owner, gs.idx
	free := g.freeSlots(owner)
	if g.over || len(free) == 0 || i < 0 || i >= len(g.discard[owner]) || g.discard[owner][i].ID != gs.card.ID ||
		g.specialSummonRefusal(owner, g.discard[owner][i], nil) != "" {
		return
	}
	card := g.discard[owner][i]
	g.discard[owner] = slices.Delete(g.discard[owner], i, i+1)
	g.dropGraveMark(owner, i)
	g.placeEffectUnit(owner, free[0], StanceAttack, card, string(ZoneGrave), owner)
}

// giveOppToken puts one token tok (id) on owner's opponent's first free slot in attack stance, as
// owner's Special Summon. Nothing happens when tok is not a valid token named id or no slot is free.
func (g *Game) giveOppToken(owner PlayerID, id string, tok Card) {
	opp := other(owner)
	free := g.freeSlots(opp)
	n := utf8.RuneCountInString(tok.Name)
	if g.over || len(free) == 0 || tok.ID != id || len(id) <= len(tokenIDSuffix) || !strings.HasSuffix(id, tokenIDSuffix) ||
		n == 0 || n > maxTokenName || tok.ATK < 0 || tok.ATK > 99 || tok.DEF < 0 || tok.DEF > 99 {
		return
	}
	c := Card{ID: tok.ID, Name: tok.Name, ATK: tok.ATK, DEF: tok.DEF, Printing: tok.Printing, Token: true}
	g.placeEffectUnit(opp, free[0], StanceAttack, c, "", owner)
}

// destroySummoned destroys by effect (destroyByEffect: an equip's immunity and a destroy ward keep
// a unit, Bất tử never does) every unit the turn player controls that was summoned this turn, slot
// order, each re-checked first. It stops on game over.
func (g *Game) destroySummoned() {
	tp := g.current
	for _, t := range g.snapshotUnits(func(_ PlayerID, u *Unit) bool { return u.SummonedTurn == g.turn }, tp) {
		if g.over {
			return
		}
		if g.fields[t.p][t.slot] == t.u {
			g.destroyByEffect(t.p, t.slot)
		}
	}
}
