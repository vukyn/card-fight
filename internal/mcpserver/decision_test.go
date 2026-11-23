package mcpserver

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/match"
)

const slimeText = "Khi bị phá: có thể triệu hồi 1 Slime con (ATK 1 / DEF 1) vào ô trống, tư thế tùy chọn."

// slimeDecks returns a match with the real Slime script: slimeSeat's deck is Slimes, the
// other seat's is Ogres. Every card has its own plain name (JSON escapes "<" and ">",
// which would hide a leak from strings.Contains) and a printing.
func slimeDecks(t *testing.T, slimeSeat engine.PlayerID, agentFirst bool) (*match.Match, *mcp.ClientSession) {
	t.Helper()
	runner, err := effects.Load("../../data/cards/effects", map[string]cards.CardMeta{
		"slime": {Effect: &cards.Effect{Script: "slime.lua", Text: slimeText, Trigger: cards.TriggerDestroyed}},
	}, realTokens(t))
	if err != nil {
		t.Fatal(err)
	}
	rs := engine.Ruleset{StartHP: 30, StartHand: 2, MaxField: 3, DeckSize: 8, MaxHand: 5, SummonedCanAttack: true}
	var decks [2][]engine.Card
	for p := range 2 {
		prefix := map[int]string{0: "HumanSecret", 1: "AgentCard"}[p]
		decks[p] = make([]engine.Card, rs.DeckSize)
		for i := range decks[p] {
			c := engine.Card{ID: "ogre", Name: fmt.Sprintf("%s%02d", prefix, i), ATK: 5, DEF: 5, Printing: "foil"}
			if engine.PlayerID(p) == slimeSeat {
				c = engine.Card{ID: "slime", Name: fmt.Sprintf("%s%02d", prefix, i), ATK: 1, DEF: 2, Text: slimeText, Trigger: "destroyed", Printing: "foil"}
			}
			decks[p][i] = c
		}
	}
	m, cs, _ := setupGame(t, rs, decks, agentFirst, engine.WithEffects(runner))
	return m, cs
}

func playMCP(t *testing.T, cs *mcp.ClientSession, id string) string {
	t.Helper()
	txt, isErr := call(t, cs, "play", map[string]any{"action_id": id, "reason": "r"})
	if isErr {
		t.Fatalf("play %s: %s", id, txt)
	}
	return txt
}

// agentDecides: the agent (first) summons a Slime; the human destroys it on its turn, so
// the agent must decide during the human's turn.
func agentDecides(t *testing.T) (*match.Match, *mcp.ClientSession) {
	t.Helper()
	m, cs := slimeDecks(t, 1, true)
	playMCP(t, cs, "summon:0:0:attack")
	playMCP(t, cs, "end_turn")
	mustPlay(t, m, 0, "summon:0:0:attack")
	mustPlay(t, m, 0, "to_battle")
	mustPlay(t, m, 0, "attack:0:0")
	return m, cs
}

// humanDecides: the human (first) summons a Slime; the agent destroys it on its own turn,
// so the human must decide during the agent's turn.
func humanDecides(t *testing.T) (*match.Match, *mcp.ClientSession, string) {
	t.Helper()
	m, cs := slimeDecks(t, 0, false)
	mustPlay(t, m, 0, "summon:0:0:attack")
	mustPlay(t, m, 0, "end_turn")
	call(t, cs, "wait_for_my_turn", nil)
	playMCP(t, cs, "summon:0:0:attack")
	playMCP(t, cs, "to_battle")
	return m, cs, playMCP(t, cs, "attack:0:0")
}

type decisionOut struct {
	Status   string           `json:"status"`
	Legal    []engine.Action  `json:"legal"`
	Decision *engine.Decision `json:"decision"`
	View     struct {
		Decision *engine.Decision `json:"decision"`
	} `json:"view"`
}

func decode(t *testing.T, label, txt string) decisionOut {
	t.Helper()
	var out decisionOut
	if err := json.Unmarshal([]byte(txt), &out); err != nil {
		t.Fatalf("%s: %v: %s", label, err, txt)
	}
	return out
}

func TestDecisionInToolResults(t *testing.T) {
	_, cs := agentDecides(t)
	check := func(label, txt string, wantStatus bool) {
		t.Helper()
		out := decode(t, label, txt)
		if wantStatus && out.Status != "your_turn" {
			t.Fatalf("%s status %q, want your_turn during the human's turn", label, out.Status)
		}
		d := out.Decision
		if d == nil || d.Decider != 1 || d.Card.ID != "slime" || len(d.Options) != 7 || d.Options[6] != (engine.ChoiceOption{ID: "skip", Label: "Bỏ qua"}) {
			t.Fatalf("%s decision %+v", label, d)
		}
		if len(out.Legal) != 7 || out.Legal[0].ID != "choose:attack:0" {
			t.Fatalf("%s legal %+v, want only the choices", label, out.Legal)
		}
		if strings.Contains(txt, "printing") || strings.Contains(txt, "foil") {
			t.Fatalf("%s leaks a printing: %s", label, txt)
		}
	}
	txt, _ := call(t, cs, "wait_for_my_turn", nil)
	check("wait", txt, true)
	txt, _ = call(t, cs, "get_state", nil)
	check("get_state", txt, false)
	txt, _ = call(t, cs, "legal_actions", nil)
	check("legal_actions", txt, false)
}

