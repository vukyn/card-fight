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
	// water is the Mực nước (RUL-020), shared by both players, 0..MaxWater.
	water int
	// waterRaised marks a raise call this turn; without one the water recedes 1 at the End phase.
	waterRaised bool

	turn     int
	current  PlayerID
	phase    Phase // empty only while the turn passes or before the game starts
	summoned bool  // current player already summoned this turn
	// noBattle is set by a spell that skips the Battle phase (SkipBattle): to_battle is not legal
	// for the rest of the turn. drawPhase clears it at every turn start.
	noBattle bool
	// handTrapUsed is, per player, whether that player answered a chain from the hand this turn
	// (RUL-030); drawPhase clears both at every turn start.
	handTrapUsed [2]bool
	// specialSummons counts, per player, the Special Summons that player made this turn (EFX-082);
	// drawPhase clears both at every turn start.
	specialSummons [2]int
	// summons counts, per player, every unit that player landed during their own turn (EFX-078): a
	// Triệu hồi thường and each Special Summon unit count 1. drawPhase clears both.
	summons [2]int
	// thirdSummonDue is set the first time the turn player's summons reach 3 in a turn, and cleared
	// when settle tries to open the third-summon window; thirdSummonDone keeps it to once per turn.
	// drawPhase clears both.
	thirdSummonDue, thirdSummonDone bool
	// follows are the landings the follow rule (CRD-040) has still to look at, oldest first; settle
	// opens or drops each once nothing else is left to resolve.
	follows []followDue
	// deckLock is, per player, the turn a hand trap's deck_lock holds that player's deck (RUL-030);
	// 0 = none. Active while turn == value, so it ends at the next turn start with no reset.
	deckLock [2]int
	// summonDraw is, per player, a hand trap's summon_draw (RUL-030): that player draws 1 each time
	// the opponent Special Summons during turn, at most left more times.
	summonDraw [2]summonDraw
	// wardDestroy and wardDamage are, per player, the last turn a trap's turn-wide ward lasts
	// (EFX-055, wards.go); 0 = none. Active while turn <= value, so no reset.
	wardDestroy [2]int
	wardDamage  [2]int
	// edict holds, per player, the Royal Edict cast on that player's side (EFX-080, negate.go): its
	// monsters are negated and it takes no battle damage while turn <= edict.until; 0 = none.
	edict [2]edictFlag
	// graveUsed holds, per player, the graveyard indices whose Dưới mộ effect was activated
	// this turn; reset at that player's turn start.
	graveUsed [2]map[int]bool
	over      bool
	winner    PlayerID
	// opening is true during the opening step (RUL-027): PhaseSetup after the order and the deal,
	// until both players answered. openingChoice holds each answer, "" while undecided.
	opening       bool
	openingChoice [2]string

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
	// decisionEquip is the unit an equip_attached hook offered the open decision for, or nil (EFX-061).
	decisionEquip *equipSource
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
// no hands yet): the toss winner is the current player and chooses the order (chooseOrder). The
// hands are then dealt at turn 1 and the setup step goes on until both players answer redraw or
// keep (the opening, RUL-027).
func New(r Ruleset, decks [2][]Card, seed int64, opts ...Option) (*Game, error) {
	for p, d := range decks {
		if len(d) < r.DeckMin || len(d) > r.DeckMax {
			return nil, fmt.Errorf("%w: player %d deck has %d cards, want %d-%d", ErrBadDeck, p, len(d), r.DeckMin, r.DeckMax)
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
// deals the opening hands one card at a time (alternating, first player first) and opens the
// opening step (RUL-027), which enters the first Draw phase once both players answered.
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
	g.opening = true
}

// chooseOpening records p's opening answer ("redraw" or "keep") and emits opening_choice with no
// detail. Once both players answered it resolves them, the first player first whatever the answer
// order, so seed + log replays and the RNG order does not depend on who answered first. A redraw
// puts the whole hand back into the deck, shuffles it and draws the same count. Then turn 1 starts.
func (g *Game) chooseOpening(p PlayerID, choice string) {
	g.openingChoice[p] = choice
	g.emit(Event{Player: p, Type: EvOpeningChoice})
	if g.openingChoice[0] == "" || g.openingChoice[1] == "" {
		return
	}
	for _, q := range []PlayerID{g.current, other(g.current)} {
		if g.openingChoice[q] == "redraw" {
			g.redraw(q)
		}
	}
	g.opening = false
	g.emit(Event{Player: g.current, Type: EvTurnStart})
	g.enterPhase(PhaseDraw)
}

// redraw returns p's whole hand to the deck, shuffles the deck and draws as many cards: the
// shuffle event, the draws (hidden from the other seat by ViewEvents), then the public redraw event.
func (g *Game) redraw(p PlayerID) {
	n := len(g.hands[p])
	g.decks[p] = slices.Concat(g.hands[p], g.decks[p])
	g.hands[p] = nil
	d := g.decks[p]
	g.rng.Shuffle(len(d), func(i, j int) { d[i], d[j] = d[j], d[i] })
	g.emit(Event{Player: p, Type: EvShuffle})
	for range n {
		g.draw(p)
	}
	g.emit(Event{Player: p, Type: EvRedraw})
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

// deckLocked reports whether a deck_lock holds p's deck this turn (RUL-030).
func (g *Game) deckLocked(p PlayerID) bool {
	return g.deckLock[p] != 0 && g.deckLock[p] == g.turn
}

// effectDraw draws one card for p by an effect: as drawOrLose, except that under a deck_lock
// (RUL-030) it draws nothing and never loses. Every draw but the Draw phase's own comes here.
func (g *Game) effectDraw(p PlayerID) bool {
	if g.over || g.deckLocked(p) {
		return false
	}
	return g.drawOrLose(p)
}

// drawOrLose draws one card for p. An empty deck loses p the game (RUL-032: every draw, the Draw
// phase's and every effect's, owner 2026-12-05); a partial draw keeps the cards drawn before. It
// returns false when nothing was drawn, also when the game is already over.
func (g *Game) drawOrLose(p PlayerID) bool {
	if g.over {
		return false
	}
	if !g.draw(p) {
		g.gameOver(other(p), "deck_out")
		return false
	}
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
func (g *Game) fieldEmpty(p PlayerID) bool { return g.unitCount(p) == 0 }

// unitCount is the number of units on p's field: every non-empty slot, tokens and any stance.
func (g *Game) unitCount(p PlayerID) int {
	n := 0
	for _, u := range g.fields[p] {
		if u != nil {
			n++
		}
	}
	return n
}

func (g *Game) Current() PlayerID { return g.current }

// MaxHP is the HP cap of this game, Ruleset.StartHP.
func (g *Game) MaxHP() int { return g.rules.StartHP }

// Rules returns the game's Ruleset (a copy; SpellSlots already defaulted by New).
func (g *Game) Rules() Ruleset { return g.rules }

// Actor is the player who must act now: the decider while a decision is open; in the opening
// step, where both players may act (CanAct), the first undecided one, the first player first;
// otherwise the current player.
func (g *Game) Actor() PlayerID {
	if g.decision != nil {
		return g.decision.Decider
	}
	if g.opening && g.openingChoice[g.current] != "" {
		return other(g.current)
	}
	return g.current
}

// CanAct reports whether p may act now: in the opening step every player who has not answered
// yet, otherwise only the Actor; nobody once the game is over.
func (g *Game) CanAct(p PlayerID) bool {
	if g.over {
		return false
	}
	if g.opening {
		return g.openingChoice[p] == ""
	}
	return p == g.Actor()
}

// CanConcede reports whether p may concede now (RUL-023): any time the game is not over, in
// either seat's turn and while any decision, chain or the opening step is open; only not during
// the coin toss's order choice (PhaseSetup before the deal).
func (g *Game) CanConcede(p PlayerID) bool {
	return !g.over && (g.phase != PhaseSetup || g.opening)
}

// ConcedeAction is the concede action (RUL-023) as a list entry, for a seat layer that offers it
// beside LegalActions (the agent's MCP legal).
func ConcedeAction() Action { return newAction(ActionConcede, ActConcede) }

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
