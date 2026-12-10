package engine

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type ActionType string

const (
	ActSummon       ActionType = "summon"
	ActChangeStance ActionType = "change_stance"
	ActAttack       ActionType = "attack"
	ActToBattle     ActionType = "to_battle"
	ActEndBattle    ActionType = "end_battle"
	ActEndTurn      ActionType = "end_turn"
	ActDiscard      ActionType = "discard"
	ActChoose       ActionType = "choose" // answers the open decision; id "choose:<option id>"
	// ActActivate activates a Mỗi lượt or Dưới mộ effect: "activate:field:<slot>", "activate:grave:<idx>", "activate:env" or "activate:zone:<n>" (a continuous spell, EFX-062).
	ActActivate ActionType = "activate"
	// ActOrder is the coin-toss winner's choice in the setup phase: "order:first" or "order:second".
	ActOrder ActionType = "order"
	// ActionOpening is a player's opening answer after the deal (RUL-027): "redraw" or "keep".
	ActionOpening ActionType = "opening"
	// ActCast casts an instant spell from the hand: "cast:<hand>".
	ActCast ActionType = "cast"
	// ActSet sets a trap face down from the hand: "set:<hand>".
	ActSet ActionType = "set"
	// ActionConcede is the action id a seat plays to concede (RUL-023): the other seat wins at
	// once. Apply accepts it whenever CanConcede says so; it is never in LegalActions.
	ActionConcede = "concede"
	// ActConcede is the type of the concede action a seat layer may list beside LegalActions.
	ActConcede ActionType = "concede"
)

// Action is one legal move. Unused index fields are -1.
type Action struct {
	ID          string     `json:"id"`
	Type        ActionType `json:"type"`
	HandIdx     int        `json:"hand_idx"`
	FieldIdx    int        `json:"field_idx"`
	AttackerIdx int        `json:"attacker_idx"`
	TargetIdx   int        `json:"target_idx"`
	Direct      bool       `json:"direct"`
	Stance      Stance     `json:"stance"`
	// Sacrifice is the field slots a summon gives up to pay its cost.
	Sacrifice []int `json:"sacrifice,omitempty"`
	// GraveIdx is the graveyard index a Dưới mộ activation uses.
	GraveIdx int `json:"grave_idx"`
}

func newAction(id string, t ActionType) Action {
	return Action{ID: id, Type: t, HandIdx: -1, FieldIdx: -1, AttackerIdx: -1, TargetIdx: -1, GraveIdx: -1}
}

func other(p PlayerID) PlayerID { return 1 - p }

// LegalActions lists every legal action for p in stable order; nil if p cannot act (CanAct) or
// the game is over. While a decision is open only its decider acts, and only to answer it.
func (g *Game) LegalActions(p PlayerID) []Action {
	if !g.CanAct(p) {
		return nil
	}
	if g.decision != nil {
		return g.choiceActions()
	}
	var acts []Action
	switch g.phase {
	case PhaseSetup:
		if g.opening {
			return []Action{newAction("redraw", ActionOpening), newAction("keep", ActionOpening)}
		}
		return []Action{newAction("order:first", ActOrder), newAction("order:second", ActOrder)}
	case PhaseMain1, PhaseMain2:
		acts = append(acts, g.mainActions(p)...)
		if g.phase == PhaseMain1 && g.turn > 1 && !g.noBattle {
			acts = append(acts, newAction("to_battle", ActToBattle))
		}
	case PhaseBattle:
		acts = append(acts, g.attackActions(p)...)
		acts = append(acts, newAction("end_battle", ActEndBattle))
	case PhaseEnd:
		return g.discardActions(p)
	default:
		return nil
	}
	acts = append(acts, newAction("end_turn", ActEndTurn))
	return acts
}

