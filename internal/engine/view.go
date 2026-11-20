package engine

// SideView is one player's side of the table as seen by a viewer.
// Hand is only populated for the viewer's own side.
type SideView struct {
	HP        int     `json:"hp"`
	DeckCount int     `json:"deck_count"`
	HandCount int     `json:"hand_count"`
	Field     []*Unit `json:"field"` // one entry per slot, always MaxField long; null = empty slot
	Discard   []Card  `json:"discard"`
	Hand      []Card  `json:"hand,omitempty"`
}

// PlayerView is everything a player is allowed to know about the game.
type PlayerView struct {
	You      PlayerID  `json:"you"`
	Turn     int       `json:"turn"`
	Current  PlayerID  `json:"current"`
	Phase    Phase     `json:"phase"`
	Me       SideView  `json:"me"`
	Opponent SideView  `json:"opponent"`
	Over     bool      `json:"over"`
	Winner   *PlayerID `json:"winner,omitempty"`
}

func (g *Game) side(p PlayerID, withHand bool) SideView {
	s := SideView{
		HP:        g.hp[p],
		DeckCount: len(g.decks[p]),
		HandCount: len(g.hands[p]),
		Field:     make([]*Unit, len(g.fields[p])),
		Discard:   append([]Card{}, g.discard[p]...),
	}
	for i, u := range g.fields[p] {
		if u != nil {
			c := *u
			s.Field[i] = &c
		}
	}
	if withHand {
		s.Hand = append([]Card{}, g.hands[p]...)
	}
	return s
}

// View returns a deep copy of the game as seen by p; the opponent's hand is hidden.
func (g *Game) View(p PlayerID) PlayerView {
	v := PlayerView{
		You:      p,
		Turn:     g.turn,
		Current:  g.current,
		Phase:    g.phase,
		Me:       g.side(p, true),
		Opponent: g.side(other(p), false),
		Over:     g.over,
	}
	if g.over {
		w := g.winner
		v.Winner = &w
	}
	return v
}

func cloneEvent(e Event) Event {
	if e.Card != nil {
		c := *e.Card
		e.Card = &c
	}
	if e.Target != nil {
		c := *e.Target
		e.Target = &c
	}
	if e.Slot != nil {
		s := *e.Slot
		e.Slot = &s
	}
	return e
}

// ViewEvents returns deep copies of evts with the other player's drawn card hidden.
func ViewEvents(evts []Event, viewer PlayerID) []Event {
	out := make([]Event, len(evts))
	for i, e := range evts {
		e = cloneEvent(e)
		if e.Type == EvDraw && e.Player != viewer {
			e.Card = nil
		}
		out[i] = e
	}
	return out
}
