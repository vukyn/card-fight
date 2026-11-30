package mcpserver

import (
	"fmt"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/vukyn/card-fight/internal/match"
)

// scanner reads every agent-facing result and reports a Vietnamese-only letter in it. The agent's own
// reason text is English here; HiddenMark is the one Vietnamese string allowed, and it must not appear.
type scanner struct {
	t  *testing.T
	cs *mcp.ClientSession
}

func (s scanner) check(when, tool, txt string) {
	s.t.Helper()
	if strings.Contains(txt, match.HiddenMark) {
		s.t.Errorf("%s %s holds the hidden mark: %s", when, tool, txt)
	}
	for _, hit := range vietnameseLines(txt) {
		s.t.Errorf("%s %s holds Vietnamese: %q", when, tool, hit)
	}
}

// sweep calls every read tool (wait_for_my_turn only when the agent holds the turn, so it returns at once).
func (s scanner) sweep(when string, waits bool) {
	s.t.Helper()
	tools := []string{"get_state", "legal_actions", "get_history"}
	if waits {
		tools = append(tools, "wait_for_my_turn")
	}
	for _, tool := range tools {
		var args map[string]any
		if tool == "get_history" {
			args = map[string]any{"since_turn": 0}
		}
		txt, isErr := call(s.t, s.cs, tool, args)
		if isErr {
			s.t.Fatalf("%s %s: %s", when, tool, txt)
		}
		s.check(when, tool, txt)
	}
}

// play sends the action, scans its result, then sweeps.
func (s scanner) play(id string) {
	s.t.Helper()
	s.check("play "+id, "play", playMCP(s.t, s.cs, id))
	s.sweep("after "+id, false)
}

// vietnameseLines returns the snippets of s around each Vietnamese-only letter.
func vietnameseLines(s string) []string {
	var hits []string
	for from := 0; from < len(s); {
		at := strings.IndexFunc(s[from:], isVietnameseLetter)
		if at < 0 {
			break
		}
		at += from
		hits = append(hits, s[max(0, at-40):min(len(s), at+40)])
		from = at + 1
		if len(hits) >= 5 {
			break
		}
	}
	return hits
}

// TestAgentFacingTextHasNoVietnamese (AGT-016): real matches through a placement, a trap window and a
// script choice whose label is Vietnamese for the human (Gust: "Iron Sword (của bạn)"); no agent-facing
// JSON (view, legal, play results, wait_for_my_turn, history) holds a Vietnamese letter.
func TestAgentFacingTextHasNoVietnamese(t *testing.T) {
	t.Run("placement", func(t *testing.T) {
		_, cs := agentDecides(t)
		s := scanner{t, cs}
		s.sweep("decision open", true)
		s.play("choose:summon")
		s.play("choose:slot:1")
		s.play("choose:attack")
		s.sweep("end", false)
	})

	t.Run("trap window", func(t *testing.T) {
		g := trapGame(t, 1)
		m, cs, _ := connect(t, g)
		s := scanner{t, cs}
		mustPlay(t, m, 0, "end_turn")
		s.play(fmt.Sprintf("summon:%d:0:defense", handIdxOf(g, 1, "dragonling")))
		s.play(fmt.Sprintf("set:%d", handIdxOf(g, 1, "ancient_oath")))
		s.play("end_turn")
		playSeat(t, m, g, 0, "raider", "summon:%d:0:attack")
		mustPlay(t, m, 0, "to_battle")
		mustPlay(t, m, 0, "attack:0:0")
		s.sweep("trap window open", true)
		s.play("choose:trap:0")
		s.sweep("after the trap", false)
	})

	t.Run("script choice", func(t *testing.T) {
		g := agentFieldSpellGame(t, "iron_sword", "gust")
		_, cs, _ := connect(t, g)
		s := scanner{t, cs}
		s.play(fmt.Sprintf("summon:%d:0:attack", agentHandIdx(g, "twig")))
		s.play(fmt.Sprintf("cast:%d:0", agentHandIdx(g, "iron_sword")))
		s.play(fmt.Sprintf("cast:%d", agentHandIdx(g, "gust")))
		s.sweep("gust decision open", true)
		if d := g.View(1).Decision; d == nil || !strings.Contains(d.Options[0].Label, "của bạn") {
			t.Fatalf("scenario lost its Vietnamese label: %+v", d)
		}
		s.play("choose:p1:0")
	})

	t.Run("game over", func(t *testing.T) {
		m, cs, _ := setup(t, true)
		toGameOver(t, m)
		scanner{t, cs}.sweep("game over", false)
	})
}
