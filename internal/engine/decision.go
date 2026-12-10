package engine

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// Option limits for a decision; an option list outside them drops the offer.
const (
	maxOptions     = 16
	maxOptionID    = 32
	maxOptionLabel = 60
)

// ErrBadOptions is wrapped by every error ValidateOptions returns.
var ErrBadOptions = errors.New("bad decision options")

// offer is a decision an effect queued for the owner of the card that offered it.
type offer struct {
	owner   PlayerID
	card    Card
	trigger string // the effect that offered
	// step names where a multi-step decision is; "" is its first step. It never leaves the engine.
	step string
	// private hides the options from the seat that does not decide.
	private bool
	// src is the field unit whose activation offered it, nil when none (see EffectAPI.SelfSlot).
	src *selfSource
	// grave is the graveyard card whose Dưới mộ activation offered it, nil when none (see EffectAPI.SummonSelf).
	grave *graveSource
	// zone is the continuous spell whose zone hook offered it, nil when none (EFX-062).
	zone *zoneSource
	// equip is the unit an equip_attached hook offered it for (EFX-061).
	equip *equipSource
	// place makes it an engine-built placement (WEB-023) instead of an effect's decision.
	place *placement
	// byOpponent gives the step to the opponent of owner (EFX-081); never private.
	byOpponent bool
	// purge makes it an engine-built purge step of owner's side for the spell card (EFX-085).
	purge bool
}

// openNextDecision opens the next queued offer when no decision is open. An offer whose
// options are empty or invalid is dropped and the next one is tried; game over drops them all.
func (g *Game) openNextDecision() {
	for g.decision == nil && len(g.offers) > 0 {
		if g.over {
			g.offers = nil
			return
		}
		o := g.offers[0]
		g.offers = g.offers[1:]
		if o.purge {
			g.openPurge(o.owner, o.card)
			continue
		}
		if g.effects == nil {
			continue
		}
		if o.place != nil {
			g.openPlacement(o.place)
			continue
		}
		api := effectAPI{g: g, hook: hookOptions, owner: o.owner, card: o.card, trigger: o.trigger, step: o.step, private: o.private, src: o.src, grave: o.grave, zone: o.zone, equip: o.equip}
		opts := g.effects.ChoiceOptions(api, o.owner, o.card, o.trigger)
		if len(opts) == 0 || ValidateOptions(opts) != nil {
			continue
		}
		decider := o.owner
		if o.byOpponent {
			decider = other(o.owner)
		}
		g.decision = &Decision{Decider: decider, ByOpponent: o.byOpponent, Card: o.card, Trigger: o.trigger, Options: slices.Clone(opts), Private: o.private, Step: o.step}
		g.decisionSrc = o.src
		g.decisionGrave = o.grave
		g.decisionZone = o.zone
		g.decisionEquip = o.equip
		c := o.card
		g.emit(Event{Player: decider, Type: EvDecision, Card: &c, Detail: "open", Trigger: o.trigger})
	}
	if len(g.offers) == 0 {
		g.offers = nil
	}
}

// ValidateOptions checks an option list: at most maxOptions, unique ids made of
// [a-z0-9_:-] and 1-maxOptionID long, labels 1-maxOptionLabel characters.
func ValidateOptions(opts []ChoiceOption) error {
	if len(opts) > maxOptions {
		return fmt.Errorf("%w: %d options, at most %d", ErrBadOptions, len(opts), maxOptions)
	}
	seen := make(map[string]bool, len(opts))
	for _, o := range opts {
		if !validOptionID(o.ID) {
			return fmt.Errorf("%w: id %q", ErrBadOptions, o.ID)
		}
		if seen[o.ID] {
			return fmt.Errorf("%w: duplicate id %q", ErrBadOptions, o.ID)
		}
		if o.Card != "" && !validOptionID(o.Card) {
			return fmt.Errorf("%w: card of %q", ErrBadOptions, o.ID)
		}
		seen[o.ID] = true
		if n := utf8.RuneCountInString(o.Label); n == 0 || n > maxOptionLabel || !utf8.ValidString(o.Label) {
			return fmt.Errorf("%w: label of %q", ErrBadOptions, o.ID)
		}
		if n := utf8.RuneCountInString(o.LabelEN); n == 0 || n > maxOptionLabel || !utf8.ValidString(o.LabelEN) {
			return fmt.Errorf("%w: label_en of %q", ErrBadOptions, o.ID)
		}
	}
	return nil
}

