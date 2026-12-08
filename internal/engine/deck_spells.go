package engine

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Deck reads and moves for EFX-055 cards 1 and 2 (Grave Calling, Wayfinding).

// ErrBadDeckMove is returned by Mill and Search when the rules do not allow the move; nothing moves.
var ErrBadDeckMove = errors.New("bad deck move")

// Tag is one card tag with its Vietnamese label and its English twin (data/cards/GLOSSARY.md).
type Tag struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	LabelEN string `json:"label_en"`
}

// Tags lists the card tags a deck filter may name (EFX-058). The tag is data on the card
// (Card.Tags); this is the one place that says which ids exist.
var Tags = []Tag{{"offering", "Lễ vật", "Offering"}, {"kaiju", "Cự Thú", "Kaiju"}, {"oath", "Lời thề", "Oath"}}

// ValidTag reports whether id is a known card tag.
func ValidTag(id string) bool {
	return slices.ContainsFunc(Tags, func(tag Tag) bool { return tag.ID == id })
}

// DeckKinds are the kinds DeckCards and the deck moves accept; "card" is any non-token card.
var DeckKinds = []string{"monster", "environment", "spell", "trap", "card"}

// DeckFilter narrows a DeckCards read: at most one field is set. Name is an exact display name,
// Contains a substring, Faction a faction id and Tag a known tag id.
type DeckFilter struct {
	Name     string
	Contains string
	Faction  string
	Tag      string
}

// matches reports whether c satisfies the filter (an empty filter matches everything). A monster
// goes through Presence, the one matcher; a spell or trap is matched on the card itself.
func (f DeckFilter) matches(c Card) bool {
	switch {
	case f.Tag != "":
		return slices.Contains(c.Tags, f.Tag)
	case c.IsMonster() && (f.Name != "" || f.Contains != "" || f.Faction != ""):
		return Presence{Name: f.Name, Contains: f.Contains, Faction: f.Faction}.Matches(c)
	case f.Name != "":
		return c.Name == f.Name
	case f.Contains != "":
		return strings.Contains(c.Name, f.Contains)
	case f.Faction != "":
		return c.Faction == f.Faction
	}
	return true
}

// deckKindMatches reports whether c is of a deck kind: "monster" (never a spell, trap or token),
// "environment" (an environment spell), "spell" (any spell), "trap" or "card" (any non-token card).
func deckKindMatches(kind string, c Card) bool {
	switch kind {
	case "monster":
		return c.IsMonster() && !c.Token
	case "environment":
		return c.Spell == SpellEnvironment
	case "spell":
		return c.Type == "spell"
	case "trap":
		return c.Type == "trap"
	case "card":
		return !c.Token
	}
	return false
}

// DeckCards lists the owner's own deck cards of kind that pass filter, one per distinct id, sorted
// by name then id, never in deck order. It answers in a cast gate, in an activation gate and in the
// choice hooks of a private decision (the deck is the owner's hidden zone); elsewhere, or for an
// unknown kind or a bad filter, it is nil.
func (a effectAPI) DeckCards(kind string, filter DeckFilter) []Card {
	if (a.hook != hookCastGate && a.hook != hookGate && !a.Private()) || !validPlayer(a.owner) || !slices.Contains(DeckKinds, kind) {
		return nil
	}
	if filter.Tag != "" && !ValidTag(filter.Tag) {
		return nil
	}
	var out []Card
	for _, c := range a.g.decks[a.owner] {
		if deckKindMatches(kind, c) && filter.matches(c) && !slices.ContainsFunc(out, func(o Card) bool { return o.ID == c.ID }) {
			out = append(out, c)
		}
	}
	slices.SortFunc(out, func(x, y Card) int { return cmp.Or(cmp.Compare(x.Name, y.Name), cmp.Compare(x.ID, y.ID)) })
	if out == nil {
		out = []Card{}
	}
	return out
}

// SearchTrigger reports whether on_choice of a decision with trigger t may search the deck
// (EFX-058). The sandbox gate uses the same list.
func SearchTrigger(t string) bool {
	switch t {
	case TriggerCast, TriggerPerTurn, TriggerSummoned, TriggerDestroyed, TriggerGraveyard:
		return true
	}
	return false
}

