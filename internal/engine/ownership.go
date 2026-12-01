package engine

// SummonToOpponent is Card.SummonTo for a monster whose normal summon lands on the opponent's field.
const SummonToOpponent = "opponent"

// homeOf is the player whose zones a unit standing on p's field goes back to when it leaves
// (RUL-021): p for a unit p owns, the other player for a foreign one (controlled by p, owned by the
// other). Collection and decks are never touched; this only picks the graveyard, hand or deck.
func (g *Game) homeOf(p PlayerID, u *Unit) PlayerID {
	if u != nil && u.Foreign {
		return other(p)
	}
	return p
}

// summonsToOpponent reports whether c's normal summon goes onto the opponent's field.
func summonsToOpponent(c Card) bool { return c.SummonTo == SummonToOpponent }

// raiseLeave raises the Rời sân effect (RUL-021) of the unit u that just left p's field: it
// fires on every path out (destroy, sacrifice, Thu hồi, return to hand or deck, Khắc nhập), never
// on a Bất tử save, which keeps the unit. The effect belongs to the card's owner and resolves
// unless the game is over. Tokens never fire.
func (g *Game) raiseLeave(p PlayerID, u *Unit) {
	le, ok := g.effects.(LeaveEffects)
	if !ok || g.over || u == nil || u.Card.Token || !u.Card.HasTrigger(TriggerLeave) || !g.effects.Handles(u.Card.ID) {
		return
	}
	c, owner := u.Card, g.homeOf(p, u)
	g.raise(&link{kind: linkTrigger, controller: owner, card: c, trigger: TriggerLeave, slot: -1, zone: -1, resolve: func(g *Game) {
		if g.over {
			return
		}
		g.emit(Event{Player: owner, Type: EvEffect, Card: &c, Detail: TriggerLeave})
		le.OnLeave(effectAPI{g: g, hook: hookDestroyed, owner: owner, card: c, slot: -1, trigger: TriggerLeave}, owner, c)
	}})
}

// LeaveEffects is implemented by an Effects that runs the leave trigger (Rời sân, RUL-021); the
// engine type-asserts it, and without it that trigger never fires.
type LeaveEffects interface {
	// OnLeave runs after a monster left the field by any path; owner is the card's owner. It has
	// Bị phá's powers (draw, summon tokens, heal, damage).
	OnLeave(api EffectAPI, owner PlayerID, card Card)
}

// TakeRandomOppHand moves one uniformly random card (game RNG, so a seed replays) from the hand of
// the owner's opponent to the owner's hand and emits the public `steal` event (RUL-021): both seats
// read the card's name; the new hand index only the owner. Only in the Đầu lượt of a unit. An
// empty hand takes nothing and returns false.
func (a effectAPI) TakeRandomOppHand() (Card, bool) {
	g := a.g
	if a.hook != hookTurnStart || a.trigger != TriggerTurnStart || g.over {
		return Card{}, false
	}
	from := other(a.owner)
	if len(g.hands[from]) == 0 {
		return Card{}, false
	}
	i := g.rng.IntN(len(g.hands[from]))
	c := g.hands[from][i]
	g.hands[from] = append(g.hands[from][:i:i], g.hands[from][i+1:]...)
	handIdx := g.insertInHand(a.owner, c)
	src := a.card
	g.emit(Event{Player: a.owner, Type: EvSteal, Card: &c, Target: &src, HandIdx: &handIdx})
	return c, true
}

// recallForeign is recall for a foreign unit on p's field (RUL-021): the card goes to home's hand
// (random position) or home's deck (shuffled with the match RNG), and the return event names home,
// so the new hand index reaches the owner only. A created card never enters a deck.
func (g *Game) recallForeign(p PlayerID, slot int, home PlayerID, to RecallTo) {
	c := g.fields[p][slot].Card
	s := slot
	switch {
	case c.Created && to == RecallDeck:
		g.leaveField(p, slot, func() {
			g.emit(Event{Player: home, Type: EvReturn, Card: &c, Slot: &s, Detail: "token", Foreign: true})
		}, nil)
	case to == RecallDeck:
		g.leaveField(p, slot, func() {
			g.decks[home] = append(g.decks[home], c)
			g.emit(Event{Player: home, Type: EvReturn, Card: &c, Slot: &s, Detail: string(RecallDeck), Foreign: true})
			d := g.decks[home]
			g.rng.Shuffle(len(d), func(i, j int) { d[i], d[j] = d[j], d[i] })
			g.emit(Event{Player: home, Type: EvShuffle})
		}, nil)
	default:
		g.leaveField(p, slot, func() {
			handIdx := g.insertInHand(home, c)
			g.emit(Event{Player: home, Type: EvReturn, Card: &c, Slot: &s, HandIdx: &handIdx, Foreign: true})
		}, nil)
	}
}
