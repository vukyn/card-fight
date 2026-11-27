package engine

import (
	"slices"
	"testing"
)

// summonFake is a castFake that also runs the summoned hook and records its calls.
type summonFake struct {
	*castFake
	calls  []Card
	owners []PlayerID
	run    func(api EffectAPI)
	grave  func(api EffectAPI, c Card)
}

func (f *summonFake) OnGraveyard(api EffectAPI, _ PlayerID, c Card) {
	if f.grave != nil {
		f.grave(api, c)
	}
}

func (f *summonFake) OnSummoned(api EffectAPI, owner PlayerID, c Card) {
	f.calls = append(f.calls, c)
	f.owners = append(f.owners, owner)
	if f.run != nil {
		f.run(api)
	}
}

func summonedCard(id string) Card {
	return Card{ID: id, Name: id, ATK: 2, DEF: 2, Effects: []Effect{{Trigger: TriggerSummoned, Text: "x"}}}
}

func newSummonFake(ids ...string) *summonFake {
	return &summonFake{castFake: newCastFake(ids...)}
}

func TestSummonedFiresOnNormalSummon(t *testing.T) {
	g := setup(t)
	f := newSummonFake("gob")
	g.effects = f
	g.hands[0] = []Card{summonedCard("gob")}
	evs := mustApply(t, g, 0, "summon:0:0:attack")
	if len(f.calls) != 1 || f.calls[0].ID != "gob" || f.owners[0] != 0 {
		t.Fatalf("calls %+v owners %v", f.calls, f.owners)
	}
	n := len(evs)
	if evs[n-2].Type != EvSummon || evs[n-1].Type != EvEffect || evs[n-1].Detail != TriggerSummoned {
		t.Fatalf("events %v", eventTypes(evs))
	}
}

func TestSummonedAfterSacrificedGraveyard(t *testing.T) {
	g := setup(t)
	f := newSummonFake("gob", "fodder")
	g.effects = f
	fodder := &Unit{Card: Card{ID: "fodder", Name: "fodder", ATK: 1, DEF: 1, Effects: []Effect{{Trigger: "graveyard", Text: "x"}}}, Stance: StanceAttack, SummonedTurn: 1}
	g.setField(0, fodder)
	c := summonedCard("gob")
	c.Cost = Cost{Sacrifice: 1}
	g.hands[0] = []Card{c}
	evs := mustApply(t, g, 0, "summon:0:0:attack:0")
	var details []string
	for _, e := range evs {
		if e.Type == EvEffect {
			details = append(details, e.Detail)
		}
	}
	if len(details) != 2 || details[0] != "graveyard" || details[1] != TriggerSummoned {
		t.Fatalf("effect order %v", details)
	}
	if len(f.calls) != 1 {
		t.Fatalf("calls %d", len(f.calls))
	}
}

func TestSummonedNotOnEffectSummon(t *testing.T) {
	g := setup(t)
	f := newSummonFake("gob")
	g.effects = f
	g.hands[0] = []Card{summonedCard("gob")}
	api := effectAPI{g: g, hook: hookChoice, owner: 0, card: Card{ID: "src"}}
	if err := api.SummonCard(ZoneHand, "gob", 0, StanceAttack); err != nil {
		t.Fatal(err)
	}
	g.fields[0][0] = nil
	g.discard[0] = []Card{summonedCard("gob")}
	if err := api.SummonCard(ZoneGrave, "gob", 0, StanceAttack); err != nil {
		t.Fatal(err)
	}
	tok := Card{ID: "t_token", Name: "t", Token: true, ATK: 0, DEF: 1, Effects: []Effect{{Trigger: TriggerSummoned, Text: "x"}}}
	if err := api.SummonToken(0, 1, StanceDefense, tok); err != nil {
		t.Fatal(err)
	}
	if len(f.calls) != 0 {
		t.Fatalf("effect summons fired summoned: %+v", f.calls)
	}
}

func TestSummonedNotWithoutTrigger(t *testing.T) {
	g := setup(t)
	f := newSummonFake("plain")
	g.effects = f
	g.hands[0] = []Card{{ID: "plain", Name: "plain", ATK: 1, DEF: 1}}
	evs := mustApply(t, g, 0, "summon:0:0:attack")
	if len(f.calls) != 0 {
		t.Fatal("hook ran for a card without the trigger")
	}
	for _, e := range evs {
		if e.Type == EvEffect {
			t.Fatalf("effect event %+v", e)
		}
	}
}

func TestSummonedNotUnhandled(t *testing.T) {
	g := setup(t)
	f := newSummonFake()
	g.effects = f
	g.hands[0] = []Card{summonedCard("gob")}
	mustApply(t, g, 0, "summon:0:0:attack")
	if len(f.calls) != 0 {
		t.Fatal("hook ran for an unloaded script")
	}
}

func TestSummonedNoInterfaceNoCall(t *testing.T) {
	g := setup(t)
	g.effects = newCastFake("gob")
	g.hands[0] = []Card{summonedCard("gob")}
	evs := mustApply(t, g, 0, "summon:0:0:attack")
	for _, e := range evs {
		if e.Type == EvEffect {
			t.Fatalf("effect event without SummonEffects: %+v", e)
		}
	}
}

