package engine

import (
	"fmt"
	"strconv"
	"strings"
)

// Chains (RUL-018). Every link is pushed on g.chain. The side opposite the newest link's
// controller may answer it with a set opp_effect trap: only when it holds one that can fire does a
// private response window open (window "chain"); a fired trap becomes the next link and the other
// side may answer it in turn. When the side to answer passes, or holds nothing that can fire, the
// chain resolves last in, first out (resolveChain). A trap that negates marks the link directly
// below it, which then resolves as nothing (a negate event), keeping whatever was paid to start it.

// chainWindow is the Window of the private decision that answers the newest link of a chain.
const chainWindow = "chain"

// LinkCard is the public card of a chain link, as a chain trap reads it. Type is "monster",
// "spell" or "trap"; Faction is "" when the card has none (always for a token).
type LinkCard struct {
	ID, Name, Type, Faction string
}

// LinkInfo is a chain link as an opp_effect trap reads it: what started it (Kind: "activate",
// "cast", "trap" or "trigger"), its trigger id, its controller and its card. Only public data.
type LinkInfo struct {
	Kind       string
	Trigger    string
	Controller PlayerID
	Card       LinkCard
}

// ChainTrapResult is what a fired opp_effect trap does: Negate negates the link it answered;
// Ward (EFX-055, WardDestroy or WardDamage, "" = none) sets the trap owner's turn-wide ward when
// the trap's link resolves, alone or with Negate. OppDraw (1..2, 0 = none; EFX-055 card 9) makes the
// opponent of the trap's owner draw that many once the result is applied.
type ChainTrapResult struct {
	Negate  bool
	Ward    string
	OppDraw int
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

// info is l as a chain trap reads it.
func (l *link) info() LinkInfo {
	return LinkInfo{Kind: string(l.kind), Trigger: l.trigger, Controller: l.controller, Card: linkCardOf(l.card)}
}

// push adds l to the open chain. When the side opposite its controller holds a trap that can
// answer it, a private chain window opens for that side; otherwise the chain resolves at once.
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
	if len(zones) == 0 {
		g.resolveChain()
		return
	}
	if depth == 1 {
		g.announce(l, depth)
	}
	opts := make([]ChoiceOption, 0, len(zones)+1)
	for _, z := range zones {
		opts = append(opts, ChoiceOption{ID: fmt.Sprintf("trap:%d", z), Label: g.spells[answerer][z].Card.Name, LabelEN: g.spells[answerer][z].Card.Name})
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

// firableChainTraps lists, in ascending zone order, answerer's set traps that may answer top:
// face down, set in an earlier turn, with a loaded opp_effect effect whose gate is open. A side
// never answers its own link, and nothing fires after game over or without ChainTrapEffects.
func (g *Game) firableChainTraps(answerer PlayerID, top *link) []int {
	ce, ok := g.effects.(ChainTrapEffects)
	if !ok || g.over || top.controller == answerer {
		return nil
	}
	info := top.info()
	var zones []int
	for z, s := range g.spells[answerer] {
		if s == nil || !s.FaceDown || s.SetTurn == g.turn || !s.Card.HasTrigger(TriggerOppEffect) || !g.effects.Handles(s.Card.ID) {
			continue
		}
		api := effectAPI{g: g, hook: hookTrapGate, owner: answerer, card: s.Card, slot: -1, trigger: TriggerOppEffect}
		if ce.CanTriggerChain(api, answerer, s.Card, info) {
			zones = append(zones, z)
		}
	}
	return zones
}

// answerChain closes the open chain window with the answer id. "skip" resolves the chain.
// "trap:<zone>" reveals that trap (trap event; it stays in its zone face up until its link
// resolves) and pushes it as the next link, which the other side may answer in turn. When the
// trap's link resolves it emits effect, runs OnTriggerChain and, on Negate, negates the link it
// answered; resolved or negated, the trap then leaves its zone for the graveyard (no destroy event).
func (g *Game) answerChain(id string) {
	answerer := g.decision.Decider
	g.decision = nil
	zs, ok := strings.CutPrefix(id, "trap:")
	if !ok {
		g.resolveChain()
		return
	}
	z, _ := strconv.Atoi(zs)
	s := g.spells[answerer][z]
	s.FaceDown = false
	c := s.Card
	g.emit(Event{Player: answerer, Type: EvTrap, Card: &c, Zone: zs})
	below := g.chain[len(g.chain)-1]
	g.push(&link{kind: linkTrap, controller: answerer, card: c, trigger: TriggerOppEffect, slot: -1, zone: z,
		resolve: func(g *Game) {
			g.emit(Event{Player: answerer, Type: EvEffect, Card: &c, Detail: TriggerOppEffect})
			if ce, ok := g.effects.(ChainTrapEffects); ok {
				api := effectAPI{g: g, hook: hookTrap, owner: answerer, card: c, slot: -1, trigger: TriggerOppEffect}
				res := ce.OnTriggerChain(api, answerer, c, below.info())
				if res.Negate {
					below.negated = true
				}
				// Set before the answered link resolves, so it covers what that link does (EFX-055).
				g.setWard(answerer, res.Ward)
				// The opponent's draw comes after the negate (an empty deck draws nothing, the
				// engine caps the count). With a negate it waits for the answered link's negate
				// event, so the log reads negate first, then draw.
				oppDraw := func(g *Game) {
					for range min(res.OppDraw, 2) {
						if g.over || !g.draw(1-answerer) {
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
			g.spendFiredTrap(answerer, z, s)
		},
		onNegate: func(g *Game) { g.spendFiredTrap(answerer, z, s) },
	})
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
