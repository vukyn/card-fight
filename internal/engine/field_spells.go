package engine

import (
	"fmt"
	"strconv"
)

// ZoneEnv is the Event.Zone of the environment zone.
const ZoneEnv = "env"

// leaveField is the only code that empties a monster slot. It takes p's unit in slot off the
// field, calls announce (the caller emits the unit's own leave event there), and only then
// detaches the unit's equips, cause before effect: all of them are detached at once, then each
// goes to its owner's graveyard with a destroy event, in attachedEquips order (p's own zones
// ascending, then the opponent's equips on it, EFX-068). onEquip, when not nil, runs for each such
// equip just before it leaves, with the equip's owner (destroy passes it to fire Khi quái được gắn
// bị phá, EFX-048: it raises the trigger, which resolves at the next checkpoint). It returns the
// unit that left.
func (g *Game) leaveField(p PlayerID, slot int, announce func(), onEquip func(owner PlayerID, z int, equip Card)) *Unit {
	u := g.fields[p][slot]
	refs := g.attachedEquips(p, slot)
	g.fields[p][slot] = nil
	announce()
	// Every equip is detached before the first hook runs (EFX-053): a hook that places a unit into
	// the emptied slot must not see that unit wear a later equip still waiting to leave.
	for _, r := range refs {
		r.slot.EquipTo, r.slot.EquipOpp = -1, false
	}
	for _, r := range refs {
		if g.spells[r.owner][r.zone] != r.slot {
			continue
		}
		if onEquip != nil {
			onEquip(r.owner, r.zone, r.slot.Card)
		}
		g.destroySpellZone(r.owner, r.zone)
	}
	g.raiseLeave(p, u) // Rời sân (RUL-021): every path out of the field comes through here
	return u
}

// fireEquipDestroyed raises an equip's Khi quái được gắn bị phá effect (EFX-048) when it lists
// the trigger, its script is loaded and the game is not over. When it resolves (game not over) it
// emits an effect event with its zone, then runs EquipEffects.OnEquipDestroyed with a Bị phá API
// and no source unit. The equip has already left its zone by then (OC5).
func (g *Game) fireEquipDestroyed(owner PlayerID, z int, equip Card) {
	ee, ok := g.effects.(EquipEffects)
	if !ok || g.over || !equip.HasTrigger(TriggerEquipDestroyed) || !g.effects.Handles(equip.ID) {
		return
	}
	c := equip
	g.raise(&link{kind: linkTrigger, controller: owner, card: c, trigger: TriggerEquipDestroyed, slot: -1, zone: z, resolve: func(g *Game) {
		if g.over {
			return
		}
		g.emit(Event{Player: owner, Type: EvEffect, Card: &c, Zone: strconv.Itoa(z), Detail: TriggerEquipDestroyed})
		ee.OnEquipDestroyed(effectAPI{g: g, hook: hookDestroyed, owner: owner, card: c, slot: -1, trigger: TriggerEquipDestroyed}, owner, c)
	}})
}

// fireEquipAttached raises an equip's Khi gắn effect (EFX-061) once its cast resolved onto the unit
// tu in slot target. Like fireEquipDestroyed: an effect event with the equip's zone, then the hook
// with a Bị phá API, no source unit and the equipped unit named by Equipped. A negated cast never
// reaches it; nothing runs after game over.
func (g *Game) fireEquipAttached(owner PlayerID, z int, equip Card, target int, tu *Unit) {
	ee, ok := g.effects.(EquipAttachEffects)
	if !ok || g.over || !equip.HasTrigger(TriggerEquipAttached) || !g.effects.Handles(equip.ID) {
		return
	}
	c := equip
	g.raise(&link{kind: linkTrigger, controller: owner, card: c, trigger: TriggerEquipAttached, slot: -1, zone: z, resolve: func(g *Game) {
		if g.over {
			return
		}
		g.emit(Event{Player: owner, Type: EvEffect, Card: &c, Zone: strconv.Itoa(z), Detail: TriggerEquipAttached})
		ee.OnEquipAttached(effectAPI{g: g, hook: hookDestroyed, owner: owner, card: c, slot: -1, trigger: TriggerEquipAttached, equip: &equipSource{owner: owner, slot: target, unit: tu}}, owner, c)
	}})
}