func TestPlayChooseOverMCP(t *testing.T) {
	m, cs := agentDecides(t)
	if _, err := m.Play(0, "end_battle", "r"); !errors.Is(err, engine.ErrNotYourTurn) {
		t.Fatalf("human (turn player) play during the agent's decision: %v, want ErrNotYourTurn", err)
	}
	txt := playMCP(t, cs, "choose:defense:1")
	if !strings.Contains(txt, `"type":"decision"`) || !strings.Contains(txt, `"detail":"defense:1"`) {
		t.Fatalf("play result lacks the answer: %s", txt)
	}
	v, _ := m.View(1)
	u := v.Me.Field[1]
	if u == nil || !u.Card.Token || u.Card.ID != "slime_token" || u.Stance != engine.StanceDefense {
		t.Fatalf("agent slot 1 = %+v", u)
	}
	state, _ := call(t, cs, "get_state", nil)
	if out := decode(t, "get_state", state); out.Decision != nil || out.View.Decision != nil || len(out.Legal) != 0 {
		t.Fatalf("after the answer: %s", state)
	}
	if hv, legal := m.View(0); hv.Decision != nil || len(legal) == 0 {
		t.Fatal("the human's turn did not resume")
	}
}

// TestDecisionNoHandLeak: while a decision is open, for either decider, no MCP result names
// a card in the human's hand.
func TestDecisionNoHandLeak(t *testing.T) {
	for _, tc := range []struct {
		name string
		// wait: the agent must act, so wait_for_my_turn returns at once. While the human
		// decides it would block for maxWait; match.TestAgentWaitsWhileHumanDecides covers
		// that result, which is built by the same code.
		wait  bool
		setup func(t *testing.T) (*match.Match, *mcp.ClientSession, []string)
	}{
		{"agent decides", true, func(t *testing.T) (*match.Match, *mcp.ClientSession, []string) {
			m, cs := agentDecides(t)
			return m, cs, nil
		}},
		{"human decides", false, func(t *testing.T) (*match.Match, *mcp.ClientSession, []string) {
			m, cs, attack := humanDecides(t)
			if out := decode(t, "play", attack); len(out.Legal) != 0 {
				t.Fatalf("agent legal after its attack %+v, want none while the human decides", out.Legal)
			}
			// The agent's play during the human's decision is refused.
			refused, isErr := call(t, cs, "play", map[string]any{"action_id": "end_turn", "reason": "r"})
			if !isErr {
				t.Fatalf("agent end_turn during the human's decision went through: %s", refused)
			}
			return m, cs, []string{attack, refused}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, cs, extra := tc.setup(t)
			hv, _ := m.View(0)
			if len(hv.Me.Hand) == 0 || hv.Decision == nil {
				t.Fatalf("hand %d, decision %+v: test vacuous", len(hv.Me.Hand), hv.Decision)
			}
			results := map[string]string{}
			for i, txt := range extra {
				results[fmt.Sprintf("extra%d", i)] = txt
			}
			tools := []string{"get_state", "legal_actions"}
			if tc.wait {
				tools = append(tools, "wait_for_my_turn")
			}
			for _, tool := range tools {
				results[tool], _ = call(t, cs, tool, nil)
			}
			results["history"], _ = call(t, cs, "get_history", map[string]any{"since_turn": 0})
			if !strings.Contains(results["get_state"], hv.Decision.Card.Name) {
				t.Fatalf("the decision's public card %q is missing; the name check would be vacuous", hv.Decision.Card.Name)
			}
			for label, txt := range results {
				for _, c := range hv.Me.Hand {
					if strings.Contains(txt, c.Name) {
						t.Errorf("%s leaks the human's hand card %s", label, c.Name)
					}
				}
			}
		})
	}
}

// TestPlayCarriesOpponentDecision: when the agent's own play makes the human decide, the
// result carries the public decision and tells the agent to wait; a play refused during
// that decision says the same.
func TestPlayCarriesOpponentDecision(t *testing.T) {
	_, cs, txt := humanDecides(t)
	var out struct {
		Legal    []engine.Action  `json:"legal"`
		Hint     string           `json:"hint"`
		Decision *engine.Decision `json:"decision"`
	}
	if err := json.Unmarshal([]byte(txt), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Legal) != 0 || out.Decision == nil || out.Decision.Decider != 0 || !strings.Contains(out.Hint, "wait_for_my_turn") {
		t.Fatalf("play result: %s", txt)
	}
	refused, isErr := call(t, cs, "play", map[string]any{"action_id": "end_turn", "reason": "r"})
	if !isErr || !strings.Contains(refused, "wait_for_my_turn") {
		t.Fatalf("refused play: %v %s", isErr, refused)
	}
}

// realTokens are the shipped tokens, so the real slime script can summon.
func realTokens(t *testing.T) map[string]cards.Token {
	t.Helper()
	_, _, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	return tokens
}
