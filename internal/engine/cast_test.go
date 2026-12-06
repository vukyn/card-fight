package engine

import (
	"errors"
	"slices"
	"testing"
)

// castFake handles the ids in handled and records every OnCast call.
type castFake struct {
	handled map[string]bool
	casts   []Card
}

func newCastFake(ids ...string) *castFake {
	f := &castFake{handled: map[string]bool{}}
	for _, id := range ids {
		f.handled[id] = true
	}
	return f
}

func (f *castFake) Handles(id string) bool                                         { return f.handled[id] }
func (f *castFake) OnDestroyed(EffectAPI, PlayerID, Card)                          {}
func (f *castFake) OnGraveyard(EffectAPI, PlayerID, Card)                          {}
func (f *castFake) OnKill(EffectAPI, PlayerID, Card)                               {}
func (f *castFake) OnActivate(EffectAPI, PlayerID, Card, string)                   {}
func (f *castFake) ChoiceOptions(EffectAPI, PlayerID, Card, string) []ChoiceOption { return nil }
func (f *castFake) OnChoice(EffectAPI, PlayerID, Card, string, string)             {}
func (f *castFake) OnTurnEnd(EffectAPI, PlayerID, Card)                            {}
func (f *castFake) OnAttack(EffectAPI, PlayerID, Card) AttackMod                   { return AttackMod{} }
func (f *castFake) OnCast(_ EffectAPI, _ PlayerID, c Card)                         { f.casts = append(f.casts, c) }

// castGateFake is a castFake with a CastGate that answers open and records the hand size the
// gate saw.
type castGateFake struct {
	*castFake
	open     bool
	handSeen []int
}

func (f *castGateFake) CanCast(api EffectAPI, _ PlayerID, _ Card) bool {
	f.handSeen = append(f.handSeen, api.HandCount())
	return f.open
}

// instant is an instant spell card with a cast effect.
func instant(id, name string) Card {
	return Card{ID: id, Name: name, Type: CardTypeSpell, Spell: SpellInstant, Effects: []Effect{{Trigger: TriggerCast, Text: "x"}}}
}

func hasActionID(g *Game, p PlayerID, id string) bool {
	return slices.ContainsFunc(g.LegalActions(p), func(a Action) bool { return a.ID == id })
}

func TestCastLegalOnlyInMain(t *testing.T) {
	g := setup(t)
	g.effects = newCastFake("bolt")
	g.hands[0] = []Card{instant("bolt", "Bolt")}

	for _, ph := range []Phase{PhaseMain1, PhaseMain2} {
		g.forcePhase(ph)
		if !hasActionID(g, 0, "cast:0") {
			t.Fatalf("%s: cast:0 missing from %v", ph, g.LegalActions(0))
		}
	}
	for _, a := range g.LegalActions(0) {
		if a.ID == "cast:0" && (a.Type != ActCast || a.HandIdx != 0) {
			t.Fatalf("cast action %+v", a)
		}
	}
	for _, ph := range []Phase{PhaseBattle, PhaseEnd} {
		g.forcePhase(ph)
		if hasPrefixID(g, 0, "cast:") {
			t.Fatalf("%s: cast listed", ph)
		}
	}

	g.forcePhase(PhaseMain1)
	g.current = 1
	g.hands[1] = []Card{instant("bolt", "Bolt")}
	if hasPrefixID(g, 0, "cast:") {
		t.Fatal("cast listed in the opponent's turn")
	}
	g.current = 0

	g.offers = []offer{{owner: 0, card: instant("bolt", "Bolt")}}
	if hasPrefixID(g, 0, "cast:") {
		t.Fatal("cast listed while an offer is queued")
	}
	g.offers = nil

	g.decision = &Decision{Decider: 0, Card: instant("bolt", "Bolt"), Options: []ChoiceOption{{ID: "a", Label: "A", LabelEN: "A"}}}
	if hasPrefixID(g, 0, "cast:") {
		t.Fatal("cast listed while a decision is open")
	}
	g.decision = nil

	g.effects = newCastFake()
	if hasPrefixID(g, 0, "cast:") {
		t.Fatal("cast listed for a spell without a loaded effect")
	}
}

func TestCastGate(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{instant("bolt", "Bolt"), {ID: "c1", Name: "C1", ATK: 1, DEF: 1}}

	closed := &castGateFake{castFake: newCastFake("bolt"), open: false}
	g.effects = closed
	if hasPrefixID(g, 0, "cast:") {
		t.Fatal("cast listed while the gate is closed")
	}
	if len(closed.handSeen) == 0 || closed.handSeen[0] != 2 {
		t.Fatalf("gate saw hand %v, want 2 (spell still in hand)", closed.handSeen)
	}

	g.effects = &castGateFake{castFake: newCastFake("bolt"), open: true}
	if !hasActionID(g, 0, "cast:0") {
		t.Fatal("cast missing while the gate is open")
	}

	g.effects = newCastFake("bolt")
	if !hasActionID(g, 0, "cast:0") {
		t.Fatal("cast missing without a CastGate")
	}
}