// destroySpellZone is the one path that removes a spell card from p's Phép/Bẫy slot z (a zone
// index) or from p's environment zone (z = -1): it empties the zone, emits a destroy event
// carrying the zone, then sends the card to its owner's graveyard. Its ATK bonus goes with it,
// since bonuses are read from the zones. An empty zone is a no-op.
func (g *Game) destroySpellZone(p PlayerID, z int) { g.destroySpellZoneDetail(p, z, "") }

// destroySpellZoneDetail is destroySpellZone with a detail on the destroy event: "upkeep" or
// "expired" for a continuous spell leaving at its owner's End phase (RUL-015), "negated" or
// "no_target" for a field spell whose cast link was negated or whose equip target left (RUL-018),
// or "even" for a larger_side lock environment whose sides hold equal monster counts (EFX-083).
func (g *Game) destroySpellZoneDetail(p PlayerID, z int, detail string) {
	var c Card
	zone := ZoneEnv
	if z < 0 {
		if g.envs[p] == nil {
			return
		}
		c, g.envs[p] = *g.envs[p], nil
		g.envUsed[p] = false
	} else {
		if g.spells[p][z] == nil {
			return
		}
		c, g.spells[p][z] = g.spells[p][z].Card, nil
		zone = strconv.Itoa(z)
	}
	g.emit(Event{Player: p, Type: EvDestroy, Card: &c, Zone: zone, Detail: detail})
	g.toGraveyard(p, c)
}

// attacksLocked reports whether p's units cannot attack: the other side has a continuous spell
// with the side attack lock in a Phép/Bẫy zone (RUL-015, EFX-046), its cast resolved (a Pending
// one grants nothing yet, RUL-018), or an environment in either zone has the larger_side lock and p
// holds strictly more units than the opponent (EFX-083; it binds the environment's owner too).
// Read live, never stored.
func (g *Game) attacksLocked(p PlayerID) bool {
	for _, s := range g.spells[other(p)] {
		if s != nil && !s.Pending && s.Card.Spell == SpellContinuous && s.Card.Continuous.LockOpponentAttacks {
			return true
		}
	}
	return g.hasLockEnv() && g.unitCount(p) > g.unitCount(other(p))
}

// hasLockEnv reports whether either environment zone holds a larger_side lock.
func (g *Game) hasLockEnv() bool {
	for _, e := range g.envs {
		if e != nil && e.Environment.Lock == EnvLockLargerSide {
			return true
		}
	}
	return false
}

// envLockCheck is the End-phase rule check of the larger_side lock (EFX-083): when both sides hold
// the same number of units (0-0 included), every lock environment is destroyed, the current
// player's first. Not a link: no chain window, no effect event. Game over stops it.
func (g *Game) envLockCheck() {
	if g.over || g.unitCount(0) != g.unitCount(1) {
		return
	}
	for _, p := range []PlayerID{g.current, other(g.current)} {
		if e := g.envs[p]; e != nil && e.Environment.Lock == EnvLockLargerSide {
			g.destroySpellZoneDetail(p, -1, "even")
		}
	}
}

// healCurse returns the continuous spell of p's opponent that turns p's heals into damage
// (EFX-090), the lowest zone first, or nil. Read live from the zones, like attacksLocked:
// a Pending or face-down card grants nothing, and several copies still convert a heal once.
func (g *Game) healCurse(p PlayerID) *Card {
	for _, s := range g.spells[other(p)] {
		if s != nil && !s.Pending && !s.FaceDown && s.Card.Spell == SpellContinuous && s.Card.Continuous.OppHealToDamage {
			c := s.Card
			return &c
		}
	}
	return nil
}

