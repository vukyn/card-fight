package match

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// twinMatch is the agent's Main 1 with a Vine Trap in hand while the human's "Vine Trap" twin
// (another card with the same name) is public on the field; v is the agent's Vine Trap hand index.
func twinMatch(t *testing.T) (m *Match, v int) {
	t.Helper()
	twin := engine.Card{ID: "vine_twin", Name: "Vine Trap", ATK: 1, DEF: 1}
	rules := engine.DefaultRuleset()
	rules.StartHand, rules.MaxHand, rules.DeckMin, rules.DeckMax = 5, 7, 8, 8
	human := []engine.Card{twin, twin, twin, twin, maskPad, maskPad, maskPad, maskPad}
	agent := []engine.Card{maskVine, maskVine, maskVine, maskPad, maskPad, maskPad, maskPad, maskPad}
	for seed := int64(1); seed < 3000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{slices.Clone(human), slices.Clone(agent)}, seed)
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		m, err := New("m-twin-item", g, 0, filepath.Join(t.TempDir(), "run"))
		if err != nil {
			t.Fatal(err)
		}
		w := handIdx(m, 0, "vine_twin")
		if w < 0 {
			m.Close()
			continue
		}
		mustPlay(t, m, 0, "summon:"+itoa(w)+":0:attack")
		mustPlay(t, m, 0, "end_turn")
		if v = handIdx(m, m.Agent, "vine_trap"); v < 0 {
			m.Close()
			continue
		}
		t.Cleanup(func() { m.Close() })
		return m, v
	}
	t.Fatal("no seed deals the scenario")
	return nil, 0
}

func lastAgentItem(m *Match) string {
	items := kindUpdates(m, "agent")
	return string(items[len(items)-1].Agent)
}

// AGT-014: the panel item of a set: tool_use names the card being set; a public copy of that
// name must not unmask it, before the set applies or after, while the card stays hidden.
func TestSetItemMaskedWithPublicCopy(t *testing.T) {
	for name, set := range map[string]func(v int) SetCard{
		"by card guard": func(int) SetCard { return SetCard{ID: "vine_trap", Hand: -1} },
		"by hand index": func(v int) SetCard { return SetCard{Hand: v} },
	} {
		t.Run(name, func(t *testing.T) {
			m, v := twinMatch(t)
			m.PublishAgentMasked(func(mask func(string) string) any { return mask("úp Vine Trap") }, set(v))
			if got := lastAgentItem(m); got != `"úp [lá ẩn]"` {
				t.Fatalf("before the set: %s", got)
			}
			if _, err := m.Play(m.Agent, "set:"+itoa(v), "úp"); err != nil {
				t.Fatal(err)
			}
			mustPlay(t, m, m.Agent, "end_turn")
			if got := lastAgentItem(m); got != `"úp [lá ẩn]"` {
				t.Fatalf("after the set: %s", got)
			}
		})
	}
}

// Without a set card the public twin keeps the name readable: the rule only forces what a set: sets.
func TestPlainItemKeepsPublicName(t *testing.T) {
	m, _ := twinMatch(t)
	m.PublishAgentMasked(func(mask func(string) string) any { return mask("Vine Trap đẹp") })
	if got := lastAgentItem(m); got != `"Vine Trap đẹp"` {
		t.Fatalf("plain item: %s", got)
	}
}
