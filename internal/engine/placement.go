package engine

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// placeWindow names the engine-built decisions of a placement (WEB-023): a slot pick, then a
// stance pick. They are public and have no skip: once a placement opens, the unit lands.
const placeWindow = "place"

// placement is a summon whose slot and stance the engine asks for, queued like an offer. card is
// what the decisions show; the real card is taken from its zone only when it lands.
type placement struct {
	owner  PlayerID
	card   Card         // the card or token shown, and for a token the unit placed
	zone   Zone         // where a card comes from; "" for a token or summon_self
	token  bool         // a token: built from card, never taken from a zone
	grave  *graveSource // summon_self: exactly this graveyard card
	slot   int          // -1 until picked
	stance Stance       // "" until picked or fixed by the script
}

// queuePlacement adds a placement to the offer queue, after the offers already queued (an
// on_choice puts it ahead of them, as for an offer).
func (a effectAPI) queuePlacement(pl placement) {
	pl.owner, pl.slot = a.owner, -1
	a.g.offers = append(a.g.offers, offer{owner: a.owner, card: pl.card, place: &pl})
}

// placeHookOK: the short forms work where an offer may open.
func (a effectAPI) placeHookOK() bool {
	switch a.hook {
	case hookDestroyed, hookGraveyard, hookActivate, hookChoice, hookCast, hookSummoned:
		return true
	}
	return false
}

func validStanceOrNone(st Stance) bool { return st == "" || st == StanceAttack || st == StanceDefense }

// PlaceCard queues a placement of the first monster with this id from the owner's hand, deck or
// graveyard (WEB-023). stance "" lets the owner pick it. The card stays in its zone until it lands.
func (a effectAPI) PlaceCard(zone Zone, id string, stance Stance) error {
	g := a.g
	pile := a.pile(zone)
	switch {
	case !a.placeHookOK():
		return fmt.Errorf("%w: a placement is not allowed in this hook", ErrBadSummon)
	case g.over:
		return fmt.Errorf("%w: game over", ErrBadSummon)
	case pile == nil:
		return fmt.Errorf("%w: zone %q", ErrBadSummon, zone)
	case !validStanceOrNone(stance):
		return fmt.Errorf("%w: stance %q", ErrBadSummon, stance)
	case strings.HasSuffix(id, tokenIDSuffix):
		return fmt.Errorf("%w: %q is a token", ErrBadSummon, id)
	}
	i := slices.IndexFunc(*pile, func(c Card) bool { return c.ID == id && !c.Token && c.IsMonster() })
	if i < 0 {
		return fmt.Errorf("%w: no %q in the %s", ErrBadSummon, id, zone)
	}
	if why := g.specialSummonRefusal(a.owner, (*pile)[i], &a.card); why != "" {
		return fmt.Errorf("%w: %q %s", ErrBadSummon, id, why)
	}
	a.queuePlacement(placement{card: (*pile)[i], zone: zone, stance: stance})
	return nil
}

// PlaceSelf queues a placement of exactly the graveyard card whose Dưới mộ activation runs.
func (a effectAPI) PlaceSelf(stance Stance) error {
	g := a.g
	gs := a.grave
	var why string // the refusal, if any; read by its case and its message
	if gs != nil {
		why = g.specialSummonRefusal(a.owner, gs.card, nil)
	}
	switch {
	case (a.hook != hookActivate && a.hook != hookChoice) || a.trigger != TriggerFromGraveyard || gs == nil:
		return fmt.Errorf("%w: only allowed in on_activate or on_choice of a from_graveyard effect", ErrBadSummon)
	case g.over:
		return fmt.Errorf("%w: game over", ErrBadSummon)
	case !validStanceOrNone(stance):
		return fmt.Errorf("%w: stance %q", ErrBadSummon, stance)
	case !gs.card.IsMonster():
		return fmt.Errorf("%w: only a monster is summoned", ErrBadSummon)
	case why != "":
		return fmt.Errorf("%w: %q %s", ErrBadSummon, gs.card.ID, why)
	case gs.owner != a.owner || gs.idx < 0 || gs.idx >= len(g.discard[a.owner]) || g.discard[a.owner][gs.idx].ID != gs.card.ID:
		return fmt.Errorf("%w: the activated card is no longer in the graveyard", ErrBadSummon)
	}
	a.queuePlacement(placement{card: gs.card, grave: gs, stance: stance})
	return nil
}

// PlaceToken queues a placement of a token on the owner's own field.
func (a effectAPI) PlaceToken(p PlayerID, c Card, stance Stance) error {
	switch {
	case !a.placeHookOK():
		return fmt.Errorf("%w: a placement is not allowed in this hook", ErrBadToken)
	case a.g.over:
		return fmt.Errorf("%w: game over", ErrBadToken)
	case p != a.owner:
		return fmt.Errorf("%w: a placed token goes on its owner's own field", ErrBadToken)
	case !validStanceOrNone(stance):
		return fmt.Errorf("%w: stance %q", ErrBadToken, stance)
	case c.ATK < 0 || c.ATK > 99 || c.DEF < 0 || c.DEF > 99:
		return fmt.Errorf("%w: stats out of range 0-99", ErrBadToken)
	case len(c.ID) <= len(tokenIDSuffix) || !strings.HasSuffix(c.ID, tokenIDSuffix):
		return fmt.Errorf("%w: id %q must end in %q", ErrBadToken, c.ID, tokenIDSuffix)
	case c.Name == "" || utf8.RuneCountInString(c.Name) > maxTokenName:
		return fmt.Errorf("%w: name must be 1-%d characters", ErrBadToken, maxTokenName)
	}
	tok := Card{ID: c.ID, Name: c.Name, ATK: c.ATK, DEF: c.DEF, Printing: c.Printing, Token: true, Hatch: c.Hatch}
	a.queuePlacement(placement{card: tok, token: true, stance: stance})
	return nil
}

