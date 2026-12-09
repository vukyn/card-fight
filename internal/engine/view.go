package engine

import (
	"cmp"
	"slices"
)

// SideView is one player's side of the table as seen by a viewer.
// Hand is only populated for the viewer's own side.
type SideView struct {
	HP        int     `json:"hp"`
	DeckCount int     `json:"deck_count"`
	HandCount int     `json:"hand_count"`
	Field     []*Unit `json:"field"` // one entry per slot, always MaxField long; null = empty slot
	Discard   []Card  `json:"discard"`
	Hand      []Card  `json:"hand,omitempty"`
	// Spells is the Phép/Bẫy row, always SpellSlots long; null = empty slot. Public.
	Spells []*SpellSlot `json:"spells"`
	// Env is the environment zone's card, omitted when empty. Public.
	Env *Card `json:"env,omitempty"`
	// EnvActivated is true once the environment's per_turn effect was used this turn. Public.
	EnvActivated bool `json:"env_activated,omitempty"`
	// AttacksLocked is true while the other side has a continuous spell that locks this side's
	// attacks (RUL-015, EFX-046): no unit of this side has an attack action. Public.
	AttacksLocked bool `json:"attacks_locked,omitempty"`
	// Revealed is this side's active deck reveal (RevealTop): the revealed cards still in place,
	// by position at reveal time. Public, so both seats see it; omitted when none.
	Revealed []RevealedCard `json:"revealed,omitempty"`
	// Wards are this side's active turn-wide wards (EFX-055): "destroy" and/or "damage", destroy
	// first. Public; omitted when none.
	Wards []string `json:"wards,omitempty"`
	// NoBattleDamage is true while this side takes no battle damage this turn (EFX-080, Royal Edict).
	// Public; omitted when false.
	NoBattleDamage bool `json:"no_battle_damage,omitempty"`
}

// PlayerView is everything a player is allowed to know about the game.
type PlayerView struct {
	You      PlayerID  `json:"you"`
	Turn     int       `json:"turn"`
	Current  PlayerID  `json:"current"`
	Actor    PlayerID  `json:"actor"` // who must act now: the decider while a decision is open
	Phase    Phase     `json:"phase"`
	Me       SideView  `json:"me"`
	Opponent SideView  `json:"opponent"`
	Over     bool      `json:"over"`
	Winner   *PlayerID `json:"winner,omitempty"`
	// Decision is the open decision, if any. It is public, so both seats see the same one.
	Decision *Decision `json:"decision,omitempty"`
	// Chain is the open chain, bottom first, omitted when none (RUL-018). Every link's card is
	// public, so both seats see the same one.
	Chain []ChainLinkView `json:"chain,omitempty"`
	// Opening is the opening step's state (RUL-027), omitted outside it. Only whether each side
	// has answered, never the answer.
	Opening *OpeningView `json:"opening,omitempty"`
	// WaterLevel is the Mực nước 0..MaxWater, public and shared (RUL-020); omitted at 0.
	WaterLevel int `json:"water_level,omitempty"`
	// CanConcede tells the seat it may play "concede" now (RUL-023); omitted when false.
	CanConcede bool `json:"can_concede,omitempty"`
}

// OpeningView is what a seat knows of the opening step: whether it answered, and whether the
// opponent did.
type OpeningView struct {
	Decided         bool `json:"decided"`
	OpponentDecided bool `json:"opponent_decided"`
}

