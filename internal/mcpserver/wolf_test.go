package mcpserver

import (
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
	"github.com/vukyn/card-fight/internal/match"
)

// wolfPupGame opens a Wolf Pup decision. The pup owner (seat 0 when humanOwns, else seat 1)
// has an all-pup deck; the other seat has a Bruiser deck and destroys the pup in battle.
func wolfPupGame(t *testing.T, humanOwns bool) (*match.Match, *mcp.ClientSession) {
	t.Helper()
	pool, meta, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	runner, err := effects.Load("../../data/cards/effects", meta, tokens)
	if err != nil {
		t.Fatal(err)
	}
	pups := slices.Repeat([]engine.Card{pool["wolf_pup"]}, engine.DefaultRuleset().DeckMax)
	bruisers := slices.Repeat([]engine.Card{{ID: "bruiser", Name: "Bruiser", ATK: 9, DEF: 9}}, len(pups))
	decks := [2][]engine.Card{pups, bruisers}
	owner := engine.PlayerID(0)
	if !humanOwns {
		decks = [2][]engine.Card{bruisers, pups}
		owner = 1
	}
	for seed := int64(1); seed < 200; seed++ {
		g, err := engine.New(engine.DefaultRuleset(), decks, seed, engine.WithEffects(runner))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		do := func(seat engine.PlayerID, id string) {
			t.Helper()
			if _, err := applySkip(g, seat, id); err != nil {
				t.Fatalf("apply %d %s: %v", seat, id, err)
			}
		}
		endTurn := func(seat engine.PlayerID) {
			t.Helper()
			do(seat, "end_turn")
			for _, a := range g.LegalActions(seat) {
				if a.ID == "discard:0" {
					do(seat, "discard:0")
					break
				}
			}
		}
		// the first seat summons its card and passes, the second summons its card, then
		// whoever holds the Bruiser attacks the pup.
		if owner == 0 {
			do(0, "summon:0:0:attack")
			endTurn(0)
			do(1, "summon:0:0:attack")
			do(1, "to_battle")
			do(1, "attack:0:0")
		} else {
			do(0, "summon:0:0:attack")
			endTurn(0)
			do(1, "summon:0:0:attack")
			endTurn(1)
			do(0, "to_battle")
			do(0, "attack:0:0")
		}
		m, cs, _ := connect(t, g)
		return m, cs
	}
	t.Fatal("no seed with seat 0 first")
	return nil, nil
}

// wolfLeaks are strings that exist only in the pup owner's private options.
var wolfLeaks = []string{"Tấn công, ô", "Phòng thủ, ô", "Bỏ qua", "choose:"}

// TestWolfPupPrivateStepNoLeak: while the human's Wolf Pup step is open, no MCP result for the
// agent seat names the human's option labels or choose ids (they would reveal whether the deck
// still holds a pup); the decision shows as private with no options.
func TestWolfPupPrivateStepNoLeak(t *testing.T) {
	m, cs := wolfPupGame(t, true)
	hv, _ := m.View(0)
	if hv.Decision == nil || !hv.Decision.Private || hv.Decision.Decider != 0 || len(hv.Decision.Options) == 0 {
		t.Fatalf("decision %+v, want the human's private step with options", hv.Decision)
	}
	for _, tool := range []string{"get_state", "legal_actions", "get_history"} {
		var args map[string]any
		if tool == "get_history" {
			args = map[string]any{"since_turn": 0}
		}
		txt, _ := call(t, cs, tool, args)
		for _, s := range wolfLeaks {
			if strings.Contains(txt, s) {
				t.Errorf("%s names %q during the human's private step: %s", tool, s, txt)
			}
		}
	}
	state, _ := call(t, cs, "get_state", nil)
	if !strings.Contains(state, `"options":[]`) || !strings.Contains(state, `"private":true`) {
		t.Errorf("get_state lacks private decision with empty options: %s", state)
	}
}

// TestWolfPupAgentSeesOwnPrivateStep: the reverse. The agent's own pup opens a private step
// whose options only the agent sees, and its legal actions carry the choices.
func TestWolfPupAgentSeesOwnPrivateStep(t *testing.T) {
	m, cs := wolfPupGame(t, false)
	hv, _ := m.View(0)
	if hv.Decision == nil || !hv.Decision.Private || hv.Decision.Decider != 1 || len(hv.Decision.Options) != 0 {
		t.Fatalf("human view decision %+v, want private, decider 1, no options", hv.Decision)
	}
	state, _ := call(t, cs, "get_state", nil)
	legal, _ := call(t, cs, "legal_actions", nil)
	for _, want := range []string{"Summon Wolf Pup from deck", "Skip"} {
		if !strings.Contains(state, want) {
			t.Errorf("agent get_state lacks its own option %q: %s", want, state)
		}
	}
	if !strings.Contains(legal, "choose:summon") || !strings.Contains(legal, "choose:skip") {
		t.Errorf("agent legal_actions lack its choices: %s", legal)
	}
}

// TestRecallHandIdxHiddenFromAgent: the human's Thu hồi card returns to a random hand position;
// no MCP result for the agent seat carries that index, though the return itself stays public.
func TestRecallHandIdxHiddenFromAgent(t *testing.T) {
	recaller := engine.Card{ID: "assassin", Name: "Assassin", ATK: 5, DEF: 2, Recall: true}
	size := engine.DefaultRuleset().DeckMax
	decks := [2][]engine.Card{slices.Repeat([]engine.Card{recaller}, size), slices.Repeat([]engine.Card{recaller}, size)}
	for seed := int64(1); seed < 200; seed++ {
		g, err := engine.New(engine.DefaultRuleset(), decks, seed)
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		do := func(seat engine.PlayerID, id string) {
			t.Helper()
			if _, err := applySkip(g, seat, id); err != nil {
				t.Fatalf("apply %d %s: %v", seat, id, err)
			}
		}
		pass := func(seat engine.PlayerID) {
			t.Helper()
			do(seat, "end_turn")
			for _, a := range g.LegalActions(seat) {
				if a.ID == "discard:0" {
					do(seat, "discard:0")
					break
				}
			}
		}
		do(0, "summon:0:0:attack")
		pass(0)
		pass(1)
		do(0, "to_battle")
		do(0, "attack:0:direct")
		m, cs, _ := connect(t, g)
		hv, _ := m.View(0)
		returned := false
		for _, e := range g.Log() {
			if e.Type == engine.EvReturn && e.HandIdx != nil {
				returned = true
			}
		}
		if !returned || hv.Me.Hand == nil {
			t.Fatal("setup: no return event with hand_idx in the engine log")
		}
		for _, tool := range []string{"get_state", "get_history"} {
			var args map[string]any
			if tool == "get_history" {
				args = map[string]any{"since_turn": 0}
			}
			txt, _ := call(t, cs, tool, args)
			if strings.Contains(txt, "hand_idx") {
				t.Errorf("%s leaks hand_idx: %s", tool, txt)
			}
			if tool == "get_history" && !strings.Contains(txt, `"return"`) {
				t.Errorf("get_history lost the public return event: %s", txt)
			}
		}
		return
	}
	t.Fatal("no seed with seat 0 first")
}
