package engine

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// blankTrap is what the other seat sees in place of a face-down card: a trap with nothing else.
func blankTrap() Card { return Card{Type: CardTypeTrap} }

// setActions lists the traps p may set face down, in hand order: only while no decision is open
// or queued and a Phép/Bẫy zone is free. The caller restricts it to the owner's Main phases.
func (g *Game) setActions(p PlayerID) []Action {
	if len(g.offers) > 0 || g.decision != nil || g.freeSpellSlot(p) < 0 {
		return nil
	}
	var acts []Action
	for h, c := range g.hands[p] {
		if !c.IsTrap() {
			continue
		}
		a := newAction(fmt.Sprintf("set:%d", h), ActSet)
		a.HandIdx = h
		acts = append(acts, a)
	}
	return acts
}

// setTrap moves a hand trap face down into p's lowest free Phép/Bẫy zone and emits set.
func (g *Game) setTrap(p PlayerID, handIdx int) {
	c := g.hands[p][handIdx]
	g.hands[p] = append(g.hands[p][:handIdx:handIdx], g.hands[p][handIdx+1:]...)
	z := g.freeSpellSlot(p)
	g.spells[p][z] = &SpellSlot{Card: c, EquipTo: -1, FaceDown: true, SetTurn: g.turn}
	g.emit(Event{Player: p, Type: EvSet, Card: &c, Zone: strconv.Itoa(z)})
}

// pendingAttack is a declared attack paused while the defender answers a trap window: the
// attack action's arguments, the units it named and what the traps were shown.
type pendingAttack struct {
	player   PlayerID
	ai, ti   int
	direct   bool
	atk, def *Unit
	info     AttackInfo
	// mod is the fired trap's attacker modifier; candidates are the trap owner's units the
	// attack may be moved to while the redirect decision is open (EFX-035), by slot.
	mod        int
	targetDEF  int // the fired trap's DEF bonus for the target, this battle only
	candidates map[int]*Unit
	// summonID and summon are a trap's Triệu hồi ĐB (EFX-070) while its source and placement
	// steps are open: the card id, then the placement once the source is known.
	summonID string
	summon   *placement
	// deflected marks that a Deflect decision was already offered for this attack (EFX-067).
	deflected bool
}

// trapWindow is the Window of a decision that answers a declared attack.
const trapWindow = "trap"

// redirectWindow is the Window of the public decision that picks the new target of a redirected
// attack (EFX-035).
const redirectWindow = "redirect"

// summonSourceWindow is the Window of the private step that picks where a trap's summon (EFX-070)
// comes from. It opens whenever the summon applies and at least one copy exists, listing only the
// zones that hold one, so opening it tells the attacker nothing. Its placement steps use placeWindow.
const summonSourceWindow = "summon_source"

// skipLabel is the label of the option that declines a response window.
const (
	skipLabel   = "Bỏ qua"
	skipLabelEN = "Skip"
)

// attackSide describes p's unit in slot for a trap; a token never has a faction.
func (g *Game) attackSide(p PlayerID, slot int) AttackSide {
	s := sideOf(g.fields[p][slot].Card, slot)
	s.Flying = g.effectiveFlying(p, slot)
	return s
}

// firableTraps lists, in ascending zone order, the defender's set traps that may answer this
// attack: face down, set in an earlier turn, with a loaded attacked effect whose gate is open.
// Nothing fires after game over or without TrapEffects.
func (g *Game) firableTraps(defender PlayerID, info AttackInfo) []int {
	te, ok := g.effects.(TrapEffects)
	if !ok || g.over {
		return nil
	}
	var zones []int
	for z, s := range g.spells[defender] {
		if s == nil || !s.FaceDown || s.SetTurn == g.turn || !s.Card.HasTrigger(TriggerAttacked) || !g.effects.Handles(s.Card.ID) {
			continue
		}
		api := effectAPI{g: g, hook: hookTrapGate, owner: defender, card: s.Card, slot: -1, trigger: TriggerAttacked}
		if te.CanTrigger(api, defender, s.Card, info) {
			zones = append(zones, z)
		}
	}
	return zones
}