// mainActions lists the summons (see summonActions), the stance changes, the activations
// (see activateActions) and the casts (see castActions).
func (g *Game) mainActions(p PlayerID) []Action {
	acts := g.summonActions(p)
	acts = append(acts, g.summonOppActions(p)...)
	acts = append(acts, g.summonFreeActions(p)...)
	for i, u := range g.fields[p] {
		if u == nil || u.StanceChanged || u.Attacked || u.SummonedTurn == g.turn {
			continue
		}
		a := newAction(fmt.Sprintf("stance:%d", i), ActChangeStance)
		a.FieldIdx = i
		acts = append(acts, a)
	}
	acts = append(acts, g.activateActions(p)...)
	acts = append(acts, g.castActions(p)...)
	return append(acts, g.setActions(p)...)
}

// activateActions lists the effects p may activate: the environment, the continuous spells in
// zone order (EFX-062), field monsters with trigger per_turn not yet activated, in slot order, then graveyard cards with trigger from_graveyard whose index
// was not used this turn, in index order. Only with effects on and no decision open or
// queued; tokens never activate. No summon is used and nothing is paid.
func (g *Game) activateActions(p PlayerID) []Action {
	if g.effects == nil || len(g.offers) > 0 || g.decision != nil {
		return nil
	}
	var acts []Action
	if g.envActivatable(p) {
		acts = append(acts, newAction("activate:env", ActActivate))
	}
	acts = append(acts, g.zoneActions(p)...)
	for i, u := range g.fields[p] {
		if u == nil || u.Activated || !g.activatable(u.Card, TriggerPerTurn) || g.negated(p, i) || !g.gateOpen(p, i, u) {
			continue
		}
		a := newAction(fmt.Sprintf("activate:field:%d", i), ActActivate)
		a.FieldIdx = i
		acts = append(acts, a)
	}
	for i, c := range g.discard[p] {
		if g.graveUsed[p][i] || !g.activatable(c, TriggerFromGraveyard) {
			continue
		}
		a := newAction(fmt.Sprintf("activate:grave:%d", i), ActActivate)
		a.GraveIdx = i
		acts = append(acts, a)
	}
	return acts
}

// envActivatable reports whether p's environment may activate its per_turn effect now: a card is
// in the zone, it has a loaded per_turn effect, it was not used this turn and its gate is open.
func (g *Game) envActivatable(p PlayerID) bool {
	env := g.envs[p]
	if env == nil || g.envUsed[p] || !g.activatable(*env, TriggerPerTurn) {
		return false
	}
	gate, ok := g.effects.(ActivationGate)
	if !ok {
		return true
	}
	return gate.CanActivate(effectAPI{g: g, hook: hookGate, owner: p, card: *env, slot: -1, trigger: TriggerPerTurn}, p, *env)
}

// gateOpen asks the Effects' ActivationGate, if any, whether p's unit in slot may activate its
// per_turn effect now. The gate's api answers only Counter.
func (g *Game) gateOpen(p PlayerID, slot int, u *Unit) bool {
	gate, ok := g.effects.(ActivationGate)
	if !ok {
		return true
	}
	return gate.CanActivate(effectAPI{g: g, hook: hookGate, owner: p, card: u.Card, slot: slot, unit: u, trigger: TriggerPerTurn}, p, u.Card)
}

// activatable reports whether c is a real card with this trigger and a loaded effect.
func (g *Game) activatable(c Card, trigger string) bool {
	return !c.Token && c.HasTrigger(trigger) && g.effects.Handles(c.ID)
}