func TestCastResolves(t *testing.T) {
	g := setup(t)
	f := newCastFake("bolt")
	g.effects = f
	spell := instant("bolt", "Bolt")
	g.hands[0] = []Card{spell, {ID: "c1", Name: "C1", ATK: 1, DEF: 1}}

	evs := mustApply(t, g, 0, "cast:0")
	var types []EventType
	for _, e := range evs {
		types = append(types, e.Type)
		if e.Type == EvDestroy || e.Type == EvDiscard {
			t.Fatalf("unexpected %s event", e.Type)
		}
	}
	if len(evs) != 2 || evs[0].Type != EvCast || evs[1].Type != EvEffect {
		t.Fatalf("events %v, want [cast effect]", types)
	}
	if evs[0].Detail != SpellInstant || evs[0].Player != 0 || evs[0].Card == nil || evs[0].Card.ID != "bolt" {
		t.Fatalf("cast event %+v", evs[0])
	}
	if evs[1].Detail != TriggerCast || evs[1].Card == nil || evs[1].Card.ID != "bolt" {
		t.Fatalf("effect event %+v", evs[1])
	}
	if len(f.casts) != 1 || f.casts[0].ID != "bolt" {
		t.Fatalf("OnCast calls %v", f.casts)
	}
	if d := g.discard[0]; len(d) == 0 || d[len(d)-1].ID != "bolt" {
		t.Fatalf("discard %v, want bolt last", d)
	}
	if len(g.hands[0]) != 1 || g.hands[0][0].ID != "c1" {
		t.Fatalf("hand %v", g.hands[0])
	}
	if g.summoned || !hasPrefixID(g, 0, "summon:0:") {
		t.Fatal("cast used the turn's summon")
	}
}

func TestCastRunsHandEmpty(t *testing.T) {
	g := setup(t)
	g.effects = newCastFake("bolt")
	g.hands[0] = []Card{instant("bolt", "Bolt")}
	u := unit(1, 1, StanceAttack, 1)
	u.Card.SelfDestruct = []string{SDHandEmpty}
	g.setField(0, u)

	evs := mustApply(t, g, 0, "cast:0")
	if !slices.ContainsFunc(evs, func(e Event) bool { return e.Type == EvSelfDestruct && e.Detail == SDHandEmpty }) {
		t.Fatalf("no hand_empty self-destruct in %v", evs)
	}
	if g.fields[0][0] != nil {
		t.Fatal("unit still on the field")
	}
}

func TestSpellNeverSummoned(t *testing.T) {
	g := setup(t)
	g.effects = newCastFake("goblin_spell")
	spell := instant("goblin_spell", "Goblin Spell")
	spell.Faction = "goblin"
	g.hands[0] = []Card{spell}
	g.decks[0] = []Card{spell, {ID: "c1", Name: "C1", ATK: 1, DEF: 1}}

	for _, a := range g.LegalActions(0) {
		if a.Type == ActSummon && a.HandIdx == 0 {
			t.Fatalf("spell listed as a summon: %s", a.ID)
		}
	}

	api := effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerCast, private: true}
	if got := api.HandCards(Presence{Contains: "Goblin"}, nil); len(got) != 0 {
		t.Fatalf("HandCards contains: %v", got)
	}
	if got := api.HandCards(Presence{Faction: "goblin"}, nil); len(got) != 0 {
		t.Fatalf("HandCards faction: %v", got)
	}
	if api.HasCard(ZoneHand, "goblin_spell") {
		t.Fatal("HasCard found a spell in hand")
	}
	if err := api.SummonCard(ZoneDeck, "goblin_spell", 0, StanceAttack); err == nil {
		t.Fatal("SummonCard summoned a spell")
	}
	if len(g.decks[0]) != 2 || g.fields[0][0] != nil {
		t.Fatal("refused SummonCard moved something")
	}
	if got := api.AllHandCards(); len(got) != 1 || got[0].ID != "goblin_spell" {
		t.Fatalf("AllHandCards %v", got)
	}
	public := effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerCast}
	if got := public.AllHandCards(); got != nil {
		t.Fatalf("AllHandCards outside a private decision: %v", got)
	}
}