// openTrapWindow pauses p's attack when the defender has a firable trap: it emits declare and
// opens a private decision for the defender, and reports whether it did. Nothing of the attack
// has happened yet; the answer resumes it (answerTrap).
func (g *Game) openTrapWindow(p PlayerID, ai, ti int, direct bool) bool {
	opp := other(p)
	info := AttackInfo{Attacker: g.attackSide(p, ai)}
	info.Attacker.ATK = g.effectiveATK(p, ai)
	pa := &pendingAttack{player: p, ai: ai, ti: ti, direct: direct, atk: g.fields[p][ai]}
	if !direct {
		t := g.attackSide(opp, ti)
		info.Target = &t
		pa.def = g.fields[opp][ti]
	}
	zones := g.firableTraps(opp, info)
	if len(zones) == 0 {
		return false
	}
	pa.info = info
	opts := make([]ChoiceOption, 0, len(zones)+1)
	for _, z := range zones {
		opts = append(opts, ChoiceOption{ID: fmt.Sprintf("trap:%d", z), Label: g.spells[opp][z].Card.Name, LabelEN: g.spells[opp][z].Card.Name})
	}
	opts = append(opts, ChoiceOption{ID: "skip", Label: skipLabel, LabelEN: skipLabelEN})

	atk, slot := pa.atk.Card, ai
	e := Event{Player: p, Type: EvDeclare, Card: &atk, Slot: &slot}
	if direct {
		e.Detail = "direct"
	} else {
		def, tslot := pa.def.Card, ti
		e.Target, e.TargetSlot = &def, &tslot
	}
	g.emit(e)
	g.pendingAttack = pa
	g.decision = &Decision{Decider: opp, Card: blankTrap(), Trigger: TriggerAttacked, Options: opts, Private: true, Window: trapWindow}
	blank := blankTrap()
	g.emit(Event{Player: opp, Type: EvDecision, Card: &blank, Detail: "open", Trigger: TriggerAttacked})
	return true
}