// effectDamageBonus follows effect damage p took with the extra of every continuous spell of p's
// opponent that carries opp_effect_damage_bonus (EFX-089), in zone order, each its own damage event
// with the spell as source. Read live from the zones, like healCurse: a Pending or face-down card adds
// nothing. The extra goes through takeDamage, so a damage ward still stops it and it never raises
// another extra; game over stops the rest.
func (g *Game) effectDamageBonus(p PlayerID) {
	for _, s := range g.spells[other(p)] {
		if g.over {
			return
		}
		if s == nil || s.Pending || s.FaceDown || s.Card.Spell != SpellContinuous || s.Card.Continuous.OppEffectDamageBonus <= 0 {
			continue
		}
		c := s.Card
		g.takeDamage(p, c.Continuous.OppEffectDamageBonus, &c)
	}
}

// continuousUpkeep runs p's continuous spells at p's End phase, in ascending zone order: each
// pays its HP upkeep (cost event) when p's HP is above it, else it is destroyed ("upkeep") with no
// HP lost and no tick; a paid one ticks down and goes to the graveyard at 0 ("expired"), unless its
// card has no turns (EFX-062: it never expires). Game over stops it.
func (g *Game) continuousUpkeep(p PlayerID) {
	for z, s := range g.spells[p] {
		if g.over {
			return
		}
		if s == nil || s.Pending || s.Card.Spell != SpellContinuous {
			continue
		}
		if cost := s.Card.Continuous.UpkeepHP; cost > 0 {
			if g.hp[p] <= cost {
				g.destroySpellZoneDetail(p, z, "upkeep")
				continue
			}
			g.hp[p] -= cost
			c := s.Card
			g.emit(Event{Player: p, Type: EvCost, Card: &c, Amount: cost, Detail: "upkeep", Zone: strconv.Itoa(z)})
		}
		if s.Card.Continuous.Turns == 0 {
			continue // no turns: it never expires (EFX-062)
		}
		s.TurnsLeft--
		if s.TurnsLeft <= 0 {
			g.destroySpellZoneDetail(p, z, "expired")
		}
	}
}

// freeSpellSlot is p's lowest empty Phép/Bẫy slot, or -1 when the row is full.
func (g *Game) freeSpellSlot(p PlayerID) int {
	for z, s := range g.spells[p] {
		if s == nil {
			return z
		}
	}
	return -1
}

// equipRef is one equip attached to a unit: the zone that holds it and that zone's owner.
type equipRef struct {
	owner PlayerID
	zone  int
	slot  *SpellSlot
}

// attachedEquips lists the equips attached to p's unit in slot: p's own equips (EquipOpp unset),
// then the opponent's equips cast on it (EquipOpp, EFX-068), each in ascending zone order. A
// Pending cast attaches to nothing yet. Every equip reader goes through it.
func (g *Game) attachedEquips(p PlayerID, slot int) []equipRef {
	var out []equipRef
	for _, owner := range []PlayerID{p, other(p)} {
		for z, s := range g.spells[owner] {
			if s != nil && !s.Pending && s.Card.Spell == SpellEquip && s.EquipTo == slot && s.EquipOpp == (owner != p) {
				out = append(out, equipRef{owner: owner, zone: z, slot: s})
			}
		}
	}
	return out
}

// equipLock is the condition of the first equip lock (EFX-068) that holds on p's unit in slot: an
// attached equip with LockAttackWhile whose owner has a matching monster on their own field. nil
// when none holds. Read live, so it lifts the moment the named monster or the equip leaves.
func (g *Game) equipLock(p PlayerID, slot int) *Presence {
	if g.fields[p][slot] == nil {
		return nil
	}
	for _, r := range g.attachedEquips(p, slot) {
		w := r.slot.Card.Equip.LockAttackWhile
		if w == nil {
			continue
		}
		for _, u := range g.fields[r.owner] {
			if u != nil && w.Matches(u.Card) {
				return w
			}
		}
	}
	return nil
}

