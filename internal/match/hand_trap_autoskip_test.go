package match

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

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

// emptyHandMatch: the human (seat 0, first) draws Battle Mage on turn 1 from a deck of them; the
// agent was dealt startHand twigs and has not drawn yet. The real Runner over the shipped scripts.
func emptyHandMatch(t *testing.T, startHand int) *Match {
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
	rs.StartHand = startHand
	rs.FirstPlayerDrawsTurn1 = true
	rs.DeckMin, rs.DeckMax = 14, 14
	decks := [2][]engine.Card{slices.Repeat([]engine.Card{pool["battle_mage"]}, 14), slices.Repeat([]engine.Card{ttTwig}, 14)}
	for seed := int64(1); seed < 500; seed++ {
		g, err := engine.New(rs, decks, seed, engine.WithEffects(runner))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 || len(g.View(1).Me.Hand) != startHand {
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

// TestEmptyHandOpensNoChainWindow (review M1): with the real Runner, an answerer with an empty
// hand and no set trap gets no window at all (no decision event), so nothing needs skipping. The
// same play against a one-card hand opens one, so the check is not vacuous.
func TestEmptyHandOpensNoChainWindow(t *testing.T) {
	for _, c := range []struct {
		hand    int
		windows int
	}{{0, 0}, {1, 1}} {
		m := emptyHandMatch(t, c.hand)
		playCard(t, m, 0, "battle_mage", "summon:%d:0:attack")
		from := len(entriesOf(m))
		mustPlay(t, m, 0, "activate:field:0")
		opened := 0
		for _, e := range entriesOf(m)[from:] {
			if e.Type == engine.EvDecision && e.Detail == "open" {
				opened++
			}
		}
		if opened != c.windows {
			t.Errorf("hand %d: %d decision opens, want %d", c.hand, opened, c.windows)
		}
	}
}

// agentSkipEntries lists the agent's chain-window entries from index from: "open" and the
// answers, each answer checked to carry no reason.
func agentSkipEntries(t *testing.T, m *Match, from int) []string {
	t.Helper()
	var out []string
	for _, e := range entriesOf(m)[from:] {
		if e.Type != engine.EvDecision || e.Player != m.Agent || e.Trigger != cards.TriggerOppEffect {
			continue
		}
		out = append(out, e.Detail)
		if e.Detail == "skip" && e.Reason != "" {
			t.Errorf("auto-skip reason %q, want none", e.Reason)
		}
	}
	return out
}

// TestAutoSkipAfterHumanTrapTimeout (review M5): the human's trap window times out and skips; the
// attack destroys the human's Goblin Scout, whose Xuống mộ link opens the agent's skip-only
// window, which the match answers inside the same timeout play.
func TestAutoSkipAfterHumanTrapTimeout(t *testing.T) {
	pool, _, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	rs := bigHandRules()
	inHand := func(g *engine.Game, p engine.PlayerID, id string) bool {
		return slices.ContainsFunc(g.View(p).Me.Hand, func(c engine.Card) bool { return c.ID == id })
	}
	m, c := agentClockMatch(t, rs, twigDecks(rs, []engine.Card{pool["goblin_scout"], pool["vine_trap"]}, []engine.Card{ttRaider}), 0, func(g *engine.Game) bool {
		return inHand(g, 0, "goblin_scout") && inHand(g, 0, "vine_trap") && inHand(g, 1, "raider")
	})
	playCard(t, m, 0, "goblin_scout", "summon:%d:0:defense")
	playCard(t, m, 0, "vine_trap", "set:%d")
	mustPlay(t, m, 0, "end_turn")
	playCard(t, m, 1, "raider", "summon:%d:0:attack")
	mustPlay(t, m, 1, "to_battle")
	mustPlay(t, m, 1, "attack:0:0")
	assertTrapWindow(t, m, 0)
	live := liveTimers(c)
	if len(live) != 1 {
		t.Fatalf("want one live timer, got %d", len(live))
	}
	n := entryCount(m)

	fire(live[0])

	if got := agentSkipEntries(t, m, n); !slices.Equal(got, []string{"open", "skip"}) {
		t.Fatalf("agent window entries %v, want open then skip", got)
	}
	if v, _ := m.View(1); v.Decision != nil {
		t.Fatalf("agent decision still open: %+v", v.Decision)
	}
	if !slices.ContainsFunc(entriesOf(m)[n:], func(e Entry) bool {
		return e.Type == engine.EvEffect && e.Card != nil && e.Card.ID == "goblin_scout"
	}) {
		t.Fatal("the Scout's Xuống mộ did not resolve after the skip")
	}
}

// TestAutoSkipAfterAgentTurnTimeout (review M5): the agent's expired turn is ended for it; the
// human's turn starts with Saint Giong's Đầu lượt link, whose skip-only window for the agent the
// match answers inside the same timeout.
func TestAutoSkipAfterAgentTurnTimeout(t *testing.T) {
	pool, _, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	rs := bigHandRules()
	m, c := agentClockMatch(t, rs, twigDecks(rs, nil, []engine.Card{pool["saint_giong"]}), 1, func(g *engine.Game) bool {
		return slices.ContainsFunc(g.View(1).Me.Hand, func(c engine.Card) bool { return c.ID == "saint_giong" })
	})
	m.SetAgentTurnTimeout(agentLimit)
	mustPlay(t, m, 0, "end_turn")
	playCard(t, m, 1, "saint_giong", "summon:%d:0:attack")
	mustPlay(t, m, 1, "end_turn")
	tm := oneAgentTimer(t, c)
	n := entryCount(m)

	fire(tm)

	assertTimeoutEntry(t, m, n, 0, engine.EvEndTurn, "")
	if got := agentSkipEntries(t, m, n); !slices.Equal(got, []string{"open", "skip"}) {
		t.Fatalf("agent window entries %v, want open then skip", got)
	}
	if p, turn := current(m); p != 1 || turn != 4 {
		t.Fatalf("current %d turn %d, want the human's turn 4", p, turn)
	}
	if v, _ := m.View(0); v.Decision != nil {
		t.Fatalf("agent decision still open: %+v", v.Decision)
	}
}

// TestAgentChainWindowWithTrapLeftOpen (review M5): a window offering the agent's set trap is the
// agent's to answer; the match leaves it open.
func TestAgentChainWindowWithTrapLeftOpen(t *testing.T) {
	pool, _, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	rs := bigHandRules()
	inHand := func(g *engine.Game, p engine.PlayerID, id string) bool {
		return slices.ContainsFunc(g.View(p).Me.Hand, func(c engine.Card) bool { return c.ID == id })
	}
	m, _ := agentClockMatch(t, rs, twigDecks(rs, []engine.Card{pool["battle_mage"]}, []engine.Card{pool["sealing_rune"]}), 0, func(g *engine.Game) bool {
		return inHand(g, 0, "battle_mage") && inHand(g, 1, "sealing_rune")
	})
	mustPlay(t, m, 0, "end_turn")
	playCard(t, m, 1, "sealing_rune", "set:%d")
	mustPlay(t, m, 1, "end_turn")
	playCard(t, m, 0, "battle_mage", "summon:%d:0:attack")
	mustPlay(t, m, 0, "activate:field:0")
	v, _ := m.View(1)
	d := v.Decision
	if d == nil || d.Window != engine.ChainWindow || d.Decider != 1 || len(d.Options) != 2 || !strings.HasPrefix(d.Options[0].ID, "trap:") {
		t.Fatalf("agent decision %+v, want its chain window with the trap", d)
	}
}

// humanWindowMatch: the agent (seat 0) moves first and holds Battle Mage; the human (seat 1)
// holds twigs plus extra. The shipped effects; the timers are fake.
func humanWindowMatch(t *testing.T, extra ...string) (*Match, *fakeClock) {
	t.Helper()
	pool, _, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	rs := bigHandRules()
	var human []engine.Card
	for _, id := range extra {
		human = append(human, pool[id])
	}
	inHand := func(g *engine.Game, p engine.PlayerID, id string) bool {
		return slices.ContainsFunc(g.View(p).Me.Hand, func(c engine.Card) bool { return c.ID == id })
	}
	return agentClockMatch(t, rs, twigDecks(rs, []engine.Card{pool["battle_mage"]}, human), 1, func(g *engine.Game) bool {
		if !inHand(g, 0, "battle_mage") {
			return false
		}
		for _, id := range extra {
			if !inHand(g, 1, id) {
				return false
			}
		}
		return true
	})
}

// TestHumanSkipOnlyChainWindowAutoSkipped: the agent's effect opens the human's chain window with
// only skip (a hand, no hand trap); the match answers it for the human within the agent's play,
// so the agent's play result already shows the effect resolved, its wait sees no pending human
// decision, and no human decision timer is left running.
func TestHumanSkipOnlyChainWindowAutoSkipped(t *testing.T) {
	m, c := humanWindowMatch(t)
	playCard(t, m, 0, "battle_mage", "summon:%d:0:attack")
	from := entryCount(m)
	got := mustPlay(t, m, 0, "activate:field:0")
	if v, _ := m.View(1); v.Decision != nil {
		t.Fatalf("human decision still open: %+v", v.Decision)
	}
	if !slices.ContainsFunc(got, func(e Entry) bool { return e.Type == engine.EvDecision && e.Player == 1 && e.Detail == "skip" }) {
		t.Fatalf("the agent's play result lacks the human's auto-skip: %+v", got)
	}
	if !slices.ContainsFunc(got, func(e Entry) bool { return e.Type == engine.EvEffect && e.Card != nil && e.Card.ID == "battle_mage" }) {
		t.Fatalf("the agent's play result lacks the resolved effect: %+v", got)
	}
	var human []string
	for _, e := range entriesOf(m)[from:] {
		if e.Type == engine.EvDecision && e.Player == 1 {
			human = append(human, e.Detail)
			if e.Detail == "skip" && e.Reason != "" {
				t.Errorf("auto-skip reason %q, want none", e.Reason)
			}
		}
	}
	if !slices.Equal(human, []string{"open", "skip"}) {
		t.Fatalf("human window entries %v, want open then skip", human)
	}
	if live := liveTimers(c); len(live) != 0 {
		t.Fatalf("%d live timers after the auto-skip, want none", len(live))
	}
	if dl := m.DecisionDeadline(1); !dl.IsZero() {
		t.Fatalf("human decision deadline %v, want none", dl)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	ti, err := m.WaitForTurn(ctx, 0, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if ti.Decision != nil || ti.View.Decision != nil {
		t.Fatalf("the agent's wait sees a pending decision: %+v", ti.View.Decision)
	}
}

// TestHumanChainWindowWithRealOptionLeftOpen: a human window that offers a hand trap or a set
// trap is the human's to answer; the match leaves it open, with its decision timer.
func TestHumanChainWindowWithRealOptionLeftOpen(t *testing.T) {
	for _, tc := range []struct {
		name, card, prefix string
	}{{"hand", "hush_crow", "hand:"}, {"trap", "sealing_rune", "trap:"}} {
		t.Run(tc.name, func(t *testing.T) {
			m, c := humanWindowMatch(t, tc.card)
			if tc.prefix == "trap:" {
				mustPlay(t, m, 0, "end_turn")
				playCard(t, m, 1, tc.card, "set:%d")
				mustPlay(t, m, 1, "end_turn")
			}
			playCard(t, m, 0, "battle_mage", "summon:%d:0:attack")
			mustPlay(t, m, 0, "activate:field:0")
			v, _ := m.View(1)
			d := v.Decision
			if d == nil || d.Window != engine.ChainWindow || d.Decider != 1 {
				t.Fatalf("human decision %+v, want its chain window", d)
			}
			if !slices.ContainsFunc(d.Options, func(o engine.ChoiceOption) bool { return strings.HasPrefix(o.ID, tc.prefix) }) {
				t.Fatalf("options %+v, want a %s option", d.Options, tc.prefix)
			}
			if len(liveTimers(c)) != 1 {
				t.Fatalf("want the human decision timer live, got %d timers", len(liveTimers(c)))
			}
		})
	}
}
