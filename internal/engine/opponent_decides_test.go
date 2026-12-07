package engine

import "testing"

// oppSlimeFake is slimeFake whose destroyed Slime offers the step to its owner's opponent (EFX-081).
type oppSlimeFake struct{ slimeFake }

func (f *oppSlimeFake) OnDestroyed(api EffectAPI, owner PlayerID, card Card) {
	f.destroyed = append(f.destroyed, card.ID)
	if card.ID == "slime" {
		api.OfferOpponent("")
	}
}

// oppSlimeKilled (EFX-081): the agent destroys the human's Slime; its step goes to the agent, the
// opponent of the Slime's owner. The options and the answer still run for the owner.
func oppSlimeKilled(t *testing.T) (*Game, *oppSlimeFake, []Event) {
	t.Helper()
	f := &oppSlimeFake{}
	g := slimeDuel(t, f, []*Unit{unit(7, 0, StanceAttack, 1)}, []*Unit{slimeUnit(2, 2, StanceAttack), unit(1, 1, StanceDefense, 1)})
	return g, f, mustApply(t, g, agent, "attack:0:0")
}

func TestOfferOpponentDecider(t *testing.T) {
	g, _, evts := oppSlimeKilled(t)
	d := g.View(human).Decision
	if d == nil || d.Decider != agent || !d.ByOpponent || d.Card.ID != "slime" || len(d.Options) == 0 {
		t.Fatalf("decision %+v", d)
	}
	if last := evts[len(evts)-1]; last.Type != EvDecision || last.Detail != "open" || last.Player != agent {
		t.Fatalf("open event %+v, want the decider (agent) as player", last)
	}
	if ids := legalIDs(g, human); len(ids) != 0 {
		t.Fatalf("card owner may act: %v", ids)
	}
	// Options were computed for the owner: the human's free slots 0 and 2.
	want := []string{"choose:attack:0", "choose:defense:0", "choose:attack:2", "choose:defense:2", "choose:skip"}
	if got := legalIDs(g, agent); !equalStrings(got, want) {
		t.Fatalf("decider legal %v, want %v", got, want)
	}
}

func TestOfferOpponentAnswerRunsForOwner(t *testing.T) {
	g, f, _ := oppSlimeKilled(t)
	evts := mustApply(t, g, agent, "choose:defense:2")
	if len(f.choices) != 1 || f.choices[0] != "defense:2" {
		t.Fatalf("choices %v", f.choices)
	}
	if u := g.fields[human][2]; u == nil || u.Card.ID != "slime_token" {
		t.Fatalf("token not on the owner's field: %+v", g.fields[human])
	}
	if g.decision != nil {
		t.Fatalf("decision still open: %+v", g.decision)
	}
	ans := evts[0]
	if ans.Type != EvDecision || ans.Player != agent || ans.Detail != "defense:2" {
		t.Fatalf("answer event %+v", ans)
	}
}