func TestAllHandCardsDedupInHandOrder(t *testing.T) {
	g := setup(t)
	a := Card{ID: "a", Name: "A", ATK: 1, DEF: 1}
	b := instant("b", "B")
	g.hands[0] = []Card{b, a, b, a}
	api := effectAPI{g: g, hook: hookOptions, owner: 0, slot: -1, private: true}
	got := api.AllHandCards()
	if len(got) != 2 || got[0].ID != "b" || got[1].ID != "a" {
		t.Fatalf("AllHandCards %v", got)
	}
}

// allHooks is every hook kind an effectAPI can be handed.
var allHooks = []hookKind{hookDestroyed, hookGraveyard, hookOptions, hookChoice, hookKill, hookActivate, hookField, hookTurnEnd, hookGate, hookAttack, hookCast, hookCastGate}

func TestDiscardOnlyInCastChoice(t *testing.T) {
	g := setup(t)
	c1 := Card{ID: "c1", Name: "C1", ATK: 1, DEF: 1}
	g.hands[0] = []Card{c1}

	for _, h := range allHooks {
		for _, trig := range []string{TriggerCast, TriggerPerTurn, "graveyard", ""} {
			if h == hookChoice && trig == TriggerCast {
				continue
			}
			api := effectAPI{g: g, hook: h, owner: 0, slot: -1, trigger: trig, private: true}
			if err := api.Discard("c1"); err == nil {
				t.Fatalf("hook %d trigger %q: Discard allowed", h, trig)
			}
		}
	}
	if len(g.hands[0]) != 1 || len(g.discard[0]) != 0 {
		t.Fatal("a refused Discard moved a card")
	}

	api := effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerCast}
	if err := api.Discard("missing"); err == nil {
		t.Fatal("Discard of a missing card succeeded")
	}
	start := len(g.log)
	if err := api.Discard("c1"); err != nil {
		t.Fatal(err)
	}
	if len(g.hands[0]) != 0 || len(g.discard[0]) != 1 || g.discard[0][0].ID != "c1" {
		t.Fatalf("hand %v discard %v", g.hands[0], g.discard[0])
	}
	evs := g.log[start:]
	if len(evs) != 1 || evs[0].Type != EvDiscard || evs[0].Player != 0 || evs[0].Card == nil || evs[0].Card.ID != "c1" {
		t.Fatalf("events %+v, want one discard of c1", evs)
	}
}

func TestHandCountEveryHook(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{{ID: "a"}, instant("b", "B")}
	g.hands[1] = []Card{{ID: "c"}}
	for _, h := range allHooks {
		if n := (effectAPI{g: g, hook: h, owner: 0, slot: -1}).HandCount(); n != 2 {
			t.Fatalf("hook %d: HandCount %d, want 2", h, n)
		}
		if n := (effectAPI{g: g, hook: h, owner: 1, slot: -1}).HandCount(); n != 1 {
			t.Fatalf("hook %d: HandCount %d for owner 1, want 1", h, n)
		}
	}
}

func castAPI(g *Game, hook hookKind, trigger string) effectAPI {
	return effectAPI{g: g, hook: hook, owner: 0, card: instant("bolt", "Bolt"), slot: -1, trigger: trigger}
}

func TestPayHPInCast(t *testing.T) {
	g := setup(t)
	api := castAPI(g, hookCast, TriggerCast)
	g.hp[0] = 30
	if err := api.PayHP(3); err != nil {
		t.Fatal(err)
	}
	if e := g.log[len(g.log)-1]; g.hp[0] != 27 || e.Type != EvCost || e.Amount != 3 || e.Detail != "hp" {
		t.Fatalf("hp %d event %+v", g.hp[0], e)
	}
	g.hp[0] = 3
	before := len(g.log)
	if err := api.PayHP(3); !errors.Is(err, ErrBadPayment) || g.hp[0] != 3 || len(g.log) != before {
		t.Fatalf("err %v hp %d", err, g.hp[0])
	}
}

func TestAddCounterAtInCastChoice(t *testing.T) {
	g := setup(t)
	tok := unit(1, 1, StanceAttack, 1)
	tok.Card.Token = true
	g.setField(0, nil, unit(2, 2, StanceAttack, 1), tok)
	api := castAPI(g, hookChoice, TriggerCast)
	if err := api.AddCounterAt("growth", 1); err != nil {
		t.Fatal(err)
	}
	if e := g.log[len(g.log)-1]; g.fields[0][1].Counters["growth"] != 1 || e.Type != EvCounter || *e.Slot != 1 || e.Amount != 1 || e.Detail != "growth" {
		t.Fatalf("event %+v", e)
	}
	if err := api.AddCounterAt("growth", 2); err != nil || g.fields[0][2].Counters["growth"] != 1 {
		t.Fatalf("token: err %v", err)
	}
	if err := api.AddCounterAt("growth", 1); err != nil || g.fields[0][1].Counters["growth"] != 2 {
		t.Fatalf("second: err %v", err)
	}
	before := len(g.log)
	if err := api.AddCounterAt("growth", 1); err != nil || g.fields[0][1].Counters["growth"] != 2 || len(g.log) != before {
		t.Fatalf("cap: err %v", err)
	}
}