// spellBonus is the ATK field spells give p's unit in slot: the sum of its equips plus every
// environment, on both sides, whose faction the unit matches (every unit, tokens included,
// when the environment has no faction; a token never matches a faction). 0 for an empty slot.
func (g *Game) spellBonus(p PlayerID, slot int) int {
	u := g.fields[p][slot]
	if u == nil {
		return 0
	}
	total := 0
	for _, r := range g.attachedEquips(p, slot) {
		total += r.slot.Card.Equip.ATK // negative on an opponent equip (EFX-068)
		if b := r.slot.Card.Equip.Bonus; b != nil && b.Name == u.Card.Name {
			total += b.ATK
		}
		if pa := r.slot.Card.Equip.PerAlly; pa != nil {
			total += perAllyBonus(g.fields[p], slot, pa)
		}
	}
	for owner, env := range g.envs {
		if envReaches(env, PlayerID(owner), p, u) {
			total += env.Environment.ATK
		}
	}
	return total
}

// perAllyBonus is pa's ATK for the unit in slot: pa.ATK for each other unit on field whose card is of
// pa.Faction (a token has no faction), at most pa.Max (CRD-031).
func perAllyBonus(field []*Unit, slot int, pa *EquipPerAlly) int {
	n := 0
	for i, other := range field {
		if i != slot && other != nil && pa.Faction != "" && other.Card.Faction == pa.Faction {
			n++
		}
	}
	return min(n*pa.ATK, pa.Max)
}

// envReaches reports whether the environment env, on owner's side, gives its bonus to u on p's
// field: every unit, tokens included, when it has no faction; otherwise a non-token monster of that
// faction. A stance filter keeps only units in that stance, own_only only owner's field (CRD-011).
func envReaches(env *Card, owner, p PlayerID, u *Unit) bool {
	if env == nil {
		return false
	}
	if env.Environment.OwnOnly && owner != p {
		return false
	}
	if env.Environment.Stance != "" && u.Stance != env.Environment.Stance {
		return false
	}
	return env.Environment.Faction == "" || (Presence{Faction: env.Environment.Faction}).Matches(u.Card)
}

// envDEF is the DEF every environment, on both sides, gives p's unit in slot (EFX-066), matched
// as spellBonus matches the ATK. 0 for an empty slot.
func (g *Game) envDEF(p PlayerID, slot int) int {
	u := g.fields[p][slot]
	if u == nil {
		return 0
	}
	total := 0
	for owner, env := range g.envs {
		if envReaches(env, PlayerID(owner), p, u) {
			total += env.Environment.DEF
		}
	}
	return total
}

// effectiveUndying is the Bất tử saves p's unit in slot has per turn: its card's (none while it is
// negated, EFX-080) plus every equip's, capped at MaxUndying. 0 for an empty slot. Read from the
// zones, never stored.
func (g *Game) effectiveUndying(p PlayerID, slot int) int {
	u := g.fields[p][slot]
	if u == nil {
		return 0
	}
	total := u.Card.Undying
	if g.negated(p, slot) {
		total = 0 // a negated unit keeps only what its equips grant (EFX-080)
	}
	for _, r := range g.attachedEquips(p, slot) {
		total += r.slot.Card.Equip.Undying
	}
	_, granted := g.grantsFor(p, slot)
	return min(total+granted, MaxUndying)
}

// effectiveTaunt reports whether p's unit in slot has Khiêu khích: printed on its card (unless it
// is negated, EFX-080) or granted by an attached equip. False for an empty slot. Read from the
// zones, never stored.
func (g *Game) effectiveTaunt(p PlayerID, slot int) bool {
	u := g.fields[p][slot]
	if u == nil {
		return false
	}
	if u.Card.Taunt && !g.negated(p, slot) {
		return true
	}
	for _, r := range g.attachedEquips(p, slot) {
		if r.slot.Card.Equip.Taunt {
			return true
		}
	}
	return false
}

// equipDEF is the DEF p's unit in slot gets from its attached equips (EFX-061). 0 for an empty slot.
func (g *Game) equipDEF(p PlayerID, slot int) int {
	if g.fields[p][slot] == nil {
		return 0
	}
	total := 0
	for _, r := range g.attachedEquips(p, slot) {
		total += r.slot.Card.Equip.DEF
	}
	return total
}

