package engine

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Continuous spells with effects (EFX-062): zone counters, the turn_start / turn_end zone hooks and
// the activate:zone:<n> activation. The zone hooks run through ZoneEffects with no source unit; the
// zone's state (counters, the once-per-turn mark) lives on its *SpellSlot, so it goes when the spell
// leaves through destroySpellZone.

// ErrBadZoneCounter is returned when an effect may not change a zone's counters.
var ErrBadZoneCounter = errors.New("bad zone counter")

// maxZoneDamage caps Damage from a zone hook (EFX-062: Divine Crossbow's count plus its bonus).
const maxZoneDamage = 99

// zoneActivatePrefix starts the id of a zone activation: "activate:zone:<n>".
const zoneActivatePrefix = "activate:zone:"

// zoneSource is the continuous spell whose zone hook runs a call or offered a decision: its owner,
// zone and slot. It is shared by pointer with the offers it makes, like graveSource.
type zoneSource struct {
	owner PlayerID
	zone  int
	slot  *SpellSlot
}

// live reports whether the same spell is still in its zone.
func (z *zoneSource) live(g *Game) bool {
	return z != nil && validPlayer(z.owner) && z.zone >= 0 && z.zone < len(g.spells[z.owner]) && g.spells[z.owner][z.zone] == z.slot
}

// zoneSpellFires reports whether s is a resolved, face-up continuous spell with a loaded effect on
// trigger.
func (g *Game) zoneSpellFires(s *SpellSlot, trigger string) bool {
	return s != nil && !s.Pending && !s.FaceDown && s.Card.Spell == SpellContinuous && g.activatable(s.Card, trigger)
}

// raiseZoneHooks raises the trigger (turn_start or turn_end) of each of p's continuous spells that
// lists it, in zone order; each resolves only while the same spell is in its zone and the game goes
// on. Nothing is raised unless Effects implements ZoneEffects.
func (g *Game) raiseZoneHooks(p PlayerID, trigger string) {
	ze, ok := g.effects.(ZoneEffects)
	if !ok || g.over {
		return
	}
	hook := hookTurnStart
	run := ze.OnZoneTurnStart
	switch trigger {
	case TriggerTurnEnd:
		hook, run = hookTurnEnd, ze.OnZoneTurnEnd
	case TriggerOppTurnStart:
		// EFX-084: a continuous spell's Đầu lượt của đối thủ runs its on_opp_turn_start.
		ots, ok := g.effects.(OppTurnStartEffects)
		if !ok {
			return
		}
		run = func(api EffectAPI, owner PlayerID, card Card, _ int) { ots.OnOppTurnStart(api, owner, card) }
	}
	for z, s := range g.spells[p] {
		if !g.zoneSpellFires(s, trigger) {
			continue
		}
		c, src := s.Card, &zoneSource{owner: p, zone: z, slot: s}
		g.raise(&link{kind: linkTrigger, controller: p, card: c, trigger: trigger, slot: -1, zone: z, resolve: func(g *Game) {
			if g.over || !src.live(g) {
				return
			}
			g.emit(Event{Player: p, Type: EvEffect, Card: &c, Detail: trigger, Zone: strconv.Itoa(src.zone)})
			run(effectAPI{g: g, hook: hook, owner: p, card: c, slot: -1, trigger: trigger, zone: src}, p, c, src.zone)
		}})
	}
}

// zoneActivatable reports whether p may activate the per_turn effect of the continuous spell in
// zone z now: ZoneEffects is there, the spell fires on per_turn, it was not activated this turn and
// its gate is open.
func (g *Game) zoneActivatable(p PlayerID, z int) bool {
	ze, ok := g.effects.(ZoneEffects)
	s := g.spells[p][z]
	if !ok || !g.zoneSpellFires(s, TriggerPerTurn) || s.Activated {
		return false
	}
	src := &zoneSource{owner: p, zone: z, slot: s}
	return ze.CanActivateZone(effectAPI{g: g, hook: hookGate, owner: p, card: s.Card, slot: -1, trigger: TriggerPerTurn, zone: src}, p, s.Card, z)
}

