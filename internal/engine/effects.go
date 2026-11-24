package engine

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// maxEffectDraw caps one Draw call so a script cannot loop the deck.
const maxEffectDraw = 5

// tokenIDSuffix is how every token id ends, so a token can never share an id with a real card.
const tokenIDSuffix = "_token"

// maxTokenName caps a token's name, counted in characters.
const maxTokenName = 30

// ErrBadToken is returned by SummonToken for a summon the rules do not allow.
var ErrBadToken = errors.New("bad token summon")

// maxATKGain caps one AddATK call.
const maxATKGain = 9

// ErrBadBuff is returned by AddATK for a gain the rules do not allow.
var ErrBadBuff = errors.New("bad atk gain")

// ErrBadSummon is returned by SummonCard for a summon the rules do not allow.
var ErrBadSummon = errors.New("bad card summon")

// Zone names one of the owner's own card piles an effect may look into or take from.
type Zone string

const (
	ZoneHand Zone = "hand"
	ZoneDeck Zone = "deck"
)

// EffectAPI is what an effect may do to the game. Every call goes through the
// engine, so an effect cannot bypass the rules or touch hidden state.
type EffectAPI interface {
	// Draw draws up to n cards for p, stops on an empty deck, never loses the
	// game, and returns how many were drawn.
	Draw(p PlayerID, n int) int
	// Offer queues a decision for the card's owner. It works only inside OnDestroyed,
	// OnGraveyard and OnActivate; anywhere else it does nothing.
	Offer()
	// FreeSlots lists p's empty field slots in ascending order.
	FreeSlots(p PlayerID) []int
	// SummonToken places a token for p in an empty slot. It does not use up the turn's
	// summon, and the token may attack but cannot change stance in the turn it appears.
	SummonToken(p PlayerID, slot int, stance Stance, c Card) error
	// AddATK raises the ATK bonus of the unit that runs the effect by n (1-9), keeping its
	// effective ATK at most MaxATK. It works only inside OnKill and inside OnActivate for a
	// field monster (per_turn); a graveyard activation gets an error. A unit that left the
	// field gains nothing, without an error.
	AddATK(n int) error
	// HasCard reports whether the owner's own hand or deck holds a card with this id. It
	// never looks at the opponent's cards and tells nothing about order or count; an unknown
	// zone is false.
	HasCard(zone Zone, id string) bool
	// SummonCard takes the first card with this id from the owner's own hand (lowest index)
	// or deck (nearest the top) and places it in the owner's empty slot. It works only inside
	// OnChoice. A deck take reshuffles the deck with the match RNG. It ignores the card's
	// cost, does not use up the turn's summon, and the unit may attack but cannot change
	// stance in the turn it appears. A refused summon moves nothing.
	SummonCard(zone Zone, id string, slot int, stance Stance) error
}

// Effects runs card effects. The engine logs an effect event and calls a hook only for
// a card the runner handles, so a card without an effect leaves no trace in the log.
type Effects interface {
	// Handles reports whether the card with this id has an effect.
	Handles(cardID string) bool
	OnDestroyed(api EffectAPI, owner PlayerID, card Card)
	// OnGraveyard runs when a card with trigger graveyard reaches its owner's graveyard.
	OnGraveyard(api EffectAPI, owner PlayerID, card Card)
	// OnKill runs when a card with trigger kill attacks, destroys the defender in battle
	// and survives.
	OnKill(api EffectAPI, owner PlayerID, card Card)
	// OnActivate runs when the owner activates a card with trigger per_turn (a field monster)
	// or from_graveyard (a graveyard card).
	OnActivate(api EffectAPI, owner PlayerID, card Card)
	// ChoiceOptions returns the answers to a decision the card offered, when it opens.
	// No options drops the offer.
	ChoiceOptions(api EffectAPI, owner PlayerID, card Card) []ChoiceOption
	// OnChoice applies the answer; id is always one of the options just returned.
	OnChoice(api EffectAPI, owner PlayerID, card Card, id string)
}