// activate starts an activation: it marks the unit, the environment or the graveyard index used
// and emits activate, then the activation enters a chain as link 1 (RUL-018). When the link
// resolves it emits effect and calls OnActivate; a negated one runs nothing and keeps the mark.
// A graveyard card stays where it is.
func (g *Game) activate(p PlayerID, act *Action) {
	if z, ok := zoneOfAction(act.ID); ok {
		g.activateZone(p, z)
		return
	}
	if act.ID == "activate:env" {
		// The environment has no unit: slot -1, no unit, so unit-bound API calls refuse.
		g.envUsed[p] = true
		c := *g.envs[p]
		g.emit(Event{Player: p, Type: EvActivate, Card: &c, Zone: ZoneEnv})
		if !g.payCost(p, c, -1, nil, TriggerPerTurn, nil, nil) {
			return
		}
		g.startChain(&link{kind: linkActivate, controller: p, card: c, trigger: TriggerPerTurn, slot: -1, zone: -1, resolve: func(g *Game) {
			g.emit(Event{Player: p, Type: EvEffect, Card: &c, Detail: TriggerPerTurn})
			g.effects.OnActivate(effectAPI{g: g, hook: hookActivate, owner: p, card: c, slot: -1, trigger: TriggerPerTurn}, p, c, TriggerPerTurn)
		}})
		return
	}
	if act.FieldIdx >= 0 {
		u := g.fields[p][act.FieldIdx]
		u.Activated = true
		c, s := u.Card, act.FieldIdx
		g.emit(Event{Player: p, Type: EvActivate, Card: &c, Slot: &s})
		if !g.payCost(p, c, s, u, TriggerPerTurn, nil, nil) {
			return
		}
		g.startChain(&link{kind: linkActivate, controller: p, card: c, trigger: TriggerPerTurn, slot: s, unit: u, zone: -1, resolve: func(g *Game) {
			g.emit(Event{Player: p, Type: EvEffect, Card: &c, Detail: TriggerPerTurn})
			g.effects.OnActivate(effectAPI{g: g, hook: hookActivate, owner: p, card: c, slot: s, unit: u, trigger: TriggerPerTurn}, p, c, TriggerPerTurn)
		}})
		return
	}
	if g.graveUsed[p] == nil {
		g.graveUsed[p] = map[int]bool{}
	}
	g.graveUsed[p][act.GraveIdx] = true
	c := g.discard[p][act.GraveIdx]
	// The activated card is remembered by index, kept aligned by dropGraveMark, so SummonSelf
	// takes exactly this copy. Older sources stay aligned only while a link, the open decision
	// or a queued offer still holds them (liveGraveSrcs); the rest are spent.
	gs := &graveSource{owner: p, idx: act.GraveIdx, card: c}
	g.graveSrcs = append(g.liveGraveSrcs(), gs)
	g.emit(Event{Player: p, Type: EvActivate, Card: &c, Detail: fmt.Sprintf("grave:%d", act.GraveIdx)})
	if !g.payCost(p, c, -1, nil, TriggerFromGraveyard, gs, nil) {
		return
	}
	g.startChain(&link{kind: linkActivate, controller: p, card: c, trigger: TriggerFromGraveyard, slot: -1, zone: -1, grave: gs, resolve: func(g *Game) {
		g.emit(Event{Player: p, Type: EvEffect, Card: &c, Detail: TriggerFromGraveyard})
		g.effects.OnActivate(effectAPI{g: g, hook: hookActivate, owner: p, card: c, slot: -1, trigger: TriggerFromGraveyard, grave: gs}, p, c, TriggerFromGraveyard)
	}})
}

