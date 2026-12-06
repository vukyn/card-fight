package mcpserver

import (
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// brickWallGame deals the human (seat 0) Brick Wall, a wall and a Brick House Pig in its opening hand
// and the agent (seat 1) the raider; human first.
func brickWallGame(t *testing.T) *engine.Game {
	t.Helper()
	pool, meta, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	runner, err := effects.Load("../../data/cards/effects", meta, tokens)
	if err != nil {
		t.Fatal(err)
	}
	rs := engine.DefaultRuleset()
	rs.StartHand = 9
	rs.MaxHand = 12
	rs.DeckMin, rs.DeckMax = 14, 14
	pad := func(d []engine.Card) []engine.Card {
		for len(d) < 14 {
			d = append(d, engine.Card{ID: "twig", Name: "Twig", ATK: 1, DEF: 1})
		}
		return d
	}
	decks := [2][]engine.Card{pad([]engine.Card{pool["brick_wall"], trapWall, pool["brick_house_pig"]}), pad([]engine.Card{trapRaider})}
	has := func(g *engine.Game, p engine.PlayerID, id string) bool {
		return slices.ContainsFunc(g.View(p).Me.Hand, func(c engine.Card) bool { return c.ID == id })
	}
	for seed := int64(1); seed < 5000; seed++ {
		g, err := engine.New(rs, decks, seed, engine.WithEffects(runner))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() == 0 && has(g, 0, "brick_wall") && has(g, 0, "dragonling") && has(g, 0, "brick_house_pig") && has(g, 1, "raider") {
			return g
		}
	}
	t.Fatal("no seed deals the scenario")
	return nil
}

// TestBrickWallSourceStepNoLeakToAgent: the human sets Brick Wall holding a Brick House Pig; the agent
// attacks. Through the trap window and the private source step the agent's tools never name the wall
// or the pig, and the agent sees the step as a private decision with no options.
func TestBrickWallSourceStepNoLeakToAgent(t *testing.T) {
	g := brickWallGame(t)
	m, cs, _ := connect(t, g)
	secrets := []string{"brick_wall", "Brick Wall", "brick_house_pig", "Brick House Pig"}
	sweep := func(when string) {
		t.Helper()
		for _, tool := range []string{"get_state", "legal_actions", "get_history"} {
			var args map[string]any
			if tool == "get_history" {
				args = map[string]any{"since_turn": 0}
			}
			txt, isErr := call(t, cs, tool, args)
			if isErr {
				t.Fatalf("%s %s returned an error result: %s", when, tool, txt)
			}
			for _, s := range secrets {
				if strings.Contains(txt, s) {
					t.Errorf("%s %s names %q: %s", when, tool, s, txt)
				}
			}
		}
	}
	playSeat(t, m, g, 0, "dragonling", "summon:%d:0:defense")
	playSeat(t, m, g, 0, "brick_wall", "set:%d")
	mustPlay(t, m, 0, "end_turn")
	sweep("after set")
	// The agent summons the raider and attacks the dragonling through the MCP tools.
	i := handIdxOf(g, 1, "raider")
	for _, id := range []string{"summon:" + itoa(i) + ":0:attack", "to_battle", "attack:0:0"} {
		txt, isErr := call(t, cs, "play", map[string]any{"action_id": id, "reason": "r"})
		if isErr {
			t.Fatalf("%s refused: %s", id, txt)
		}
		for _, s := range secrets {
			if strings.Contains(txt, s) {
				t.Errorf("play %s names %q: %s", id, s, txt)
			}
		}
	}
	if d := g.View(0).Decision; d == nil || d.Window != "trap" {
		t.Fatalf("human decision %+v, want the trap window", d)
	}
	sweep("during the trap window")

	mustPlay(t, m, 0, "choose:trap:0")
	hd := g.View(0).Decision
	if hd == nil || !hd.Private || hd.Decider != 0 || len(hd.Options) == 0 {
		t.Fatalf("human decision %+v, want its private source step with options", hd)
	}
	av := g.View(1).Decision
	if av == nil || !av.Private || len(av.Options) != 0 {
		t.Fatalf("agent decision %+v, want the private step with options: []", av)
	}
	if len(g.LegalActions(1)) != 0 {
		t.Fatalf("the agent can act during the source step: %v", g.LegalActions(1))
	}
	// The fired trap is public by now; the pig, still in hand, is not.
	secrets = []string{`"id":"brick_house_pig"`, `"name":"Brick House Pig"`}
	sweep("during the source step")
	txt, isErr := call(t, cs, "get_state", nil)
	if isErr || !strings.Contains(txt, `"options":[]`) {
		t.Errorf("agent state lacks the empty private options: %s", txt)
	}
}