// zoneActions lists p's zone activations, in zone order.
func (g *Game) zoneActions(p PlayerID) []Action {
	var acts []Action
	for z := range g.spells[p] {
		if g.zoneActivatable(p, z) {
			acts = append(acts, newAction(zoneActivatePrefix+strconv.Itoa(z), ActActivate))
		}
	}
	return acts
}

// activateZone starts a zone activation: it marks the zone used and emits activate with the zone;
// the activation then enters a chain as link 1 (RUL-018). On resolution, while the same spell is
// still there, it emits effect and calls OnZoneActivate; a negated one runs nothing and keeps the
// mark.
func (g *Game) activateZone(p PlayerID, z int) {
	ze := g.effects.(ZoneEffects)
	s := g.spells[p][z]
	s.Activated = true
	c, src := s.Card, &zoneSource{owner: p, zone: z, slot: s}
	zone := strconv.Itoa(z)
	g.emit(Event{Player: p, Type: EvActivate, Card: &c, Zone: zone})
	if !g.payCost(p, c, -1, nil, TriggerPerTurn, nil, src) {
		return
	}
	g.startChain(&link{kind: linkActivate, controller: p, card: c, trigger: TriggerPerTurn, slot: -1, zone: z, resolve: func(g *Game) {
		if g.over || !src.live(g) {
			return
		}
		g.emit(Event{Player: p, Type: EvEffect, Card: &c, Detail: TriggerPerTurn, Zone: zone})
		ze.OnZoneActivate(effectAPI{g: g, hook: hookActivate, owner: p, card: c, slot: -1, trigger: TriggerPerTurn, zone: src}, p, c, z)
	}})
}

// zoneOfAction is the zone an activate:zone:<n> action names, ok false for any other id.
func zoneOfAction(id string) (int, bool) {
	rest, ok := strings.CutPrefix(id, zoneActivatePrefix)
	if !ok {
		return 0, false
	}
	z, err := strconv.Atoi(rest)
	return z, err == nil
}

// startZoneCounters gives a continuous spell that just landed in p's zone z the counters its card
// starts with (CountersStart), each capped at its kind's max, in CounterKinds order, one counter
// event per kind.
func (g *Game) startZoneCounters(p PlayerID, z int, s *SpellSlot) {
	for _, k := range CounterKinds {
		n := min(s.Card.CountersStart[k.ID], k.Max)
		if n > 0 {
			g.setZoneCount(p, z, s, k.ID, n)
		}
	}
}

// setZoneCount sets the count of kind on the zone's slot to n and emits a counter event carrying
// the zone; no change, no event.
func (g *Game) setZoneCount(p PlayerID, z int, s *SpellSlot, kind string, n int) {
	if s.Counters[kind] == n {
		return
	}
	if s.Counters == nil {
		s.Counters = map[string]int{}
	}
	if n == 0 {
		delete(s.Counters, kind)
	} else {
		s.Counters[kind] = n
	}
	c := s.Card
	g.emit(Event{Player: p, Type: EvCounter, Card: &c, Zone: strconv.Itoa(z), Amount: n, Detail: kind})
}

// onePerFieldBlocked reports whether c may not be cast by p because it is one per field and p's own
// zones (Phép/Bẫy row, a pending cast included, and the environment) hold a card with its id.
func (g *Game) onePerFieldBlocked(p PlayerID, c Card) bool {
	if !c.OnePerField {
		return false
	}
	for _, s := range g.spells[p] {
		if s != nil && s.Card.ID == c.ID {
			return true
		}
	}
	return g.envs[p] != nil && g.envs[p].ID == c.ID
}

// fieldHoldsOnePer reports whether c is a one-per-field monster (EFX-061) and p's own field already
// holds a unit with its id: it is then listed by no summon and refused by every placement.
//
// It also covers a tag limit (EFX-076): c names TagLimit and p's field holds a unit carrying it.
func (g *Game) fieldHoldsOnePer(p PlayerID, c Card) bool {
	return g.fieldRefuses(p, c, nil)
}

