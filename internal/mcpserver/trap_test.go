package mcpserver

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
	"github.com/vukyn/card-fight/internal/match"
)

var (
	trapWall   = engine.Card{ID: "dragonling", Name: "Dragonling", ATK: 1, DEF: 3, Faction: "dragon"}
	trapRaider = engine.Card{ID: "raider", Name: "Raider", ATK: 4, DEF: 1}
)

// trapGame deals seat 0 (human) and seat 1 (agent) a 14-card deck with the shipped Ancient Oath
// and a Dragon wall on the owner's side and the raider on the other; human first, every named
// card in its owner's opening hand.
func trapGame(t *testing.T, oathSeat engine.PlayerID, extra ...string) *engine.Game {
	t.Helper()
	return trapGameWith(t, "ancient_oath", oathSeat, extra...)
}

// trapGameWith is trapGame with the trap trapID in place of Ancient Oath (EFX-054: Vine Trap).
func trapGameWith(t *testing.T, trapID string, oathSeat engine.PlayerID, extra ...string) *engine.Game {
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
	mk := func(own bool) []engine.Card {
		d := []engine.Card{trapRaider}
		if own {
			d = []engine.Card{pool[trapID], trapWall}
		} else {
			for _, id := range extra {
				d = append(d, pool[id])
			}
		}
		for len(d) < 14 {
			d = append(d, engine.Card{ID: "twig", Name: "Twig", ATK: 1, DEF: 1})
		}
		return d
	}
	decks := [2][]engine.Card{mk(oathSeat == 0), mk(oathSeat == 1)}
	has := func(g *engine.Game, p engine.PlayerID, id string) bool {
		return slices.ContainsFunc(g.View(p).Me.Hand, func(c engine.Card) bool { return c.ID == id })
	}
	for seed := int64(1); seed < 5000; seed++ {
		g, err := engine.New(rs, decks, seed, engine.WithEffects(runner))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		other := 1 - oathSeat
		if g.Current() == 0 && has(g, oathSeat, trapID) && has(g, oathSeat, "dragonling") && has(g, other, "raider") && !slices.ContainsFunc(extra, func(id string) bool { return !has(g, other, id) }) {
			return g
		}
	}
	t.Fatal("no seed deals the scenario")
	return nil
}

func handIdxOf(g *engine.Game, p engine.PlayerID, id string) int {
	return slices.IndexFunc(g.View(p).Me.Hand, func(c engine.Card) bool { return c.ID == id })
}

func playSeat(t *testing.T, m *match.Match, g *engine.Game, p engine.PlayerID, id, format string) {
	t.Helper()
	i := handIdxOf(g, p, id)
	if i < 0 {
		t.Fatalf("%s not in seat %d hand", id, p)
	}
	mustPlay(t, m, p, strings.Replace(format, "%d", itoa(i), 1))
}

func itoa(i int) string { return strconv.Itoa(i) }

// TestTrapFaceDownNoLeakToAgent: the human sets Ancient Oath; no agent tool result names it until it
// fires, and while the human decides the agent sees a private decision with no options and a blank card.
func TestTrapFaceDownNoLeakToAgent(t *testing.T) {
	g := trapGame(t, 0)
	m, cs, _ := connect(t, g)
	secrets := []string{"ancient_oath", "Ancient Oath"}
	sweep := func(when string, waits bool) {
		t.Helper()
		tools := []string{"get_state", "legal_actions", "get_history"}
		if waits {
			tools = append(tools, "wait_for_my_turn")
		}
		for _, tool := range tools {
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
					t.Errorf("%s %s names the face-down trap (%q): %s", when, tool, s, txt)
				}
			}
		}
	}
	playSeat(t, m, g, 0, "dragonling", "summon:%d:0:defense")
	playSeat(t, m, g, 0, "ancient_oath", "set:%d")
	sweep("after set", false)
	mustPlay(t, m, 0, "end_turn")
	sweep("after end_turn", true) // the agent holds the turn, so wait returns at once
	playSeat(t, m, g, 1, "raider", "summon:%d:0:attack")
	mustPlay(t, m, 1, "to_battle")
	txt, isErr := call(t, cs, "play", map[string]any{"action_id": "attack:0:0", "reason": "r"})
	if isErr {
		t.Fatalf("attack refused: %s", txt)
	}
	for _, s := range secrets {
		if strings.Contains(txt, s) {
			t.Errorf("play result names the trap (%q): %s", s, txt)
		}
	}
	if !strings.Contains(txt, `"options":[]`) || !strings.Contains(txt, `"private":true`) || !strings.Contains(txt, "wait_for_my_turn") {
		t.Errorf("agent's window view lacks private + empty options + hint: %s", txt)
	}
	hv := g.View(0)
	if hv.Decision == nil || hv.Decision.Window != "trap" || len(hv.Decision.Options) == 0 {
		t.Fatalf("human decision %+v", hv.Decision)
	}
	av := g.View(1).Decision
	if av == nil || av.Window != "trap" || len(av.Options) != 0 || av.Card.Name != "" || av.Card.ID != "" {
		t.Fatalf("agent sees decision %+v, want no options and a blank card", av)
	}
	sweep("during the window", false) // wait would block: the agent is not the decider
}

