package engine

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Chains (RUL-018). Every link is pushed on g.chain. The side opposite the newest link's
// controller may answer it with a set opp_effect trap: only when it holds one that can fire does a
// private response window open (window "chain"); a fired trap becomes the next link and the other
// side may answer it in turn. When the side to answer passes, or holds nothing that can fire, the
// chain resolves last in, first out (resolveChain). A trap that negates marks the link directly
// below it, which then resolves as nothing (a negate event), keeping whatever was paid to start it.
//
// Hand traps (RUL-030): the window also opens while the answerer's hand is not empty and that
// player has not answered from the hand this turn, both public facts, so whether a window opens
// says nothing about the hand. A Từ tay monster in the hand whose gate is open is offered as
// "hand:<idx>"; answering with it spends the card to the graveyard and pushes it as a link.

// chainWindow is the Window of the private decision that answers the newest link of a chain.
const chainWindow = "chain"

// ChainWindow is chainWindow for other packages (the match auto-skips a skip-only window, RUL-030).
const ChainWindow = chainWindow

// LinkCard is the public card of a chain link, as a chain trap reads it. Type is "monster",
// "spell" or "trap"; Faction is "" when the card has none (always for a token).
type LinkCard struct {
	ID, Name, Type, Faction string
}

// LinkInfo is a chain link as an opp_effect trap reads it: what started it (Kind: "activate",
// "cast", "trap" or "trigger"), its trigger id, its controller and its card. Only public data.
//
// Window is the window being answered: "chain" (RUL-030) or "third_summon" (EFX-078). In the
// third-summon window there is no link: Controller is the turn player, Count their summon count
// this turn, and Kind, Trigger and Card are empty.
type LinkInfo struct {
	Kind       string
	Trigger    string
	Controller PlayerID
	Card       LinkCard
	Window     string
	Count      int
}

// ChainTrapResult is what a fired opp_effect trap does: Negate negates the link it answered;
// Ward (EFX-055, WardDestroy or WardDamage, "" = none) sets the trap owner's turn-wide ward when
// the trap's link resolves, alone or with Negate. OppDraw (1..2, 0 = none; EFX-055 card 9) makes the
// opponent of the trap's owner draw that many once the result is applied.
//
// Two keys belong to a hand trap's result only (RUL-030); the engine ignores them on a chain
// trap's. DeckLock locks the opponent's deck for the rest of the turn: no effect moves a card from
// it to the hand. SummonDraw (1..2, 0 = none) makes the owner draw 1 each time the opponent Special
// Summons for the rest of the turn, at most that many times.
//
// OppMill (1..5, 0 = none; EFX-086) sends the top cards of the deck of the trap owner's opponent
// to their graveyard when the result is applied, as a mill (a short deck mills what it holds and
// never loses).
type ChainTrapResult struct {
	Negate     bool
	Ward       string
	OppDraw    int
	DeckLock   bool
	SummonDraw int
	OppMill    int
}

// ChainTrapEffects is implemented by an Effects that runs opp_effect traps (RUL-018). The engine
// type-asserts it, as for TrapEffects; without it no chain window ever opens.
type ChainTrapEffects interface {
	// CanTriggerChain reports whether the owner's face-down trap may answer this link. It must
	// not change the game.
	CanTriggerChain(api EffectAPI, owner PlayerID, card Card, ev LinkInfo) bool
	// OnTriggerChain runs when the trap's own link resolves and returns what it does to the link
	// it answered. It must not change the game: the engine applies the result.
	OnTriggerChain(api EffectAPI, owner PlayerID, card Card, ev LinkInfo) ChainTrapResult
}

// DrawChainTrapEffects is implemented by an Effects that runs opp_draw_effect traps (EFX-086): a
// set trap that answers only a link whose effect line draws or searches (Effect.Draws). Same
// contract as ChainTrapEffects; without it no such trap is offered.
type DrawChainTrapEffects interface {
	CanTriggerDrawChain(api EffectAPI, owner PlayerID, card Card, ev LinkInfo) bool
	OnTriggerDrawChain(api EffectAPI, owner PlayerID, card Card, ev LinkInfo) ChainTrapResult
}

// HandTrapEffects is implemented by an Effects that runs Từ tay monsters (RUL-030). The engine
// type-asserts it; without it no hand window ever opens.
type HandTrapEffects interface {
	// CanTriggerHand reports whether the owner's hand card may answer this link. It must not
	// change the game.
	CanTriggerHand(api EffectAPI, owner PlayerID, card Card, ev LinkInfo) bool
	// OnTriggerHand runs when the hand card's own link resolves and returns what it does, with
	// the shape of a chain trap's result. It must not change the game: the engine applies it.
	OnTriggerHand(api EffectAPI, owner PlayerID, card Card, ev LinkInfo) ChainTrapResult
}

