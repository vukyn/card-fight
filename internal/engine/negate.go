package engine

import (
	"errors"
	"fmt"
)

// Negated monsters (EFX-080). A negated monster has its effects and keywords off while it stands on
// a field: no Trên sân bonus for itself or others, no triggered or activated effect, and none of its
// printed keywords (Khiêu khích, Bay, Bất tử, Thu hồi, Tự huỷ, attack_needs, water immunity, exposure,
// Deflect, hatching). It keeps its printed ATK/DEF, what it gained on the field (bonuses, timed mods,
// counters) and whatever its attached equips grant. Its leave effects (Bị phá, Xuống mộ, Rời sân)
// still run: negation covers it only while it is on the field. Two sources, both read live:
//   - a continuous spell with NegateMonsters standing face up and resolved in either player's zone
//     negates every monster on both fields;
//   - NegateOpponentMonsters (Royal Edict) negates every monster on the caster's opponent's field,
//     arrivals included, until the end of the turn, and that player takes no battle damage that turn.

// edictFlag is a Royal Edict on one side: the last turn it lasts (0 = none) and the spell, which
// names the prevented battle damage.
type edictFlag struct {
	until int
	card  Card
}

// wardDetailBattle is the ward event detail of battle damage a Royal Edict prevented; Card the spell.
const wardDetailBattle = "battle"

// ErrBadNegate is returned by NegateOpponentMonsters when the rules do not allow it; nothing changes.
var ErrBadNegate = errors.New("bad negate_opponent_monsters")

// edictActive reports whether a Royal Edict covers p's side this turn.
func (g *Game) edictActive(p PlayerID) bool {
	return validPlayer(p) && g.edict[p].until > 0 && g.turn <= g.edict[p].until
}

// noBattleDamage reports whether p takes no battle damage this turn (a Royal Edict on p's side).
func (g *Game) noBattleDamage(p PlayerID) bool { return g.edictActive(p) }

// silencingSeal returns the first continuous spell with NegateMonsters standing in either player's
// zone (player 0 first, lowest zone first), resolved and face up, or nil.
func (g *Game) silencingSeal() *Card {
	for _, row := range g.spells {
		for _, s := range row {
			if s != nil && !s.Pending && !s.FaceDown && s.Card.Spell == SpellContinuous && s.Card.Continuous.NegateMonsters {
				c := s.Card
				return &c
			}
		}
	}
	return nil
}

// sideNegated reports whether every monster on p's field is negated now.
func (g *Game) sideNegated(p PlayerID) bool {
	return g.edictActive(p) || g.silencingSeal() != nil
}

// negated reports whether p's unit in slot is negated now; false for an empty slot. Every reader of
// a field monster's effects or keywords asks it.
func (g *Game) negated(p PlayerID, slot int) bool {
	return slot >= 0 && slot < len(g.fields[p]) && g.fields[p][slot] != nil && g.sideNegated(p)
}

// unitNegated is negated for a unit known by pointer: false when u is not on p's field.
func (g *Game) unitNegated(p PlayerID, u *Unit) bool {
	if u == nil || !g.sideNegated(p) {
		return false
	}
	for _, f := range g.fields[p] {
		if f == u {
			return true
		}
	}
	return false
}

// NegateOpponentMonsters negates every monster on the opponent's field until the end of this turn,
// arrivals included, and keeps that opponent from taking battle damage this turn (EFX-080, Royal
// Edict). Only in an instant spell's on_cast; anywhere else, or after game over, it is an error
// and changes nothing. Event negate_monsters {player = caster, card = the spell}.
func (a effectAPI) NegateOpponentMonsters() error {
	g := a.g
	switch {
	case a.hook != hookCast:
		return fmt.Errorf("%w: only allowed in on_cast", ErrBadNegate)
	case g.over:
		return fmt.Errorf("%w: game over", ErrBadNegate)
	case !validPlayer(a.owner):
		return fmt.Errorf("%w: bad owner %d", ErrBadNegate, a.owner)
	}
	c := a.card
	g.edict[other(a.owner)] = edictFlag{until: g.turn, card: c}
	g.emit(Event{Player: a.owner, Type: EvNegateMonsters, Card: &c})
	return nil
}