// TestAgentAnswersTrapWindowThroughMCP: the agent's set trap, the human attacks; wait_for_my_turn
// returns the window with trap:<z> / skip and play choose:trap:<z> resolves it.
func TestAgentAnswersTrapWindowThroughMCP(t *testing.T) {
	g := trapGame(t, 1)
	m, cs, _ := connect(t, g)
	mustPlay(t, m, 0, "end_turn")
	for _, a := range []struct{ id, f string }{{"dragonling", "summon:%d:0:defense"}, {"ancient_oath", "set:%d"}} {
		i := handIdxOf(g, 1, a.id)
		if txt, isErr := call(t, cs, "play", map[string]any{"action_id": strings.Replace(a.f, "%d", itoa(i), 1), "reason": "r"}); isErr {
			t.Fatalf("%s refused: %s", a.id, txt)
		}
	}
	if _, isErr := call(t, cs, "play", map[string]any{"action_id": "end_turn", "reason": "r"}); isErr {
		t.Fatal("end_turn refused")
	}
	playSeat(t, m, g, 0, "raider", "summon:%d:0:attack")
	mustPlay(t, m, 0, "to_battle")
	mustPlay(t, m, 0, "attack:0:0")

	txt, isErr := call(t, cs, "wait_for_my_turn", nil)
	if isErr {
		t.Fatal(txt)
	}
	var out struct {
		Status   string `json:"status"`
		Decision *struct {
			Window  string `json:"window"`
			Options []struct {
				ID string `json:"id"`
			} `json:"options"`
		} `json:"decision"`
		Legal []engine.Action `json:"legal"`
	}
	if err := json.Unmarshal([]byte(txt), &out); err != nil {
		t.Fatal(err)
	}
	if out.Status != "your_turn" || out.Decision == nil || out.Decision.Window != "trap" {
		t.Fatalf("wait result: %s", txt)
	}
	var ids []string
	for _, o := range out.Decision.Options {
		ids = append(ids, o.ID)
	}
	if !slices.Equal(ids, []string{"trap:0", "skip"}) {
		t.Fatalf("options %v", ids)
	}
	if txt, isErr := call(t, cs, "play", map[string]any{"action_id": "choose:trap:0", "reason": "oath"}); isErr {
		t.Fatalf("choose refused: %s", txt)
	}
	if g.View(1).Decision != nil || g.View(1).Me.Field[0] == nil {
		t.Fatalf("window still open or the dragon fell: %+v", g.View(1).Decision)
	}
}

// TestPlayDescriptionMentionsSet: the play tool names set and the trap window answers.
func TestPlayDescriptionMentionsSet(t *testing.T) {
	_, cs, _ := setup(t, true)
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range res.Tools {
		if tool.Name == "play" {
			for _, want := range []string{"set:<hand>", "choose:trap:<slot>", "choose:skip", "wait_for_my_turn", "ally_battle_destroyed"} {
				if !strings.Contains(tool.Description, want) {
					t.Errorf("play description lacks %q", want)
				}
			}
			return
		}
	}
	t.Fatal("no play tool")
}

