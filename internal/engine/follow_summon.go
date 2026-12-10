package engine

import (
	"slices"
	"strconv"
	"strings"
)

// Xuống theo quân (CRD-040): a monster with FollowSummon waits in its owner's hand and may come
// down beside one of its owner's monsters of FollowSummon.Faction. Every unit that lands on its
// summoner's own field (a Triệu hồi thường or any Special Summon) is noted (noteFollow); settle then
// opens one decision per noted landing, once nothing else is left to resolve and before the
// third-summon window. The decision opens only while that player holds a FollowSummon card for the
// landed unit's faction and has a free slot, so its opening tells the opponent such a card is in
// that hand: an owner-approved exception (2026-12-10) to "a private step always opens while a slot
// is free", for this rule only. The options never name a hand index.

// FollowSummonKeyword is the keyword id of the rule; the decision carries it as its Trigger.
const FollowSummonKeyword = "follow_summon"

// followWindow is the Window of the follow decision; answers are routed by it.
const followWindow = "follow"

// FollowSummon is a monster's follow_summon rule (CRD-040): while it is in its owner's hand, each
// time another monster of Faction (not a copy of this card) lands on its owner's field, its owner
// may Special Summon it from the hand.
type FollowSummon struct {
	Faction string `json:"faction"`
}

// followDue is one landing the follow rule still has to look at.
type followDue struct {
	player PlayerID
	card   Card
}

// noteFollow records that summoner landed c on field player p's field. Only a unit that lands on its
// summoner's own field and is not foreign counts; a token or a card without a faction never does.
func (g *Game) noteFollow(p, summoner PlayerID, c Card, foreign bool) {
	if g.over || !validPlayer(p) || p != summoner || foreign || c.Token || c.Faction == "" {
		return
	}
	g.follows = append(g.follows, followDue{player: p, card: c})
}

// followCard is the index of the first card in p's hand that may follow landed, or -1: a monster
// whose FollowSummon names landed's faction, with another id, that p may Special Summon.
func (g *Game) followCard(p PlayerID, landed Card) int {
	return slices.IndexFunc(g.hands[p], func(c Card) bool {
		return c.IsMonster() && c.FollowSummon != nil && c.FollowSummon.Faction == landed.Faction && c.ID != landed.ID &&
			g.specialSummonRefusal(p, c, nil) == ""
	})
}

// openFollow opens the next noted landing's decision and reports whether one opened. It runs only
// when nothing else is left (no chain, decision, offer, trigger or step) and the game goes on;
// a landing whose player holds no card that may follow it, or has no free slot, is dropped.
// Options: "follow:<slot>:<stance>" per free slot and stance, then "skip"; private.
func (g *Game) openFollow() bool {
	for len(g.follows) > 0 {
		if g.over {
			g.follows = nil
			return false
		}
		if len(g.chain) > 0 || g.decision != nil || len(g.offers) > 0 || len(g.triggers) > 0 || len(g.pending) > 0 {
			return false
		}
		due := g.follows[0]
		g.follows = g.follows[1:]
		p := due.player
		i := g.followCard(p, due.card)
		free := g.freeSlots(p)
		if i < 0 || len(free) == 0 {
			continue
		}
		c := g.hands[p][i]
		opts := make([]ChoiceOption, 0, 2*len(free)+1)
		for _, s := range free {
			n := strconv.Itoa(s + 1)
			opts = append(opts,
				ChoiceOption{ID: "follow:" + strconv.Itoa(s) + ":" + string(StanceAttack), Label: "Ô " + n + " · Tấn công", LabelEN: "Slot " + n + " · Attack", Card: c.ID},
				ChoiceOption{ID: "follow:" + strconv.Itoa(s) + ":" + string(StanceDefense), Label: "Ô " + n + " · Phòng thủ", LabelEN: "Slot " + n + " · Defense", Card: c.ID})
		}
		opts = append(opts, ChoiceOption{ID: "skip", Label: skipLabel, LabelEN: skipLabelEN})
		if ValidateOptions(opts) != nil {
			continue
		}
		g.decision = &Decision{Decider: p, Card: c, Trigger: FollowSummonKeyword, Options: opts, Private: true, Window: followWindow}
		g.emit(Event{Player: p, Type: EvDecision, Card: &c, Detail: "open", Trigger: FollowSummonKeyword})
		return true
	}
	g.follows = nil
	return false
}

// answerFollow closes the follow decision. "skip" does nothing. "follow:<slot>:<stance>" Special
// Summons the first copy of the decision's card from the decider's hand to that slot through the
// effect-summon path (counted like every Special Summon; no cost, no Triệu hồi thường). A slot filled
// meanwhile, a card gone from the hand or a refusal moves nothing.
func (g *Game) answerFollow(id string) {
	d := g.decision
	g.decision = nil
	rest, ok := strings.CutPrefix(id, "follow:")
	if !ok || g.over {
		return
	}
	ss, st, ok := strings.Cut(rest, ":")
	slot, err := strconv.Atoi(ss)
	stance := Stance(st)
	p := d.Decider
	if !ok || err != nil || slot < 0 || slot >= len(g.fields[p]) || g.fields[p][slot] != nil || (stance != StanceAttack && stance != StanceDefense) {
		return
	}
	i := slices.IndexFunc(g.hands[p], func(c Card) bool { return c.ID == d.Card.ID && c.IsMonster() })
	if i < 0 {
		return
	}
	c := g.hands[p][i]
	if g.specialSummonRefusal(p, c, nil) != "" {
		return
	}
	g.hands[p] = slices.Delete(g.hands[p], i, i+1)
	g.placeEffectUnit(p, slot, stance, c, "", p)
	g.then(stepCheckpoint)
}
