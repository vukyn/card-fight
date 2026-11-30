package engine

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// stepFake answers every decision with options from opts (keyed by step) and records what
// the choice hooks saw. A choice on "a" with id "go" offers the step "next".
type stepFake struct {
	opts    map[string][]ChoiceOption // by step
	private bool                      // the follow-up offer's privacy

	steps    []string // Step() seen by ChoiceOptions, in order
	privates []bool   // Private() seen by ChoiceOptions, in order
	hand     [][]Card
	activate [][]Card
}

func (f *stepFake) Handles(string) bool                          { return true }
func (f *stepFake) OnDestroyed(EffectAPI, PlayerID, Card)        {}
func (f *stepFake) OnGraveyard(EffectAPI, PlayerID, Card)        {}
func (f *stepFake) OnKill(EffectAPI, PlayerID, Card)             {}
func (f *stepFake) OnAttack(EffectAPI, PlayerID, Card) AttackMod { return AttackMod{} }
func (f *stepFake) OnCast(EffectAPI, PlayerID, Card)             {}
func (f *stepFake) OnTurnEnd(EffectAPI, PlayerID, Card)          {}
func (f *stepFake) OnActivate(api EffectAPI, _ PlayerID, _ Card, _ string) {
	f.activate = append(f.activate, api.HandCards(Presence{Contains: "Goblin"}, nil))
}

func (f *stepFake) ChoiceOptions(api EffectAPI, _ PlayerID, card Card, _ string) []ChoiceOption {
	f.steps = append(f.steps, card.ID+":"+api.Step())
	f.privates = append(f.privates, api.Private())
	f.hand = append(f.hand, api.HandCards(Presence{Contains: "Goblin"}, []string{"Goblin King"}))
	return f.opts[api.Step()]
}

func (f *stepFake) OnChoice(api EffectAPI, _ PlayerID, card Card, _ string, id string) {
	if card.ID == "a" && id == "go" && api.Step() == "" {
		api.Offer("next", f.private)
	}
}

// decisionGame starts a game in the agent's Main 1 with the given offers queued and opened.
func decisionGame(t *testing.T, f *stepFake, offers ...offer) *Game {
	t.Helper()
	g := newDefault(t, 1)
	g.forceState(agent, 3)
	g.effects = f
	g.forcePhase(PhaseMain1)
	g.offers = append(g.offers, offers...)
	g.openNextDecision()
	if g.decision == nil {
		t.Fatal("no decision opened")
	}
	return g
}

func TestFollowUpOfferOpensFirst(t *testing.T) {
	f := &stepFake{opts: map[string][]ChoiceOption{
		"":     {{ID: "go", Label: "Đi", LabelEN: "Đi"}},
		"next": {{ID: "done", Label: "Xong", LabelEN: "Xong"}},
	}}
	g := decisionGame(t, f,
		offer{owner: agent, card: Card{ID: "a", Name: "A"}, trigger: "destroyed"},
		offer{owner: agent, card: Card{ID: "b", Name: "B"}, trigger: "destroyed"})
	mustApply(t, g, agent, "choose:go")
	if d := g.decision; d == nil || d.Card.ID != "a" || d.Step != "next" {
		t.Fatalf("decision %+v, want a's step next", d)
	}
	mustApply(t, g, agent, "choose:done")
	if d := g.decision; d == nil || d.Card.ID != "b" || d.Step != "" {
		t.Fatalf("decision %+v, want b's first step", d)
	}
	want := []string{"a:", "a:next", "b:"}
	if !reflect.DeepEqual(f.steps, want) {
		t.Fatalf("steps %v, want %v", f.steps, want)
	}
}

func TestPrivateDecisionHiddenFromOpponent(t *testing.T) {
	f := &stepFake{opts: map[string][]ChoiceOption{
		"secret": {{ID: "x", Label: "Ex", LabelEN: "Ex"}, {ID: "y", Label: "Why", LabelEN: "Why"}},
	}}
	g := decisionGame(t, f, offer{owner: human, card: Card{ID: "c", Name: "C"}, trigger: "destroyed", step: "secret", private: true})

	if d := g.View(human).Decision; d == nil || len(d.Options) != 2 || !d.Private {
		t.Fatalf("decider view %+v", d)
	}
	v := g.View(agent)
	if v.Decision == nil || v.Decision.Options == nil || len(v.Decision.Options) != 0 || !v.Decision.Private {
		t.Fatalf("opponent view %+v", v.Decision)
	}
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, `"options":[]`) || strings.Contains(s, `"step"`) || strings.Contains(s, "secret") {
		t.Fatalf("opponent json leaks: %s", s)
	}
	if b, _ := json.Marshal(g.View(human)); strings.Contains(string(b), "secret") {
		t.Fatalf("decider json carries the step: %s", b)
	}
}

func TestAnswerEventCarriesLabel(t *testing.T) {
	f := &stepFake{opts: map[string][]ChoiceOption{"": {{ID: "x", Label: "Ex", LabelEN: "Ex"}}}}
	g := decisionGame(t, f, offer{owner: agent, card: Card{ID: "c", Name: "C"}, trigger: "destroyed"})
	for _, e := range g.log {
		if e.Type == EvDecision && e.Label != "" {
			t.Fatalf("open event has a label: %+v", e)
		}
	}
	evts := mustApply(t, g, agent, "choose:x")
	var found bool
	for _, e := range evts {
		if e.Type == EvDecision {
			found = true
			if e.Detail != "x" || e.Label != "Ex" {
				t.Fatalf("answer event %+v", e)
			}
		}
	}
	if !found {
		t.Fatal("no answer event")
	}
}