// answerTrap closes the open trap window with the defender's answer id ("trap:<zone>" or
// "skip") and resumes the paused attack. A fired trap is revealed (it stays in its zone face up)
// and enters a chain as link 1 (RUL-018), which the attacker may answer. When its link resolves
// it runs its hook and goes to the graveyard as an instant spell does (no destroy, no discard
// event); a negated one only goes to the graveyard, and the attack goes on as if skipped. The
// attack then resolves with the trap's modifier only if the units it named are still in their
// slots and the game is not over; otherwise it is dropped and the attacker keeps its attack.
// A trap that redirects (EFX-035) moves the attack to one of its owner's units first: the only
// valid slot at once, several through a public decision (redirectWindow, answerRedirect).
// A trap that cancels (EFX-034) ends the attack there instead (cancelAttack); its modifier and
// redirect are ignored. A trap that destroys the attacker (EFX-064) does so by effect after the
// cancel, if any; without a cancel the resume guard then drops the attack. After the cancel or
// destroy (EFX-070) the attacker may be locked (lockAttacker) and a token queued for the trap's
// owner (queueTrapToken); a summon then moves the attack onto a monster the owner Triệu hồi ĐB
// (startTrapSummon) before it resumes.
func (g *Game) answerTrap(id string) {
	pa := g.pendingAttack
	g.pendingAttack = nil
	g.decision = nil
	owner := other(pa.player)
	zs, ok := strings.CutPrefix(id, "trap:")
	if !ok {
		g.then(func(g *Game) { g.resumeAttack(pa) })
		return
	}
	z, _ := strconv.Atoi(zs)
	s := g.spells[owner][z]
	s.FaceDown = false
	c := s.Card
	g.emit(Event{Player: owner, Type: EvTrap, Card: &c, Zone: zs})
	// What the trap's link sets when it resolves; zero when it was negated.
	var res TrapResult
	var redirect []int
	var redirectTo *Unit
	g.then(func(g *Game) {
		// Order: the trap has left its zone; Thu hồi of the attacker, then the draw, then the
		// attack goes on only if the attacker is still there (the resume guard).
		if res.AttackerTo != "" && g.fields[pa.player][pa.ai] == pa.atk {
			g.recall(pa.player, pa.ai, res.AttackerTo)
		}
		// A trap draws at most 2, whatever the effects layer returned (as AttackerATK is clamped).
		for range min(res.Draw, 2) {
			if g.over || !g.draw(owner) {
				break
			}
		}
		if res.Cancel {
			g.cancelAttack(pa, res.AttackerStance)
			if res.DestroyAttacker {
				g.destroyAttacker(pa)
			}
			g.lockAttacker(pa, res.LockAttacker)
			g.queueTrapToken(owner, res)
			return
		}
		if res.DestroyAttacker {
			// Alone: the attacker is destroyed, and the resume guard drops the attack when it left.
			g.destroyAttacker(pa)
		}
		g.lockAttacker(pa, res.LockAttacker)
		// Queued now, it opens only once the attack's own steps (a summon's included) are done.
		g.queueTrapToken(owner, res)
		if res.Summon != "" {
			g.startTrapSummon(owner, pa, c, res.Summon)
			return
		}
		if len(redirect) > 1 {
			g.pendingAttack = pa
			g.openRedirect(owner, pa, c, redirect)
			return
		}
		if len(redirect) == 1 {
			retarget(pa, redirect[0], redirectTo)
		}
		g.resumeAttack(pa)
	})
	g.startChain(&link{kind: linkTrap, controller: owner, card: c, trigger: TriggerAttacked, slot: -1, zone: z,
		resolve: func(g *Game) {
			g.emit(Event{Player: owner, Type: EvEffect, Card: &c, Detail: TriggerAttacked})
			if te, ok := g.effects.(TrapEffects); ok {
				res = te.OnTrigger(effectAPI{g: g, hook: hookTrap, owner: owner, card: c, slot: -1, trigger: TriggerAttacked}, owner, c, pa.info)
				// A second guard behind the Lua side: a destroy with a modifier or a redirect is
				// invalid, and the whole result then counts as nothing (EFX-064).
				if res.DestroyAttacker && (res.AttackerATK != 0 || res.TargetDEF != 0 || len(res.Redirect) > 0) {
					res = TrapResult{}
				}
				// And a recall of the attacker is about an attack that no longer goes on: with a cancel, a
				// redirect, a modifier, a destroy or a ward the whole result counts as nothing (EFX-060).
				if res.AttackerTo != "" && (res.Cancel || len(res.Redirect) > 0 || res.AttackerATK != 0 || res.TargetDEF != 0 || res.DestroyAttacker || res.Ward != "") {
					res = TrapResult{}
				}
				// EFX-070: no unit is left to lock after a Thu hồi or a destroy; a summon moves an
				// attack that goes on, so it is invalid with what ends or moves it otherwise; a token
				// must be the token card the effects layer handed over.
				if res.LockAttacker && (res.AttackerTo != "" || res.DestroyAttacker) {
					res = TrapResult{}
				}
				if res.Summon != "" && (res.Cancel || len(res.Redirect) > 0 || res.AttackerTo != "" || res.DestroyAttacker || res.Ward != "") {
					res = TrapResult{}
				}
				if res.Token != "" && !validTrapToken(res) {
					res = TrapResult{}
				}
				if !res.Cancel {
					// A second guard behind the Lua side: below the floor clamps, above 0 counts as 0.
					pa.mod = min(max(res.AttackerATK, MinAttackMod), 0)
					redirect = g.redirectSlots(owner, pa, res.Redirect)
					// Ignored with a redirect (the Lua side rejects that combination); only a battle reads it, so a direct attack never does.
					if res.TargetDEF >= 1 && res.TargetDEF <= maxATKGain && len(res.Redirect) == 0 {
						pa.targetDEF = res.TargetDEF
					}
					if len(redirect) == 1 {
						redirectTo = g.fields[owner][redirect[0]]
					}
				}
				// Set now, before the attack goes on, so it covers this battle (EFX-055).
				g.setWard(owner, trapWard(res))
			}
			g.spendFiredTrap(owner, z, s)
		},
		onNegate: func(g *Game) { g.spendFiredTrap(owner, z, s) },
	})
}

