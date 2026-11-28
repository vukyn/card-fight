package mcpserver

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/match"
)

// agentTurn is trapGame with the agent (seat 1, holding Ancient Oath and a Dragonling) to move.
func agentTurn(t *testing.T) (*engine.Game, *match.Match, *mcp.ClientSession) {
	t.Helper()
	g := trapGame(t, 1)
	m, cs, _ := connect(t, g)
	mustPlay(t, m, 0, "end_turn")
	return g, m, cs
}

type legalItem struct {
	ID      string `json:"id"`
	HandIdx int    `json:"hand_idx"`
	Card    string `json:"card"`
	Name    string `json:"name"`
}

// TestLegalNamesHandCard (AGT-011): every agent legal action with a hand index names that card;
// the others carry no card.
func TestLegalNamesHandCard(t *testing.T) {
	g, _, cs := agentTurn(t)
	txt, isErr := call(t, cs, "legal_actions", nil)
	if isErr {
		t.Fatal(txt)
	}
	var out struct {
		Legal []legalItem `json:"legal"`
	}
	if err := json.Unmarshal([]byte(txt), &out); err != nil {
		t.Fatal(err)
	}
	wall := handIdxOf(g, 1, "dragonling")
	var named, endTurn bool
	for _, a := range out.Legal {
		switch {
		case a.HandIdx == wall && strings.HasPrefix(a.ID, "summon:"):
			named = a.Card == "dragonling" && a.Name == "Dragonling"
		case a.ID == "end_turn":
			endTurn = a.Card == "" && a.Name == ""
		case a.HandIdx < 0 && a.Card != "":
			t.Errorf("%s names a card without a hand index", a.ID)
		}
	}
	if !named || !endTurn {
		t.Fatalf("named %v end_turn clean %v in %s", named, endTurn, txt)
	}
}

// TestHumanLegalHasNoCardField: the human's legal actions are untouched (no card key).
func TestHumanLegalHasNoCardField(t *testing.T) {
	g := trapGame(t, 1)
	m, _, _ := connect(t, g)
	_, legal := m.View(m.Human)
	b, _ := json.Marshal(legal)
	if len(legal) == 0 || strings.Contains(string(b), `"card"`) {
		t.Fatalf("human legal %s", b)
	}
}

// TestPlayCardGuardRefusesMismatch (AGT-011): play with a card that is not the hand card at the
// action's index is refused, names the right ids for that card, and changes nothing.
func TestPlayCardGuardRefusesMismatch(t *testing.T) {
	g, _, cs := agentTurn(t)
	wall, oath := handIdxOf(g, 1, "dragonling"), handIdxOf(g, 1, "ancient_oath")
	txt, isErr := call(t, cs, "play", map[string]any{"action_id": "summon:" + itoa(wall) + ":0:defense", "reason": "r", "card": "ancient_oath"})
	if !isErr || !strings.Contains(txt, "ancient_oath") || !strings.Contains(txt, "set:"+itoa(oath)) {
		t.Fatalf("isErr %v text %s", isErr, txt)
	}
	if handIdxOf(g, 1, "dragonling") != wall || g.View(1).Me.Field[0] != nil {
		t.Fatal("the refused play changed the game")
	}
	// The agent panel shows only the part before " Legal:" (errorSummary): it must name no
	// hand card, since the human reads it.
	shown := strings.SplitN(txt, " Legal:", 2)[0]
	for _, hidden := range []string{"dragonling", "Dragonling", "ancient_oath", "Ancient Oath"} {
		if strings.Contains(shown, hidden) {
			t.Fatalf("the panel part %q names %s", shown, hidden)
		}
	}
}

func TestPlayCardGuardMatchPlays(t *testing.T) {
	g, _, cs := agentTurn(t)
	wall := handIdxOf(g, 1, "dragonling")
	if txt, isErr := call(t, cs, "play", map[string]any{"action_id": "summon:" + itoa(wall) + ":0:defense", "reason": "r", "card": "dragonling"}); isErr {
		t.Fatal(txt)
	}
	if u := g.View(1).Me.Field[0]; u == nil || u.Card.ID != "dragonling" {
		t.Fatalf("slot 0 %+v", u)
	}
}

// TestPlayCardGuardIgnoredWithoutHandIdx: an action with no hand index ignores card.
func TestPlayCardGuardIgnoredWithoutHandIdx(t *testing.T) {
	_, _, cs := agentTurn(t)
	if txt, isErr := call(t, cs, "play", map[string]any{"action_id": "end_turn", "reason": "r", "card": "x"}); isErr {
		t.Fatal(txt)
	}
}