func TestHandReadsOnlyInPrivateChoice(t *testing.T) {
	f := &stepFake{opts: map[string][]ChoiceOption{"": {{ID: "x", Label: "Ex", LabelEN: "Ex"}}}}
	g := newDefault(t, 1)
	g.forceState(agent, 3)
	g.effects = f
	g.forcePhase(PhaseMain1)
	g.hands[agent] = []Card{
		{ID: "goblin_scout", Name: "Goblin Scout"},
		{ID: "goblin_king", Name: "Goblin King"},
		{ID: "goblin_scout", Name: "Goblin Scout"},
		{ID: "slime", Name: "Slime"},
	}
	g.offers = []offer{
		{owner: agent, card: Card{ID: "p", Name: "P"}, trigger: "destroyed", private: true},
		{owner: agent, card: Card{ID: "q", Name: "Q"}, trigger: "destroyed"},
	}
	g.openNextDecision()
	mustApply(t, g, agent, "choose:x")
	if len(f.hand) != 2 {
		t.Fatalf("ChoiceOptions calls %d, want 2", len(f.hand))
	}
	if want := []Card{{ID: "goblin_scout", Name: "Goblin Scout"}}; !reflect.DeepEqual(f.hand[0], want) {
		t.Fatalf("private HandCards %+v, want %+v", f.hand[0], want)
	}
	if f.hand[1] != nil {
		t.Fatalf("public HandCards %v, want nil", f.hand[1])
	}
	if !reflect.DeepEqual(f.privates, []bool{true, false}) {
		t.Fatalf("Private() %v", f.privates)
	}
	api := effectAPI{g: g, hook: hookActivate, owner: agent, slot: -1}
	f.OnActivate(api, agent, Card{}, TriggerFromGraveyard)
	if f.activate[0] != nil {
		t.Fatalf("OnActivate HandCards %v, want nil", f.activate[0])
	}
}

// TestHasCardOnlyInPrivateChoice: HasCard reads hidden cards, so it answers only while a
// private decision is asked or answered.
func TestHasCardOnlyInPrivateChoice(t *testing.T) {
	g := setup(t)
	g.hands[human] = []Card{whelp}
	for _, c := range []struct {
		name    string
		hook    hookKind
		private bool
		want    bool
	}{
		{"private options", hookOptions, true, true},
		{"private choice", hookChoice, true, true},
		{"public options", hookOptions, false, false},
		{"public choice", hookChoice, false, false},
		{"activate", hookActivate, true, false},
		{"destroyed", hookDestroyed, true, false},
		{"field", hookField, true, false},
	} {
		api := effectAPI{g: g, hook: c.hook, owner: human, slot: -1, private: c.private}
		if got := api.HasCard(ZoneHand, whelp.ID); got != c.want {
			t.Errorf("%s: HasCard = %v, want %v", c.name, got, c.want)
		}
	}
}

// TestHandCardsDedupKeepsFirstOrder: two copies of one soldier give one entry, at the place of
// its first appearance.
func TestHandCardsDedupKeepsFirstOrder(t *testing.T) {
	g := setup(t)
	scout := Card{ID: "goblin_scout", Name: "Goblin Scout"}
	warrior := Card{ID: "goblin_warrior", Name: "Goblin Warrior"}
	g.hands[agent] = []Card{scout, warrior, scout}
	api := effectAPI{g: g, hook: hookOptions, owner: agent, slot: -1, private: true}
	if got, want := api.HandCards(Presence{Contains: "Goblin"}, nil), []Card{scout, warrior}; !reflect.DeepEqual(got, want) {
		t.Fatalf("HandCards %+v, want %+v", got, want)
	}
}

// TestEndPhaseMultiStepDecision: a decision opened in the End phase that has a follow-up step
// holds the turn until the last step is answered.
func TestEndPhaseMultiStepDecision(t *testing.T) {
	f := &stepFake{opts: map[string][]ChoiceOption{
		"":     {{ID: "go", Label: "Đi", LabelEN: "Đi"}},
		"next": {{ID: "done", Label: "Xong", LabelEN: "Xong"}},
	}}
	g := setup(t)
	g.effects = f
	g.QueueOfferForTest(0, Card{ID: "a", Name: "A"})
	mustApply(t, g, 0, "end_turn")
	if g.Turn() != 3 || g.Phase() != PhaseEnd || g.decision == nil {
		t.Fatalf("turn=%d phase=%s decision=%+v, want the first step open in end", g.Turn(), g.Phase(), g.decision)
	}
	mustApply(t, g, 0, "choose:go")
	if g.Turn() != 3 || g.Phase() != PhaseEnd || g.decision == nil || g.decision.Step != "next" {
		t.Fatalf("turn=%d phase=%s decision=%+v, want step next open in end", g.Turn(), g.Phase(), g.decision)
	}
	mustApply(t, g, 0, "choose:done")
	if g.Turn() != 4 || g.Current() != 1 || g.Phase() != PhaseMain1 {
		t.Fatalf("turn=%d current=%d phase=%s, want 4 1 main1", g.Turn(), g.Current(), g.Phase())
	}
}
