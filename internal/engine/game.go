package engine

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

type Game struct {
	rules   Ruleset
	hands   [2][]Card
	decks   [2][]Card  // index 0 is the top of the deck
	fields  [2][]*Unit // one entry per slot, always rules.MaxField long; nil = empty slot
	discard [2][]Card
	// spells is each player's Phép/Bẫy row, always rules.SpellSlots long; nil = empty slot.
	spells [2][]*SpellSlot
	// envs is each player's environment zone; nil = empty.
	envs [2]*Card
	// envUsed marks, per player, that the environment's per_turn effect was activated this turn.
	// Reset at the owner's turn start and whenever the zone receives a new card or empties.
	envUsed [2]bool
	hp      [2]int

	turn     int
	current  PlayerID
	phase    Phase // empty only while the turn passes or before the game starts
	summoned bool  // current player already summoned this turn
	// noBattle is set by a spell that skips the Battle phase (SkipBattle): to_battle is not legal
	// for the rest of the turn. drawPhase clears it at every turn start.
	noBattle bool
	// wardDestroy and wardDamage are, per player, the last turn a trap's turn-wide ward lasts
	// (EFX-055, wards.go); 0 = none. Active while turn <= value, so no reset.
	wardDestroy [2]int
	wardDamage  [2]int
	// graveUsed holds, per player, the graveyard indices whose Dưới mộ effect was activated
	// this turn; reset at that player's turn start.
	graveUsed [2]map[int]bool
	over      bool
	winner    PlayerID

	effects Effects // nil = no card effects
	offers  []offer // decisions effects asked for, FIFO, not yet open
	// held is the queued offers an answer set aside while its hook's own triggers and offers go
	// first (answer); the last entry goes back into offers once they have.
	held [][]offer
	// handEmptyChecks counts the hand_empty checks run; tests read it (one per action).
	handEmptyChecks int
	decision        *Decision // the open decision; while set only its decider may act
	// decisionSrc is the field unit whose activation offered the open decision, or nil.
	decisionSrc *selfSource
	// decisionGrave is the graveyard card whose Dưới mộ activation offered the open decision, or nil.
	decisionGrave *graveSource
	// decisionZone is the continuous spell whose zone hook offered the open decision, or nil (EFX-062).
	decisionZone *zoneSource
	// decisionPlace is the placement whose step the open decision is (WEB-023), nil otherwise.
	decisionPlace *placement
	// pendingAttack is the attack paused by an open trap window, nil otherwise.
	pendingAttack *pendingAttack
	// pendingSummon is the Triệu hồi thường paused by an open summon trap window (EFX-033), nil otherwise.
	pendingSummon *pendingSummon
	// pendingBattleDestroy is the battle paused by an open battle-destroy trap window (EFX-064), nil otherwise.
	pendingBattleDestroy *pendingBattleDestroy
	// graveSrcs are the Dưới mộ sources dropGraveMark keeps aligned: the latest graveyard
	// activation's. An activation is legal only with no decision open or queued, so every older
	// source is spent by then and is dropped.
	graveSrcs []*graveSource
	// pending is the rest of the current action, front first (steps.go); it waits while a
	// decision is open and goes on after the answer.
	pending []step
	// triggers are the raised triggered effects waiting for the next checkpoint, front first.
	triggers []*link
	// chain is the open chain, bottom first.
	chain []*link
	// collect is non-nil while a chain resolves: links raised meanwhile go there.
	collect *[]*link
	// reveal is the active public deck reveal (RevealTop), nil when none; endRevealIfDone ends it.
	reveal *activeReveal

	rng *rand.Rand
	log []Event
}

