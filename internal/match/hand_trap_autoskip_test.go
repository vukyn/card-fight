package match

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// handMoth is a Từ tay monster (RUL-030) whose gate is always open.
var handMoth = engine.Card{ID: "moth", Name: "Moth", ATK: 1, DEF: 1, Effects: []engine.Effect{{Trigger: cards.TriggerFromHand, Text: "x"}}}

// handTrapMatch deals the human (seat 0, to play first) Battle Mage and the agent a hand of
// twigs, plus the moth when withMoth. Battle Mage's real script and a moth script are loaded.
func handTrapMatch(t *testing.T, withMoth bool) *Match {
	t.Helper()
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	src, err := os.ReadFile("../../data/cards/effects/battle_mage.lua")
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"battle_mage.lua": string(src), "moth.lua": "function on_trigger(ctx) return {} end\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	runner, err := effects.Load(dir, map[string]cards.CardMeta{
		"battle_mage": meta["battle_mage"],
		"moth":        {Effects: &cards.EffectsMeta{Script: "moth.lua", Triggers: []string{cards.TriggerFromHand}}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	rs := engine.DefaultRuleset()
	rs.StartHand = 9
	rs.MaxHand = 12
	rs.DeckMin, rs.DeckMax = 14, 14
	pad := func(d []engine.Card) []engine.Card {
		for len(d) < rs.DeckMax {
			d = append(d, ttTwig)
		}
		return d
	}
	agentDeck := pad(nil)
	if withMoth {
		agentDeck = pad([]engine.Card{handMoth})
	}
	decks := [2][]engine.Card{pad([]engine.Card{pool["battle_mage"]}), agentDeck}
	has := func(g *engine.Game, p engine.PlayerID, id string) bool {
		return slices.ContainsFunc(g.View(p).Me.Hand, func(c engine.Card) bool { return c.ID == id })
	}
	for seed := int64(1); seed < 5000; seed++ {
		g, err := engine.New(rs, decks, seed, engine.WithEffects(runner))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 || !has(g, 0, "battle_mage") || withMoth != has(g, 1, "moth") {
			continue
		}
		m, err := New("m1", g, 0, filepath.Join(t.TempDir(), "run"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { m.Close() })
		return m
	}
	t.Fatal("no seed deals the scenario")
	return nil
}

// TestAgentSkipOnlyChainWindowAutoSkipped: the human's effect opens the agent's chain window with
// only skip (a hand, no hand trap); the match answers it for the agent within the same play, so
// the effect resolves before Play returns and the agent is never to act.
func TestAgentSkipOnlyChainWindowAutoSkipped(t *testing.T) {
	m := handTrapMatch(t, false)
	playCard(t, m, 0, "battle_mage", "summon:%d:0:attack")
	from := len(entriesOf(m))
	got := mustPlay(t, m, 0, "activate:field:0")
	if v, _ := m.View(1); v.Decision != nil {
		t.Fatalf("agent decision still open: %+v", v.Decision)
	}
	// The skip is part of what the play did: Play returns its entries too.
	if !slices.ContainsFunc(got, func(e Entry) bool { return e.Type == engine.EvDecision && e.Player == 1 && e.Detail == "skip" }) {
		t.Fatalf("play result lacks the auto-skip: %+v", got)
	}
	es := entriesOf(m)[from:]
	opened, answered := -1, -1
	for i, e := range es {
		if e.Type == engine.EvDecision && e.Player == 1 && e.Detail == "open" {
			opened = i
		}
		if e.Type == engine.EvDecision && e.Player == 1 && e.Detail == "skip" {
			answered = i
			if e.Reason != "" {
				t.Errorf("auto-skip reason %q, want none", e.Reason)
			}
		}
	}
	if opened < 0 || answered < opened {
		t.Fatalf("no window opened then skipped for the agent: %+v", es)
	}
	if !slices.ContainsFunc(es[answered:], func(e Entry) bool { return e.Type == engine.EvEffect && e.Card != nil && e.Card.ID == "battle_mage" }) {
		t.Fatalf("Battle Mage did not resolve after the skip: %+v", es)
	}
	if m.g.CanAct(1) {
		t.Fatal("the agent is to act")
	}
}

// TestAgentChainWindowWithHandOptionLeftOpen: a window that offers a hand trap is the agent's to
// answer; the match leaves it open.
func TestAgentChainWindowWithHandOptionLeftOpen(t *testing.T) {
	m := handTrapMatch(t, true)
	playCard(t, m, 0, "battle_mage", "summon:%d:0:attack")
	mustPlay(t, m, 0, "activate:field:0")
	v, _ := m.View(1)
	d := v.Decision
	if d == nil || d.Window != engine.ChainWindow || d.Decider != 1 {
		t.Fatalf("agent decision %+v, want its chain window", d)
	}
	if len(d.Options) != 2 || d.Options[1].ID != "skip" || d.Options[0].Card != "moth" {
		t.Fatalf("options %+v, want the moth then skip", d.Options)
	}
	if !m.g.CanAct(1) {
		t.Fatal("the agent may not answer its window")
	}
}
