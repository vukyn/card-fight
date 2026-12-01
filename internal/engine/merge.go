package engine

import (
	"errors"
	"fmt"
)

// Khắc nhập (RUL-022): two own monsters become one slot. The first (top) keeps its card, effects,
// stance, counters, bonuses and equips; the second lies under it as material (Unit.Material), adds
// its printed ATK and DEF and has no effects while it is material. Both cards leave together.

// EvMerge is emitted when a unit becomes the material of another: card = the top, slot = the top's
// slot, target = the material card, target_slot = the slot it came from. Public.
const EvMerge EventType = "merge"

// ErrBadMerge is returned by Merge for a call the rules do not allow; nothing moves.
var ErrBadMerge = errors.New("bad merge")

// materialATK and materialDEF are the printed ATK and DEF of the material under p's unit in slot,
// 0 when it has none. atkAura and defAura fold them in, so battle and views read one number.
func (g *Game) materialATK(p PlayerID, slot int) int {
	if u := g.fields[p][slot]; u != nil && u.Material != nil {
		return u.Material.ATK
	}
	return 0
}

func (g *Game) materialDEF(p PlayerID, slot int) int {
	if u := g.fields[p][slot]; u != nil && u.Material != nil {
		return u.Material.DEF
	}
	return 0
}

// announceMaterialDestroy emits the destroy event of u's material right after its top's, public like
// the top's. A unit without material emits nothing.
func (g *Game) announceMaterialDestroy(p PlayerID, slot int, u *Unit) {
	if u == nil || u.Material == nil {
		return
	}
	m, s := *u.Material, slot
	g.emit(Event{Player: p, Type: EvDestroy, Card: &m, Slot: &s, Detail: "material"})
}

// materialToGraveyard sends a unit's material to its owner's graveyard as an ordinary card, raising
// its Xuống mộ. A token or a created card vanishes instead. Nil is a no-op.
func (g *Game) materialToGraveyard(p PlayerID, m *Card) {
	if m == nil || m.Token || m.Created {
		return
	}
	g.toGraveyard(p, *m)
}

// materialHome sends a leaving unit's material back to p's hand (random position) or deck (appended;
// the caller shuffles), emitting its return event. A token, or a created card going to the deck,
// vanishes (return, detail token). It reports whether a card entered the deck.
func (g *Game) materialHome(p PlayerID, slot int, m *Card, to RecallTo) bool {
	if m == nil {
		return false
	}
	c, s := *m, slot
	switch {
	case c.Token || (c.Created && to == RecallDeck):
		g.emit(Event{Player: p, Type: EvReturn, Card: &c, Slot: &s, Detail: "token"})
		return false
	case to == RecallDeck:
		g.decks[p] = append(g.decks[p], c)
		g.emit(Event{Player: p, Type: EvReturn, Card: &c, Slot: &s, Detail: string(RecallDeck)})
		return true
	}
	handIdx := g.insertInHand(p, c)
	g.emit(Event{Player: p, Type: EvReturn, Card: &c, Slot: &s, HandIdx: &handIdx})
	return false
}

// Merge is ctx.merge: the owner's unit in materialSlot becomes the material of the unit in topSlot.
// Only in on_choice of a cast decision. Both slots must be occupied, different and not merged
// already (max 2 cards per slot), else it is an error and nothing moves. The material leaves its slot
// without a destroy: its equips detach as on any leave, its counters, bonuses and mods are lost and
// no Bị phá or Xuống mộ fires. After game over it does nothing.
func (a effectAPI) Merge(topSlot, materialSlot int) error {
	g := a.g
	switch {
	case a.hook != hookChoice || a.trigger != TriggerCast:
		return fmt.Errorf("%w: only allowed in a cast spell's choice", ErrBadMerge)
	case g.over:
		return nil
	case !validPlayer(a.owner):
		return fmt.Errorf("%w: bad owner %d", ErrBadMerge, a.owner)
	}
	field := g.fields[a.owner]
	occupied := func(slot int) bool { return slot >= 0 && slot < len(field) && field[slot] != nil }
	switch {
	case topSlot == materialSlot:
		return fmt.Errorf("%w: the two slots are the same", ErrBadMerge)
	case !occupied(topSlot):
		return fmt.Errorf("%w: no unit in slot %d", ErrBadMerge, topSlot)
	case !occupied(materialSlot):
		return fmt.Errorf("%w: no unit in slot %d", ErrBadMerge, materialSlot)
	case field[topSlot].Foreign || field[materialSlot].Foreign:
		return fmt.Errorf("%w: a unit its controller does not own cannot be merged", ErrBadMerge)
	case field[topSlot].Material != nil || field[materialSlot].Material != nil:
		return fmt.Errorf("%w: a merged unit cannot be merged again", ErrBadMerge)
	}
	top, material := field[topSlot], field[materialSlot]
	m, ms := material.Card, materialSlot
	g.leaveField(a.owner, materialSlot, func() {
		top.Material = &m
		t, ts, mc := top.Card, topSlot, material.Card
		g.emit(Event{Player: a.owner, Type: EvMerge, Card: &t, Slot: &ts, Target: &mc, TargetSlot: &ms})
	}, nil)
	return nil
}