// summonActions lists every summon p may make this turn: nil once the turn's summon is used.
// A spell is never summoned.
// A card's HP cost needs more HP than it costs; its sacrifice cost needs p's monsters whose weights
// (sacrificeWeight; tokens count 1) add up to it, and the card may then take any slot empty once they are gone.
// Order: hand index, sacrifice set (minimal sets by size, then lexicographic), slot, stance, so a
// free card lists exactly as before costs existed.
func (g *Game) summonActions(p PlayerID) []Action {
	if g.summoned {
		return nil
	}
	free := g.freeSlots(p)
	var occupied []int
	for s, u := range g.fields[p] {
		if u != nil {
			occupied = append(occupied, s)
		}
	}
	var acts []Action
	for h, c := range g.hands[p] {
		if !c.IsMonster() || c.SpecialOnly || (c.Cost.HP > 0 && g.hp[p] <= c.Cost.HP) || c.SummonByTag != "" || g.fieldHoldsOnePer(summonField(p, c), c) {
			continue
		}
		if summonsToOpponent(c) {
			// Only an empty slot of the opponent's field; nothing is sacrificed (RUL-021).
			for _, s := range g.freeSlots(other(p)) {
				for _, st := range []Stance{StanceAttack, StanceDefense} {
					act := newAction(fmt.Sprintf("summon:%d:%d:%s", h, s, st), ActSummon)
					act.HandIdx, act.FieldIdx, act.Stance = h, s, st
					acts = append(acts, act)
				}
			}
			continue
		}
		var matching []int // own slots holding a monster that satisfies the presence condition
		if pr := c.Cost.Presence; pr != nil {
			for _, s := range occupied {
				if pr.Matches(g.fields[p][s].Card) {
					matching = append(matching, s)
				}
			}
			if len(matching) == 0 {
				continue
			}
		}
		candidates := occupied // own slots that may be sacrificed
		if sm := c.Cost.SacrificeMatch; sm != nil && c.Cost.Sacrifice > 0 {
			candidates = nil
			for _, s := range occupied {
				if sm.Matches(g.fields[p][s].Card) {
					candidates = append(candidates, s)
				}
			}
		}
		sets := g.sacrificeSets(p, candidates, c)
		if reqs := c.Cost.Requirements(); len(reqs) > 0 {
			sets = nil
			for _, set := range combinations(candidates, len(reqs)) {
				if g.fillsRequirements(p, set, reqs) {
					sets = append(sets, set)
				}
			}
		}
		for _, set := range sets {
			// A sacrifice set must leave a matching monster on the field.
			if len(matching) > 0 && !slices.ContainsFunc(matching, func(s int) bool { return !slices.Contains(set, s) }) {
				continue
			}
			for _, s := range mergeSlots(free, set) {
				for _, st := range []Stance{StanceAttack, StanceDefense} {
					id := fmt.Sprintf("summon:%d:%d:%s", h, s, st)
					if len(set) > 0 {
						id += ":" + joinSlots(set)
					}
					a := newAction(id, ActSummon)
					a.HandIdx, a.FieldIdx, a.Stance = h, s, st
					if len(set) > 0 {
						a.Sacrifice = append([]int(nil), set...) // own copy per action
					}
					acts = append(acts, a)
				}
			}
		}
	}
	return acts
}

// sacrificeWeight is how many sacrifices p's unit in slot counts toward card's Hiến tế cost:
// the larger of the Weight of p's own environment when its SacrificeWeight names the unit's
// card (RUL-014) and card's own SacrificeWeight when its Match matches the unit (RUL-019),
// else 1. A token always counts 1.
func (g *Game) sacrificeWeight(p PlayerID, slot int, card Card) int {
	u := g.fields[p][slot]
	if u == nil || u.Card.Token {
		return 1
	}
	w := 1
	if env := g.envs[p]; env != nil {
		if sw := env.Environment.SacrificeWeight; sw.Weight > 1 && sw.ID == u.Card.ID {
			w = sw.Weight
		}
	}
	if cw := card.Cost.SacrificeWeight; cw != nil && cw.Weight > w && cw.Match.Matches(u.Card) {
		w = cw.Weight
	}
	return min(w, MaxSacrificeWeight)
}

// sacrificeSets lists the sets of candidate slots that pay card's Hiến tế cost n: total weight
// >= n with no spare unit (dropping any one leaves less than n), so a weight-2 unit may pay
// a cost of 1 alone and the listing never grows past the minimal sets. Order: by size, then
// lexicographic; with every weight 1 it is exactly combinations(candidates, n).
func (g *Game) sacrificeSets(p PlayerID, candidates []int, card Card) [][]int {
	n := card.Cost.Sacrifice
	if n <= 0 {
		return [][]int{nil}
	}
	var out [][]int
	for k := 1; k <= min(n, len(candidates)); k++ {
		for _, set := range combinations(candidates, k) {
			total, least := 0, MaxSacrificeWeight
			for _, s := range set {
				w := g.sacrificeWeight(p, s, card)
				total += w
				least = min(least, w)
			}
			if total >= n && total-least < n {
				out = append(out, set)
			}
		}
	}
	return out
}