// cancelAttack ends the paused attack without resolving it (EFX-034): the attacker, if it is still
// the unit in its slot and the game is not over, spends the attack as resolveAttack would, goes
// to stance when that is StanceDefense, and attack_cancel is emitted. Nothing of the attack runs:
// no attack event, Khi tấn công, battle, damage, Tiêu diệt, after_attack or Thu hồi. The forced
// stance change does not set StanceChanged; Attacked already blocks a change this turn.
func (g *Game) cancelAttack(pa *pendingAttack, stance Stance) {
	u := pa.atk
	if g.over || g.fields[pa.player][pa.ai] != u {
		return
	}
	spendAttack(u)
	c, slot := u.Card, pa.ai
	e := Event{Player: pa.player, Type: EvAttackCancel, Card: &c, Slot: &slot}
	if stance == StanceDefense {
		u.Stance = StanceDefense
		e.Detail = string(StanceDefense)
	}
	g.emit(e)
}

// destroyAttacker destroys the paused attack's attacker by effect (EFX-064), if it is still the
// same unit in its slot and the game is not over: Arcane Ward keeps it (ward event), Bất tử never
// saves it.
func (g *Game) destroyAttacker(pa *pendingAttack) {
	if g.over || g.fields[pa.player][pa.ai] != pa.atk {
		return
	}
	g.destroyByEffect(pa.player, pa.ai)
}

// lockAttacker locks the paused attack's attacker through the end of its owner's next turn
// (EFX-070) when lock is set, if it is still the same unit in its slot and the game is not over.
// The attack was declared in its owner's turn, so turn+2 is that owner's next turn.
func (g *Game) lockAttacker(pa *pendingAttack, lock bool) {
	if !lock || g.over || g.fields[pa.player][pa.ai] != pa.atk {
		return
	}
	g.lockUnit(pa.player, pa.ai, g.turn+2)
}

// validTrapToken reports whether a trap result's TokenCard is the token it names.
func validTrapToken(res TrapResult) bool {
	c := res.TokenCard
	n := utf8.RuneCountInString(c.Name)
	return c.ID == res.Token && len(c.ID) > len(tokenIDSuffix) && strings.HasSuffix(c.ID, tokenIDSuffix) &&
		n > 0 && n <= maxTokenName && c.ATK >= 0 && c.ATK <= 99 && c.DEF >= 0 && c.DEF <= 99
}

// queueTrapToken queues the placement of a trap result's token (EFX-070) for the trap's owner,
// like any placement: slot and stance steps, no skip, dropped when no slot is free as it opens.
func (g *Game) queueTrapToken(owner PlayerID, res TrapResult) {
	if res.Token == "" || g.over {
		return
	}
	c := res.TokenCard
	tok := Card{ID: c.ID, Name: c.Name, ATK: c.ATK, DEF: c.DEF, Printing: c.Printing, Token: true}
	g.offers = append(g.offers, offer{owner: owner, card: tok, place: &placement{owner: owner, card: tok, token: true, slot: -1}})
}

