package engine

import (
	"fmt"
	"strconv"
	"strings"
)

// Hatch is a token's hatching rule (EFX-057): At egg counters, then Count placements of Into.
type Hatch struct {
	At    int  `json:"at"`
	Count int  `json:"count"`
	Into  Card `json:"into"`
}

// hatchUnits runs at p's turn start, after the draw and before the Đầu lượt links: each of p's
// units whose card has Hatch gains an egg counter, and at Hatch.At it leaves the field (vanishes,
// event hatch) and Count placements of Into are queued for p, which the engine asks slot and
// stance for (its own slot is free by then). It stops at game over.
func (g *Game) hatchUnits(p PlayerID) {
	for slot, u := range g.fields[p] {
		if g.over {
			return
		}
		if u == nil || u.Card.Hatch == nil || g.negated(p, slot) {
			continue
		}
		h := *u.Card.Hatch
		effectAPI{g: g, owner: p}.bumpCounter(u, slot, "egg")
		if u.Counters["egg"] < h.At {
			continue
		}
		c, s := u.Card, slot
		g.leaveField(p, slot, func() { g.emit(Event{Player: p, Type: EvHatch, Card: &c, Slot: &s}) }, nil)
		into := h.Into
		into.Token = true
		for range h.Count {
			pl := placement{owner: p, card: into, token: true, slot: -1}
			g.offers = append(g.offers, offer{owner: p, card: into, place: &pl})
		}
	}
}

// deflectWindow is the Window of the public decision a deflecting unit's owner answers (EFX-067).
const deflectWindow = "deflect"

// openDeflect pauses an attack about to resolve on a unit whose card has Deflect, once per turn per
// unit, while its owner has another unit: a public decision slot:<n> per other own unit plus skip.
// It marks the turn whatever the answer, and reports whether it opened.
func (g *Game) openDeflect(pa *pendingAttack) bool {
	if pa.direct || pa.deflected || pa.def == nil || !pa.def.Card.Deflect || pa.def.DeflectTurn == g.turn || g.unitNegated(other(pa.player), pa.def) {
		return false
	}
	owner := other(pa.player)
	pa.candidates = map[int]*Unit{}
	var opts []ChoiceOption
	for s, u := range g.fields[owner] {
		if u == nil || s == pa.ti {
			continue
		}
		pa.candidates[s] = u
		opts = append(opts, ChoiceOption{ID: fmt.Sprintf("slot:%d", s), Label: fmt.Sprintf("%s (ô %d)", u.Card.Name, s+1), LabelEN: fmt.Sprintf("%s (slot %d)", u.Card.Name, s+1), Card: u.Card.ID})
	}
	if len(opts) == 0 {
		return false
	}
	pa.deflected = true
	pa.def.DeflectTurn = g.turn
	opts = append(opts, ChoiceOption{ID: "skip", Label: skipLabel, LabelEN: skipLabelEN})
	c := pa.def.Card
	g.pendingAttack = pa
	g.decision = &Decision{Decider: owner, Card: c, Options: opts, Window: deflectWindow}
	g.emit(Event{Player: owner, Type: EvDecision, Card: &c, Detail: "open"})
	return true
}

// answerDeflect moves the paused attack to the picked unit, if it is still the unit offered, then
// resumes it; skip resumes it as it was.
func (g *Game) answerDeflect(id string) {
	pa := g.pendingAttack
	g.pendingAttack = nil
	g.decision = nil
	owner := other(pa.player)
	if s, err := strconv.Atoi(strings.TrimPrefix(id, "slot:")); err == nil && id != "skip" {
		if u := pa.candidates[s]; u != nil && g.fields[owner][s] == u {
			retarget(pa, s, u)
		}
	}
	g.then(func(g *Game) { g.resumeAttack(pa) })
}