// fillsRequirements reports whether each requirement can take a distinct unit of set (p's
// slots) that it matches (RUL-016); len(set) == len(reqs). Every assignment is tried: at most
// 3! with the cost cap.
func (g *Game) fillsRequirements(p PlayerID, set []int, reqs []Presence) bool {
	used := make([]bool, len(set))
	var fill func(r int) bool
	fill = func(r int) bool {
		if r == len(reqs) {
			return true
		}
		for i, s := range set {
			if !used[i] && reqs[r].Matches(g.fields[p][s].Card) {
				used[i] = true
				if fill(r + 1) {
					return true
				}
				used[i] = false
			}
		}
		return false
	}
	return len(set) == len(reqs) && fill(0)
}

// combinations lists every k-element subset of the ascending slots, each ascending, in
// lexicographic order; k == 0 gives one empty set, k > len(slots) gives none.
func combinations(slots []int, k int) [][]int {
	if k <= 0 {
		return [][]int{nil}
	}
	var out [][]int
	for i := 0; i+k <= len(slots); i++ {
		for _, rest := range combinations(slots[i+1:], k-1) {
			out = append(out, append([]int{slots[i]}, rest...))
		}
	}
	return out
}

// mergeSlots merges two ascending, disjoint slot lists into one ascending list.
func mergeSlots(a, b []int) []int {
	out := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) || j < len(b) {
		if j == len(b) || (i < len(a) && a[i] < b[j]) {
			out = append(out, a[i])
			i++
		} else {
			out = append(out, b[j])
			j++
		}
	}
	return out
}

func joinSlots(slots []int) string {
	parts := make([]string, len(slots))
	for i, s := range slots {
		parts[i] = strconv.Itoa(s)
	}
	return strings.Join(parts, ",")
}

// discardActions lists one discard per hand card while the hand is over the limit; nil otherwise.
func (g *Game) discardActions(p PlayerID) []Action {
	if !g.mustDiscard() {
		return nil
	}
	acts := make([]Action, 0, len(g.hands[p]))
	for h := range g.hands[p] {
		a := newAction(fmt.Sprintf("discard:%d", h), ActDiscard)
		a.HandIdx = h
		acts = append(acts, a)
	}
	return acts
}

// attackActions lists every attack the current units can make.
func (g *Game) attackActions(p PlayerID) []Action {
	// The other side's continuous spell locks every attack of p's units (RUL-015, EFX-046).
	if g.attacksLocked(p) {
		return nil
	}
	var acts []Action
	opp := g.fields[other(p)]
	direct := g.fieldEmpty(other(p))
	// While the defender has a taunt monster (either stance), only taunt monsters can be attacked.
	taunted := false
	for j := range opp {
		if g.effectiveTaunt(other(p), j) {
			taunted = true
			break
		}
	}
	for i, u := range g.fields[p] {
		if u == nil || u.Stance != StanceAttack || (u.Attacked && u.ExtraAttacks == 0) || (!g.rules.SummonedCanAttack && u.SummonedTurn >= g.turn) || g.attackLocked(u) || g.equipLock(p, i) != nil || g.attackAsleep(p, i) {
			continue
		}
		if direct {
			a := newAction(fmt.Sprintf("attack:%d:direct", i), ActAttack)
			a.AttackerIdx, a.Direct = i, true
			acts = append(acts, a)
			continue
		}
		for j, target := range opp {
			if target == nil || (taunted && !g.effectiveTaunt(other(p), j)) {
				continue
			}
			a := newAction(fmt.Sprintf("attack:%d:%d", i, j), ActAttack)
			a.AttackerIdx, a.TargetIdx = i, j
			acts = append(acts, a)
		}
		// A flying unit may also go over the defender's monsters, unless one of them taunts.
		if g.effectiveFlying(p, i) && !taunted {
			a := newAction(fmt.Sprintf("attack:%d:direct", i), ActAttack)
			a.AttackerIdx, a.Direct = i, true
			acts = append(acts, a)
		}
	}
	return acts
}

