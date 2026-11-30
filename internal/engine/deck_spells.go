package engine

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
)

// Deck reads and moves for EFX-055 cards 1 and 2 (Grave Calling, Wayfinding).

// ErrBadDeckMove is returned by Mill and Search when the rules do not allow the move; nothing moves.
var ErrBadDeckMove = errors.New("bad deck move")

// deckKindMatches reports whether c is of a DeckCards kind: "monster" (never a spell, trap or
// token) or "environment" (an environment spell).
func deckKindMatches(kind string, c Card) bool {
	switch kind {
	case "monster":
		return c.IsMonster() && !c.Token
	case "environment":
		return c.Spell == SpellEnvironment
	}
	return false
}

// DeckCards lists the owner's own deck cards of kind, one per distinct id, sorted by name then id,
// never in deck order. It answers in a cast gate and in the choice hooks of a private decision
// (the deck is the owner's hidden zone); elsewhere, or for an unknown kind, it is nil.
func (a effectAPI) DeckCards(kind string) []Card {
	if (a.hook != hookCastGate && !a.Private()) || !validPlayer(a.owner) || (kind != "monster" && kind != "environment") {
		return nil
	}
	var out []Card
	for _, c := range a.g.decks[a.owner] {
		if deckKindMatches(kind, c) && !slices.ContainsFunc(out, func(o Card) bool { return o.ID == c.ID }) {
			out = append(out, c)
		}
	}
	slices.SortFunc(out, func(x, y Card) int { return cmp.Or(cmp.Compare(x.Name, y.Name), cmp.Compare(x.ID, y.ID)) })
	if out == nil {
		out = []Card{}
	}
	return out
}

// takeFromDeck removes the first card of kind with id from the owner's deck (nearest the top) and
// shuffles what is left with the match RNG. It is only allowed in on_choice of a cast decision.
func (a effectAPI) takeFromDeck(kind, id string) (Card, error) {
	g := a.g
	switch {
	case a.hook != hookChoice || a.trigger != TriggerCast:
		return Card{}, fmt.Errorf("%w: only allowed in on_choice of a cast decision", ErrBadDeckMove)
	case g.over:
		return Card{}, fmt.Errorf("%w: game over", ErrBadDeckMove)
	case !validPlayer(a.owner):
		return Card{}, fmt.Errorf("%w: bad owner", ErrBadDeckMove)
	}
	d := g.decks[a.owner]
	i := slices.IndexFunc(d, func(c Card) bool { return c.ID == id && deckKindMatches(kind, c) })
	if i < 0 {
		return Card{}, fmt.Errorf("%w: no %s %q in the deck", ErrBadDeckMove, kind, id)
	}
	c := d[i]
	d = slices.Delete(d, i, i+1)
	g.rng.Shuffle(len(d), func(i, j int) { d[i], d[j] = d[j], d[i] })
	g.decks[a.owner] = d
	return c, nil
}

// Mill sends a monster from the owner's deck to their graveyard (Grave Calling): a public mill event,
// the shuffle, then toGraveyard, so its Xuống mộ fires.
func (a effectAPI) Mill(id string) error {
	c, err := a.takeFromDeck("monster", id)
	if err != nil {
		return err
	}
	g := a.g
	g.emit(Event{Player: a.owner, Type: EvMill, Card: &c})
	g.emit(Event{Player: a.owner, Type: EvShuffle})
	g.toGraveyard(a.owner, c)
	return nil
}

// Search puts an environment spell from the owner's deck at a random position of their hand
// (Wayfinding; EFX-021, the card is public): a search event the opponent sees in full (owner
// decision 2026-11-28) whose hand_idx only the owner keeps, then the shuffle. RNG order: the
// deck shuffle, then the insert index.
func (a effectAPI) Search(id string) error {
	c, err := a.takeFromDeck("environment", id)
	if err != nil {
		return err
	}
	g := a.g
	handIdx := g.insertInHand(a.owner, c)
	g.emit(Event{Player: a.owner, Type: EvSearch, Card: &c, HandIdx: &handIdx})
	g.emit(Event{Player: a.owner, Type: EvShuffle})
	return nil
}

// ErrBadCreate is CreateInHand's refusal (EFX-065).
var ErrBadCreate = errors.New("bad create")

// CreateInHand is ctx.create_card (EFX-065): a Created copy of c lands at a random hand position
// (insertInHand, Wayfinding's rule); the create event shows the card to both seats, hand_idx to the
// owner only. A created card vanishes wherever it would reach the graveyard or a deck.
func (a effectAPI) CreateInHand(c Card) (int, error) {
	if c.Token || c.ID == "" {
		return -1, fmt.Errorf("%w: %q is not a card", ErrBadCreate, c.ID)
	}
	g := a.g
	if g.over {
		return -1, nil
	}
	c.Created = true
	handIdx := g.insertInHand(a.owner, c)
	g.emit(Event{Player: a.owner, Type: EvCreate, Card: &c, HandIdx: &handIdx})
	return handIdx, nil
}
