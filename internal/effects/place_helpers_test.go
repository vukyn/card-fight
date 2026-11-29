package effects

import (
	"fmt"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// answerPlace answers the engine's placement steps for seat (WEB-023): the slot step when it is
// asked (it is skipped with one free slot), then the stance step when it is asked (a fixed stance
// skips it). It returns every event the answers emitted.
func answerPlace(t *testing.T, g *engine.Game, seat engine.PlayerID, slot int, stance engine.Stance) []engine.Event {
	t.Helper()
	var evs []engine.Event
	if d := g.View(seat).Decision; d != nil && d.Window == "place" && hasOption(d, fmt.Sprintf("slot:%d", slot)) {
		evs = append(evs, mustApply(t, g, seat, fmt.Sprintf("choose:slot:%d", slot))...)
	}
	if d := g.View(seat).Decision; d != nil && d.Window == "place" && hasOption(d, string(stance)) {
		evs = append(evs, mustApply(t, g, seat, "choose:"+string(stance))...)
	}
	return evs
}

func hasOption(d *engine.Decision, id string) bool {
	for _, o := range d.Options {
		if o.ID == id {
			return true
		}
	}
	return false
}

// place is answerPlace inside a play script.
func (p *play) place(seat engine.PlayerID, slot int, stance engine.Stance) {
	if p.err != nil {
		return
	}
	if d := p.g.View(seat).Decision; d != nil && d.Window == "place" && hasOption(d, fmt.Sprintf("slot:%d", slot)) {
		p.do(seat, fmt.Sprintf("choose:slot:%d", slot))
	}
	if d := p.g.View(seat).Decision; d != nil && d.Window == "place" && hasOption(d, string(stance)) {
		p.do(seat, "choose:"+string(stance))
	}
}

// legalChoose lists seat's legal choose action ids.
func legalChoose(g *engine.Game, seat engine.PlayerID) []string {
	var out []string
	for _, a := range g.LegalActions(seat) {
		if strings.HasPrefix(a.ID, "choose:") {
			out = append(out, a.ID)
		}
	}
	return out
}