// trapSummonZones lists, hand first, the zones of owner's that hold a monster with id a trap may
// Triệu hồi ĐB (not a token, not one that cannot be special-summoned).
func (g *Game) trapSummonZones(owner PlayerID, id string) []Zone {
	if strings.HasSuffix(id, tokenIDSuffix) {
		return nil
	}
	var zones []Zone
	for _, z := range []Zone{ZoneHand, ZoneDeck} {
		if pile := (effectAPI{g: g, owner: owner}).pile(z); slices.ContainsFunc(*pile, func(c Card) bool { return trapSummonable(c, id) && !g.fieldHoldsOnePer(owner, c) }) {
			zones = append(zones, z)
		}
	}
	return zones
}

func trapSummonable(c Card, id string) bool {
	return c.ID == id && !c.Token && c.IsMonster() && !c.NoSpecialSummon && c.SummonByTag == ""
}

// startTrapSummon runs a trap's summon (EFX-070) while the attack stays paused: with no copy left
// or no free slot the attack resumes as if the trap had no summon. Otherwise the owner first picks
// the source in a private step (summonSourceWindow) listing only the zones that hold a copy; it
// opens even with one, so its opening tells the attacker nothing about hand or deck. Then the
// placement steps open, and once the unit lands the attack moves onto it and resumes.
func (g *Game) startTrapSummon(owner PlayerID, pa *pendingAttack, trap Card, id string) {
	zones := g.trapSummonZones(owner, id)
	if g.over || len(zones) == 0 || len(g.freeSlots(owner)) == 0 {
		g.resumeAttack(pa)
		return
	}
	pa.summonID = id
	g.pendingAttack = pa
	opts := make([]ChoiceOption, 0, len(zones))
	for _, z := range zones {
		if z == ZoneHand {
			opts = append(opts, ChoiceOption{ID: string(ZoneHand), Label: "Từ tay", LabelEN: "From hand"})
		} else {
			opts = append(opts, ChoiceOption{ID: string(ZoneDeck), Label: "Từ deck", LabelEN: "From deck"})
		}
	}
	g.decision = &Decision{Decider: owner, Card: trap, Trigger: TriggerAttacked, Options: opts, Private: true, Window: summonSourceWindow}
	g.emit(Event{Player: owner, Type: EvDecision, Card: &trap, Detail: "open", Trigger: TriggerAttacked})
}

// answerSummonSource takes the picked source and goes on with the placement steps.
func (g *Game) answerSummonSource(id string) {
	pa := g.pendingAttack
	g.pendingAttack = nil
	g.decision = nil
	zone := ZoneDeck
	if id == string(ZoneHand) {
		zone = ZoneHand
	}
	g.then(func(g *Game) { g.placeTrapSummon(other(pa.player), pa, zone, pa.summonID) })
}

// placeTrapSummon starts the placement of the first summonable copy of id in zone; the card
// stays there until it lands. Nothing to place resumes the attack unchanged.
func (g *Game) placeTrapSummon(owner PlayerID, pa *pendingAttack, zone Zone, id string) {
	pile := (effectAPI{g: g, owner: owner}).pile(zone)
	i := slices.IndexFunc(*pile, func(c Card) bool { return trapSummonable(c, id) && !g.fieldHoldsOnePer(owner, c) })
	if i < 0 {
		g.resumeAttack(pa)
		return
	}
	pa.summon = &placement{owner: owner, card: (*pile)[i], zone: zone, slot: -1}
	g.stepTrapSummon(pa)
}

// stepTrapSummon opens the next placement step of the trap's summon (slot when several are free,
// then stance; public, no skip), or lands it and moves the attack onto the new unit at once,
// before anything queued: the attack resumes right after the unit lands.
func (g *Game) stepTrapSummon(pa *pendingAttack) {
	pl := pa.summon
	if pl.slot < 0 {
		free := g.freeSlots(pl.owner)
		switch len(free) {
		case 0:
			pa.summon = nil
			g.resumeAttack(pa)
			return
		case 1:
			pl.slot = free[0]
		default:
			g.pendingAttack = pa
			g.openPlaceDecision(pl, placeSlotOptions(free))
			return
		}
	}
	if pl.stance == "" {
		g.pendingAttack = pa
		g.openPlaceDecision(pl, placeStanceOptions())
		return
	}
	pa.summon = nil
	if s := pl.slot; !g.over && s < len(g.fields[pl.owner]) && g.fields[pl.owner][s] == nil {
		g.landPlacement(pl)
		if u := g.fields[pl.owner][s]; u != nil {
			// The trap's DEF bonus was for the original target; the new unit fights unchanged.
			retarget(pa, s, u)
			pa.targetDEF = 0
		}
	}
	g.resumeAttack(pa)
}