// openPlacement opens the next step of pl, or lands it when nothing is left to ask. It reports
// whether a decision opened.
func (g *Game) openPlacement(pl *placement) bool {
	if pl.slot < 0 {
		free := g.freeSlots(pl.owner)
		switch len(free) {
		case 0:
			return false // no room: the placement drops and nothing moves
		case 1:
			pl.slot = free[0]
		default:
			g.openPlaceDecision(pl, placeSlotOptions(free))
			return true
		}
	}
	if pl.stance == "" {
		g.openPlaceDecision(pl, placeStanceOptions())
		return true
	}
	g.landPlacement(pl)
	return false
}

// placeSlotOptions is a placement's slot step: "slot:<n>" "Ô n+1" per free slot.
func placeSlotOptions(free []int) []ChoiceOption {
	opts := make([]ChoiceOption, 0, len(free))
	for _, s := range free {
		opts = append(opts, ChoiceOption{ID: "slot:" + strconv.Itoa(s), Label: "Ô " + strconv.Itoa(s+1), LabelEN: "Slot " + strconv.Itoa(s+1)})
	}
	return opts
}

// placeStanceOptions is a placement's stance step.
func placeStanceOptions() []ChoiceOption {
	return []ChoiceOption{{ID: "attack", Label: "Tấn công", LabelEN: "Attack"}, {ID: "defense", Label: "Phòng thủ", LabelEN: "Defense"}}
}

// pickPlace records a slot or stance answer on pl and reports whether id was one.
func pickPlace(pl *placement, id string) bool {
	switch {
	case strings.HasPrefix(id, "slot:"):
		s, err := strconv.Atoi(strings.TrimPrefix(id, "slot:"))
		if err != nil {
			return false
		}
		pl.slot = s
	case id == string(StanceAttack) || id == string(StanceDefense):
		pl.stance = Stance(id)
	default:
		return false
	}
	return true
}

func (g *Game) openPlaceDecision(pl *placement, opts []ChoiceOption) {
	g.decision = &Decision{Decider: pl.owner, Card: pl.card, Options: opts, Window: placeWindow}
	g.decisionPlace = pl
	c := pl.card
	g.emit(Event{Player: pl.owner, Type: EvDecision, Card: &c, Detail: "open"})
}

// answerPlace records the picked slot or stance and queues the placement's next step first.
func (g *Game) answerPlace(id string) {
	pl := *g.decisionPlace
	g.decision, g.decisionPlace = nil, nil
	if !pickPlace(&pl, id) {
		return
	}
	g.offers = append([]offer{{owner: pl.owner, card: pl.card, place: &pl}}, g.offers...)
}

// landPlacement takes the card from its zone (or builds the token) and places it through the
// effect-summon path. A slot filled meanwhile or a card gone moves nothing.
func (g *Game) landPlacement(pl *placement) {
	p := pl.owner
	if g.over || pl.slot < 0 || pl.slot >= len(g.fields[p]) || g.fields[p][pl.slot] != nil {
		return
	}
	switch {
	case pl.token:
		g.placeEffectUnit(p, pl.slot, pl.stance, pl.card, "", p)
	case pl.grave != nil:
		gs := pl.grave
		if gs.owner != p || gs.idx < 0 || gs.idx >= len(g.discard[p]) || g.discard[p][gs.idx].ID != gs.card.ID {
			return
		}
		i := gs.idx
		c := g.discard[p][i]
		if g.fieldHoldsOnePer(p, c) {
			return
		}
		g.discard[p] = slices.Delete(g.discard[p], i, i+1)
		g.dropGraveMark(p, i)
		g.placeEffectUnit(p, pl.slot, pl.stance, c, string(ZoneGrave), p)
	default:
		api := effectAPI{g: g, owner: p}
		pile := api.pile(pl.zone)
		if pile == nil {
			return
		}
		i := slices.IndexFunc(*pile, func(c Card) bool { return c.ID == pl.card.ID && !c.Token && c.IsMonster() })
		if i < 0 {
			return
		}
		c := (*pile)[i]
		if g.fieldHoldsOnePer(p, c) {
			return
		}
		*pile = slices.Delete(*pile, i, i+1)
		from := ""
		switch pl.zone {
		case ZoneDeck:
			d := *pile
			g.rng.Shuffle(len(d), func(i, j int) { d[i], d[j] = d[j], d[i] })
			from = string(ZoneDeck)
		case ZoneGrave:
			from = string(ZoneGrave)
			g.dropGraveMark(p, i)
		}
		g.placeEffectUnit(p, pl.slot, pl.stance, c, from, p)
		if pl.zone == ZoneDeck {
			g.emit(Event{Player: p, Type: EvShuffle})
		}
	}
}
