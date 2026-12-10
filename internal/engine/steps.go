package engine

import "slices"

// The resumable resolution core (RUL-018). The rest of an action is a list of steps on Game
// (pending), run front first by advance, which stops while a decision is open, so a window can
// pause an action between two steps and the answer resumes it. A triggered effect never runs
// where it fires: it is raised as a link and queued (triggers); a checkpoint step drains the
// queue, each queued link becoming link 1 of its own chain, resolved in full before the next.
// Triggers raised while a chain resolves are collected and go right after that chain, ahead of
// older queued ones (depth first), so a nested trigger keeps today's inline place, shifted only
// past the end of the effect that raised it. Steps are closures over game state only: no clock,
// no goroutine, and the same action log replays the same game.

// step is one piece of an action's resolution.
type step func(g *Game)

// linkKind is what started a link.
type linkKind string

const (
	linkActivate linkKind = "activate"
	linkCast     linkKind = "cast"
	linkTrap     linkKind = "trap"
	linkTrigger  linkKind = "trigger"
	linkHand     linkKind = "hand" // a Từ tay answer from the hand (RUL-030)
)

// link is one entry of a chain: what runs when it resolves and who controls it.
type link struct {
	kind       linkKind
	controller PlayerID
	card       Card
	trigger    string
	slot       int // the source unit's slot, -1 when none
	unit       *Unit
	zone       int // the source zone (an equip trigger), -1 when none
	grave      *graveSource
	negated    bool
	// resolve emits the effect event and runs the hook, re-checking today's guards first.
	resolve func(g *Game)
	// onNegate runs instead of resolve when a later link negated this one; nil = nothing.
	onNegate func(g *Game)
}

// then inserts s at the front of pending, in order: they run before the rest of the action.
// Nothing is scheduled once the game is over.
func (g *Game) then(s ...step) {
	if g.over || len(s) == 0 {
		return
	}
	g.pending = append(slices.Clone(s), g.pending...)
}

// raise queues a triggered link. While a chain resolves it is collected for after that chain;
// otherwise it waits in the queue for the next checkpoint. Nothing is raised after game over.
func (g *Game) raise(l *link) {
	if g.over {
		return
	}
	if g.collect != nil {
		*g.collect = append(*g.collect, l)
		return
	}
	g.triggers = append(g.triggers, l)
}

// stepCheckpoint drains the trigger queue: the first queued link starts a chain, and the
// checkpoint comes back for the rest once that chain (and anything it raised) has resolved.
func stepCheckpoint(g *Game) {
	if g.over || len(g.triggers) == 0 {
		return
	}
	l := g.triggers[0]
	g.triggers = g.triggers[1:]
	if len(g.triggers) == 0 {
		g.triggers = nil
	}
	g.then(stepCheckpoint) // come back for the rest of the queue
	g.startChain(l)
}

// advance runs pending steps until none is left, a decision opens or the game ends.
func (g *Game) advance() {
	for !g.over && g.decision == nil && len(g.pending) > 0 {
		s := g.pending[0]
		g.pending = g.pending[1:]
		if len(g.pending) == 0 {
			g.pending = nil
		}
		s(g)
	}
}

// startChain opens a chain on l: it is pushed as link 1 (push), which opens a response window or
// resolves the chain at once.
func (g *Game) startChain(l *link) { g.push(l) }

// resolveChain resolves the open chain from the top down. Links raised meanwhile are collected
// and, once the chain is empty, go to the front of the trigger queue in the order raised.
func (g *Game) resolveChain() {
	var collected []*link
	g.collect = &collected
	for len(g.chain) > 0 && !g.over {
		l := g.chain[len(g.chain)-1]
		g.chain = g.chain[:len(g.chain)-1]
		if l.negated {
			c := l.card
			g.emit(Event{Player: l.controller, Type: EvNegate, Card: &c, Link: len(g.chain) + 1})
			if l.onNegate != nil {
				l.onNegate(g)
			}
			continue
		}
		l.resolve(g)
	}
	g.collect = nil
	if g.over {
		return
	}
	g.chain = nil
	if len(collected) > 0 {
		g.triggers = append(collected, g.triggers...)
	}
}

// settle finishes an action: it runs what is pending, then, while nothing is open or pending
// and the game goes on, opens the next queued decision, and when none opens lets a paused End
// phase go on, until nothing changes.
func (g *Game) settle() {
	for {
		if !g.over && len(g.pending) == 0 && len(g.triggers) > 0 {
			g.then(stepCheckpoint)
		}
		g.advance()
		// A reveal whose effect is done (no decision of its card open, queued or held) shuffles
		// and ends, also when the action stops on another decision, such as a chain window.
		if g.over || g.decision != nil || len(g.pending) > 0 {
			g.endRevealIfDone()
			return
		}
		g.openNextDecision()
		g.endRevealIfDone()
		// An offer that landed a unit (a placement) may have raised a trigger or queued a step:
		// run them now, not at the next action.
		if g.decision == nil && !g.over && (len(g.triggers) > 0 || len(g.pending) > 0) {
			continue
		}
		// Xuống theo quân (CRD-040) asks next, one landing at a time, once the landing and
		// everything it set off have settled; the summon it makes settles before the next one.
		if g.decision == nil && g.openFollow() {
			return
		}
		// The third-summon window (EFX-078) opens once the summon and everything it set off have
		// settled: no chain, decision, trigger or step left, and before a paused End phase goes on.
		if g.decision == nil && g.openThirdSummon() {
			return
		}
		if g.decision != nil || !g.resumeEnd() {
			return
		}
	}
}

// liveGraveSrcs is the Dưới mộ sources something can still use: a queued or open link, the
// open decision or a queued or held offer. dropGraveMark keeps those aligned; the rest are spent.
func (g *Game) liveGraveSrcs() []*graveSource {
	var out []*graveSource
	keep := func(gs *graveSource) {
		if gs != nil && slices.Contains(g.graveSrcs, gs) && !slices.Contains(out, gs) {
			out = append(out, gs)
		}
	}
	for _, l := range g.triggers {
		keep(l.grave)
	}
	for _, l := range g.chain {
		keep(l.grave)
	}
	if g.collect != nil {
		for _, l := range *g.collect {
			keep(l.grave)
		}
	}
	keep(g.decisionGrave)
	for _, o := range g.offers {
		keep(o.grave)
	}
	for _, h := range g.held {
		for _, o := range h {
			keep(o.grave)
		}
	}
	return out
}

// payCost runs the cost of an activation or a cast, after its activate / cast event and before
// its link: true when the link may be built. A failed cost, a script error or game over stops it.
// Triggers the cost raises wait in the queue, so they drain after that link's chain. zs is the
// continuous spell's zone for a zone activation (nil otherwise), so its cost reads its own counters.
func (g *Game) payCost(p PlayerID, c Card, slot int, u *Unit, trigger string, gs *graveSource, zs *zoneSource) bool {
	ce, ok := g.effects.(CostEffects)
	if !ok {
		return true
	}
	ok = ce.Cost(effectAPI{g: g, hook: hookCost, owner: p, card: c, slot: slot, unit: u, trigger: trigger, grave: gs, zone: zs}, p, c, trigger)
	return ok && !g.over
}