// answerTrapPlace records the summon's picked slot or stance and goes on with its next step.
func (g *Game) answerTrapPlace(id string) {
	pa := g.pendingAttack
	g.pendingAttack = nil
	g.decision, g.decisionPlace = nil, nil
	pickPlace(pa.summon, id)
	g.then(func(g *Game) { g.stepTrapSummon(pa) })
}

// redirectSlots keeps, in ascending order and once each, the slots of owner's field that hold a
// unit and are not the attack's original target (a redirect to the same monster is no redirect).
func (g *Game) redirectSlots(owner PlayerID, pa *pendingAttack, slots []int) []int {
	var out []int
	for _, s := range slots {
		if s < 0 || s >= len(g.fields[owner]) || g.fields[owner][s] == nil || (!pa.direct && s == pa.ti) || slices.Contains(out, s) {
			continue
		}
		out = append(out, s)
	}
	slices.Sort(out)
	return out
}

// openRedirect keeps the attack paused on a public decision for the trap's owner: one option per
// slot ("slot:<n>", "<name> (ô n+1)"), no skip, since the trap has fired.
func (g *Game) openRedirect(owner PlayerID, pa *pendingAttack, trap Card, slots []int) {
	pa.candidates = map[int]*Unit{}
	opts := make([]ChoiceOption, 0, len(slots))
	for _, s := range slots {
		u := g.fields[owner][s]
		pa.candidates[s] = u
		opts = append(opts, ChoiceOption{ID: fmt.Sprintf("slot:%d", s), Label: fmt.Sprintf("%s (ô %d)", u.Card.Name, s+1), LabelEN: fmt.Sprintf("%s (slot %d)", u.Card.Name, s+1), Card: u.Card.ID})
	}
	g.decision = &Decision{Decider: owner, Card: trap, Trigger: TriggerAttacked, Options: opts, Window: redirectWindow}
	g.emit(Event{Player: owner, Type: EvDecision, Card: &trap, Detail: "open", Trigger: TriggerAttacked})
}

// answerRedirect moves the paused attack to the picked unit, if it is still the unit offered,
// then resumes it like any trap answer.
func (g *Game) answerRedirect(id string) {
	pa := g.pendingAttack
	g.pendingAttack = nil
	g.decision = nil
	owner := other(pa.player)
	if s, err := strconv.Atoi(strings.TrimPrefix(id, "slot:")); err == nil {
		if u := pa.candidates[s]; u != nil && g.fields[owner][s] == u {
			retarget(pa, s, u)
		}
	}
	g.then(func(g *Game) { g.resumeAttack(pa) })
}

// retarget makes the paused attack hit the defender's unit u in slot s instead.
func retarget(pa *pendingAttack, s int, u *Unit) {
	pa.direct, pa.ti, pa.def = false, s, u
}

// resumeAttack resolves the paused attack with the trap's modifier if the units it names are
// still in their slots and the game is not over; otherwise it is dropped and the attacker keeps
// its attack. The answers schedule it as a step, so it runs with the rest of the action.
func (g *Game) resumeAttack(pa *pendingAttack) {
	opp := other(pa.player)
	if g.over || g.fields[pa.player][pa.ai] != pa.atk || (!pa.direct && g.fields[opp][pa.ti] != pa.def) {
		return
	}
	if g.openDeflect(pa) {
		return
	}
	g.resolveAttack(pa.player, pa.ai, pa.ti, pa.direct, pa.mod, pa.targetDEF)
}
