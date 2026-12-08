package engine

import "strconv"

// Special Summons (EFX-082) and the two hand-trap results that read the deck (RUL-030).
//
// A Special Summon is every unit landing that is not a Triệu hồi thường: an effect's summon
// (placeEffectUnit: summon_card, summon_self, tokens, placements, a trap's summon) and the hand
// actions summon_opp and summon_free. The summoner is the effect's owner, or the player who plays
// the card, whichever field the unit lands on. Each one is counted for the summoner, then, in this order,
// the opponent's summon_draw draws (inline, so the log reads summon, then draw) and the opponent's
// continuous spells that list opp_special_summon are raised as links (resolved at the next
// checkpoint, like every triggered effect).

// maxSummonDraw caps a hand trap's summon_draw.
const maxSummonDraw = 2

// summonDraw is a player's active summon_draw: it holds during turn, for left more draws.
type summonDraw struct {
	turn, left int
}

// setDeckLock locks p's deck for the rest of the turn (RUL-030) with a public deck_lock event.
func (g *Game) setDeckLock(p PlayerID) {
	if g.over {
		return
	}
	g.deckLock[p] = g.turn
	g.emit(Event{Player: p, Type: EvDeckLock})
}

// noteSpecialSummon records that p Special Summoned c (EFX-082): p's count for the turn goes up,
// the opponent's summon_draw draws one and the opponent's opp_special_summon zones are raised.
// Nothing happens after game over.
func (g *Game) noteSpecialSummon(p PlayerID, c Card) {
	if g.over || !validPlayer(p) {
		return
	}
	g.specialSummons[p]++
	g.countSummon(p)
	opp := other(p)
	if sd := &g.summonDraw[opp]; sd.turn == g.turn && sd.left > 0 {
		sd.left--
		// Through the effect-draw path: an empty deck loses (RUL-032), a deck_lock blocks it.
		g.effectDraw(opp)
	}
	g.raiseOppSpecialSummon(opp, SpecialSummonInfo{Count: g.specialSummons[p], Card: linkCardOf(c), OppTurn: g.current == p})
}

// raiseOppSpecialSummon raises the opp_special_summon trigger of each of p's continuous spells
// that lists it, in zone order, for a Special Summon by p's opponent; each resolves only while the
// same spell is in its zone and the game goes on, with Đầu lượt's powers on the zone. Nothing is
// raised unless Effects implements OppSpecialSummonEffects.
func (g *Game) raiseOppSpecialSummon(p PlayerID, ev SpecialSummonInfo) {
	oe, ok := g.effects.(OppSpecialSummonEffects)
	if !ok || g.over {
		return
	}
	for z, s := range g.spells[p] {
		if !g.zoneSpellFires(s, TriggerOppSpecialSummon) {
			continue
		}
		c, src := s.Card, &zoneSource{owner: p, zone: z, slot: s}
		g.raise(&link{kind: linkTrigger, controller: p, card: c, trigger: TriggerOppSpecialSummon, slot: -1, zone: z, resolve: func(g *Game) {
			if g.over || !src.live(g) {
				return
			}
			g.emit(Event{Player: p, Type: EvEffect, Card: &c, Detail: TriggerOppSpecialSummon, Zone: strconv.Itoa(src.zone)})
			oe.OnOppSpecialSummon(effectAPI{g: g, hook: hookTurnStart, owner: p, card: c, slot: -1, trigger: TriggerOppSpecialSummon, zone: src}, p, c, src.zone, ev)
		}})
	}
}