// deckMoveIndex checks a deck move as takeFromDeck does and returns the deck index of the card it
// would take, changing nothing.
func (a effectAPI) deckMoveIndex(kind, id string, allowed func(string) bool) (int, error) {
	g := a.g
	switch {
	case a.hook != hookChoice || !allowed(a.trigger):
		return -1, fmt.Errorf("%w: not allowed in this hook", ErrBadDeckMove)
	case g.over:
		return -1, fmt.Errorf("%w: game over", ErrBadDeckMove)
	case !validPlayer(a.owner):
		return -1, fmt.Errorf("%w: bad owner", ErrBadDeckMove)
	}
	i := slices.IndexFunc(g.decks[a.owner], func(c Card) bool { return c.ID == id && deckKindMatches(kind, c) })
	if i < 0 {
		return -1, fmt.Errorf("%w: no %s %q in the deck", ErrBadDeckMove, kind, id)
	}
	return i, nil
}

// checkDeckMove reports deckMoveIndex's error only.
func (a effectAPI) checkDeckMove(kind, id string, allowed func(string) bool) error {
	_, err := a.deckMoveIndex(kind, id, allowed)
	return err
}

// takeFromDeck removes the first card of kind with id from the owner's deck (nearest the top) and
// shuffles what is left with the match RNG. It is only allowed in on_choice of a decision whose
// trigger allowed(trigger) accepts.
func (a effectAPI) takeFromDeck(kind, id string, allowed func(string) bool) (Card, error) {
	i, err := a.deckMoveIndex(kind, id, allowed)
	if err != nil {
		return Card{}, err
	}
	g := a.g
	d := g.decks[a.owner]
	c := d[i]
	d = slices.Delete(d, i, i+1)
	g.rng.Shuffle(len(d), func(i, j int) { d[i], d[j] = d[j], d[i] })
	g.decks[a.owner] = d
	return c, nil
}

// Mill sends a monster from the owner's deck to their graveyard (Grave Calling): a public mill event,
// the shuffle, then toGraveyard, so its Xuống mộ fires.
func (a effectAPI) Mill(id string) error {
	c, err := a.takeFromDeck("monster", id, func(t string) bool { return t == TriggerCast })
	if err != nil {
		return err
	}
	g := a.g
	g.emit(Event{Player: a.owner, Type: EvMill, Card: &c})
	g.emit(Event{Player: a.owner, Type: EvShuffle})
	g.toGraveyard(a.owner, c)
	return nil
}

// ErrBadMillOpponent is returned by MillOpponent when the rules do not allow it; nothing moves.
var ErrBadMillOpponent = errors.New("bad mill_opp")

func (a effectAPI) MillOpponent(n int) (int, error) {
	g := a.g
	switch a.hook {
	case hookDestroyed, hookGraveyard, hookKill, hookSummoned, hookTurnStart, hookTurnEnd, hookActivate, hookCast, hookChoice:
	default:
		return 0, fmt.Errorf("%w: not allowed in this hook", ErrBadMillOpponent)
	}
	switch {
	case !validPlayer(a.owner):
		return 0, fmt.Errorf("%w: bad owner", ErrBadMillOpponent)
	case n < 1 || n > 5:
		return 0, fmt.Errorf("%w: n %d out of range 1-5", ErrBadMillOpponent, n)
	case g.over:
		return 0, nil
	}
	return g.millTop(other(a.owner), n), nil
}

// maxMill is the most cards one mill moves (ctx.mill_opp, a chain trap's opp_mill).
const maxMill = 5

// millTop sends the top n cards of p's deck to p's graveyard in order: one public mill event each,
// then toGraveyard (Xuống mộ fires). A short deck mills what it holds; milling never loses. It
// returns the number milled.
func (g *Game) millTop(p PlayerID, n int) int {
	milled := 0
	for range n {
		if g.over || len(g.decks[p]) == 0 {
			break
		}
		c := g.decks[p][0]
		g.decks[p] = g.decks[p][1:]
		g.emit(Event{Player: p, Type: EvMill, Card: &c})
		g.toGraveyard(p, c)
		milled++
	}
	return milled
}