// side builds p's side of the table as seen by viewer: a face-down card is blank unless p is the viewer.
func (g *Game) side(p PlayerID, viewer PlayerID, withHand bool) SideView {
	s := SideView{
		HP:        g.hp[p],
		DeckCount: len(g.decks[p]),
		HandCount: len(g.hands[p]),
		Field:     make([]*Unit, len(g.fields[p])),
		Discard:   append([]Card{}, g.discard[p]...),
		Spells:    make([]*SpellSlot, len(g.spells[p])),
		// Read live from the other side's continuous spells (RUL-015, EFX-046) and from a larger_side
		// lock environment in either zone (EFX-083).
		AttacksLocked: g.attacksLocked(p),
		Revealed:      g.sideRevealed(p),
		Wards:         g.activeWards(p),
		// Read live from the Royal Edict on this side (EFX-080).
		NoBattleDamage: g.noBattleDamage(p),
	}
	for z, sp := range g.spells[p] {
		if sp != nil {
			c := *sp
			visible := g.setVisible(p, z)
			if sp.FaceDown && p != viewer && !visible {
				c.Card = blankTrap()
			}
			c.Exposed = sp.FaceDown && visible
			c.Counters = nil
			c.CounterView = counterViews(sp.Counters)
			s.Spells[z] = &c
		}
	}
	if env := g.envs[p]; env != nil {
		c := *env
		s.Env = &c
		s.EnvActivated = g.envUsed[p]
	}
	for i, u := range g.fields[p] {
		if u != nil {
			c := *u
			// Only the part of the aura that fits in 0..MaxATK, so the view's sum is what battle uses
			// (a negative aura from an opponent's equip stops at 0 ATK, EFX-068).
			c.ATKAura = max(min(g.atkAura(p, i)+g.modsATK(u), max(MaxATK-u.EffectiveATK(), 0)), -u.EffectiveATK())
			c.DEFAura = min(g.defAura(p, i)+g.modsDEF(u), max(MaxDEF-u.EffectiveDEF(), 0))
			c.Mods = nil
			for _, m := range u.Mods {
				if g.turn <= m.UntilTurn {
					c.ModView = append(c.ModView, StatModView{ATK: m.ATK, DEF: m.DEF, UntilTurn: m.UntilTurn})
				}
			}
			// A negated unit's printed keywords are off (EFX-080): whatever it still has comes from its
			// equips, so it reads as granted.
			neg := g.negated(p, i)
			c.Negated = neg
			printed := u.Card
			if neg {
				printed = Card{}
			}
			c.UndyingBonus = g.effectiveUndying(p, i) - printed.Undying
			c.TauntGranted = !printed.Taunt && g.effectiveTaunt(p, i)
			c.FlyingGranted = !printed.Flying && g.effectiveFlying(p, i)
			c.WaterImmuneGranted = !printed.WaterImmune && g.effectiveWaterImmune(p, i)
			c.EffectImmune = g.effectImmune(p, i)
			c.AttackLockWhile = g.equipLock(p, i)
			c.AttackLocked = g.attackLocked(u) || c.AttackLockWhile != nil
			c.AttackAsleep = g.attackAsleep(p, i)
			c.Counters = nil
			c.CounterView = counterViews(u.Counters)
			if u.Material != nil {
				m := *u.Material
				c.Material = &m
			}
			s.Field[i] = &c
		}
	}
	if withHand {
		s.Hand = append([]Card{}, g.hands[p]...)
	}
	return s
}

// View returns a deep copy of the game as seen by p; the opponent's hand is hidden.
func (g *Game) View(p PlayerID) PlayerView {
	v := PlayerView{
		You:        p,
		Turn:       g.turn,
		Current:    g.current,
		Actor:      g.Actor(),
		Phase:      g.phase,
		Me:         g.side(p, p, true),
		Opponent:   g.side(other(p), p, false),
		Over:       g.over,
		Decision:   g.viewDecision(p),
		Chain:      g.viewChain(),
		WaterLevel: g.water,
		CanConcede: g.CanConcede(p),
	}
	if g.over {
		w := g.winner
		v.Winner = &w
	}
	if g.opening {
		v.Opening = &OpeningView{Decided: g.openingChoice[p] != "", OpponentDecided: g.openingChoice[other(p)] != ""}
	}
	return v
}

func cloneEvent(e Event) Event {
	if e.Card != nil {
		c := *e.Card
		e.Card = &c
	}
	if e.Target != nil {
		c := *e.Target
		e.Target = &c
	}
	if e.Slot != nil {
		s := *e.Slot
		e.Slot = &s
	}
	if e.HandIdx != nil {
		h := *e.HandIdx
		e.HandIdx = &h
	}
	if e.TargetSlot != nil {
		s := *e.TargetSlot
		e.TargetSlot = &s
	}
	return e
}