func validOptionID(id string) bool {
	if id == "" || len(id) > maxOptionID {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || strings.ContainsRune("_:-", r)) {
			return false
		}
	}
	return true
}

// choiceActions lists one choose action per option of the open decision.
func (g *Game) choiceActions() []Action {
	acts := make([]Action, 0, len(g.decision.Options))
	for _, o := range g.decision.Options {
		acts = append(acts, newAction("choose:"+o.ID, ActChoose))
	}
	return acts
}

// publicAnswer is the answer id as the public decision event carries it. A chain or third-summon
// window's hand answer drops its index (RUL-030): "hand", since the hand_trap event names the card, while the
// position it held stays hidden.
func publicAnswer(d *Decision, id string) string {
	if (d.Window == chainWindow || d.Window == ThirdSummonWindow) && strings.HasPrefix(id, "hand:") {
		return "hand"
	}
	return id
}

// answer applies the decider's choice: it logs it with the chosen option's label, runs the
// answer hook and closes the decision. Offers made by the answer hook, and by the triggers it
// raised, are the next steps: they go ahead of every offer already queued, in the order made.
func (g *Game) answer(actionID string) {
	d := g.decision
	id := strings.TrimPrefix(actionID, "choose:")
	label, labelEN := "", ""
	if i := slices.IndexFunc(d.Options, func(o ChoiceOption) bool { return o.ID == id }); i >= 0 {
		label, labelEN = d.Options[i].Label, d.Options[i].LabelEN
	}
	c := d.Card
	g.emit(Event{Player: d.Decider, Type: EvDecision, Card: &c, Detail: publicAnswer(d, id), Trigger: d.Trigger, Label: label, LabelEN: labelEN})
	if d.Window == chainWindow {
		g.answerChain(id)
		return
	}
	// Routed by its own Window, ahead of the attack path: it may open after an attack step (EFX-078).
	if d.Window == ThirdSummonWindow {
		g.answerThirdSummon(id)
		return
	}
	if d.Window == followWindow {
		g.answerFollow(id)
		return
	}
	if d.Window == purgeWindow {
		g.answerPurge(id)
		return
	}
	if g.pendingAttack != nil {
		switch d.Window {
		case redirectWindow:
			g.answerRedirect(id)
		case deflectWindow:
			g.answerDeflect(id)
		case summonSourceWindow:
			g.answerSummonSource(id)
		case placeWindow:
			g.answerTrapPlace(id)
		default:
			g.answerTrap(id)
		}
		return
	}
	if g.pendingSummon != nil {
		g.answerSummonTrap(id)
		return
	}
	if g.pendingBattleDestroy != nil {
		g.answerBattleDestroyTrap(id)
		return
	}
	if d.Window == placeWindow && g.decisionPlace != nil {
		g.answerPlace(id)
		return
	}
	if g.effects != nil {
		g.held = append(g.held, g.offers)
		g.offers = nil
		owner := d.Decider
		if d.ByOpponent {
			owner = other(d.Decider) // the card's owner; its opponent answered (EFX-081)
		}
		g.effects.OnChoice(effectAPI{g: g, hook: hookChoice, owner: owner, card: d.Card, trigger: d.Trigger, step: d.Step, private: d.Private, src: g.decisionSrc, grave: g.decisionGrave, zone: g.decisionZone, equip: g.decisionEquip}, owner, d.Card, d.Trigger, id)
		// The triggers the answer hook raised resolve first (a hook finishes before them), and the
		// offers they make still go ahead of the older queued ones, held meanwhile on g.held so the
		// reveal end and the Dưới mộ marks still see them.
		g.then(stepCheckpoint, (*Game).restoreHeld)
	}
	g.decision = nil
	g.decisionSrc = nil
	g.decisionGrave = nil
	g.decisionZone = nil
	g.decisionEquip = nil
}

// restoreHeld puts the offers the last answer set aside back behind the ones queued since.
func (g *Game) restoreHeld() {
	n := len(g.held) - 1
	if n < 0 {
		return
	}
	g.offers = append(g.offers, g.held[n]...)
	g.held = g.held[:n]
	if n == 0 {
		g.held = nil
	}
}

// viewDecision returns a deep copy of the open decision as seat sees it, or nil. A private
// decision shows its options to the decider only; the other seat gets an empty list.
func (g *Game) viewDecision(seat PlayerID) *Decision {
	if g.decision == nil {
		return nil
	}
	d := *g.decision
	if d.Private && seat != d.Decider {
		d.Options = []ChoiceOption{}
	} else {
		d.Options = slices.Clone(d.Options)
	}
	return &d
}