// ChainLinkView is one link of the open chain in a view. Every link's card is public.
type ChainLinkView struct {
	Player  PlayerID `json:"player"`
	Card    Card     `json:"card"`
	Kind    string   `json:"kind"`
	Trigger string   `json:"trigger"`
}

// linkCardOf describes c as a chain trap reads it.
func linkCardOf(c Card) LinkCard {
	lc := LinkCard{ID: c.ID, Name: c.Name, Type: c.Type, Faction: c.Faction}
	if c.IsMonster() {
		lc.Type = "monster"
	}
	if c.Token {
		lc.Faction = ""
	}
	return lc
}

// draws reports whether l's effect line is labelled as drawing or searching (EFX-086): the
// card's effect whose trigger is the link's. A link with no such line does not draw.
func (l *link) draws() bool {
	for _, e := range l.card.Effects {
		if e.Trigger == l.trigger {
			return e.Draws
		}
	}
	return false
}

// info is l as a chain trap reads it.
func (l *link) info() LinkInfo {
	return LinkInfo{Kind: string(l.kind), Trigger: l.trigger, Controller: l.controller, Card: linkCardOf(l.card), Window: chainWindow}
}

// push adds l to the open chain. When the side opposite its controller holds a trap that can
// answer it, or may still answer from the hand (handWindow), a private chain window opens for
// that side; otherwise the chain resolves at once.
// The chain event goes out for every link from the second on, and for link 1 only when a window
// opens on it. Nothing is pushed after game over.
func (g *Game) push(l *link) {
	if g.over {
		return
	}
	g.chain = append(g.chain, l)
	depth := len(g.chain)
	if depth > 1 {
		g.announce(l, depth)
	}
	answerer := other(l.controller)
	zones := g.firableChainTraps(answerer, l)
	if len(zones) == 0 && !g.handWindow(answerer) {
		g.resolveChain()
		return
	}
	if depth == 1 {
		g.announce(l, depth)
	}
	idxs := g.firableHandTraps(answerer, l)
	opts := make([]ChoiceOption, 0, len(zones)+len(idxs)+1)
	for _, z := range zones {
		opts = append(opts, ChoiceOption{ID: fmt.Sprintf("trap:%d", z), Label: g.spells[answerer][z].Card.Name, LabelEN: g.spells[answerer][z].Card.Name})
	}
	for _, i := range idxs {
		c := g.hands[answerer][i]
		opts = append(opts, ChoiceOption{ID: fmt.Sprintf("hand:%d", i), Label: c.Name, LabelEN: c.Name, Card: c.ID})
	}
	opts = append(opts, ChoiceOption{ID: "skip", Label: skipLabel, LabelEN: skipLabelEN})
	// The decision card is the link being answered: it is public, unlike the traps that may answer.
	c := l.card
	g.decision = &Decision{Decider: answerer, Card: c, Trigger: TriggerOppEffect, Options: opts, Private: true, Window: chainWindow}
	g.emit(Event{Player: answerer, Type: EvDecision, Card: &c, Detail: "open", Trigger: TriggerOppEffect})
}

// announce emits the chain event of l at depth.
func (g *Game) announce(l *link, depth int) {
	c := l.card
	g.emit(Event{Player: l.controller, Type: EvChain, Card: &c, Detail: string(l.kind), Trigger: l.trigger, Link: depth})
}

// firableChainTraps lists, in ascending zone order, answerer's set traps that may answer top
// (chainTrapTrigger). A side never answers its own link, and nothing fires after game over.
func (g *Game) firableChainTraps(answerer PlayerID, top *link) []int {
	if g.over || top.controller == answerer {
		return nil
	}
	var zones []int
	for z := range g.spells[answerer] {
		if g.chainTrapTrigger(answerer, z, top) != "" {
			zones = append(zones, z)
		}
	}
	return zones
}

