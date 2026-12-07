package engine

import (
	"slices"
	"strconv"
	"strings"
)

// purgeWindow is the engine-built step of a faction-limit purge (EFX-085): a side over the limit of
// a continuous spell that just landed sends one of its monsters to the graveyard.
const purgeWindow = "purge"

// standingFactionLimits lists the faction limits of every continuous spell standing (resolved,
// face up) in either player's zone; several stack.
func (g *Game) standingFactionLimits() []string {
	var limits []string
	for p := range g.spells {
		for _, s := range g.spells[p] {
			if s != nil && !s.Pending && !s.FaceDown && s.Card.Spell == SpellContinuous && s.Card.Continuous.FactionLimit != "" {
				limits = append(limits, s.Card.Continuous.FactionLimit)
			}
		}
	}
	return limits
}

// limitFaction is the faction a faction limit counts c under: "" for a faction-less card or a token.
func limitFaction(c Card) string {
	if c.Token {
		return ""
	}
	return c.Faction
}

// factionLimitRefuses reports whether c landing on p's field (slots in freed leaving first) would
// break a standing faction limit (EFX-085).
func (g *Game) factionLimitRefuses(p PlayerID, c Card, freed []int) bool {
	limits := g.standingFactionLimits()
	if len(limits) == 0 {
		return false
	}
	f := limitFaction(c)
	for s, u := range g.fields[p] {
		if u == nil || slices.Contains(freed, s) {
			continue
		}
		uf := limitFaction(u.Card)
		for _, l := range limits {
			switch l {
			case FactionLimitOneEach:
				if f != "" && uf == f {
					return true
				}
			case FactionLimitOneFaction:
				if uf != f {
					return true
				}
			}
		}
	}
	return false
}

// purgeSlots lists p's field slots whose monsters break limit: for one_each every monster of a
// faction with 2+, for one_faction every monster while 2+ factions stand. Nil when within it.
func (g *Game) purgeSlots(p PlayerID, limit string) []int {
	count := map[string]int{}
	for _, u := range g.fields[p] {
		if u != nil {
			count[limitFaction(u.Card)]++
		}
	}
	var slots []int
	for s, u := range g.fields[p] {
		if u == nil {
			continue
		}
		switch limit {
		case FactionLimitOneEach:
			if f := limitFaction(u.Card); f != "" && count[f] > 1 {
				slots = append(slots, s)
			}
		case FactionLimitOneFaction:
			if len(count) > 1 {
				slots = append(slots, s)
			}
		}
	}
	return slots
}

// queuePurge queues the purge of a faction-limit spell p's cast just landed: p's side first, then
// the opponent's. Nothing for a spell without a limit.
func (g *Game) queuePurge(p PlayerID, spell Card) {
	if spell.Continuous.FactionLimit == "" {
		return
	}
	g.offers = append(g.offers, offer{owner: p, card: spell, purge: true}, offer{owner: other(p), card: spell, purge: true})
}

// openPurge opens side's next purge step for spell, or nothing when the side is within the limit or
// no spell with that limit stands any more. Counts are read now.
func (g *Game) openPurge(side PlayerID, spell Card) {
	limit := spell.Continuous.FactionLimit
	if !slices.Contains(g.standingFactionLimits(), limit) {
		return
	}
	slots := g.purgeSlots(side, limit)
	if len(slots) == 0 {
		return
	}
	opts := make([]ChoiceOption, 0, len(slots))
	for _, s := range slots {
		u := g.fields[side][s]
		n := strconv.Itoa(s + 1)
		opts = append(opts, ChoiceOption{ID: "slot:" + strconv.Itoa(s), Label: "Ô " + n + ": " + u.Card.Name, LabelEN: "Slot " + n + ": " + u.Card.Name, Card: u.Card.ID})
	}
	g.decision = &Decision{Decider: side, Card: spell, Options: opts, Window: purgeWindow}
	c := spell
	g.emit(Event{Player: side, Type: EvDecision, Card: &c, Detail: "open"})
}

// answerPurge sends the picked monster to its owner's graveyard like a sacrifice (Xuống mộ fires,
// no Bị phá; a token vanishes) and queues the side's next step first.
func (g *Game) answerPurge(id string) {
	d := g.decision
	g.decision = nil
	side := d.Decider
	if s, err := strconv.Atoi(strings.TrimPrefix(id, "slot:")); err == nil && s >= 0 && s < len(g.fields[side]) && g.fields[side][s] != nil {
		g.sacrificeToGraveyard(side, s)
	}
	g.offers = append([]offer{{owner: side, card: d.Card, purge: true}}, g.offers...)
}
