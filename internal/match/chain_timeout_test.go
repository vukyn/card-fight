package match

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// TestDecisionTimerSkipsChainWindow: the human's chain window (RUL-018) opens on the agent's
// monster effect; when its timer fires the match plays choose:skip with reason timeout, the link
// resolves and the deadline is cleared.
func TestDecisionTimerSkipsChainWindow(t *testing.T) {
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
		for len(d) < rs.DeckMax {
			d = append(d, ttTwig)
		}
		return d
	}
	decks := [2][]engine.Card{pad([]engine.Card{pool["sealing_rune"]}), pad([]engine.Card{pool["battle_mage"]})}
	has := func(g *engine.Game, p engine.PlayerID, id string) bool {
		return slices.ContainsFunc(g.View(p).Me.Hand, func(c engine.Card) bool { return c.ID == id })
	}
	var m *Match
	var c *fakeClock
	for seed := int64(1); seed < 5000 && m == nil; seed++ {
		g, err := engine.New(rs, decks, seed, engine.WithEffects(runner))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 || !has(g, 0, "sealing_rune") || !has(g, 1, "battle_mage") {
			continue
		}
		m, err = New("m1", g, 0, filepath.Join(t.TempDir(), "run"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { m.Close() })
		c = &fakeClock{}
		c.install(m)
	}
	if m == nil {
		t.Fatal("no seed deals the scenario")
	}
	playCard(t, m, 0, "sealing_rune", "set:%d")
	mustPlay(t, m, 0, "end_turn")
	playCard(t, m, 1, "battle_mage", "summon:%d:0:attack")
	hp := func() int { v, _ := m.View(0); return v.Me.HP }
	before := hp()
	mustPlay(t, m, 1, "activate:field:0")
	v, _ := m.View(0)
	if v.Decision == nil || v.Decision.Window != "chain" || v.Decision.Decider != 0 {
		t.Fatalf("no chain window open for seat 0: %+v", v.Decision)
	}
	live := liveTimers(c)
	if len(live) != 1 || live[0].d != DecisionTimeout {
		t.Fatalf("want one timer of %v, got %d", DecisionTimeout, len(live))
	}
	if m.DecisionDeadline(0).IsZero() {
		t.Fatal("no deadline while the chain window is open")
	}

	live[0].f()

	m.mu.Lock()
	es := slices.Clone(m.entries)
	m.mu.Unlock()
	i := slices.IndexFunc(es, func(e Entry) bool {
		return e.Type == engine.EvDecision && e.Player == 0 && e.Detail == "skip"
	})
	if i < 0 || es[i].Reason != "timeout" {
		t.Fatalf("no timeout skip in the entries (index %d)", i)
	}
	if v, _ := m.View(0); v.Decision != nil {
		t.Fatalf("a decision is still open: %+v", v.Decision)
	}
	if hp() != before-2 {
		t.Fatalf("the link did not resolve: HP %d -> %d", before, hp())
	}
	if !m.DecisionDeadline(0).IsZero() {
		t.Fatal("deadline kept after the window closed")
	}
}