// Apply executes the action with the given ID if currently legal for p (a player who CanAct), runs the
// hand_empty self-destruct check once it has resolved, opens the next queued decision,
// resumes a paused End phase once no decision is left, and returns deep copies of the events
// it caused. State and log are untouched on error.
func (g *Game) Apply(p PlayerID, actionID string) ([]Event, error) {
	if g.over {
		return nil, ErrGameOver
	}
	// Conceding (RUL-023) is open to either seat at any time after the order choice, whoever must
	// act; it is never listed in LegalActions, so the UI menus and the timeout auto-plays never
	// pick it.
	if actionID == ActionConcede {
		if !g.CanConcede(p) {
			return nil, fmt.Errorf("%w: %q", ErrIllegalAction, actionID)
		}
		start := len(g.log)
		g.emit(Event{Player: p, Type: EvConcede})
		g.opening = false
		g.gameOver(other(p), "concede")
		out := make([]Event, 0, len(g.log)-start)
		for _, e := range g.log[start:] {
			out = append(out, cloneEvent(e))
		}
		return out, nil
	}
	if !g.CanAct(p) {
		return nil, ErrNotYourTurn
	}
	var act *Action
	for _, a := range g.LegalActions(p) {
		if a.ID == actionID {
			a := a
			act = &a
			break
		}
	}
	if act == nil {
		return nil, fmt.Errorf("%w: %q", ErrIllegalAction, actionID)
	}
	start := len(g.log)
	// An answer to a window resumes a paused action whose tail already holds the end-of-action
	// checks, so they are appended only for a new action.
	resumed := len(g.pending) > 0
	switch act.Type {
	case ActOrder:
		g.chooseOrder(p, act.ID == "order:first")
	case ActionOpening:
		g.chooseOpening(p, act.ID)
	case ActSummon:
		g.summon(p, act)
	case ActSummonFree:
		g.summonFree(p, act)
	case ActSummonOpp:
		g.summonOpp(p, act)
	case ActChangeStance:
		u := g.fields[p][act.FieldIdx]
		if u.Stance == StanceAttack {
			u.Stance = StanceDefense
		} else {
			u.Stance = StanceAttack
		}
		u.StanceChanged = true
		c := u.Card
		g.emit(Event{Player: p, Type: EvChangeStance, Card: &c, Detail: string(u.Stance)})
	case ActAttack:
		// A firable trap pauses the attack before anything of it happens; the answer resumes it.
		if !g.openTrapWindow(p, act.AttackerIdx, act.TargetIdx, act.Direct) {
			pa := &pendingAttack{player: p, ai: act.AttackerIdx, ti: act.TargetIdx, direct: act.Direct, atk: g.fields[p][act.AttackerIdx]}
			if !act.Direct {
				pa.def = g.fields[other(p)][act.TargetIdx]
			}
			g.resumeAttack(pa)
		}
	case ActToBattle:
		g.emit(Event{Player: p, Type: EvToBattle})
		g.enterPhase(PhaseBattle)
	case ActEndBattle:
		g.emit(Event{Player: p, Type: EvEndBattle})
		g.enterPhase(PhaseMain2)
	case ActEndTurn:
		g.emit(Event{Player: p, Type: EvEndTurn})
		g.enterPhase(PhaseEnd)
	case ActDiscard:
		c := g.hands[p][act.HandIdx]
		g.hands[p] = append(g.hands[p][:act.HandIdx:act.HandIdx], g.hands[p][act.HandIdx+1:]...)
		g.emit(Event{Player: p, Type: EvDiscard, Card: &c})
		g.toGraveyard(p, c)
		// Its Xuống mộ resolves before the End phase goes on (it may draw past the limit again).
		g.then(stepCheckpoint, (*Game).endPhase)
	case ActChoose:
		g.answer(act.ID)
	case ActActivate:
		g.activate(p, act)
	case ActCast:
		g.cast(p, act)
	case ActSet:
		g.setTrap(p, act.HandIdx)
	}
	// The rest of the action: its triggered effects resolve, then the hand_empty check runs once
	// and its own effects resolve, all before decisions open. A resumed action already has them.
	if !g.over && !resumed {
		g.pending = append(g.pending, stepCheckpoint, (*Game).checkHandEmpty, stepCheckpoint)
	}
	// Then open what effects offered; a reveal whose effect is done ends, and a paused End phase
	// goes on once the last decision has closed (settle).
	g.settle()
	g.logExposures()
	out := make([]Event, 0, len(g.log)-start)
	for _, e := range g.log[start:] {
		out = append(out, cloneEvent(e))
	}
	return out, nil
}

