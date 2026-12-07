package engine

import (
	"slices"
	"testing"
)

// RUL-030: a hand trap's deck_lock stops every effect that moves a card from the locked player's
// deck to the hand, for the rest of the turn. The Draw phase's own draw is not an effect.

func castChoice(g *Game, p PlayerID) effectAPI {
	return effectAPI{g: g, hook: hookChoice, owner: p, slot: -1, trigger: TriggerCast, private: true}
}

func TestDeckLockBlocksEffectDrawAndSearch(t *testing.T) {
	g := setup(t)
	g.decks[0] = []Card{plainCard("a"), plainCard("b"), plainCard("c")}
	g.deckLock[0] = g.turn
	start := len(g.log)
	if n := castChoice(g, 0).Draw(0, 2); n != 0 {
		t.Fatalf("drew %d under the lock", n)
	}
	if err := castChoice(g, 0).Search("b"); err != nil {
		t.Fatalf("search under the lock: %v", err)
	}
	if len(g.hands[0]) != 0 || len(g.decks[0]) != 3 || len(g.log) != start {
		t.Fatalf("hand %v deck %v events %+v: want nothing moved or logged", g.hands[0], g.decks[0], g.log[start:])
	}
	// The other seat is not locked.
	g.decks[1] = []Card{plainCard("x")}
	if n := castChoice(g, 1).Draw(1, 1); n != 1 {
		t.Fatalf("seat 1 drew %d, want 1", n)
	}
	// A bad search still fails while the lock holds only for the right hook.
	if err := (effectAPI{g: g, hook: hookOptions, owner: 0, slot: -1, trigger: TriggerCast}).Search("b"); err == nil {
		t.Fatal("search outside on_choice must still fail under the lock")
	}
}

func TestDeckLockBlocksTakeRevealed(t *testing.T) {
	g := revealGame(t)
	if err := revealAPI(g, hookCast, TriggerCast).RevealTop(2); err != nil {
		t.Fatal(err)
	}
	g.deckLock[0] = g.turn
	if err := revealAPI(g, hookChoice, TriggerCast).TakeRevealed(0); err != nil {
		t.Fatalf("take_revealed under the lock: %v", err)
	}
	if len(g.hands[0]) != 0 || len(g.decks[0]) != 5 || countEvents(g.log, EvSearch) != 0 {
		t.Fatalf("hand %v deck %d: want the card left in the deck", g.hands[0], len(g.decks[0]))
	}
}

func TestDeckLockBlocksChainOppDraw(t *testing.T) {
	g := setup(t)
	g.decks[0] = []Card{plainCard("a"), plainCard("b")}
	g.deckLock[0] = g.turn
	g.applyChainResult(1, &link{}, ChainTrapResult{OppDraw: 2}, false)
	if len(g.hands[0]) != 0 {
		t.Fatalf("opp_draw drew %v under the lock", g.hands[0])
	}
}

func TestDeckLockEmptyDeckNeverLoses(t *testing.T) {
	g := setup(t)
	g.decks[0] = nil
	g.deckLock[0] = g.turn
	if n := castChoice(g, 0).Draw(0, 1); n != 0 || g.over {
		t.Fatalf("drew %d, over %v: a blocked draw must not lose", n, g.over)
	}
	g.applyChainResult(1, &link{}, ChainTrapResult{OppDraw: 1}, false)
	if g.over {
		t.Fatal("a blocked opp_draw lost the game")
	}
	// Without the lock the same draw loses (RUL-032).
	g.deckLock[0] = 0
	castChoice(g, 0).Draw(0, 1)
	if !g.over || g.winner != 1 {
		t.Fatalf("over %v winner %d, want seat 1 to win by deck-out", g.over, g.winner)
	}
}

// The lock set for the coming turn does not stop that turn's Draw phase, and it ends at the next
// turn start.
func TestDeckLockDrawPhaseNotBlockedAndEnds(t *testing.T) {
	g := setup(t)
	g.decks[1] = []Card{plainCard("a"), plainCard("b"), plainCard("c")}
	g.deckLock[1] = g.turn + 1
	evs := mustApply(t, g, 0, "end_turn")
	if g.current != 1 || g.turn != 4 {
		t.Fatalf("turn %d current %d", g.turn, g.current)
	}
	if !slices.ContainsFunc(evs, func(e Event) bool { return e.Type == EvDraw && e.Player == 1 }) || len(g.hands[1]) != 1 {
		t.Fatalf("seat 1's Draw phase was blocked: hand %v", g.hands[1])
	}
	if n := castChoice(g, 1).Draw(1, 1); n != 0 {
		t.Fatalf("effect draw %d during the locked turn", n)
	}
	mustApply(t, g, 1, "end_turn")
	if n := castChoice(g, 1).Draw(1, 1); n != 1 {
		t.Fatalf("effect draw %d after the lock ended", n)
	}
}