// chainTrapTrigger is the trigger answerer's zone z fires with against top, "" when it cannot
// answer: a trap face down, set in an earlier turn, with a loaded script and an open gate for
// opp_effect (any link, ChainTrapEffects) or opp_draw_effect (a link whose line draws,
// DrawChainTrapEffects; EFX-086). A card holding both is one option and fires as opp_effect when
// that gate is open, else as opp_draw_effect.
func (g *Game) chainTrapTrigger(answerer PlayerID, z int, top *link) string {
	s := g.spells[answerer][z]
	if s == nil || !s.FaceDown || s.SetTurn == g.turn || !g.effects.Handles(s.Card.ID) {
		return ""
	}
	gate := func(trigger string, can func(EffectAPI, PlayerID, Card, LinkInfo) bool) bool {
		api := effectAPI{g: g, hook: hookTrapGate, owner: answerer, card: s.Card, slot: -1, trigger: trigger}
		return can(api, answerer, s.Card, top.info())
	}
	if ce, ok := g.effects.(ChainTrapEffects); ok && s.Card.HasTrigger(TriggerOppEffect) && gate(TriggerOppEffect, ce.CanTriggerChain) {
		return TriggerOppEffect
	}
	if de, ok := g.effects.(DrawChainTrapEffects); ok && top.draws() && s.Card.HasTrigger(TriggerOppDrawEffect) && gate(TriggerOppDrawEffect, de.CanTriggerDrawChain) {
		return TriggerOppDrawEffect
	}
	return ""
}

// handWindow reports whether answerer may still answer the top link from the hand (RUL-030): its hand is
// not empty and it has not answered from the hand this turn. It reads only public facts, so it
// opens the window whatever the hand holds. Never after game over or without HandTrapEffects.
// answerer is always the side opposite top's controller (push).
func (g *Game) handWindow(answerer PlayerID) bool {
	_, ok := g.effects.(HandTrapEffects)
	return ok && !g.over && len(g.hands[answerer]) > 0 && !g.handTrapUsed[answerer]
}

// firableHandTraps lists, in hand order, the indices of answerer's hand cards that may answer
// top: a non-token monster with a loaded from_hand effect whose gate is open, while handWindow holds.
// Copies of one card are one option: only the lowest index of each card id is listed.
func (g *Game) firableHandTraps(answerer PlayerID, top *link) []int {
	if !g.handWindow(answerer) {
		return nil
	}
	he := g.effects.(HandTrapEffects)
	info := top.info()
	return g.handTrapOptions(answerer, func(api EffectAPI, c Card) bool { return he.CanTriggerHand(api, answerer, c, info) })
}

// handTrapOptions lists, in hand order, the indices of answerer's hand cards whose gate opens: a
// non-token monster with a loaded from_hand effect, one per card id (the lowest index). The
// caller checks the window's public facts first.
func (g *Game) handTrapOptions(answerer PlayerID, gate func(api EffectAPI, c Card) bool) []int {
	var idxs []int
	seen := map[string]bool{}
	for i, c := range g.hands[answerer] {
		if !c.IsMonster() || c.Token || !c.HasTrigger(TriggerFromHand) || !g.effects.Handles(c.ID) || seen[c.ID] {
			continue
		}
		seen[c.ID] = true
		api := effectAPI{g: g, hook: hookTrapGate, owner: answerer, card: c, slot: -1, trigger: TriggerFromHand}
		if gate(api, c) {
			idxs = append(idxs, i)
		}
	}
	return idxs
}

// answerChain closes the open chain window with the answer id. "skip" resolves the chain;
// "hand:<idx>" answers from the hand (answerHand).
// "trap:<zone>" reveals that trap (trap event; it stays in its zone face up until its link
// resolves) and pushes it as the next link, which the other side may answer in turn. When the
// trap's link resolves it emits effect, runs OnTriggerChain and, on Negate, negates the link it
// answered; resolved or negated, the trap then leaves its zone for the graveyard (no destroy event).
func (g *Game) answerChain(id string) {
	answerer := g.decision.Decider
	g.decision = nil
	if is, ok := strings.CutPrefix(id, "hand:"); ok {
		g.answerHand(answerer, is)
		return
	}
	zs, ok := strings.CutPrefix(id, "trap:")
	if !ok {
		g.resolveChain()
		return
	}
	z, _ := strconv.Atoi(zs)
	below := g.chain[len(g.chain)-1]
	// The trigger is read before the reveal, while the gates see what the window saw.
	trigger := g.chainTrapTrigger(answerer, z, below)
	if trigger == "" {
		trigger = TriggerOppEffect
	}
	s := g.spells[answerer][z]
	s.FaceDown = false
	c := s.Card
	g.emit(Event{Player: answerer, Type: EvTrap, Card: &c, Zone: zs})
	g.push(&link{kind: linkTrap, controller: answerer, card: c, trigger: trigger, slot: -1, zone: z,
		resolve: func(g *Game) {
			g.emit(Event{Player: answerer, Type: EvEffect, Card: &c, Detail: trigger})
			api := effectAPI{g: g, hook: hookTrap, owner: answerer, card: c, slot: -1, trigger: trigger}
			if de, ok := g.effects.(DrawChainTrapEffects); ok && trigger == TriggerOppDrawEffect {
				g.applyChainResult(answerer, below, de.OnTriggerDrawChain(api, answerer, c, below.info()), false)
			} else if ce, ok := g.effects.(ChainTrapEffects); ok && trigger == TriggerOppEffect {
				g.applyChainResult(answerer, below, ce.OnTriggerChain(api, answerer, c, below.info()), false)
			}
			g.spendFiredTrap(answerer, z, s)
		},
		onNegate: func(g *Game) { g.spendFiredTrap(answerer, z, s) },
	})
}