// ViewEvents returns deep copies of evts with the other player's drawn card, returned or searched hand index and set card hidden.
func ViewEvents(evts []Event, viewer PlayerID) []Event {
	out := make([]Event, len(evts))
	for i, e := range evts {
		e = cloneEvent(e)
		if e.Type == EvDraw && e.Player != viewer {
			e.Card = nil
		}
		if e.Type == EvSet && e.Player != viewer && e.Card != nil {
			c := blankTrap()
			e.Card = &c
		}
		if (e.Type == EvReturn || e.Type == EvSearch || e.Type == EvGraveToHand || e.Type == EvCreate || e.Type == EvSteal) && e.Player != viewer {
			e.HandIdx = nil
		}
		out[i] = e
	}
	return out
}

// StripPrinting returns a deep copy of v with every card's Printing cleared (the decision's card too). The
// agent must not learn how a card looks, so every view it receives goes through it. It is the agent-facing
// seam, so the decision's options also read in English there (AGT-016).
func StripPrinting(v PlayerView) PlayerView {
	v.Me = stripSide(v.Me)
	v.Opponent = stripSide(v.Opponent)
	if v.Winner != nil {
		w := *v.Winner
		v.Winner = &w
	}
	if v.Decision != nil {
		d := *v.Decision
		d.Card.Printing = ""
		d.Options = englishOptions(d.Options)
		v.Decision = &d
	}
	if v.Opening != nil {
		o := *v.Opening
		v.Opening = &o
	}
	if v.Chain != nil {
		v.Chain = slices.Clone(v.Chain)
		for i := range v.Chain {
			v.Chain[i].Card.Printing = ""
		}
	}
	return v
}

func stripSide(s SideView) SideView {
	s.Field = append([]*Unit(nil), s.Field...)
	for i, u := range s.Field {
		if u != nil {
			c := *u
			c.Card.Printing = ""
			if c.Material != nil {
				m := *c.Material
				m.Printing = ""
				c.Material = &m
			}
			c.CounterView = slices.Clone(c.CounterView)
			s.Field[i] = &c
		}
	}
	s.Discard = stripCards(s.Discard)
	s.Hand = stripCards(s.Hand)
	if s.Revealed != nil {
		s.Revealed = slices.Clone(s.Revealed)
		for i := range s.Revealed {
			s.Revealed[i].Card.Printing = ""
		}
	}
	return s
}

func stripCards(cs []Card) []Card {
	if cs == nil {
		return nil
	}
	out := make([]Card, len(cs))
	for i, c := range cs {
		c.Printing = ""
		out[i] = c
	}
	return out
}

// StripPrintingEvents returns deep copies of evts with every card's Printing cleared and a decision
// answer's label in English (AGT-016); it is the agent-facing seam for events.
func StripPrintingEvents(evts []Event) []Event {
	out := make([]Event, len(evts))
	for i, e := range evts {
		e = cloneEvent(e)
		if e.Card != nil {
			e.Card.Printing = ""
		}
		if e.Target != nil {
			e.Target.Printing = ""
		}
		if e.LabelEN != "" {
			e.Label = e.LabelEN
		}
		e.LabelEN = ""
		out[i] = e
	}
	return out
}

// englishOptions returns a copy of opts as the agent reads them (AGT-016): the label is the
// English twin when there is one, and the twin field is cleared.
func englishOptions(opts []ChoiceOption) []ChoiceOption {
	out := slices.Clone(opts)
	for i := range out {
		if out[i].LabelEN != "" {
			out[i].Label = out[i].LabelEN
		}
		out[i].LabelEN = ""
	}
	return out
}

// DeckContents returns the cards in p's deck sorted by name, id, then printing: what the deck
// holds, never its order. The order is hidden information, so callers get no way to read it here.
func (g *Game) DeckContents(p PlayerID) []Card {
	out := slices.Clone(g.decks[p])
	slices.SortFunc(out, func(a, b Card) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID), cmp.Compare(a.Printing, b.Printing))
	})
	return out
}
