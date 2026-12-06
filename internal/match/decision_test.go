package match

import (
	"context"
	"errors"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// offerFx is a fake effect for "slime": destroyed, it offers its owner a token in the first
// empty slot, or skip.
type offerFx struct{}

func (offerFx) Handles(id string) bool { return id == "slime" }

func (offerFx) OnDestroyed(api engine.EffectAPI, _ engine.PlayerID, _ engine.Card) {
	api.Offer("", false)
}

func (offerFx) OnKill(engine.EffectAPI, engine.PlayerID, engine.Card) {}
func (offerFx) OnCast(engine.EffectAPI, engine.PlayerID, engine.Card) {}
func (offerFx) OnAttack(engine.EffectAPI, engine.PlayerID, engine.Card) engine.AttackMod {
	return engine.AttackMod{}
}
func (offerFx) OnTurnEnd(engine.EffectAPI, engine.PlayerID, engine.Card)          {}
func (offerFx) OnActivate(engine.EffectAPI, engine.PlayerID, engine.Card, string) {}

func (offerFx) OnGraveyard(engine.EffectAPI, engine.PlayerID, engine.Card) {}

func (offerFx) ChoiceOptions(api engine.EffectAPI, owner engine.PlayerID, _ engine.Card, _ string) []engine.ChoiceOption {
	free := api.FreeSlots(owner)
	if len(free) == 0 {
		return nil
	}
	return []engine.ChoiceOption{{ID: "attack:" + strconv.Itoa(free[0]), Label: "Token", LabelEN: "Token"}, {ID: "skip", Label: "Skip", LabelEN: "Skip"}}
}

func (offerFx) OnChoice(api engine.EffectAPI, owner engine.PlayerID, _ engine.Card, _ string, id string) {
	if slot, ok := strings.CutPrefix(id, "attack:"); ok {
		n, _ := strconv.Atoi(slot)
		_ = api.SummonToken(owner, n, engine.StanceAttack, engine.Card{ID: "slime_token", Name: "Baby Slime", ATK: 1, DEF: 1})
	}
}

func deckOfN(c engine.Card, n int) []engine.Card {
	d := make([]engine.Card, n)
	for i := range d {
		d[i] = c
	}
	return d
}

// slimeMatch: seat 0 moves first. slimeSeat's deck is all Slimes, the other seat's all Ogres;
// the human sits in humanSeat.
func slimeMatch(t *testing.T, slimeSeat, humanSeat engine.PlayerID) *Match {
	t.Helper()
	return slimeMatchWith(t, slimeSeat, humanSeat, offerFx{})
}

// slimeMatchWith is slimeMatch with the effects fx in place of offerFx.
func slimeMatchWith(t *testing.T, slimeSeat, humanSeat engine.PlayerID, fx engine.Effects) *Match {
	t.Helper()
	rs := engine.Ruleset{StartHP: 30, StartHand: 1, MaxField: 3, DeckMin: 6, DeckMax: 6, MaxHand: 5, SummonedCanAttack: true}
	slime := engine.Card{ID: "slime", Name: "Slime", ATK: 1, DEF: 2, Effects: []engine.Effect{{Trigger: "destroyed"}}}
	ogre := engine.Card{ID: "ogre", Name: "Ogre", ATK: 5, DEF: 5}
	var decks [2][]engine.Card
	decks[slimeSeat], decks[1-slimeSeat] = deckOfN(slime, rs.DeckMax), deckOfN(ogre, rs.DeckMax)
	for seed := int64(1); seed < 200; seed++ {
		g, err := engine.New(rs, decks, seed, engine.WithEffects(fx))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		m, err := New("m1", g, humanSeat, filepath.Join(t.TempDir(), "run"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { m.Close() })
		return m
	}
	t.Fatal("no seed with seat 0 first")
	return nil
}

// killSlime: seat 0 summons its Slime and ends the turn; seat 1 summons its Ogre and
// destroys the Slime, which opens a decision for seat 0.
func killSlime(t *testing.T, m *Match) {
	t.Helper()
	mustPlay(t, m, 0, "summon:0:0:attack")
	mustPlay(t, m, 0, "end_turn")
	mustPlay(t, m, 1, "summon:0:0:attack")
	mustPlay(t, m, 1, "to_battle")
	mustPlay(t, m, 1, "attack:0:0")
}

type waitResult struct {
	ti  TurnInfo
	err error
}

func waitAsync(m *Match, p engine.PlayerID, maxWait time.Duration) <-chan waitResult {
	ch := make(chan waitResult, 1)
	go func() {
		ti, err := m.WaitForTurn(context.Background(), p, maxWait)
		ch <- waitResult{ti, err}
	}()
	return ch
}

// TestWaitForTurnWakesDecider: the agent (seat 0) waits during the human's turn; the
// human destroys the agent's Slime, and the agent wakes with only its decision's actions.
func TestWaitForTurnWakesDecider(t *testing.T) {
	m := slimeMatch(t, 0, 1)
	mustPlay(t, m, 0, "summon:0:0:attack")
	mustPlay(t, m, 0, "end_turn")
	mustPlay(t, m, 1, "summon:0:0:attack")
	mustPlay(t, m, 1, "to_battle")
	ch := waitAsync(m, 0, 2*time.Second)
	select {
	case r := <-ch:
		t.Fatalf("agent woke before the decision: %+v", r.ti.Status)
	case <-time.After(50 * time.Millisecond):
	}
	mustPlay(t, m, 1, "attack:0:0")
	r := <-ch
	if r.err != nil || r.ti.Status != "your_turn" {
		t.Fatalf("wait = %q, %v; want your_turn during the human's turn", r.ti.Status, r.err)
	}
	if r.ti.View.Current != 1 || r.ti.View.Actor != 0 {
		t.Fatalf("current %d actor %d, want 1 and 0", r.ti.View.Current, r.ti.View.Actor)
	}
	d := r.ti.Decision
	if d == nil || d.Decider != 0 || d.Card.ID != "slime" || len(d.Options) != 2 {
		t.Fatalf("TurnInfo.Decision = %+v", d)
	}
	var ids []string
	for _, a := range r.ti.Legal {
		ids = append(ids, a.ID)
	}
	if strings.Join(ids, ",") != "choose:attack:0,choose:skip" {
		t.Fatalf("legal %v, want only the decision's actions", ids)
	}
	if _, err := m.Play(1, "end_battle", "r"); !errors.Is(err, engine.ErrNotYourTurn) {
		t.Fatalf("turn player's play during the decision: %v, want ErrNotYourTurn", err)
	}
	mustPlay(t, m, 0, "choose:attack:0")
	ti, err := m.WaitForTurn(context.Background(), 1, time.Second)
	if err != nil || ti.Status != "your_turn" || ti.Decision != nil {
		t.Fatalf("human after the answer: %q %v decision %+v", ti.Status, err, ti.Decision)
	}
}

// TestAgentWaitsWhileHumanDecides: the agent (seat 1) destroys the human's Slime on its own
// turn. Until the human answers, the agent has no legal action, its play is refused and
// wait_for_my_turn keeps waiting; the answer wakes it.
func TestAgentWaitsWhileHumanDecides(t *testing.T) {
	m := slimeMatch(t, 0, 0)
	killSlime(t, m)
	ti, err := m.WaitForTurn(context.Background(), 1, 50*time.Millisecond)
	if err != nil || ti.Status != "still_waiting" {
		t.Fatalf("agent wait during the human's decision = %q, %v; want still_waiting", ti.Status, err)
	}
	if len(ti.Legal) != 0 || ti.Decision != nil {
		t.Fatalf("agent legal %v, decision %+v; want none (the human decides)", ti.Legal, ti.Decision)
	}
	if ti.View.Decision == nil || ti.View.Decision.Decider != 0 {
		t.Fatalf("view.decision = %+v, want the human's public decision", ti.View.Decision)
	}
	for _, id := range []string{"end_turn", "end_battle", "choose:skip"} {
		if _, err := m.Play(1, id, "r"); !errors.Is(err, engine.ErrNotYourTurn) {
			t.Fatalf("agent play %q during the human's decision: %v, want ErrNotYourTurn", id, err)
		}
	}
	ch := waitAsync(m, 1, 2*time.Second)
	select {
	case r := <-ch:
		t.Fatalf("agent woke before the human answered: %q", r.ti.Status)
	case <-time.After(50 * time.Millisecond):
	}
	mustPlay(t, m, 0, "choose:skip")
	r := <-ch
	if r.err != nil || r.ti.Status != "your_turn" || len(r.ti.Legal) == 0 {
		t.Fatalf("agent after the answer: %q %v legal %v", r.ti.Status, r.err, r.ti.Legal)
	}
}
