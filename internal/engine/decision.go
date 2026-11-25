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
}

// openNextDecision opens the next queued offer when no decision is open. An offer whose
// options are empty or invalid is dropped and the next one is tried; game over drops them all.
func (g *Game) openNextDecision() {
	for g.decision == nil && len(g.offers) > 0 {
		if g.over || g.effects == nil {
			g.offers = nil
			return
		}
		o := g.offers[0]
		g.offers = g.offers[1:]
		opts := g.effects.ChoiceOptions(effectAPI{g: g, hook: hookOptions, owner: o.owner, card: o.card, trigger: o.trigger}, o.owner, o.card, o.trigger)
		if len(opts) == 0 || ValidateOptions(opts) != nil {
			continue
		}
		g.decision = &Decision{Decider: o.owner, Card: o.card, Trigger: o.trigger, Options: slices.Clone(opts)}
		c := o.card
		g.emit(Event{Player: o.owner, Type: EvDecision, Card: &c, Detail: "open", Trigger: o.trigger})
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
		seen[o.ID] = true
		if n := utf8.RuneCountInString(o.Label); n == 0 || n > maxOptionLabel || !utf8.ValidString(o.Label) {
			return fmt.Errorf("%w: label of %q", ErrBadOptions, o.ID)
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

// answer applies the decider's choice: it logs it, runs the answer hook and closes the decision.
func (g *Game) answer(actionID string) {
	d := g.decision
	id := strings.TrimPrefix(actionID, "choose:")
	c := d.Card
	g.emit(Event{Player: d.Decider, Type: EvDecision, Card: &c, Detail: id, Trigger: d.Trigger})
	if g.effects != nil {
		g.effects.OnChoice(effectAPI{g: g, hook: hookChoice, owner: d.Decider, card: d.Card, trigger: d.Trigger}, d.Decider, d.Card, d.Trigger, id)
	}
	g.decision = nil
}

// viewDecision returns a deep copy of the open decision, or nil.
func (g *Game) viewDecision() *Decision {
	if g.decision == nil {
		return nil
	}
	d := *g.decision
	d.Options = slices.Clone(d.Options)
	return &d
}
