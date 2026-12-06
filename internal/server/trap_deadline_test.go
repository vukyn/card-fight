package server

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
	"github.com/vukyn/card-fight/internal/match"
)

// trapDeadlineMatch: the human (seat 0) moves first with the shipped Ancient Oath and a Dragon
// wall in hand; the agent holds a Raider.
func trapDeadlineMatch(t *testing.T) *match.Match {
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
	twig := engine.Card{ID: "twig", Name: "Twig", ATK: 1, DEF: 1}
	pad := func(d []engine.Card) []engine.Card {
		for len(d) < rs.DeckMax {
			d = append(d, twig)
		}
		return d
	}
	wall := engine.Card{ID: "wall", Name: "Wall", DEF: 9, Faction: "dragon"}
	raider := engine.Card{ID: "raider", Name: "Raider", ATK: 4, DEF: 1}
	decks := [2][]engine.Card{pad([]engine.Card{pool["ancient_oath"], wall}), pad([]engine.Card{raider})}
	has := func(g *engine.Game, p engine.PlayerID, id string) bool {
		return slices.ContainsFunc(g.View(p).Me.Hand, func(c engine.Card) bool { return c.ID == id })
	}
	for seed := int64(1); seed < 5000; seed++ {
		g, err := engine.New(rs, decks, seed, engine.WithEffects(runner))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != humanSeat || !has(g, 0, "ancient_oath") || !has(g, 0, "wall") || !has(g, 1, "raider") {
			continue
		}
		m, err := match.New("m1", g, humanSeat, filepath.Join(t.TempDir(), "run"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { m.Close() })
		return m
	}
	t.Fatal("no seed deals the scenario")
	return nil
}

func playFromHand(t *testing.T, m *match.Match, p engine.PlayerID, id, format string) {
	t.Helper()
	v, _ := m.View(p)
	i := slices.IndexFunc(v.Me.Hand, func(c engine.Card) bool { return c.ID == id })
	if i < 0 {
		t.Fatalf("%s not in seat %d hand", id, p)
	}
	if _, err := m.Play(p, strings.Replace(format, "%d", strconv.Itoa(i), 1), ""); err != nil {
		t.Fatal(err)
	}
}

func mustPlayAction(t *testing.T, m *match.Match, p engine.PlayerID, id string) {
	t.Helper()
	if _, err := m.Play(p, id, ""); err != nil {
		t.Fatalf("Play(%d,%s): %v", p, id, err)
	}
}

// TestStateDecisionDeadline: the state (and snapshot) message carries decision_deadline, in
// unix ms, only while the human's trap window is open.
func TestStateDecisionDeadline(t *testing.T) {
	m := trapDeadlineMatch(t)
	if _, ok := stateMsg(m)["decision_deadline"]; ok {
		t.Fatal("deadline with no window open")
	}
	playFromHand(t, m, 0, "wall", "summon:%d:0:defense")
	playFromHand(t, m, 0, "ancient_oath", "set:%d")
	mustPlayAction(t, m, 0, "end_turn")
	playFromHand(t, m, 1, "raider", "summon:%d:0:attack")
	mustPlayAction(t, m, 1, "to_battle")
	before := time.Now()
	mustPlayAction(t, m, 1, "attack:0:0")

	for name, msg := range map[string]map[string]any{"state": stateMsg(m), "snapshot": snapshotMsg(m, nil)} {
		got, ok := msg["decision_deadline"].(int64)
		if !ok {
			t.Fatalf("%s: decision_deadline = %#v, want unix ms", name, msg["decision_deadline"])
		}
		lo := before.Add(match.TrapWindowTimeout).UnixMilli()
		hi := time.Now().Add(match.TrapWindowTimeout).UnixMilli()
		if got < lo || got > hi {
			t.Fatalf("%s: decision_deadline %d outside [%d, %d]", name, got, lo, hi)
		}
		if got != m.DecisionDeadline(humanSeat).UnixMilli() {
			t.Fatalf("%s: decision_deadline %d != DecisionDeadline", name, got)
		}
	}

	mustPlayAction(t, m, 0, "choose:skip")
	if _, ok := stateMsg(m)["decision_deadline"]; ok {
		t.Fatal("deadline kept after the answer")
	}
}
