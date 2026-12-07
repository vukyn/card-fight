package mcpserver

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// TestHandTrapWindowNoLeakToAgent (RUL-030): the agent activates Battle Mage while the human holds
// a Từ tay monster; the human's window offers it, and no agent tool result names it or shows an
// option until the human answers with it, which reveals it through hand_trap.
func TestHandTrapWindowNoLeakToAgent(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	src, err := os.ReadFile("../../data/cards/effects/battle_mage.lua")
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"battle_mage.lua": string(src), "moth.lua": "function on_trigger(ctx) return { negate = true } end\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	runner, err := effects.Load(dir, map[string]cards.CardMeta{
		"battle_mage": meta["battle_mage"],
		"secret_moth": {Effects: &cards.EffectsMeta{Script: "moth.lua", Triggers: []string{cards.TriggerFromHand}}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	moth := engine.Card{ID: "secret_moth", Name: "SecretMoth", ATK: 1, DEF: 1, Effects: []engine.Effect{{Trigger: cards.TriggerFromHand, Text: "x"}}}
	twig := engine.Card{ID: "twig", Name: "Twig", ATK: 1, DEF: 1}
	rs := engine.DefaultRuleset()
	rs.StartHand = 9
	rs.MaxHand = 12
	rs.DeckMin, rs.DeckMax = 14, 14
	pad := func(d []engine.Card) []engine.Card {
		for len(d) < rs.DeckMax {
			d = append(d, twig)
		}
		return d
	}
	decks := [2][]engine.Card{pad([]engine.Card{moth}), pad([]engine.Card{pool["battle_mage"]})}
	var g *engine.Game
	for seed := int64(1); seed < 5000 && g == nil; seed++ {
		gg, err := engine.New(rs, decks, seed, engine.WithEffects(runner))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, gg)
		if gg.Current() == 0 && handIdxOf(gg, 0, "secret_moth") >= 0 && handIdxOf(gg, 1, "battle_mage") >= 0 {
			g = gg
		}
	}
	if g == nil {
		t.Fatal("no seed deals the scenario")
	}
	m, cs, _ := connect(t, g)
	mustPlay(t, m, 0, "end_turn")
	if txt, isErr := call(t, cs, "play", map[string]any{"action_id": "summon:" + itoa(handIdxOf(g, 1, "battle_mage")) + ":0:attack", "reason": "r"}); isErr {
		t.Fatalf("summon refused: %s", txt)
	}
	if txt, isErr := call(t, cs, "play", map[string]any{"action_id": "activate:field:0", "reason": "r"}); isErr {
		t.Fatalf("activation refused: %s", txt)
	}
	idx := handIdxOf(g, 0, "secret_moth")
	hv := g.View(0).Decision
	if hv == nil || hv.Window != engine.ChainWindow || !slices.ContainsFunc(hv.Options, func(o engine.ChoiceOption) bool {
		return o.ID == "hand:"+itoa(idx) && o.Card == "secret_moth"
	}) {
		t.Fatalf("human decision %+v, want the moth offered", hv)
	}
	for _, tool := range []string{"get_state", "legal_actions", "get_history"} {
		var args map[string]any
		if tool == "get_history" {
			args = map[string]any{"since_turn": 0}
		}
		txt, isErr := call(t, cs, tool, args)
		if isErr {
			t.Fatalf("%s: %s", tool, txt)
		}
		for _, s := range []string{"secret_moth", "SecretMoth", "hand:" + itoa(idx)} {
			if strings.Contains(txt, s) {
				t.Errorf("%s names the hand trap (%q): %s", tool, s, txt)
			}
		}
		if tool != "get_state" {
			continue
		}
		var out struct {
			View struct {
				Decision *struct {
					Window  string            `json:"window"`
					Options []json.RawMessage `json:"options"`
				} `json:"decision"`
			} `json:"view"`
		}
		if err := json.Unmarshal([]byte(txt), &out); err != nil {
			t.Fatalf("%v: %s", err, txt)
		}
		if d := out.View.Decision; d == nil || d.Window != "chain" || d.Options == nil || len(d.Options) != 0 {
			t.Fatalf("agent decision %+v, want the chain window with options: []", d)
		}
	}
	mustPlay(t, m, 0, "choose:hand:"+itoa(idx))
	history, _ := call(t, cs, "get_history", map[string]any{"since_turn": 0})
	if !strings.Contains(history, `"hand_trap"`) || !strings.Contains(history, "SecretMoth") {
		t.Fatalf("the hand trap is not revealed once used: %s", history)
	}
	// Once answered, the card is public but the hand position it held is not (review I1).
	indexed := regexp.MustCompile(`hand:[0-9]`)
	wait, _ := call(t, cs, "wait_for_my_turn", nil)
	state, _ := call(t, cs, "get_state", nil)
	for name, txt := range map[string]string{"get_history": history, "wait_for_my_turn": wait, "get_state": state} {
		if indexed.MatchString(txt) {
			t.Errorf("%s carries a hand index: %s", name, txt)
		}
	}
	for _, seat := range []engine.PlayerID{0, 1} {
		for _, e := range engine.ViewEvents(g.Log(), seat) {
			if indexed.MatchString(e.Detail) {
				t.Errorf("seat %d event %+v carries a hand index", seat, e)
			}
		}
	}
	for _, e := range m.History(1, 0) {
		if indexed.MatchString(e.Detail) {
			t.Errorf("agent history entry %+v carries a hand index", e)
		}
	}
}