// GraveToDeck takes the oldest monster with id out of the owner's graveyard (the Dưới mộ marks
// stay aligned, as for a grave summon) into their deck, shuffled with the match RNG: a public
// grave_to_deck event, then shuffle (EFX-066).
func (a effectAPI) GraveToDeck(id string) error {
	g := a.g
	switch {
	case a.hook != hookChoice || (a.trigger != TriggerPerTurn && a.trigger != TriggerCast):
		return fmt.Errorf("%w: only allowed in on_choice of a per_turn or cast decision", ErrBadDeckMove)
	case !validPlayer(a.owner):
		return fmt.Errorf("%w: bad owner", ErrBadDeckMove)
	case g.over:
		return nil
	}
	i := slices.IndexFunc(g.discard[a.owner], func(c Card) bool { return c.ID == id && c.IsMonster() && !c.Token && !c.Created })
	if i < 0 {
		return fmt.Errorf("%w: no monster %q in the graveyard", ErrBadDeckMove, id)
	}
	c := g.discard[a.owner][i]
	g.discard[a.owner] = slices.Delete(g.discard[a.owner], i, i+1)
	g.dropGraveMark(a.owner, i)
	d := append(g.decks[a.owner], c)
	g.rng.Shuffle(len(d), func(i, j int) { d[i], d[j] = d[j], d[i] })
	g.decks[a.owner] = d
	g.emit(Event{Player: a.owner, Type: EvGraveToDeck, Card: &c})
	g.emit(Event{Player: a.owner, Type: EvShuffle})
	return nil
}

// GraveToHand takes the oldest card with id (the newest under ally_destroyed) out of the owner's
// graveyard into a random hand position (EFX-092): a public grave_to_hand event whose hand_idx only
// the owner keeps. The Dưới mộ marks stay aligned. No shuffle, no deck_lock check: the deck is untouched.
// Allowed in on_choice of the search triggers, in an instant's on_cast and in on_ally_destroyed.
func (a effectAPI) GraveToHand(id string) error {
	g := a.g
	switch {
	case !(a.hook == hookChoice && SearchTrigger(a.trigger)) && a.hook != hookCast && a.trigger != TriggerAllyDestroyed:
		return fmt.Errorf("%w: not allowed in this hook", ErrBadDeckMove)
	case !validPlayer(a.owner):
		return fmt.Errorf("%w: bad owner", ErrBadDeckMove)
	case g.over:
		return nil
	}
	match := func(c Card) bool { return c.ID == id && !c.Token && !c.Created }
	pile := g.discard[a.owner]
	i := slices.IndexFunc(pile, match)
	if a.trigger == TriggerAllyDestroyed {
		// The destroyed unit just joined the graveyard: it is the newest copy.
		i = -1
		for j := len(pile) - 1; j >= 0 && i < 0; j-- {
			if match(pile[j]) {
				i = j
			}
		}
	}
	if i < 0 {
		return fmt.Errorf("%w: no card %q in the graveyard", ErrBadDeckMove, id)
	}
	c := pile[i]
	g.discard[a.owner] = slices.Delete(pile, i, i+1)
	g.dropGraveMark(a.owner, i)
	handIdx := g.insertInHand(a.owner, c)
	g.emit(Event{Player: a.owner, Type: EvGraveToHand, Card: &c, HandIdx: &handIdx})
	return nil
}

// Search puts any non-token card from the owner's deck at a random position of their hand
// (Wayfinding; EFX-021, the card is public): a search event the opponent sees in full (owner
// decision 2026-11-28) whose hand_idx only the owner keeps, then the shuffle. RNG order: the
// deck shuffle, then the insert index. Under a deck_lock on the owner it does nothing.
func (a effectAPI) Search(id string) error {
	if validPlayer(a.owner) && a.g.deckLocked(a.owner) {
		// Under a deck_lock (RUL-030) a valid search does nothing: no move, no shuffle. An invalid
		// one is still an error.
		return a.checkDeckMove("card", id, SearchTrigger)
	}
	c, err := a.takeFromDeck("card", id, SearchTrigger)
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
