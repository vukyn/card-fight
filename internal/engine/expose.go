package engine

import "strconv"

// exposed reports whether p's face-down cards are visible to the opponent now (EFX-063): p's field
// holds a unit whose card has ExposesSets and is not negated (EFX-080). Read live, so it ends when
// that unit leaves.
func (g *Game) exposed(p PlayerID) bool {
	for _, u := range g.fields[p] {
		if u != nil && u.Card.ExposesSets && !g.sideNegated(p) {
			return true
		}
	}
	return false
}

// setVisible reports whether p's face-down card in zone z is visible to the opponent: Shown by a
// trap, or exposed by a unit. False for an empty zone or a face-up card.
func (g *Game) setVisible(p PlayerID, z int) bool {
	s := g.spells[p][z]
	return s != nil && s.FaceDown && (s.Shown || g.exposed(p))
}

// showSets marks every face-down card of p Shown (reveal_sets, EFX-063).
func (g *Game) showSets(p PlayerID) {
	for _, s := range g.spells[p] {
		if s != nil && s.FaceDown {
			s.Shown = true
		}
	}
}

// logExposures emits one public expose event for each face-down card that became visible since it
// was last hidden, and forgets the mark of a card that is hidden again. Run at the end of Apply, so
// a reveal is always an explicit, logged state of the card (RUL-012's anti-goal).
func (g *Game) logExposures() {
	for p := PlayerID(0); p < 2; p++ {
		for z, s := range g.spells[p] {
			if s == nil {
				continue
			}
			visible := g.setVisible(p, z)
			switch {
			case visible && !s.ExposeLogged:
				s.ExposeLogged = true
				c := s.Card
				g.emit(Event{Player: p, Type: EvExpose, Card: &c, Zone: strconv.Itoa(z)})
			case !visible:
				s.ExposeLogged = false
			}
		}
	}
}