// sacrificeUnit takes p's unit in slot off the field as a sacrifice through leaveField: the slot
// empties, the sacrifice event is emitted (no destroy, no Bị phá), then its equips detach. The
// caller sends the returned card to the graveyard when its rules say so (a token vanishes).
func (g *Game) sacrificeUnit(p PlayerID, slot int) Card {
	c, _ := g.sacrificeUnitWithMaterial(p, slot)
	return c
}

// sacrificeUnitWithMaterial is sacrificeUnit that also returns the unit's material (RUL-022): a
// merged unit is one Hiến tế, and both cards go to the graveyard, each with its own Xuống mộ.
func (g *Game) sacrificeUnitWithMaterial(p PlayerID, slot int) (Card, *Card) {
	c := g.fields[p][slot].Card
	s := slot
	foreign := g.fields[p][slot].Foreign
	u := g.leaveField(p, slot, func() { g.emit(Event{Player: p, Type: EvSacrifice, Card: &c, Slot: &s, Foreign: foreign}) }, nil)
	return c, u.Material
}

// sacrificeToGraveyard sacrifices p's unit in slot and sends its card (a token vanishes) and its
// material to the graveyard, top first. It returns the top card.
func (g *Game) sacrificeToGraveyard(p PlayerID, slot int) Card {
	home := g.homeOf(p, g.fields[p][slot]) // a foreign unit goes to its owner's graveyard (RUL-021)
	c, mat := g.sacrificeUnitWithMaterial(p, slot)
	if !c.Token {
		g.toGraveyard(home, c)
	}
	g.materialToGraveyard(p, mat)
	return c
}

