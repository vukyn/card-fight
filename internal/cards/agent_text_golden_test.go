package cards

import (
	"encoding/json"
	"os"
	"sort"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

const agentTextGolden = "testdata/agent_text.golden.json"

type goldenEffect struct {
	Trigger string `json:"trigger"`
	Text    string `json:"text"`
}

type goldenCard struct {
	ID      string         `json:"id"`
	Name    string         `json:"name"`
	Effects []goldenEffect `json:"effects"`
	Text    string         `json:"text"`
}

type goldenLabel struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type goldenKeyword struct {
	ID         string        `json:"id"`
	Label      string        `json:"label"`
	Explain    string        `json:"explain"`
	Conditions []goldenLabel `json:"conditions"`
}

type agentTextSnapshot struct {
	Cards        []goldenCard    `json:"cards"`
	Keywords     []goldenKeyword `json:"keywords"`
	Factions     []goldenLabel   `json:"factions"`
	CounterKinds []goldenLabel   `json:"counter_kinds"`
}

// TestAgentTextUnchanged pins every card, keyword, faction and counter text the agent reads:
// the English labels and explains (AGT-016), since the agent reads English only.
// Regenerate with UPDATE_GOLDEN=1 only with the owner's approval.
func TestAgentTextUnchanged(t *testing.T) {
	pool, _, _, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}

	snapshot := agentTextSnapshot{
		Cards:        []goldenCard{},
		Keywords:     []goldenKeyword{},
		Factions:     []goldenLabel{},
		CounterKinds: []goldenLabel{},
	}
	for _, card := range pool {
		effects := []goldenEffect{}
		for _, effect := range card.Effects {
			effects = append(effects, goldenEffect{Trigger: effect.Trigger, Text: effect.Text})
		}
		snapshot.Cards = append(snapshot.Cards, goldenCard{ID: card.ID, Name: card.Name, Effects: effects, Text: card.Text})
	}
	sort.Slice(snapshot.Cards, func(i, j int) bool { return snapshot.Cards[i].ID < snapshot.Cards[j].ID })

	for _, keyword := range Keywords() {
		conditions := []goldenLabel{}
		for _, condition := range keyword.Conditions {
			conditions = append(conditions, goldenLabel{ID: condition.ID, Label: condition.LabelEN})
		}
		snapshot.Keywords = append(snapshot.Keywords, goldenKeyword{ID: keyword.ID, Label: keyword.LabelEN, Explain: keyword.ExplainEN, Conditions: conditions})
	}
	for _, faction := range engine.Factions {
		snapshot.Factions = append(snapshot.Factions, goldenLabel{ID: faction.ID, Label: faction.LabelEN})
	}
	for _, kind := range engine.CounterKinds {
		snapshot.CounterKinds = append(snapshot.CounterKinds, goldenLabel{ID: kind.ID, Label: kind.LabelEN})
	}

	got, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')

	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(agentTextGolden, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(agentTextGolden)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("agent-visible text changed; golden %s differs (regenerate only with owner approval)", agentTextGolden)
	}
}