func TestSummonedHookKindPermissions(t *testing.T) {
	g := setup(t)
	f := newSummonFake("gob")
	g.effects = f
	var drew, healed, dmg, queued int
	var tokErr, atkErr, cntErr, payErr, sacErr, cardErr error
	f.run = func(api EffectAPI) {
		g.decks[0] = append(g.decks[0], Card{ID: "d"})
		drew = api.Draw(0, 1)
		g.hp[0] = 20
		healed = api.Heal(2)
		dmg = api.Damage(1)
		tokErr = api.SummonToken(0, 1, StanceDefense, Card{ID: "t_token", Name: "t", Token: true, DEF: 1})
		atkErr = api.AddATK(1)
		cntErr = api.AddCounter("good")
		payErr = api.PayHP(1)
		_, sacErr = api.Sacrifice(1)
		cardErr = api.SummonCard(ZoneHand, "x", 2, StanceAttack)
		api.Offer("", false)
		queued = len(g.offers)
	}
	g.hands[0] = []Card{summonedCard("gob")}
	mustApply(t, g, 0, "summon:0:0:attack")
	if drew != 1 || healed != 2 || dmg != 1 || tokErr != nil {
		t.Fatalf("allowed ops: drew %d healed %d dmg %d tok %v", drew, healed, dmg, tokErr)
	}
	for name, err := range map[string]error{"add_atk": atkErr, "add_counter": cntErr, "pay_hp": payErr, "sacrifice": sacErr, "summon_card": cardErr} {
		if err == nil {
			t.Errorf("%s allowed in summoned", name)
		}
	}
	if queued != 1 {
		t.Fatal("offer not accepted")
	}
}

// summonWithGraveFodder summons "gob" over a sacrificed card whose Xuống mộ runs grave.
func summonWithGraveFodder(t *testing.T, grave func(g *Game, api EffectAPI)) (*Game, *summonFake, []Event) {
	t.Helper()
	g := setup(t)
	f := newSummonFake("gob", "fodder")
	g.effects = f
	f.grave = func(api EffectAPI, _ Card) { grave(g, api) }
	fodder := &Unit{Card: Card{ID: "fodder", Name: "fodder", ATK: 1, DEF: 1, Effects: []Effect{{Trigger: "graveyard", Text: "x"}}}, Stance: StanceAttack, SummonedTurn: 1}
	g.setField(0, fodder)
	c := summonedCard("gob")
	c.Cost = Cost{Sacrifice: 1}
	g.hands[0] = []Card{c}
	evs := mustApply(t, g, 0, "summon:0:0:attack:0")
	return g, f, evs
}

func summonedEffectEvents(evs []Event) int {
	n := 0
	for _, e := range evs {
		if e.Type == EvEffect && e.Detail == TriggerSummoned {
			n++
		}
	}
	return n
}

func TestSummonedNotAfterGameOver(t *testing.T) {
	g, f, evs := summonWithGraveFodder(t, func(g *Game, api EffectAPI) {
		g.hp[1] = 1
		api.Damage(2)
	})
	if _, over := g.Winner(); !over {
		t.Fatal("game should be over")
	}
	if len(f.calls) != 0 || summonedEffectEvents(evs) != 0 {
		t.Fatalf("summoned fired after game over: calls %d", len(f.calls))
	}
}

func TestSummonedNotWhenUnitLeftItsSlot(t *testing.T) {
	_, f, evs := summonWithGraveFodder(t, func(g *Game, _ EffectAPI) {
		g.fields[0][0] = nil
	})
	if len(f.calls) != 0 || summonedEffectEvents(evs) != 0 {
		t.Fatalf("summoned fired for a unit that left: calls %d", len(f.calls))
	}
}

// summonHealFake is a summonFake that also answers the heal trigger, damaging by the amount healed.
type summonHealFake struct {
	*summonFake
	heals []int
}

func (f *summonHealFake) OnHeal(api EffectAPI, _ PlayerID, _ Card, amount int) {
	f.heals = append(f.heals, amount)
	api.Damage(amount)
}

// A heal made inside on_summoned is a heal like any other: a Khi hồi máu unit already on the
// owner's field answers it (EFX-039 x EFX-045). No loop: on_heal cannot heal or summon.
func TestSummonedHealFiresHealTrigger(t *testing.T) {
	g := setup(t)
	f := &summonHealFake{summonFake: newSummonFake("gob", "sov")}
	f.run = func(api EffectAPI) { api.Heal(3) }
	g.effects = f
	sov := &Unit{Card: Card{ID: "sov", Name: "sov", ATK: 1, DEF: 1, Effects: []Effect{{Trigger: TriggerHeal, Text: "x"}}}, Stance: StanceDefense, SummonedTurn: 1}
	g.setField(0, sov)
	g.hp[0], g.hp[1] = 20, 20
	g.hands[0] = []Card{summonedCard("gob")}
	evs := mustApply(t, g, 0, "summon:0:1:attack")
	if !slices.Equal(f.heals, []int{3}) || g.hp[0] != 23 || g.hp[1] != 17 {
		t.Fatalf("heals %v, hp %d / %d", f.heals, g.hp[0], g.hp[1])
	}
	var order []string
	for _, e := range evs {
		switch {
		case e.Type == EvEffect:
			order = append(order, "effect:"+e.Detail)
		case e.Type == EvHeal, e.Type == EvDamage:
			order = append(order, string(e.Type))
		}
	}
	if !slices.Equal(order, []string{"effect:" + TriggerSummoned, string(EvHeal), "effect:" + TriggerHeal, string(EvDamage)}) {
		t.Fatalf("events %v", order)
	}
}