// Option configures a Game at New.
type Option func(*Game)

// WithEffects turns on card effects; without it no card has any.
func WithEffects(e Effects) Option { return func(g *Game) { g.effects = e } }

// hookKind is the hook an effectAPI was handed to; it limits what the hook may do.
type hookKind int

const (
	hookDestroyed hookKind = iota // may draw, summon tokens and offer
	hookGraveyard                 // may draw, summon tokens and offer
	hookOptions                   // read-only: may only look at free slots and the owner's own hand/deck (HasCard)
	hookChoice                    // may draw, summon tokens and summon a card from the owner's hand/deck (SummonCard)
	hookKill                      // may draw, summon tokens and raise its own unit's ATK
	hookActivate                  // may draw, summon tokens and offer; a field source may also raise its ATK
)

// effectAPI is the EffectAPI handed to one hook call, with the card that runs it. For a
// kill hook or a field activation, slot and unit name the field unit that runs it; a
// graveyard activation has slot -1 and no unit.
type effectAPI struct {
	g     *Game
	hook  hookKind
	owner PlayerID
	card  Card
	slot  int
	unit  *Unit
}

func validPlayer(p PlayerID) bool { return p == 0 || p == 1 }

func (a effectAPI) Draw(p PlayerID, n int) int {
	if !validPlayer(p) || a.hook == hookOptions {
		return 0
	}
	n = min(max(n, 0), maxEffectDraw)
	drawn := 0
	for ; drawn < n; drawn++ {
		if !a.g.draw(p) {
			break
		}
	}
	return drawn
}

func (a effectAPI) Offer() {
	if a.hook != hookDestroyed && a.hook != hookGraveyard && a.hook != hookActivate {
		return
	}
	a.g.offers = append(a.g.offers, offer{owner: a.owner, card: a.card})
}

func (a effectAPI) FreeSlots(p PlayerID) []int {
	if !validPlayer(p) {
		return nil
	}
	return a.g.freeSlots(p)
}

func (a effectAPI) SummonToken(p PlayerID, slot int, stance Stance, c Card) error {
	switch {
	case a.hook == hookOptions:
		return fmt.Errorf("%w: not allowed while listing options", ErrBadToken)
	case a.g.over:
		return fmt.Errorf("%w: game over", ErrBadToken)
	case !validPlayer(p):
		return fmt.Errorf("%w: player %d", ErrBadToken, p)
	case slot < 0 || slot >= len(a.g.fields[p]) || a.g.fields[p][slot] != nil:
		return fmt.Errorf("%w: slot %d is not empty or out of range", ErrBadToken, slot)
	case stance != StanceAttack && stance != StanceDefense:
		return fmt.Errorf("%w: stance %q", ErrBadToken, stance)
	case c.ATK < 0 || c.ATK > 99 || c.DEF < 0 || c.DEF > 99:
		return fmt.Errorf("%w: stats out of range 0-99", ErrBadToken)
	case len(c.ID) <= len(tokenIDSuffix) || !strings.HasSuffix(c.ID, tokenIDSuffix):
		return fmt.Errorf("%w: id %q must end in %q", ErrBadToken, c.ID, tokenIDSuffix)
	case c.Name == "" || utf8.RuneCountInString(c.Name) > maxTokenName:
		return fmt.Errorf("%w: name must be 1-%d characters", ErrBadToken, maxTokenName)
	}
	tok := Card{ID: c.ID, Name: c.Name, ATK: c.ATK, DEF: c.DEF, Printing: c.Printing, Token: true} // Printing is display-only
	a.g.placeEffectUnit(p, slot, stance, tok, "")
	return nil
}

