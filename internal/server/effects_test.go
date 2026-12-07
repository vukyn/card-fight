package server

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coder/websocket"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
)

func readRaw(t *testing.T, ctx context.Context, c *websocket.Conn) (string, map[string]json.RawMessage) {
	t.Helper()
	_, b, err := c.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return string(b), m
}

// TestEffectDrawHiddenFromOpponentWS: the human destroys the agent's Goblin Scout;
// the human's WS stream shows the effect and that the agent drew, never which card.
func TestEffectDrawHiddenFromOpponentWS(t *testing.T) {
	runner, err := effects.Load("../../data/cards/effects", map[string]cards.CardMeta{
		"goblin_scout": {Effects: &cards.EffectsMeta{Script: "goblin_scout.lua", Triggers: []string{cards.TriggerGraveyard}}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	// Plain names: JSON escapes "<" and ">", which would hide a leak from strings.Contains.
	agentDeck := make([]engine.Card, 30)
	humanDeck := make([]engine.Card, 30)
	for i := range agentDeck {
		agentDeck[i] = engine.Card{ID: "goblin_scout", Name: fmt.Sprintf("AgentSecret%02d", i), ATK: 2, DEF: 1, Effects: []engine.Effect{{Trigger: "graveyard", Text: "rút 1 lá."}}}
		humanDeck[i] = engine.Card{ID: "ogre", Name: "Ogre", ATK: 5, DEF: 5}
	}
	var seed int64
	for s := int64(1); s < 200 && seed == 0; s++ {
		g, err := engine.New(engine.DefaultRuleset(), [2][]engine.Card{humanDeck, agentDeck}, s)
		if err != nil {
			t.Fatal(err)
		}
		if g.Current() == humanSeat {
			seed = s
		}
	}
	s := New(Config{RunsDir: filepath.Join(t.TempDir(), "runs"), Seed: func() int64 { return seed }, UI: fakeUI(), Effects: runner},
		map[string]engine.Card{"ogre": humanDeck[0], "goblin_scout": agentDeck[0]},
		map[string]cards.Deck{"human": {Name: "Human", Cards: humanDeck}, "agent": {Name: "Agent", Cards: agentDeck}},
		&fakeLauncher{})
	ts := serve(t, s)
	t.Cleanup(s.Close)
	code, id, msg := postMatch(t, ts, `{"human_deck":"human","agent_deck":"agent"}`)
	if code != 200 {
		t.Fatalf("create: %d %s", code, msg)
	}
	m := s.Match(id)
	startMatch(t, m)
	for _, step := range []struct {
		p  engine.PlayerID
		id string
	}{{0, "summon:0:0:attack"}, {0, "end_turn"}, {1, "summon:0:0:attack"}, {1, "end_turn"}, {0, "to_battle"}} {
		if _, err := m.Play(step.p, step.id, ""); err != nil {
			t.Fatalf("play %d %s: %v", step.p, step.id, err)
		}
	}
	v, _ := m.View(1)
	victim := v.Me.Field[0].Card.Name

	c, ctx := dial(t, ts, id)
	readRaw(t, ctx, c) // snapshot
	c.Write(ctx, websocket.MessageText, []byte(`{"type":"play","action_id":"attack:0:0"}`))
	raw, msgs := readRaw(t, ctx, c)
	if msgType(msgs) != "entries" {
		t.Fatalf("type = %s", msgType(msgs))
	}
	var es []struct {
		Type   engine.EventType `json:"type"`
		Player engine.PlayerID  `json:"player"`
		Card   *engine.Card     `json:"card"`
	}
	if err := json.Unmarshal(msgs["entries"], &es); err != nil {
		t.Fatal(err)
	}
	// The Goblin's Xuống mộ is a link, and the human holds a hand, so the human's chain window
	// opens first (RUL-030); the human skips it, as the UI does, and the draw follows.
	if v, _ := m.View(0); v.Decision == nil || v.Decision.Window != engine.ChainWindow {
		t.Fatalf("no human chain window: %+v", v.Decision)
	}
	readRaw(t, ctx, c) // state after the attack
	c.Write(ctx, websocket.MessageText, []byte(`{"type":"play","action_id":"choose:skip"}`))
	raw2, msgs2 := readRaw(t, ctx, c)
	if msgType(msgs2) != "entries" {
		t.Fatalf("type = %s", msgType(msgs2))
	}
	raw += raw2
	var es2 []struct {
		Type   engine.EventType `json:"type"`
		Player engine.PlayerID  `json:"player"`
		Card   *engine.Card     `json:"card"`
	}
	if err := json.Unmarshal(msgs2["entries"], &es2); err != nil {
		t.Fatal(err)
	}
	es = append(es, es2...)
	effect, drew := false, false
	for _, e := range es {
		switch {
		case e.Type == engine.EvEffect && e.Player == 1:
			effect = true
		case effect && e.Type == engine.EvDraw && e.Player == 1:
			drew = true
			if e.Card != nil {
				t.Errorf("the agent's effect draw shows its card to the human: %+v", *e.Card)
			}
		}
	}
	if !effect || !drew {
		t.Fatalf("no effect draw in %s", raw)
	}
	if !strings.Contains(raw, victim) {
		t.Fatalf("the destroyed Goblin %q is missing; name check would be vacuous: %s", victim, raw)
	}
	stateRaw, _ := readRaw(t, ctx, c)
	c2, ctx2 := dial(t, ts, id)
	snapRaw, _ := readRaw(t, ctx2, c2)
	agentView, _ := m.View(1)
	if len(agentView.Me.Hand) == 0 {
		t.Fatal("agent hand empty; test vacuous")
	}
	for _, card := range agentView.Me.Hand {
		for label, txt := range map[string]string{"entries": raw, "state": stateRaw, "snapshot": snapRaw} {
			if strings.Contains(txt, card.Name) {
				t.Errorf("%s leaks the agent's hand card %s", label, card.Name)
			}
		}
	}
}

// TestTypedNilEffects: a nil *effects.Runner in Config.Effects (non-nil as an interface)
// must not panic when a card is destroyed; it acts as "no effects".
func TestTypedNilEffects(t *testing.T) {
	pool, decks := testDecks()
	seed := humanFirstSeed(t)
	var runner *effects.Runner
	s := New(Config{RunsDir: filepath.Join(t.TempDir(), "runs"), Seed: func() int64 { return seed }, UI: fakeUI(), Effects: runner}, pool, decks, &fakeLauncher{})
	ts := serve(t, s)
	t.Cleanup(s.Close)
	_, id := createMatch(t, ts)
	m := s.Match(id)
	startMatch(t, m)
	// Two equal Grunts in Attack: the attack destroys both.
	for _, step := range []struct {
		p  engine.PlayerID
		id string
	}{{0, "summon:0:0:attack"}, {0, "end_turn"}, {1, "summon:0:0:attack"}, {1, "to_battle"}, {1, "attack:0:0"}} {
		if _, err := m.Play(step.p, step.id, ""); err != nil {
			t.Fatalf("play %d %s: %v", step.p, step.id, err)
		}
	}
	for _, e := range m.History(0, 0) {
		if e.Type == engine.EvEffect {
			t.Fatalf("effect event with a nil runner: %+v", e)
		}
	}
}
