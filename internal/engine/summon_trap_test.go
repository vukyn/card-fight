package engine

import (
	"reflect"
	"slices"
	"testing"
)

// summonTrapFake is a castFake that runs summon traps and the summoned trigger: its gate answers
// gate, OnTriggerSummon returns result, and every call is recorded (EFX-033).
type summonTrapFake struct {
	*castFake
	gate     bool
	result   string
	gates    []SummonInfo
	fires    []SummonInfo
	summoned []string // card id per OnSummoned call
	order    []string // "trap" / "summoned" in call order
}

func (f *summonTrapFake) CanTriggerSummon(_ EffectAPI, _ PlayerID, _ Card, ev SummonInfo) bool {
	f.gates = append(f.gates, ev)
	return f.gate
}

func (f *summonTrapFake) OnTriggerSummon(_ EffectAPI, _ PlayerID, _ Card, ev SummonInfo) SummonTrapResult {
	f.fires = append(f.fires, ev)
	f.order = append(f.order, "trap")
	return SummonTrapResult{Action: f.result}
}

func (f *summonTrapFake) OnSummoned(_ EffectAPI, _ PlayerID, c Card) {
	f.summoned = append(f.summoned, c.ID)
	f.order = append(f.order, "summoned")
}

// Attacked traps are not part of these games, but TrapEffects is asked for every attack.
func (f *summonTrapFake) CanTrigger(EffectAPI, PlayerID, Card, AttackInfo) bool { return false }
func (f *summonTrapFake) OnTrigger(EffectAPI, PlayerID, Card, AttackInfo) TrapResult {
	return TrapResult{}
}

func goblinTrapCard() Card {
	return Card{ID: "gtrap", Name: "Goblin Trap", Type: CardTypeTrap, Faction: "goblin", Effects: []Effect{{Trigger: TriggerOppSummon, Text: "x"}}}
}

// pup is player 0's hand monster: a 3/3 with a Khi được Triệu hồi thường effect.
func pup() Card {
	return Card{ID: "pup", Name: "Pup", ATK: 3, DEF: 3, Faction: "goblin", Effects: []Effect{{Trigger: TriggerSummoned, Text: "x"}}}
}

// summonTrapGame is player 0's Main 1 on turn 3 with Pup in hand and an empty field; player 1
// has Goblin Trap set face down in zone 0 on turn 2.
func summonTrapGame(t *testing.T, gate bool, result string) (*Game, *summonTrapFake) {
	t.Helper()
	g := setup(t)
	f := &summonTrapFake{castFake: newCastFake("gtrap", "pup"), gate: gate, result: result}
	g.effects = f
	g.hands[0] = []Card{pup(), {ID: "filler", Name: "Filler", ATK: 1, DEF: 1}}
	g.setField(0)
	g.setField(1)
	g.spells[1][0] = &SpellSlot{Card: goblinTrapCard(), EquipTo: -1, FaceDown: true, SetTurn: 2}
	return g, f
}

func TestSummonTrapWindowOpensAfterNormalSummon(t *testing.T) {
	g, f := summonTrapGame(t, true, SummonTrapReturn)
	evs := apply(t, g, 0, "summon:0:1:attack")
	if len(evs) < 2 || evs[len(evs)-2].Type != EvSummon || evs[len(evs)-1].Type != EvDecision {
		t.Fatalf("events %+v", evs)
	}
	open := evs[len(evs)-1]
	if open.Player != 1 || open.Detail != "open" || open.Trigger != TriggerOppSummon || open.Card == nil || !reflect.DeepEqual(*open.Card, blankTrap()) {
		t.Fatalf("open %+v", open)
	}
	d := g.decision
	if d == nil || d.Decider != 1 || d.Window != "trap" || !d.Private || d.Trigger != TriggerOppSummon {
		t.Fatalf("decision %+v", d)
	}
	if want := []ChoiceOption{{ID: "trap:0", Label: "Goblin Trap", LabelEN: "Goblin Trap"}, {ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}; !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("options %+v", d.Options)
	}
	if len(g.LegalActions(0)) != 0 {
		t.Fatalf("the summoner can act: %v", g.LegalActions(0))
	}
	if len(f.summoned) != 0 {
		t.Fatal("Khi được Triệu hồi thường ran before the trap window")
	}
	if len(f.gates) != 1 || f.gates[0].Summoned != (AttackSide{Slot: 1, ID: "pup", Name: "Pup", Faction: "goblin", ATK: 3}) {
		t.Fatalf("gate saw %+v", f.gates)
	}
	if v := g.View(0).Decision; v == nil || len(v.Options) != 0 {
		t.Fatalf("summoner's view %+v, want the window with no options", v)
	}
}