// placeEffectUnit puts a unit an effect summoned in p's empty slot and logs the summon.
// It does not use the turn's summon. The unit may attack in the turn it appears but
// cannot change stance in it. from is the summon event's From.
func (g *Game) placeEffectUnit(p PlayerID, slot int, stance Stance, c Card, from string) {
	g.fields[p][slot] = &Unit{Card: c, Stance: stance, SummonedTurn: g.turn, StanceChanged: true}
	s := slot
	g.emit(Event{Player: p, Type: EvSummon, Card: &c, Slot: &s, Detail: string(stance), From: from})
}

func (a effectAPI) AddATK(n int) error {
	switch {
	case a.hook != hookKill && a.hook != hookActivate:
		return fmt.Errorf("%w: only allowed in a kill effect or a field activation", ErrBadBuff)
	case a.hook == hookActivate && (a.unit == nil || a.slot < 0):
		return fmt.Errorf("%w: a graveyard activation has no unit to raise", ErrBadBuff)
	case n < 1 || n > maxATKGain:
		return fmt.Errorf("%w: n must be 1-%d, got %d", ErrBadBuff, maxATKGain, n)
	}
	g := a.g
	if g.over || a.unit == nil || a.slot < 0 || a.slot >= len(g.fields[a.owner]) || g.fields[a.owner][a.slot] != a.unit {
		return nil // the unit left the field
	}
	u := a.unit
	before := u.EffectiveATK()
	u.ATKBonus = max(min(u.ATKBonus+n, MaxATK-u.Card.ATK), u.ATKBonus)
	gained := u.EffectiveATK() - before
	if gained <= 0 {
		return nil
	}
	c, s := u.Card, a.slot
	g.emit(Event{Player: a.owner, Type: EvBuff, Card: &c, Slot: &s, Amount: gained, Detail: "atk"})
	return nil
}

// pile returns the owner's own hand or deck for zone, or nil for an unknown zone.
func (a effectAPI) pile(zone Zone) *[]Card {
	switch zone {
	case ZoneHand:
		return &a.g.hands[a.owner]
	case ZoneDeck:
		return &a.g.decks[a.owner]
	}
	return nil
}

func (a effectAPI) HasCard(zone Zone, id string) bool {
	pile := a.pile(zone)
	return pile != nil && slices.ContainsFunc(*pile, func(c Card) bool { return c.ID == id })
}

func (a effectAPI) SummonCard(zone Zone, id string, slot int, stance Stance) error {
	g := a.g
	pile := a.pile(zone)
	switch {
	case a.hook != hookChoice:
		return fmt.Errorf("%w: only allowed in on_choice", ErrBadSummon)
	case g.over:
		return fmt.Errorf("%w: game over", ErrBadSummon)
	case pile == nil:
		return fmt.Errorf("%w: zone %q", ErrBadSummon, zone)
	case slot < 0 || slot >= len(g.fields[a.owner]) || g.fields[a.owner][slot] != nil:
		return fmt.Errorf("%w: slot %d is not empty or out of range", ErrBadSummon, slot)
	case stance != StanceAttack && stance != StanceDefense:
		return fmt.Errorf("%w: stance %q", ErrBadSummon, stance)
	case strings.HasSuffix(id, tokenIDSuffix):
		return fmt.Errorf("%w: %q is a token", ErrBadSummon, id)
	}
	i := slices.IndexFunc(*pile, func(c Card) bool { return c.ID == id && !c.Token })
	if i < 0 {
		return fmt.Errorf("%w: no %q in the %s", ErrBadSummon, id, zone)
	}
	c := (*pile)[i]
	*pile = slices.Delete(*pile, i, i+1)
	from := ""
	if zone == ZoneDeck {
		d := *pile
		g.rng.Shuffle(len(d), func(i, j int) { d[i], d[j] = d[j], d[i] })
		from = string(ZoneDeck)
	}
	g.placeEffectUnit(a.owner, slot, stance, c, from)
	if zone == ZoneDeck {
		// Logged after the summon, so the UI shows the card leave the deck, then the shuffle.
		g.emit(Event{Player: a.owner, Type: EvShuffle})
	}
	return nil
}
