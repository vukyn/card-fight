package engine

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestChoiceOptionLabelEN: label_en is required and follows label's length rule.
func TestChoiceOptionLabelEN(t *testing.T) {
	if err := ValidateOptions([]ChoiceOption{{ID: "a", Label: "Ex"}}); err == nil {
		t.Fatal("a missing label_en was accepted")
	}
	if err := ValidateOptions([]ChoiceOption{{ID: "a", Label: "Ex", LabelEN: strings.Repeat("e", 60)}}); err != nil {
		t.Fatalf("60 chars: %v", err)
	}
	if err := ValidateOptions([]ChoiceOption{{ID: "a", Label: "Ex", LabelEN: strings.Repeat("e", 61)}}); err == nil {
		t.Fatal("61 chars accepted")
	}
	if err := ValidateOptions([]ChoiceOption{{ID: "a", Label: "Ex", LabelEN: "\xff"}}); err == nil {
		t.Fatal("invalid utf8 accepted")
	}
}

// TestAnswerEventCarriesLabelEN: the answer event carries both labels.
func TestAnswerEventCarriesLabelEN(t *testing.T) {
	f := &stepFake{opts: map[string][]ChoiceOption{"": {{ID: "x", Label: "Ê", LabelEN: "Ex"}}}}
	g := decisionGame(t, f, offer{owner: agent, card: Card{ID: "c", Name: "C"}, trigger: "destroyed"})
	for _, e := range mustApply(t, g, agent, "choose:x") {
		if e.Type == EvDecision {
			if e.Label != "Ê" || e.LabelEN != "Ex" {
				t.Fatalf("answer event %+v", e)
			}
			return
		}
	}
	t.Fatal("no answer event")
}

// TestAgentSeamSwapsLabels: the agent-facing strip reads English and drops the twin; the
// human views keep both.
func TestAgentSeamSwapsLabels(t *testing.T) {
	f := &stepFake{opts: map[string][]ChoiceOption{"": {{ID: "x", Label: "Ê", LabelEN: "Ex"}, {ID: "y", Label: "Why", LabelEN: "Why"}}}}
	g := decisionGame(t, f, offer{owner: agent, card: Card{ID: "c", Name: "C"}, trigger: "destroyed"})
	human := g.View(agent).Decision
	if human.Options[0].Label != "Ê" || human.Options[0].LabelEN != "Ex" {
		t.Fatalf("human view %+v", human.Options)
	}
	v := StripPrinting(g.View(agent))
	if o := v.Decision.Options; o[0].Label != "Ex" || o[0].LabelEN != "" || o[1].Label != "Why" {
		t.Fatalf("agent view %+v", o)
	}
	if human.Options[0].Label != "Ê" {
		t.Fatal("strip mutated the source view")
	}
	evs := StripPrintingEvents(mustApply(t, g, agent, "choose:x"))
	for _, e := range evs {
		if e.Type == EvDecision && e.Detail == "x" {
			if e.Label != "Ex" || e.LabelEN != "" {
				t.Fatalf("agent event %+v", e)
			}
			b, _ := json.Marshal(e)
			if strings.Contains(string(b), "label_en") || strings.Contains(string(b), "Ê") {
				t.Fatalf("agent json %s", b)
			}
			return
		}
	}
	t.Fatal("no answer event")
}

// TestPrivateDecisionLabelENHiddenFromOpponent (Review Focus 5): a private decision's twin
// never reaches the non-decider; the opponent's view holds no options at all.
func TestPrivateDecisionLabelENHiddenFromOpponent(t *testing.T) {
	f := &stepFake{opts: map[string][]ChoiceOption{
		"secret": {{ID: "x", Label: "Ê", LabelEN: "SecretEnglish"}},
	}}
	g := decisionGame(t, f, offer{owner: human, card: Card{ID: "c", Name: "C"}, trigger: "destroyed", step: "secret", private: true})
	for _, v := range []PlayerView{g.View(agent), StripPrinting(g.View(agent))} {
		b, _ := json.Marshal(v)
		if strings.Contains(string(b), "SecretEnglish") || strings.Contains(string(b), "label_en") {
			t.Fatalf("opponent json leaks the twin: %s", b)
		}
	}
}