// effectiveFlying reports whether p's unit in slot has Bay: printed on its card (unless it is
// negated, EFX-080) or granted by an attached equip (EFX-061). False for an empty slot. Read from
// the zones, never stored.
func (g *Game) effectiveFlying(p PlayerID, slot int) bool {
	u := g.fields[p][slot]
	if u == nil {
		return false
	}
	if u.Card.Flying && !g.negated(p, slot) {
		return true
	}
	for _, r := range g.attachedEquips(p, slot) {
		if r.slot.Card.Equip.Flying {
			return true
		}
	}
	return false
}

// effectiveWaterImmune reports whether a rising Mực nước leaves p's unit in slot alone: its card
// has WaterImmune (RUL-020; not while it is negated, EFX-080) or an attached equip grants it
// (CRD-022). False for an empty slot.
func (g *Game) effectiveWaterImmune(p PlayerID, slot int) bool {
	u := g.fields[p][slot]
	if u == nil {
		return false
	}
	if u.Card.WaterImmune && !g.negated(p, slot) {
		return true
	}
	for _, r := range g.attachedEquips(p, slot) {
		if r.slot.Card.Equip.WaterImmune {
			return true
		}
	}
	return false
}

// effectImmune reports whether p's unit in slot wears an equip that keeps it from being destroyed
// by effects (EFX-055, Arcane Ward). False for an empty slot. Read from the zones, never stored.
func (g *Game) effectImmune(p PlayerID, slot int) bool {
	if g.fields[p][slot] == nil {
		return false
	}
	for _, r := range g.attachedEquips(p, slot) {
		if r.slot.Card.Equip.ImmuneEffectDestroy {
			return true
		}
	}
	return false
}

// destroyByEffect is the one path for an effect destroying a monster (EFX-055): Cataclysm and
// Goblin Trap's destroy result. A unit an equip makes immune stays, with a ward event (no
// detail); so does a unit whose side has a turn-wide destroy ward (detail "turn"); one event
// either way. Any other goes through destroy. It reports whether the unit was destroyed. Battle,
// Tự huỷ and sacrifice never come here.
func (g *Game) destroyByEffect(p PlayerID, slot int) bool {
	if g.effectImmune(p, slot) {
		c := g.fields[p][slot].Card
		s := slot
		g.emit(Event{Player: p, Type: EvWard, Card: &c, Slot: &s})
		return false
	}
	if g.destroyWarded(p) {
		g.keepWarded(p, slot)
		return false
	}
	g.destroy(p, slot)
	return true
}

// fieldCastActions lists the casts of hand card h, an equip or environment spell: an
// environment is always "cast:<h>"; an equip is "cast:<h>:<slot>" for each of p's monsters
// (each of the opponent's for an Opponent equip, EFX-068) while a Phép/Bẫy slot is free. A one-per-field card (EFX-062) lists nothing while p's own zones
// hold its id; a continuous spell with a cast HP cost (EFX-080) nothing while p's HP is not above it.
func (g *Game) fieldCastActions(p PlayerID, h int, c Card) []Action {
	if g.onePerFieldBlocked(p, c) {
		return nil
	}
	switch c.Spell {
	case SpellEnvironment:
		a := newAction(fmt.Sprintf("cast:%d", h), ActCast)
		a.HandIdx = h
		return []Action{a}
	case SpellContinuous:
		// A cast HP cost (EFX-080) needs more HP than it costs, like a summon's.
		if g.freeSpellSlot(p) < 0 || (c.Continuous.CastHP > 0 && g.hp[p] <= c.Continuous.CastHP) {
			return nil
		}
		a := newAction(fmt.Sprintf("cast:%d", h), ActCast)
		a.HandIdx = h
		return []Action{a}
	case SpellEquip:
		if g.freeSpellSlot(p) < 0 {
			return nil
		}
		var acts []Action
		side := p
		if c.Equip.Opponent {
			side = other(p)
		}
		for s, u := range g.fields[side] {
			if u == nil || (c.Equip.Faction != "" && !(Presence{Faction: c.Equip.Faction}).Matches(u.Card)) {
				continue
			}
			a := newAction(fmt.Sprintf("cast:%d:%d", h, s), ActCast)
			a.HandIdx, a.FieldIdx = h, s
			acts = append(acts, a)
		}
		return acts
	}
	return nil
}