// New validates decks, shuffles them and tosses a coin. The game starts in PhaseSetup (turn 0,
// no hands): the toss winner is the current player and chooses the order (chooseOrder).
func New(r Ruleset, decks [2][]Card, seed int64, opts ...Option) (*Game, error) {
	for p, d := range decks {
		if len(d) != r.DeckSize {
			return nil, fmt.Errorf("%w: player %d deck has %d cards, want %d", ErrBadDeck, p, len(d), r.DeckSize)
		}
		for _, c := range d {
			if c.ATK < 0 || c.ATK > 99 || c.DEF < 0 || c.DEF > 99 {
				return nil, fmt.Errorf("%w: card %q stats out of range 0-99", ErrBadDeck, c.ID)
			}
		}
	}
	if r.SpellSlots == 0 {
		r.SpellSlots = DefaultSpellSlots
	}
	g := &Game{
		rules: r,
		rng:   rand.New(rand.NewPCG(uint64(seed), uint64(seed)^0x9e3779b97f4a7c15)), // #nosec G404 -- deterministic seeded shuffle, not a security token
	}
	for _, opt := range opts {
		opt(g)
	}
	for p := range decks {
		g.decks[p] = slices.Clone(decks[p])
		g.rng.Shuffle(len(g.decks[p]), func(i, j int) {
			g.decks[p][i], g.decks[p][j] = g.decks[p][j], g.decks[p][i]
		})
		g.hp[p] = r.StartHP
		g.fields[p] = make([]*Unit, r.MaxField)
		g.spells[p] = make([]*SpellSlot, r.SpellSlots)
	}
	// The same RNG draw that used to pick the first player picks the toss winner, so a seed's
	// old first player is its toss winner.
	g.current = PlayerID(g.rng.IntN(2))
	g.emit(Event{Player: g.current, Type: EvGameStart})
	for p := PlayerID(0); p < 2; p++ {
		g.emit(Event{Player: p, Type: EvShuffle})
	}
	g.emit(Event{Player: g.current, Type: EvCoinToss})
	g.phase = PhaseSetup
	g.emit(Event{Player: g.current, Type: EvPhaseStart, Detail: string(PhaseSetup)})
	return g, nil
}

// chooseOrder applies the toss winner's choice: it sets the first player, starts turn 1,
// deals the opening hands one card at a time (alternating, first player first) and enters
// the first Draw phase.
func (g *Game) chooseOrder(winner PlayerID, first bool) {
	detail := "second"
	g.current = other(winner)
	if first {
		detail = "first"
		g.current = winner
	}
	g.emit(Event{Player: winner, Type: EvOrder, Detail: detail})
	g.turn = 1
	g.emit(Event{Player: g.current, Type: EvFirstPlayer})
	for i := 0; i < g.rules.StartHand; i++ {
		g.draw(g.current)
		g.draw(other(g.current))
	}
	g.emit(Event{Player: g.current, Type: EvTurnStart})
	g.enterPhase(PhaseDraw)
}

func (g *Game) emit(e Event) {
	e.Seq = len(g.log) + 1
	e.Turn = g.turn
	g.log = append(g.log, e)
}

// draw moves the top deck card to hand and logs it. Caller handles empty deck.
func (g *Game) draw(p PlayerID) bool {
	if len(g.decks[p]) == 0 {
		return false
	}
	c := g.decks[p][0]
	g.decks[p] = g.decks[p][1:]
	g.hands[p] = append(g.hands[p], c)
	g.emit(Event{Player: p, Type: EvDraw, Card: &c})
	return true
}

// freeSlots lists p's empty field slots in ascending order.
func (g *Game) freeSlots(p PlayerID) []int {
	var free []int
	for s, u := range g.fields[p] {
		if u == nil {
			free = append(free, s)
		}
	}
	return free
}

// fieldEmpty reports whether p has no unit in any slot.
func (g *Game) fieldEmpty(p PlayerID) bool {
	for _, u := range g.fields[p] {
		if u != nil {
			return false
		}
	}
	return true
}

func (g *Game) Current() PlayerID { return g.current }

// MaxHP is the HP cap of this game, Ruleset.StartHP.
func (g *Game) MaxHP() int { return g.rules.StartHP }

// Rules returns the game's Ruleset (a copy; SpellSlots already defaulted by New).
func (g *Game) Rules() Ruleset { return g.rules }

// Actor is the player who must act now: the decider while a decision is open, otherwise
// the current player.
func (g *Game) Actor() PlayerID {
	if g.decision != nil {
		return g.decision.Decider
	}
	return g.current
}
func (g *Game) Turn() int { return g.turn }

func (g *Game) Winner() (PlayerID, bool) { return g.winner, g.over }

// Log returns a deep copy of the event log.
func (g *Game) Log() []Event {
	out := make([]Event, len(g.log))
	for i, e := range g.log {
		out[i] = cloneEvent(e)
	}
	return out
}