// TestGustLabelsFaceDownTrapWithoutName: the human sets Ancient Oath, the agent casts Gust through
// play; the public decision still offers the face-down zone as "Lá úp" and nothing the agent gets
// names the trap.
func TestGustLabelsFaceDownTrapWithoutName(t *testing.T) {
	g := trapGame(t, 0, "gust")
	m, cs, _ := connect(t, g)
	playSeat(t, m, g, 0, "dragonling", "summon:%d:0:defense")
	playSeat(t, m, g, 0, "ancient_oath", "set:%d")
	mustPlay(t, m, 0, "end_turn")
	check := func(what, txt string, isErr bool) {
		t.Helper()
		if isErr {
			t.Fatalf("%s returned an error result: %s", what, txt)
		}
		for _, secret := range []string{"ancient_oath", "Ancient Oath"} {
			if strings.Contains(txt, secret) {
				t.Errorf("%s names the face-down trap (%q): %s", what, secret, txt)
			}
		}
	}
	txt, isErr := call(t, cs, "wait_for_my_turn", nil)
	check("wait_for_my_turn", txt, isErr)
	txt, isErr = call(t, cs, "play", map[string]any{"action_id": "cast:" + strconv.Itoa(handIdxOf(g, 1, "gust")), "reason": "r"})
	check("play gust", txt, isErr)
	d := g.View(1).Decision
	if d == nil || d.Decider != 1 || len(d.Options) != 1 || d.Options[0].ID != "p0:0" || !strings.HasPrefix(d.Options[0].Label, "Lá úp") {
		t.Fatalf("gust decision %+v, want the face-down zone offered as Lá úp", d)
	}
	for _, tool := range []string{"get_state", "legal_actions", "get_history"} {
		var args map[string]any
		if tool == "get_history" {
			args = map[string]any{"since_turn": 0}
		}
		txt, isErr := call(t, cs, tool, args)
		check(tool, txt, isErr)
		if tool == "legal_actions" && !strings.Contains(txt, "Face-down") {
			t.Errorf("legal_actions lacks the Face-down label: %s", txt)
		}
	}
}

// TestGoblinVillageLabelsFaceDownTrapWithoutName: the agent's Goblin Village destroy branch offers
// the human's set trap as "Lá úp (ô N)" and no agent tool result names it (EFX-044 x RUL-012).
func TestGoblinVillageLabelsFaceDownTrapWithoutName(t *testing.T) {
	g := trapGame(t, 0, "goblin_village", "goblin_scout")
	m, cs, _ := connect(t, g)
	playSeat(t, m, g, 0, "dragonling", "summon:%d:0:defense")
	playSeat(t, m, g, 0, "ancient_oath", "set:%d")
	mustPlay(t, m, 0, "end_turn")
	check := func(what, txt string, isErr bool) {
		t.Helper()
		if isErr {
			t.Fatalf("%s returned an error result: %s", what, txt)
		}
		for _, secret := range []string{"ancient_oath", "Ancient Oath"} {
			if strings.Contains(txt, secret) {
				t.Errorf("%s names the face-down trap (%q): %s", what, secret, txt)
			}
		}
	}
	txt, isErr := call(t, cs, "wait_for_my_turn", nil)
	check("wait_for_my_turn", txt, isErr)
	playSeat(t, m, g, 1, "goblin_village", "cast:%d")
	playSeat(t, m, g, 1, "goblin_scout", "summon:%d:0:attack")
	for _, id := range []string{"activate:env", "choose:destroy", "choose:sac:0"} {
		txt, isErr := call(t, cs, "play", map[string]any{"action_id": id, "reason": "r"})
		check("play "+id, txt, isErr)
	}
	d := g.View(1).Decision
	if d == nil || d.Decider != 1 || len(d.Options) != 2 || d.Options[0].ID != "p0:0" || d.Options[0].Label != "Lá úp (ô 1) (đối thủ)" {
		t.Fatalf("village decision %+v, want the face-down zone offered as Lá úp", d)
	}
	for _, tool := range []string{"get_state", "legal_actions", "get_history"} {
		var args map[string]any
		if tool == "get_history" {
			args = map[string]any{"since_turn": 0}
		}
		txt, isErr := call(t, cs, tool, args)
		check(tool, txt, isErr)
	}
	// The answer destroys the trap; the destroy event reveals it, as Gust's does.
	txt, isErr = call(t, cs, "play", map[string]any{"action_id": "choose:p0:0", "reason": "r"})
	if isErr || !strings.Contains(txt, `"type":"destroy"`) || !strings.Contains(txt, "ancient_oath") {
		t.Fatalf("choose:p0:0 err=%v, want a destroy event revealing the trap: %s", isErr, txt)
	}
}