// castField casts an equip, continuous or environment spell that has left p's hand. The cast
// event goes out at once and the cast enters a chain as link 1 (RUL-018); the spell takes effect
// when the link resolves. An equip or continuous spell reserves p's lowest free Phép/Bẫy slot at
// once (Pending: it grants nothing yet); on resolution the equip attaches to the monster in
// act.FieldIdx if that same unit is still there (else it is destroyed, "no_target") and the
// continuous spell starts its turns and gets its starting zone counters (EFX-062); its cast HP cost
// (EFX-080) is paid right after the cast event, before the link. An environment reserves nothing: on resolution it takes p's
// zone and the environment already there goes to the graveyard (destroy event). A negated field
// spell leaves for the graveyard with a destroy event "negated". No script runs.
func (g *Game) castField(p PlayerID, act *Action, c Card) {
	if c.Spell == SpellEquip || c.Spell == SpellContinuous {
		z := g.freeSpellSlot(p)
		slot := &SpellSlot{Card: c, EquipTo: -1, Pending: true}
		g.spells[p][z] = slot
		l := &link{kind: linkCast, controller: p, card: c, trigger: TriggerCast, slot: -1, zone: z,
			onNegate: func(g *Game) {
				if g.spells[p][z] == slot {
					g.destroySpellZoneDetail(p, z, "negated")
				}
			},
		}
		if c.Spell == SpellEquip {
			target := act.FieldIdx
			// An Opponent equip (EFX-068) goes on the opponent's monster; its zone stays p's.
			side, opp := p, c.Equip.Opponent
			if opp {
				side = other(p)
			}
			tu := g.fields[side][target]
			// Target names the equipped monster (public: it is on the field), for the log line;
			// Foreign marks it as the opponent's.
			monster := tu.Card
			g.emit(Event{Player: p, Type: EvCast, Card: &c, Target: &monster, Detail: c.Spell, Slot: &target, Zone: strconv.Itoa(z), Foreign: opp})
			if !opp {
				l.slot, l.unit = target, tu
			}
			l.resolve = func(g *Game) {
				if g.spells[p][z] != slot {
					return
				}
				if g.fields[side][target] != tu {
					g.destroySpellZoneDetail(p, z, "no_target")
					return
				}
				slot.Pending, slot.EquipTo, slot.EquipOpp = false, target, opp
				if !opp {
					g.fireEquipAttached(p, z, c, target, tu)
				}
			}
		} else {
			// The lowest free zone, attached to no unit; its lifetime starts on resolution (RUL-015).
			g.emit(Event{Player: p, Type: EvCast, Card: &c, Detail: c.Spell, Zone: strconv.Itoa(z)})
			// Its cast HP cost (EFX-080) is paid before the link, so a negated cast has still paid.
			if cost := c.Continuous.CastHP; cost > 0 {
				g.hp[p] -= cost
				g.emit(Event{Player: p, Type: EvCost, Card: &c, Amount: cost, Detail: "hp", Zone: strconv.Itoa(z)})
			}
			l.resolve = func(g *Game) {
				if g.spells[p][z] == slot {
					slot.Pending, slot.TurnsLeft = false, c.Continuous.Turns
					g.startZoneCounters(p, z, slot)
					g.queuePurge(p, c)
				}
			}
		}
		g.startChain(l)
		return
	}
	g.emit(Event{Player: p, Type: EvCast, Card: &c, Detail: c.Spell, Zone: ZoneEnv})
	g.startChain(&link{kind: linkCast, controller: p, card: c, trigger: TriggerCast, slot: -1, zone: -1,
		resolve: func(g *Game) {
			g.destroySpellZone(p, -1)
			g.envs[p] = &c
			g.envUsed[p] = false
		},
		onNegate: func(g *Game) {
			g.emit(Event{Player: p, Type: EvDestroy, Card: &c, Zone: ZoneEnv, Detail: "negated"})
			g.toGraveyard(p, c)
		},
	})
}