func TestSummonTrapSkipRunsSummonedTrigger(t *testing.T) {
	g, f := summonTrapGame(t, true, SummonTrapReturn)
	apply(t, g, 0, "summon:0:1:attack")
	apply(t, g, 1, "choose:skip")
	if g.decision != nil || g.fields[0][1] == nil || g.fields[0][1].Card.ID != "pup" {
		t.Fatalf("after skip: decision %+v slot %+v", g.decision, g.fields[0][1])
	}
	if !slices.Equal(f.summoned, []string{"pup"}) || len(f.fires) != 0 {
		t.Fatalf("summoned %v fires %v", f.summoned, f.fires)
	}
	if g.spells[1][0] == nil {
		t.Fatal("a skipped trap left its zone")
	}
}

func TestSummonTrapReturnsToHand(t *testing.T) {
	g, f := summonTrapGame(t, true, SummonTrapReturn)
	apply(t, g, 0, "summon:0:1:attack")
	evs := apply(t, g, 1, "choose:trap:0")
	if len(eventsOf(evs, EvTrap)) != 1 || len(eventsOf(evs, EvReturn)) != 1 {
		t.Fatalf("events %+v", evs)
	}
	if eff := eventsOf(evs, EvEffect); len(eff) != 1 || eff[0].Detail != TriggerOppSummon {
		t.Fatalf("effect events %+v", eff)
	}
	ret := eventsOf(evs, EvReturn)[0]
	if ret.Player != 0 || ret.Card == nil || ret.Card.ID != "pup" || ret.Slot == nil || *ret.Slot != 1 || ret.HandIdx == nil {
		t.Fatalf("return %+v", ret)
	}
	if g.fields[0][1] != nil || !slices.ContainsFunc(g.hands[0], func(c Card) bool { return c.ID == "pup" }) {
		t.Fatal("Pup did not go back to the hand")
	}
	if g.spells[1][0] != nil || !slices.ContainsFunc(g.discard[1], func(c Card) bool { return c.ID == "gtrap" }) {
		t.Fatal("the fired trap did not reach the graveyard")
	}
	if len(f.summoned) != 0 {
		t.Fatal("Khi được Triệu hồi thường ran for a returned monster")
	}
	if g.summoned != true || slices.ContainsFunc(g.LegalActions(0), func(a Action) bool { return a.Type == ActSummon }) {
		t.Fatal("the turn's summon came back")
	}
}

func TestSummonTrapDestroys(t *testing.T) {
	g, f := summonTrapGame(t, true, SummonTrapDestroy)
	apply(t, g, 0, "summon:0:1:attack")
	evs := apply(t, g, 1, "choose:trap:0")
	if d := eventsOf(evs, EvDestroy); len(d) != 1 || d[0].Card == nil || d[0].Card.ID != "pup" {
		t.Fatalf("destroy events %+v", d)
	}
	if g.fields[0][1] != nil || !slices.ContainsFunc(g.discard[0], func(c Card) bool { return c.ID == "pup" }) {
		t.Fatal("Pup was not destroyed into the graveyard")
	}
	if len(f.summoned) != 0 {
		t.Fatal("Khi được Triệu hồi thường ran for a destroyed monster")
	}
}

func TestSummonTrapNoActionKeepsMonster(t *testing.T) {
	g, f := summonTrapGame(t, true, "")
	apply(t, g, 0, "summon:0:1:attack")
	apply(t, g, 1, "choose:trap:0")
	if g.fields[0][1] == nil || !slices.Equal(f.order, []string{"trap", "summoned"}) {
		t.Fatalf("slot %+v order %v", g.fields[0][1], f.order)
	}
}

func TestSummonTrapNoWindow(t *testing.T) {
	cases := map[string]func(g *Game){
		"set this turn": func(g *Game) { g.spells[1][0].SetTurn = g.turn },
		"gate closed":   nil,
		"attack trap":   func(g *Game) { g.spells[1][0].Card.Effects = []Effect{{Trigger: TriggerAttacked, Text: "x"}} },
		"face up":       func(g *Game) { g.spells[1][0].FaceDown = false },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			g, f := summonTrapGame(t, change != nil, SummonTrapReturn)
			if change != nil {
				change(g)
			}
			apply(t, g, 0, "summon:0:1:attack")
			if g.decision != nil || !slices.Equal(f.summoned, []string{"pup"}) {
				t.Fatalf("decision %+v summoned %v", g.decision, f.summoned)
			}
		})
	}
}

func TestSummonTrapNotForSpecialSummon(t *testing.T) {
	g, f := summonTrapGame(t, true, SummonTrapReturn)
	g.placeEffectUnit(0, 1, StanceAttack, pup(), "", 0)
	if g.decision != nil || len(f.gates) != 0 {
		t.Fatalf("a Triệu hồi ĐB opened the window: %+v", g.decision)
	}
}