// fieldRefuses is fieldHoldsOnePer with the slots in freed read as empty (a summon_opp's sacrifices
// leave before the card lands).
func (g *Game) fieldRefuses(p PlayerID, c Card, freed []int) bool {
	if !c.IsMonster() {
		return false
	}
	if g.factionLimitRefuses(p, c, freed) {
		return true
	}
	if !c.OnePerField && c.TagLimit == "" {
		return false
	}
	for s, u := range g.fields[p] {
		if u == nil || slices.Contains(freed, s) {
			continue
		}
		if c.OnePerField && u.Card.ID == c.ID {
			return true
		}
		if c.TagLimit != "" && slices.Contains(u.Card.Tags, c.TagLimit) {
			return true
		}
	}
	return false
}

// summonField is the field c lands on when p normal summons it: the opponent's for a card that
// summons to the opponent (RUL-021), p's own otherwise. A one-per-field check reads that field.
func summonField(p PlayerID, c Card) PlayerID {
	if summonsToOpponent(c) {
		return other(p)
	}
	return p
}

// specialSummonRefusal says why p may not Triệu hồi ĐB c, "" when it may (EFX-061): c cannot be
// special-summoned at all (unless its special_by_tag is on the source, EFX-093), it needs a source
// card carrying its tag (source is nil for a trap or summon_self, which never qualify), or it is one
// per field and p's field holds a copy.
func (g *Game) specialSummonRefusal(p PlayerID, c Card, source *Card) string {
	switch {
	case c.NoSpecialSummon && (c.SpecialByTag == "" || source == nil || !slices.Contains(source.Tags, c.SpecialByTag)):
		return "cannot be special-summoned"
	case c.SummonByTag != "" && (source == nil || !slices.Contains(source.Tags, c.SummonByTag)):
		return "enters only through a card tagged " + c.SummonByTag
	case g.fieldHoldsOnePer(p, c):
		return "is one per field"
	}
	return ""
}

// ownSpellNamed is p's continuous spell named name in the lowest zone (resolved and face up), or
// nil.
func (g *Game) ownSpellNamed(p PlayerID, name string) (int, *SpellSlot) {
	if !validPlayer(p) {
		return -1, nil
	}
	for z, s := range g.spells[p] {
		if s != nil && !s.Pending && !s.FaceDown && s.Card.Spell == SpellContinuous && s.Card.Name == name {
			return z, s
		}
	}
	return -1, nil
}

func (a effectAPI) Zone() int {
	if a.zone == nil {
		return -1
	}
	return a.zone.zone
}

func (a effectAPI) ZoneCounter(kind string) int {
	if !a.zone.live(a.g) {
		return 0
	}
	return a.zone.slot.Counters[kind]
}

// zoneHookIs reports whether this call runs for a zone in one of hooks.
func (a effectAPI) zoneHookIs(hooks ...hookKind) bool {
	if a.zone == nil {
		return false
	}
	for _, h := range hooks {
		if a.hook == h {
			return true
		}
	}
	return false
}

func (a effectAPI) AddZoneCounter(kind string) error {
	switch {
	case !a.zoneHookIs(hookTurnStart, hookTurnEnd, hookActivate, hookChoice):
		return fmt.Errorf("%w: only allowed in a continuous spell's turn_start, turn_end, activation or choice", ErrBadZoneCounter)
	case !zoneCounterKind(kind):
		return fmt.Errorf("%w: unknown zone counter kind %q", ErrBadZoneCounter, kind)
	case a.g.over || !a.zone.live(a.g):
		return nil
	}
	s := a.zone.slot
	if n := s.Counters[kind]; n < counterMax(kind) {
		a.g.setZoneCount(a.owner, a.zone.zone, s, kind, n+1)
	}
	return nil
}

func (a effectAPI) UseZoneCounter(kind string) bool {
	if !a.zoneHookIs(hookCost, hookActivate, hookChoice) || !zoneCounterKind(kind) || a.g.over || !a.zone.live(a.g) {
		return false
	}
	s := a.zone.slot
	n := s.Counters[kind]
	if n <= 0 {
		return false
	}
	a.g.setZoneCount(a.owner, a.zone.zone, s, kind, n-1)
	return true
}