// resultHandFake is a handFake whose hand traps return res.
type resultHandFake struct {
	*handFake
	res ChainTrapResult
}

func (f *resultHandFake) OnTriggerHand(api EffectAPI, p PlayerID, c Card, ev LinkInfo) ChainTrapResult {
	f.handFake.OnTriggerHand(api, p, c, ev)
	return f.res
}

// A hand trap's deck_lock locks the opponent of its owner with a public deck_lock event.
func TestHandTrapDeckLockSetsLock(t *testing.T) {
	var calls []string
	g, hf := handGame(t, &calls, false, handTrapCard("crow", false))
	g.effects = &resultHandFake{handFake: hf, res: ChainTrapResult{DeckLock: true}}
	g.decks[0] = []Card{plainCard("a")}
	mustApply(t, g, 0, "activate:field:0")
	evs := mustApply(t, g, 1, "choose:hand:0")
	if g.deckLock[0] != g.turn || g.deckLock[1] != 0 {
		t.Fatalf("deckLock %v, want seat 0 locked on turn %d", g.deckLock, g.turn)
	}
	i := slices.IndexFunc(evs, func(e Event) bool { return e.Type == EvDeckLock })
	if i < 0 || evs[i].Player != 0 {
		t.Fatalf("events %+v: want a deck_lock event for seat 0", evs)
	}
	if n := castChoice(g, 0).Draw(0, 1); n != 0 {
		t.Fatal("seat 0 drew under the lock")
	}
}

// deck_lock and summon_draw are hand-trap keys: a chain trap's result never sets them.
func TestChainTrapIgnoresHandOnlyKeys(t *testing.T) {
	g := setup(t)
	g.applyChainResult(1, &link{}, ChainTrapResult{DeckLock: true, SummonDraw: 2}, false)
	if g.deckLock != [2]int{} || g.summonDraw != [2]summonDraw{} || countEvents(g.log, EvDeckLock) != 0 {
		t.Fatalf("deckLock %v summonDraw %v", g.deckLock, g.summonDraw)
	}
	g.applyChainResult(1, &link{}, ChainTrapResult{DeckLock: true, SummonDraw: 5}, true)
	if g.deckLock[0] != g.turn || g.summonDraw[1] != (summonDraw{turn: g.turn, left: 2}) {
		t.Fatalf("deckLock %v summonDraw %v, want seat 0 locked and seat 1's draw capped at 2", g.deckLock, g.summonDraw)
	}
}

// Under the lock a search for a card the deck lacks is still a script error; a valid one moves nothing.
func TestDeckLockSearchStillValidates(t *testing.T) {
	g := setup(t)
	g.decks[0] = []Card{plainCard("a"), plainCard("b")}
	g.deckLock[0] = g.turn
	if err := castChoice(g, 0).Search("nope"); err == nil {
		t.Fatal("a missing card searched without an error under the lock")
	}
	if err := castChoice(g, 0).Search("b"); err != nil || len(g.hands[0]) != 0 || len(g.decks[0]) != 2 {
		t.Fatalf("err %v hand %v deck %v", err, g.hands[0], g.decks[0])
	}
}

// An attack trap's draw result is an effect draw: the lock on its owner blocks it, and a blocked
// draw from an empty deck does not lose.
func TestDeckLockBlocksAttackTrapDraw(t *testing.T) {
	for _, tc := range []struct {
		name   string
		locked bool
		deck   []Card
		want   int
	}{
		{"unlocked", false, []Card{plainCard("o1"), plainCard("o2")}, 2},
		{"locked", true, []Card{plainCard("o1"), plainCard("o2")}, 0},
		{"locked empty deck", true, nil, 0},
	} {
		g, f := trapGame(t, true, 0)
		f.draw = 2
		g.decks[1] = tc.deck
		if tc.locked {
			g.deckLock[1] = g.turn
		}
		apply(t, g, 0, "attack:0:1")
		apply(t, g, 1, "choose:trap:0")
		if len(g.hands[1]) != tc.want || g.over {
			t.Errorf("%s: seat 1 hand %d over %v, want %d cards and no game over", tc.name, len(g.hands[1]), g.over, tc.want)
		}
	}
}