// summon plays a hand card to the field and pays its cost, in this order: the card leaves the
// hand, the HP cost is paid (never damage, never game over: legality kept HP above it), the
// sacrificed monsters leave the field (no destroy event, no Bị phá), the card takes its slot,
// and only then do the sacrificed cards reach the graveyard (Xuống mộ fires there; a token
// vanishes). So no effect a sacrifice fires can take the chosen slot.
func (g *Game) summon(p PlayerID, act *Action) {
	c := g.hands[p][act.HandIdx]
	g.hands[p] = append(g.hands[p][:act.HandIdx:act.HandIdx], g.hands[p][act.HandIdx+1:]...)
	if c.Cost.HP > 0 {
		g.hp[p] -= c.Cost.HP
		g.emit(Event{Player: p, Type: EvCost, Amount: c.Cost.HP, Detail: "hp"})
	}
	sacrificed := make([]Card, 0, len(act.Sacrifice))
	var materials []*Card
	var homes []PlayerID
	for _, s := range act.Sacrifice {
		homes = append(homes, g.homeOf(p, g.fields[p][s]))
		sc, mat := g.sacrificeUnitWithMaterial(p, s)
		sacrificed = append(sacrificed, sc)
		materials = append(materials, mat)
	}
	// A summon-to-opponent card (RUL-021) lands on the opponent's field, controlled by them but
	// still owned by the summoner; the summon event names the field (Player) and marks it foreign.
	fp := p
	if summonsToOpponent(c) {
		fp = other(p)
	}
	placed := &Unit{Card: c, Stance: act.Stance, SummonedTurn: g.turn, Foreign: fp != p}
	g.fields[fp][act.FieldIdx] = placed
	g.summoned = true
	slot := act.FieldIdx
	g.emit(Event{Player: fp, Type: EvSummon, Card: &c, Slot: &slot, Detail: string(act.Stance), Normal: true, Foreign: placed.Foreign})
	g.countSummon(p)
	g.noteFollow(fp, p, c, placed.Foreign)
	for i, sc := range sacrificed {
		if !sc.Token {
			g.toGraveyard(homes[i], sc)
		}
		g.materialToGraveyard(p, materials[i])
	}
	// The sacrificed cards' Xuống mộ resolve first (checkpoint). A summon trap then answers before
	// the summoned monster's own Khi được Triệu hồi thường (owner decision 2026-11-27); the answer
	// raises it (answerSummonTrap).
	g.then(stepCheckpoint, func(g *Game) {
		if !g.openSummonWindow(p, fp, slot, placed) {
			g.fireSummoned(fp, slot, placed)
		}
	})
}

// fireSummoned raises the summoned trigger of the unit a normal summon placed in slot; when it
// resolves it emits the effect event, then runs the hook. It stays quiet after game over, without
// the optional SummonEffects, for a card without the trigger or a script, and when the unit
// already left its slot (a sacrificed card's Xuống mộ may have moved it).
func (g *Game) fireSummoned(p PlayerID, slot int, u *Unit) {
	se, ok := g.effects.(SummonEffects)
	if !ok || g.over || u == nil || g.fields[p][slot] != u {
		return
	}
	c := u.Card
	if c.Token || !c.HasTrigger(TriggerSummoned) || !g.effects.Handles(c.ID) || g.negated(p, slot) {
		return
	}
	g.raise(&link{kind: linkTrigger, controller: p, card: c, trigger: TriggerSummoned, slot: slot, unit: u, zone: -1, resolve: func(g *Game) {
		if g.over || g.fields[p][slot] != u {
			return
		}
		g.emit(Event{Player: p, Type: EvEffect, Card: &c, Detail: TriggerSummoned})
		se.OnSummoned(effectAPI{g: g, hook: hookSummoned, owner: p, card: c, slot: slot, unit: u, trigger: TriggerSummoned}, p, c)
	}})
}

func (g *Game) gameOver(winner PlayerID, detail string) {
	g.over = true
	g.winner = winner
	g.offers = nil
	g.held = nil
	g.decision = nil
	g.decisionSrc = nil
	g.decisionGrave = nil
	g.decisionZone = nil
	g.decisionEquip = nil
	g.pendingAttack = nil
	g.pendingSummon = nil
	g.pendingBattleDestroy = nil
	g.follows = nil
	g.graveSrcs = nil
	g.pending = nil
	g.triggers = nil
	g.chain = nil
	g.collect = nil
	g.reveal = nil
	g.emit(Event{Player: winner, Type: EvGameOver, Detail: detail})
}

// attackAsleep reports whether p's unit in slot has an AttackNeeds no other unit on p's field
// matches (EFX-072): it then gets no attack. Read live; the unit never counts for itself. A
// negated unit has no condition (EFX-080).
func (g *Game) attackAsleep(p PlayerID, slot int) bool {
	u := g.fields[p][slot]
	if u == nil || u.Card.AttackNeeds == nil || g.negated(p, slot) {
		return false
	}
	for j, o := range g.fields[p] {
		if j != slot && o != nil && u.Card.AttackNeeds.Matches(o.Card) {
			return false
		}
	}
	return true
}
