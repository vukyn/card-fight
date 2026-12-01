package engine

import (
	"errors"
	"fmt"
)

// RecallTo is where a recalled unit goes: its owner's hand or deck.
type RecallTo string

const (
	RecallHand RecallTo = "hand"
	RecallDeck RecallTo = "deck"
)

// ErrBadRecall is returned by Recall for a call the rules do not allow; nothing moves.
var ErrBadRecall = errors.New("bad recall")

// recall sends p's unit in slot back to its owner's hand or deck. It is not a destroy: no Bị phá,
// no Xuống mộ, no destroy event, and Bất tử, Arcane Ward and turn wards never stop it; equips
// detach through leaveField and what the unit gained on the field is lost. Hand: a random
// position (returnToHand). Deck: the card joins the deck, which is shuffled with the match RNG;
// events return (detail deck) then shuffle. A token goes nowhere: return with detail token.
// Nothing happens after game over or for an empty slot.
func (g *Game) recall(p PlayerID, slot int, to RecallTo) {
	if g.over || slot < 0 || slot >= len(g.fields[p]) || g.fields[p][slot] == nil {
		return
	}
	c := g.fields[p][slot].Card
	mat := g.fields[p][slot].Material
	if home := g.homeOf(p, g.fields[p][slot]); home != p {
		g.recallForeign(p, slot, home, to) // a foreign unit goes to its owner's hand or deck (RUL-021)
		return
	}
	switch {
	case c.Token || (c.Created && to == RecallDeck): // a created card never enters a deck (EFX-065)
		g.leaveField(p, slot, func() {
			g.emit(Event{Player: p, Type: EvReturn, Card: &c, Slot: &slot, Detail: "token"})
			if g.materialHome(p, slot, mat, to) && to == RecallDeck {
				d := g.decks[p]
				g.rng.Shuffle(len(d), func(i, j int) { d[i], d[j] = d[j], d[i] })
				g.emit(Event{Player: p, Type: EvShuffle})
			}
		}, nil)
	case to == RecallDeck:
		g.leaveField(p, slot, func() {
			g.decks[p] = append(g.decks[p], c)
			g.emit(Event{Player: p, Type: EvReturn, Card: &c, Slot: &slot, Detail: string(RecallDeck)})
			g.materialHome(p, slot, mat, RecallDeck) // both are shuffled in together
			d := g.decks[p]
			g.rng.Shuffle(len(d), func(i, j int) { d[i], d[j] = d[j], d[i] })
			g.emit(Event{Player: p, Type: EvShuffle})
		}, nil)
	default:
		g.returnToHand(p, slot)
	}
}

// Recall is ctx.recall: Thu hồi one unit of player (either side) in slot to hand or deck. Only in
// on_choice of a per_turn or cast decision; a bad player, slot, empty slot or destination is an
// error and moves nothing. After game over it does nothing.
func (a effectAPI) Recall(player PlayerID, slot int, to RecallTo) error {
	g := a.g
	switch {
	case a.hook != hookChoice || (a.trigger != TriggerPerTurn && a.trigger != TriggerCast):
		return fmt.Errorf("%w: only allowed in on_choice of a per_turn or cast decision", ErrBadRecall)
	case !validPlayer(player):
		return fmt.Errorf("%w: bad player", ErrBadRecall)
	case to != RecallHand && to != RecallDeck:
		return fmt.Errorf("%w: to must be %q or %q", ErrBadRecall, RecallHand, RecallDeck)
	case slot < 0 || slot >= len(g.fields[player]) || g.fields[player][slot] == nil:
		return fmt.Errorf("%w: no unit in slot %d", ErrBadRecall, slot)
	}
	g.recall(player, slot, to)
	return nil
}
