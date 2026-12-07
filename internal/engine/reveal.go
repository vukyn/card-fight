package engine

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
)

// The public deck reveal of Lua API v33 (EFX-055 card 11, Fortune Reading).

// MaxReveal is the most cards one RevealTop may reveal.
const MaxReveal = 5

// ErrBadReveal is returned by RevealTop and TakeRevealed when the rules do not allow the call;
// nothing changes.
var ErrBadReveal = errors.New("bad reveal")

// RevealedCard is one revealed deck card: Pos is its deck index when it was revealed (0 = top).
type RevealedCard struct {
	Pos  int  `json:"pos"`
	Card Card `json:"card"`
}

// activeReveal is the one reveal a game may hold: the owner's top cards when it was made, by
// position, and the position taken from it (-1 while none).
type activeReveal struct {
	owner  PlayerID
	source string // the id of the card whose effect revealed
	cards  []Card // cards[pos] is the card revealed at deck index pos
	deck   int    // the deck size when it was made
	taken  int
}

// deckIndex is where the card revealed at pos sits in the deck now: one place higher when the
// taken card was above it.
func (r *activeReveal) deckIndex(pos int) int {
	if r.taken >= 0 && r.taken < pos {
		return pos - 1
	}
	return pos
}

// revealEntries lists the revealed cards still in place, in position order. A deck that changed in a
// way the reveal did not make (another size, another card at a position) drops every entry
// that no longer matches.
func (g *Game) revealEntries() []RevealedCard {
	r := g.reveal
	if r == nil {
		return nil
	}
	d := g.decks[r.owner]
	want := r.deck
	if r.taken >= 0 {
		want--
	}
	out := []RevealedCard{}
	if len(d) != want {
		return out
	}
	for pos, c := range r.cards {
		if pos == r.taken {
			continue
		}
		i := r.deckIndex(pos)
		if i < len(d) && d[i].ID == c.ID && d[i].Printing == c.Printing {
			out = append(out, RevealedCard{Pos: pos, Card: d[i]})
		}
	}
	return out
}

// sideRevealed is p's revealed cards for a view, nil when p reveals nothing.
func (g *Game) sideRevealed(p PlayerID) []RevealedCard {
	if g.reveal == nil || g.reveal.owner != p {
		return nil
	}
	out := g.revealEntries()
	if len(out) == 0 {
		return nil
	}
	return out
}

// DeckCount is the owner's deck size, public, in every hook.
func (a effectAPI) DeckCount() int {
	if !validPlayer(a.owner) {
		return 0
	}
	return len(a.g.decks[a.owner])
}

// RevealTop reveals the owner's top n cards to both players; they stay in the deck in place. One
// reveal event per card, top first, Detail its position. Only in on_cast, n in 1..MaxReveal and
// at most the deck size, and only while no reveal is active. After game over it does nothing.
func (a effectAPI) RevealTop(n int) error {
	g := a.g
	switch {
	case a.hook != hookCast:
		return fmt.Errorf("%w: reveal_top only allowed in on_cast", ErrBadReveal)
	case !validPlayer(a.owner):
		return fmt.Errorf("%w: bad owner", ErrBadReveal)
	case g.over:
		return nil
	case n < 1 || n > MaxReveal:
		return fmt.Errorf("%w: n %d, want 1-%d", ErrBadReveal, n, MaxReveal)
	case n > len(g.decks[a.owner]):
		return fmt.Errorf("%w: n %d, deck holds %d", ErrBadReveal, n, len(g.decks[a.owner]))
	case g.reveal != nil:
		return fmt.Errorf("%w: a reveal is already active", ErrBadReveal)
	}
	d := g.decks[a.owner]
	g.reveal = &activeReveal{owner: a.owner, source: a.card.ID, cards: slices.Clone(d[:n]), deck: len(d), taken: -1}
	for pos := range n {
		c := d[pos]
		g.emit(Event{Player: a.owner, Type: EvReveal, Card: &c, Detail: strconv.Itoa(pos)})
	}
	return nil
}

// revealOf reports whether this call belongs to the active reveal: same owner, same source card.
func (a effectAPI) revealOf() bool {
	r := a.g.reveal
	return r != nil && r.owner == a.owner && r.source == a.card.ID
}

// Revealed lists the revealed cards still in place (a fresh slice), in the choice hooks of a
// decision whose source card made the reveal; nil anywhere else.
func (a effectAPI) Revealed() []RevealedCard {
	if (a.hook != hookOptions && a.hook != hookChoice) || !a.revealOf() {
		return nil
	}
	return a.g.revealEntries()
}

// TakeRevealed moves the card revealed at pos to a random position of the owner's hand (EFX-021:
// the card is public), with a search event both seats see; its hand_idx only the owner keeps. Only
// in on_choice of a cast decision of the revealing card, once per reveal. After game over it does
// nothing, as it does under a deck_lock on the owner (RUL-030). The insert index is drawn now,
// before the end-of-effect shuffle (endRevealIfDone), so the RNG order is take-insert, then shuffle.
func (a effectAPI) TakeRevealed(pos int) error {
	g := a.g
	switch {
	case a.hook != hookChoice || a.trigger != TriggerCast:
		return fmt.Errorf("%w: take_revealed only allowed in on_choice of a cast decision", ErrBadReveal)
	case g.over:
		return nil
	case !a.revealOf():
		return fmt.Errorf("%w: no active reveal of this card", ErrBadReveal)
	case g.deckLocked(g.reveal.owner):
		return nil // a deck_lock (RUL-030): the card stays in the deck
	case g.reveal.taken >= 0:
		return fmt.Errorf("%w: a revealed card was already taken", ErrBadReveal)
	}
	r := g.reveal
	if !slices.ContainsFunc(g.revealEntries(), func(e RevealedCard) bool { return e.Pos == pos }) {
		return fmt.Errorf("%w: no revealed card at %d", ErrBadReveal, pos)
	}
	i := r.deckIndex(pos)
	c := g.decks[r.owner][i]
	g.decks[r.owner] = slices.Delete(g.decks[r.owner], i, i+1)
	r.taken = pos
	handIdx := g.insertInHand(r.owner, c)
	g.emit(Event{Player: r.owner, Type: EvSearch, Card: &c, HandIdx: &handIdx})
	return nil
}

// endRevealIfDone ends the active reveal once its effect is done: no open or queued decision of
// the revealing card for its owner is left, queued or held aside by an answer. The owner's deck is then shuffled with the match RNG
// (a shuffle event) and the reveal cleared. After game over it is only cleared.
//
// The end check keys on the source card id + owner, not on a decision token. That is safe because
// reveal_top refuses while a reveal is active, and the revealing card is an instant with a single
// cast trigger, so no other decision of the same card for the same owner can be open or queued. A
// card with a second offering trigger would need a decision token to tell its reveal's decisions
// from the others.
func (g *Game) endRevealIfDone() {
	r := g.reveal
	if r == nil {
		return
	}
	if g.over {
		g.reveal = nil
		return
	}
	if d := g.decision; d != nil && d.Decider == r.owner && d.Card.ID == r.source {
		return
	}
	ofReveal := func(o offer) bool { return o.owner == r.owner && o.card.ID == r.source }
	if slices.ContainsFunc(g.offers, ofReveal) {
		return
	}
	for _, h := range g.held {
		if slices.ContainsFunc(h, ofReveal) {
			return
		}
	}
	g.reveal = nil
	d := g.decks[r.owner]
	g.rng.Shuffle(len(d), func(i, j int) { d[i], d[j] = d[j], d[i] })
	g.emit(Event{Player: r.owner, Type: EvShuffle})
}