func (a effectAPI) SetZoneCounter(kind string, n int) error {
	switch {
	case !a.zoneHookIs(hookActivate, hookChoice) || a.trigger != TriggerPerTurn:
		return fmt.Errorf("%w: only allowed in a continuous spell's per_turn activation or its choice", ErrBadZoneCounter)
	case !zoneCounterKind(kind):
		return fmt.Errorf("%w: unknown zone counter kind %q", ErrBadZoneCounter, kind)
	case n < 0 || n > counterMax(kind):
		return fmt.Errorf("%w: %s count %d outside 0-%d", ErrBadZoneCounter, kind, n, counterMax(kind))
	case a.g.over || !a.zone.live(a.g):
		return nil
	}
	a.g.setZoneCount(a.owner, a.zone.zone, a.zone.slot, kind, n)
	return nil
}

func (a effectAPI) AddSpellCounter(name, kind string) bool {
	if a.hook != hookActivate || a.trigger != TriggerPerTurn || a.unit == nil || a.g.over || !zoneCounterKind(kind) {
		return false
	}
	z, s := a.g.ownSpellNamed(a.owner, name)
	if s == nil || s.Counters[kind] >= counterMax(kind) {
		return false
	}
	a.g.setZoneCount(a.owner, z, s, kind, s.Counters[kind]+1)
	return true
}

func (a effectAPI) SpellCounter(name, kind string) int {
	if _, s := a.g.ownSpellNamed(a.owner, name); s != nil {
		return s.Counters[kind]
	}
	return 0
}

// raiseAllyDestroyed raises the ally_destroyed trigger (EFX-069) of each of p's continuous spells
// that lists it, in zone order, for a unit destroyed on p's field; each resolves only while the same
// spell is in its zone and the game goes on, with Cuối lượt's powers on the zone (hookTurnEnd) plus
// Retire. Nothing is raised unless Effects implements AllyDestroyedEffects.
func (g *Game) raiseAllyDestroyed(p PlayerID, d AttackSide) {
	ae, ok := g.effects.(AllyDestroyedEffects)
	if !ok || g.over {
		return
	}
	for z, s := range g.spells[p] {
		if !g.zoneSpellFires(s, TriggerAllyDestroyed) {
			continue
		}
		c, src := s.Card, &zoneSource{owner: p, zone: z, slot: s}
		g.raise(&link{kind: linkTrigger, controller: p, card: c, trigger: TriggerAllyDestroyed, slot: -1, zone: z, resolve: func(g *Game) {
			if g.over || !src.live(g) {
				return
			}
			g.emit(Event{Player: p, Type: EvEffect, Card: &c, Detail: TriggerAllyDestroyed, Zone: strconv.Itoa(src.zone)})
			ae.OnAllyDestroyed(effectAPI{g: g, hook: hookTurnEnd, owner: p, card: c, slot: -1, trigger: TriggerAllyDestroyed, zone: src}, p, c, src.zone, d)
		}})
	}
}

// ErrBadRetire is returned when an effect may not retire its spell.
var ErrBadRetire = errors.New("bad retire")

func (a effectAPI) Retire() error {
	g := a.g
	// EFX-094: a zone's Đầu lượt may retire it too (Eighty-One Tribulations' ninth Nạn).
	if g.over || (a.trigger != TriggerAllyDestroyed && a.trigger != TriggerTurnStart) || !a.zone.live(g) {
		return fmt.Errorf("%w: only a continuous spell's ally_destroyed or turn_start hook, while it is in its zone", ErrBadRetire)
	}
	p, z := a.zone.owner, a.zone.zone
	c := g.spells[p][z].Card
	g.spells[p][z] = nil
	g.emit(Event{Player: p, Type: EvRetire, Card: &c, Zone: strconv.Itoa(z)})
	g.toGraveyard(p, c)
	return nil
}
