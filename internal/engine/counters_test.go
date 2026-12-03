package engine

import (
	"errors"
	"reflect"
	"testing"
)

// killAddCounter returns a hookFake whose on_kill adds one counter of kind and records the
// error and the count Counter reports afterwards.
func killAddCounter(kind string, errs *[]error, counts *[]int) *hookFake {
	return &hookFake{onKill: func(api EffectAPI, _ PlayerID, _ Card) {
		*errs = append(*errs, api.AddCounter(kind))
		*counts = append(*counts, api.Counter(kind))
	}}
}

func counterEvents(evs []Event) []Event {
	var out []Event
	for _, e := range evs {
		if e.Type == EvCounter {
			out = append(out, e)
		}
	}
	return out
}

func TestAddCounterViaKill(t *testing.T) {
	var errs []error
	var counts []int
	g := effectDuel(t, killAddCounter("growth", &errs, &counts), killUnit("whelp", 9, 7, StanceAttack), unit(1, 1, StanceAttack, 1))
	evs := mustApply(t, g, 0, "attack:0:0")
	if len(errs) != 1 || errs[0] != nil || !reflect.DeepEqual(counts, []int{1}) {
		t.Fatalf("errs %v counts %v", errs, counts)
	}
	got := counterEvents(evs)
	if len(got) != 1 {
		t.Fatalf("counter events %+v", got)
	}
	e := got[0]
	if e.Player != 0 || e.Card == nil || e.Card.ID != "whelp" || e.Slot == nil || *e.Slot != 0 || e.Detail != "growth" || e.Amount != 1 {
		t.Fatalf("counter event %+v", e)
	}
	want := []UnitCounter{{Kind: "growth", Label: "Growth", Count: 1}}
	for _, p := range []PlayerID{0, 1} {
		v := g.View(p)
		side := v.Me
		if p == 1 {
			side = v.Opponent
		}
		if u := side.Field[0]; u == nil || !reflect.DeepEqual(u.CounterView, want) {
			t.Fatalf("seat %d view unit %+v, want counters %+v", p, u, want)
		}
	}
	// The game's own unit never carries the view copy.
	if g.fields[0][0].CounterView != nil {
		t.Fatalf("game unit carries CounterView %+v", g.fields[0][0].CounterView)
	}
}

func TestCounterCapsWithoutEvent(t *testing.T) {
	var errs []error
	var counts []int
	g := effectDuel(t, killAddCounter("growth", &errs, &counts), killUnit("whelp", 9, 7, StanceAttack), unit(1, 1, StanceAttack, 1))
	var all []Event
	for i := range 3 {
		if i > 0 {
			g.fields[0][0].Attacked = false
			g.setField(1, unit(1, 1, StanceAttack, 1))
		}
		all = append(all, mustApply(t, g, 0, "attack:0:0")...)
	}
	for i, err := range errs {
		if err != nil {
			t.Fatalf("gain %d: %v", i, err)
		}
	}
	if !reflect.DeepEqual(counts, []int{1, 2, 2}) {
		t.Fatalf("counts %v, want [1 2 2]", counts)
	}
	got := counterEvents(all)
	if len(got) != 2 || got[0].Amount != 1 || got[1].Amount != 2 {
		t.Fatalf("counter events %+v, want amounts 1, 2", got)
	}
	if g.fields[0][0].Counters["growth"] != MaxCounters {
		t.Fatalf("counters %v", g.fields[0][0].Counters)
	}
}

func TestCountersLeaveWithUnit(t *testing.T) {
	var errs []error
	var counts []int
	g := effectDuel(t, killAddCounter("good", &errs, &counts), killUnit("squire", 9, 7, StanceAttack), unit(1, 1, StanceAttack, 1))
	mustApply(t, g, 0, "attack:0:0")
	if g.fields[0][0].Counters["good"] != 1 {
		t.Fatalf("counters %v", g.fields[0][0].Counters)
	}
	card := g.fields[0][0].Card
	g.destroy(0, 0)

	g.current, g.phase, g.summoned = 0, PhaseMain1, false
	g.hands[0] = []Card{card}
	mustApply(t, g, 0, "summon:0:0:attack")
	u := g.fields[0][0]
	if u == nil || len(u.Counters) != 0 {
		t.Fatalf("summoned again %+v", u)
	}
	if v := g.View(0).Me.Field[0]; v == nil || v.CounterView != nil {
		t.Fatalf("view %+v", v)
	}
}

func TestAddCounterUnknownKindErrors(t *testing.T) {
	for _, kind := range []string{"", "Growth", "rage"} {
		var errs []error
		var counts []int
		g := effectDuel(t, killAddCounter(kind, &errs, &counts), killUnit("whelp", 9, 7, StanceAttack), unit(1, 1, StanceAttack, 1))
		evs := mustApply(t, g, 0, "attack:0:0")
		if len(errs) != 1 || !errors.Is(errs[0], ErrBadCounter) {
			t.Fatalf("kind %q: errs %v", kind, errs)
		}
		if counts[0] != 0 || len(g.fields[0][0].Counters) != 0 || counterEvents(evs) != nil {
			t.Fatalf("kind %q: count %d counters %v", kind, counts[0], g.fields[0][0].Counters)
		}
	}
}

func TestAddCounterRefusedOutsideKill(t *testing.T) {
	var errs []error
	f := &hookFake{onDestroyed: func(api EffectAPI, _ PlayerID, _ Card) { errs = append(errs, api.AddCounter("growth")) }}
	victim := &Unit{Card: Card{ID: "victim", Name: "Victim", ATK: 1, DEF: 1, Effects: []Effect{{Trigger: "destroyed"}}}, Stance: StanceAttack, SummonedTurn: 1}
	g := effectDuel(t, f, unit(9, 1, StanceAttack, 1), victim)
	evs := mustApply(t, g, 0, "attack:0:0")
	if len(errs) != 1 || !errors.Is(errs[0], ErrBadCounter) {
		t.Fatalf("errs %v", errs)
	}
	if counterEvents(evs) != nil {
		t.Fatalf("counter events %+v", counterEvents(evs))
	}
}

func TestCounterViewOrder(t *testing.T) {
	g := setup(t)
	u := unit(3, 3, StanceAttack, 1)
	g.setField(0, u)
	api := effectAPI{g: g, hook: hookKill, owner: 0, card: u.Card, slot: 0, unit: u}
	if err := api.AddCounter("evil"); err != nil {
		t.Fatal(err)
	}
	if err := api.AddCounter("good"); err != nil {
		t.Fatal(err)
	}
	want := []UnitCounter{{Kind: "good", Label: "Good", Count: 1}, {Kind: "evil", Label: "Evil", Count: 1}}
	if got := g.View(0).Me.Field[0].CounterView; !reflect.DeepEqual(got, want) {
		t.Fatalf("view counters %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(CounterKinds, []CounterKind{{"growth", "Trưởng thành", "Growth", 2, false}, {"good", "Thiện", "Good", 2, false}, {"evil", "Ác", "Evil", 2, false}, {"bolt", "Lẫy", "Bolt", 5, true}, {"elixir", "Kim Đan", "Elixir", 3, true}, {"egg", "Trứng", "Egg", 2, false}, {"tribulation", "Nạn", "Tribulation", 9, true}}) {
		t.Fatalf("CounterKinds %+v", CounterKinds)
	}
}

func TestEveryCounterKindHasEnglish(t *testing.T) {
	for _, kind := range CounterKinds {
		if kind.LabelEN == "" {
			t.Errorf("counter kind %s has no LabelEN", kind.ID)
		}
	}
}