func TestAddCounterAtRefused(t *testing.T) {
	g := setup(t)
	g.setField(0, nil, unit(2, 2, StanceAttack, 1))
	g.setField(1, unit(3, 3, StanceAttack, 1), unit(3, 3, StanceAttack, 1))
	for name, c := range map[string]struct {
		api  effectAPI
		kind string
		slot int
	}{
		"cast hook":      {castAPI(g, hookCast, TriggerCast), "growth", 1},
		"kill hook":      {castAPI(g, hookKill, TriggerCast), "growth", 1},
		"per turn":       {castAPI(g, hookChoice, TriggerPerTurn), "growth", 1},
		"unknown kind":   {castAPI(g, hookChoice, TriggerCast), "evil2", 1},
		"slot -1":        {castAPI(g, hookChoice, TriggerCast), "growth", -1},
		"slot MaxField":  {castAPI(g, hookChoice, TriggerCast), "growth", g.rules.MaxField},
		"empty own slot": {castAPI(g, hookChoice, TriggerCast), "growth", 2},
		"opponent only":  {castAPI(g, hookChoice, TriggerCast), "growth", 0},
	} {
		before := len(g.log)
		if err := c.api.AddCounterAt(c.kind, c.slot); !errors.Is(err, ErrBadCounter) {
			t.Errorf("%s: err %v", name, err)
		}
		if len(g.log) != before || len(g.fields[0][1].Counters) != 0 || len(g.fields[1][0].Counters) != 0 {
			t.Errorf("%s: changed state", name)
		}
	}
}

func TestOwnFieldInCastGate(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(2, 2, StanceAttack, 1))
	got := castAPI(g, hookCastGate, TriggerCast).OwnField()
	if len(got) != 1 || got[0].Slot != 0 {
		t.Fatalf("own field %+v", got)
	}
}

func TestTrapNeverSummoned(t *testing.T) {
	g := setup(t)
	g.effects = newCastFake("goblin_trap")
	trap := Card{ID: "goblin_trap", Name: "Goblin Trap", Type: CardTypeTrap, Faction: "goblin"}
	g.hands[0] = []Card{trap}
	g.decks[0] = []Card{trap, {ID: "c1", Name: "C1", ATK: 1, DEF: 1}}

	for _, a := range g.LegalActions(0) {
		if a.Type == ActSummon && a.HandIdx == 0 {
			t.Fatalf("trap listed as a summon: %s", a.ID)
		}
	}
	if !trap.IsTrap() || trap.IsMonster() || !(Card{}).IsMonster() || !(Card{Type: "monster"}).IsMonster() {
		t.Fatal("trap/monster classification")
	}
	if (Presence{Name: "Goblin Trap"}).Matches(trap) || (Presence{Contains: "Goblin"}).Matches(trap) || (Presence{Faction: "goblin"}).Matches(trap) {
		t.Fatal("Presence matched a trap")
	}
	api := effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerCast, private: true}
	if got := api.HandCards(Presence{Faction: "goblin"}, nil); len(got) != 0 {
		t.Fatalf("HandCards faction: %v", got)
	}
	if api.HasCard(ZoneHand, "goblin_trap") {
		t.Fatal("HasCard found a trap in hand")
	}
	if err := api.SummonCard(ZoneDeck, "goblin_trap", 0, StanceAttack); err == nil {
		t.Fatal("SummonCard summoned a trap")
	}
	if len(g.decks[0]) != 2 || g.fields[0][0] != nil {
		t.Fatal("refused SummonCard moved something")
	}
}

// TestDamageInCast (EFX-088): Damage hits the opponent from an instant spell's on_cast; the gates
// and the cost hook deal nothing.
func TestDamageInCast(t *testing.T) {
	g := setup(t)
	if n := castAPI(g, hookCast, TriggerCast).Damage(3); n != 3 || g.hp[1] != g.rules.StartHP-3 || g.hp[0] != g.rules.StartHP {
		t.Fatalf("dealt %d hp %v", n, g.hp)
	}
	for _, h := range []hookKind{hookCastGate, hookCost} {
		if n := castAPI(g, h, TriggerCast).Damage(3); n != 0 {
			t.Fatalf("hook %v dealt %d", h, n)
		}
	}
}