// answerHand answers the open chain from answerer's hand index is (RUL-030), in this order: the
// card leaves the hand for the graveyard (its Xuống mộ is raised as for any card reaching it), a
// public hand_trap event names it, the player's once-per-turn mark is set, and the card is pushed
// as a link the other side may answer. When that link resolves it emits effect (detail
// from_hand), runs OnTriggerHand and applies the result as a chain trap's; negated, it does
// nothing (the card and the mark stay spent). An index that no longer holds a Từ tay card
// resolves the chain instead.
func (g *Game) answerHand(answerer PlayerID, is string) {
	i, err := strconv.Atoi(is)
	hand := g.hands[answerer]
	if err != nil || i < 0 || i >= len(hand) || !hand[i].HasTrigger(TriggerFromHand) {
		g.resolveChain()
		return
	}
	c := hand[i]
	g.hands[answerer] = slices.Delete(slices.Clone(hand), i, i+1)
	g.toGraveyard(answerer, c)
	g.emit(Event{Player: answerer, Type: EvHandTrap, Card: &c})
	g.handTrapUsed[answerer] = true
	below := g.chain[len(g.chain)-1]
	g.push(&link{kind: linkHand, controller: answerer, card: c, trigger: TriggerFromHand, slot: -1, zone: -1,
		resolve: func(g *Game) {
			g.emit(Event{Player: answerer, Type: EvEffect, Card: &c, Detail: TriggerFromHand})
			if he, ok := g.effects.(HandTrapEffects); ok {
				api := effectAPI{g: g, hook: hookTrap, owner: answerer, card: c, slot: -1, trigger: TriggerFromHand}
				g.applyChainResult(answerer, below, he.OnTriggerHand(api, answerer, c, below.info()), true)
			}
		},
	})
}

// applyChainResult applies what owner's answering link (a chain trap or a hand trap) returned
// against below, the link it answered: Negate negates below, Ward sets owner's turn-wide ward and
// OppDraw makes owner's opponent draw. A hand trap's result (hand) may also set DeckLock on the
// opponent and SummonDraw for owner (RUL-030); both are set before the opponent's draw, so a lock
// covers it.
func (g *Game) applyChainResult(owner PlayerID, below *link, res ChainTrapResult, hand bool) {
	if res.Negate {
		below.negated = true
	}
	// Set before the answered link resolves, so it covers what that link does (EFX-055).
	g.setWard(owner, res.Ward)
	if hand && res.DeckLock {
		g.setDeckLock(other(owner))
	}
	if hand && res.SummonDraw > 0 {
		g.summonDraw[owner] = summonDraw{turn: g.turn, left: min(res.SummonDraw, maxSummonDraw)}
	}
	// The mill lands now, before the answered link resolves, so a draw below reads the new top.
	if res.OppMill > 0 {
		g.millTop(other(owner), min(res.OppMill, maxMill))
	}
	// The opponent's draw comes after the negate (an empty deck loses, RUL-032; the engine caps
	// the count). With a negate it waits for the answered link's negate event, so the log reads
	// negate first, then draw.
	oppDraw := func(g *Game) {
		for range min(res.OppDraw, 2) {
			if !g.effectDraw(1 - owner) {
				break
			}
		}
	}
	if res.Negate && res.OppDraw > 0 {
		prev := below.onNegate
		below.onNegate = func(g *Game) {
			if prev != nil {
				prev(g)
			}
			oppDraw(g)
		}
	} else {
		oppDraw(g)
	}
}

// spendFiredTrap sends a fired trap from p's zone z to the graveyard once its link is done, as an
// instant spell (no destroy, no discard event). Nothing happens when the zone no longer holds it.
func (g *Game) spendFiredTrap(p PlayerID, z int, s *SpellSlot) {
	if g.spells[p][z] != s {
		return
	}
	g.spells[p][z] = nil
	g.toGraveyard(p, s.Card)
}

// viewChain is the open chain, bottom first, nil when there is none. Public in both seats.
func (g *Game) viewChain() []ChainLinkView {
	if len(g.chain) == 0 {
		return nil
	}
	out := make([]ChainLinkView, 0, len(g.chain))
	for _, l := range g.chain {
		out = append(out, ChainLinkView{Player: l.controller, Card: l.card, Kind: string(l.kind), Trigger: l.trigger})
	}
	return out
}
