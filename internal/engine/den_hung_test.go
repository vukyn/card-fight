package engine

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

// EFX-066: an environment's DEF bonus, and the graveyard-to-deck move (Đền Hùng).

func lacHongDefEnv(def int) Card {
	return Card{ID: "den_hung", Name: "Hung Temple", Type: CardTypeSpell, Spell: SpellEnvironment, Faction: "lac_hong", Environment: EnvStats{DEF: def, Faction: "lac_hong"}}
}

func lhUnit(id string, def int) *Unit {
	return &Unit{Card: Card{ID: id, Name: id, ATK: 1, DEF: def, Faction: "lac_hong"}, Stance: StanceAttack, SummonedTurn: 1}
}

func TestEnvDEFReachesMatchingUnitsOnBothFields(t *testing.T) {
	g := setup(t)
	env := lacHongDefEnv(1)
	g.envs[1] = &env // the opponent's environment still counts
	token := lhUnit("tok", 2)
	token.Card.Token = true
	g.setField(0, lhUnit("a", 2), unit(1, 2, StanceAttack, 1), token)
	g.setField(1, lhUnit("b", 3))
	if got := []int{g.effectiveDEF(0, 0), g.effectiveDEF(0, 1), g.effectiveDEF(0, 2), g.effectiveDEF(1, 0)}; !reflect.DeepEqual(got, []int{3, 2, 2, 4}) {
		t.Fatalf("effective DEF %v, want [3 2 2 4]", got)
	}
	// The view's def_aura is the part battle uses.
	if a := g.View(0).Me.Field[0].DEFAura; a != 1 {
		t.Fatalf("my def_aura %d, want 1", a)
	}
	if a := g.View(0).Opponent.Field[0].DEFAura; a != 1 {
		t.Fatalf("opponent def_aura %d, want 1", a)
	}
	if a := g.View(0).Me.Field[1].DEFAura; a != 0 {
		t.Fatalf("non-matching def_aura %d, want 0", a)
	}
	// Both environments add up.
	g.envs[0] = &env
	if got := g.effectiveDEF(0, 0); got != 4 {
		t.Fatalf("two environments: DEF %d, want 4", got)
	}
}

func TestEnvDEFWithoutFactionReachesTokens(t *testing.T) {
	g := setup(t)
	g.envs[0] = &Card{ID: "rock", Name: "Rock", Type: CardTypeSpell, Spell: SpellEnvironment, Environment: EnvStats{DEF: 2}}
	token := unit(1, 1, StanceAttack, 1)
	token.Card.Token = true
	g.setField(0, token)
	if got := g.effectiveDEF(0, 0); got != 3 {
		t.Fatalf("token DEF %d, want 3", got)
	}
}

func TestEnvDEFIsCappedAtMaxDEF(t *testing.T) {
	g := setup(t)
	env := lacHongDefEnv(9)
	g.envs[0] = &env
	g.setField(0, lhUnit("a", 95))
	if g.effectiveDEF(0, 0) != MaxDEF || g.View(0).Me.Field[0].DEFAura != MaxDEF-95 {
		t.Fatalf("DEF %d aura %d", g.effectiveDEF(0, 0), g.View(0).Me.Field[0].DEFAura)
	}
}

func TestEnvDEFUsedInBattle(t *testing.T) {
	g := setup(t)
	g.setField(0, &Unit{Card: Card{ID: "striker", Name: "Striker", ATK: 7, DEF: 1}, Stance: StanceAttack, SummonedTurn: 1})
	wall := lhUnit("wall", 6)
	wall.Stance = StanceDefense
	g.setField(1, nil, wall)
	env := lacHongDefEnv(1)
	g.envs[1] = &env
	g.forcePhase(PhaseBattle)
	mustApply(t, g, 0, "attack:0:1")
	// 7 ATK against DEF 6 + 1: the wall stands and the striker takes nothing.
	if g.fields[1][1] == nil || g.hp[0] != 30 {
		t.Fatalf("wall %v hp %d", g.fields[1][1], g.hp[0])
	}
}

func TestEnvDEFLeavesWithTheEnvironment(t *testing.T) {
	g := setup(t)
	env := lacHongDefEnv(2)
	g.envs[1] = &env
	g.setField(0, lhUnit("a", 1))
	if got := g.effectiveDEF(0, 0); got != 3 {
		t.Fatalf("DEF %d, want 3", got)
	}
	api := effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerCast}
	if err := api.DestroySpell(1, ZoneEnv); err != nil {
		t.Fatal(err)
	}
	if got, aura := g.effectiveDEF(0, 0), g.View(0).Me.Field[0].DEFAura; got != 1 || aura != 0 {
		t.Fatalf("after destroy: DEF %d aura %d", got, aura)
	}
	// A replacing environment without DEF gives none.
	g.envs[1] = &Card{ID: "sun", Name: "Nắng", Type: CardTypeSpell, Spell: SpellEnvironment, Environment: EnvStats{ATK: 1}}
	if got := g.effectiveDEF(0, 0); got != 1 {
		t.Fatalf("replaced: DEF %d, want 1", got)
	}
}

func TestRiseRespectsEnvDEF(t *testing.T) {
	g := waterGame(t)
	env := lacHongDefEnv(1)
	g.envs[0] = &env
	lh := lhUnit("lh", 2) // 2 + 1 = 3: stays at level 3
	plain := wUnit("plain", 2)
	g.setField(0, lh, plain)
	g.raiseWater(3, waterSource, 0)
	if got := fieldIDs(g, 0)[:2]; !reflect.DeepEqual(got, []string{"lh", "-"}) {
		t.Fatalf("field %v", got)
	}
}

// graveGame gives seat 0 the graveyard [a, spell, b, a] and a three-card deck.
func graveGame(t *testing.T) *Game {
	t.Helper()
	g := setup(t)
	spell := Card{ID: "bolt", Name: "Bolt", Type: CardTypeSpell, Spell: SpellInstant}
	g.discard[0] = []Card{
		{ID: "a", Name: "A", ATK: 1, DEF: 1, Faction: "lac_hong"},
		spell,
		{ID: "b", Name: "B", ATK: 1, DEF: 1, Faction: "lac_hong"},
		{ID: "a", Name: "A", ATK: 2, DEF: 2, Faction: "lac_hong"},
	}
	g.decks[0] = []Card{{ID: "d1", Name: "D1"}, {ID: "d2", Name: "D2"}, {ID: "d3", Name: "D3"}}
	g.log = nil
	return g
}

func perTurnChoice(g *Game) effectAPI {
	return effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerPerTurn}
}

func TestGraveToDeckTakesTheOldestCopy(t *testing.T) {
	g := graveGame(t)
	if err := perTurnChoice(g).GraveToDeck("a"); err != nil {
		t.Fatal(err)
	}
	ids := func(cs []Card) []string {
		var out []string
		for _, c := range cs {
			out = append(out, c.ID)
		}
		return out
	}
	if got := ids(g.discard[0]); !reflect.DeepEqual(got, []string{"bolt", "b", "a"}) {
		t.Fatalf("graveyard %v", got)
	}
	if g.discard[0][2].ATK != 2 {
		t.Fatal("the later copy left instead of the oldest")
	}
	deck := ids(g.decks[0])
	if len(deck) != 4 || !slices.Contains(deck, "a") {
		t.Fatalf("deck %v", deck)
	}
	var types []EventType
	for _, e := range g.log {
		types = append(types, e.Type)
	}
	if !reflect.DeepEqual(types, []EventType{EvGraveToDeck, EvShuffle}) {
		t.Fatalf("events %v", types)
	}
	if e := g.log[0]; e.Player != 0 || e.Card == nil || e.Card.ID != "a" {
		t.Fatalf("event %+v", e)
	}
}

func TestGraveToDeckKeepsGraveMarksAligned(t *testing.T) {
	g := graveGame(t)
	g.graveUsed[0] = map[int]bool{2: true, 3: true} // b and the later a
	if err := perTurnChoice(g).GraveToDeck("a"); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g.graveUsed[0], map[int]bool{1: true, 2: true}) {
		t.Fatalf("marks %v", g.graveUsed[0])
	}
}

func TestGraveToDeckShufflesBySeed(t *testing.T) {
	order := func() []string {
		g := graveGame(t)
		if err := perTurnChoice(g).GraveToDeck("b"); err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, c := range g.decks[0] {
			out = append(out, c.ID)
		}
		return out
	}
	if a, b := order(), order(); !reflect.DeepEqual(a, b) {
		t.Fatalf("same seed, different decks: %v %v", a, b)
	}
}

func TestGraveToDeckRefusals(t *testing.T) {
	cases := map[string]struct {
		hook    hookKind
		trigger string
		id      string
	}{
		"missing card":    {hookChoice, TriggerPerTurn, "zzz"},
		"spell":           {hookChoice, TriggerPerTurn, "bolt"},
		"empty id":        {hookChoice, TriggerPerTurn, ""},
		"attack decision": {hookChoice, TriggerAttack, "a"},
		"activate hook":   {hookActivate, TriggerPerTurn, "a"},
		"options hook":    {hookOptions, TriggerPerTurn, "a"},
		"summoned choice": {hookChoice, TriggerSummoned, "a"},
	}
	for name, tc := range cases {
		g := graveGame(t)
		api := effectAPI{g: g, hook: tc.hook, owner: 0, slot: -1, trigger: tc.trigger}
		if err := api.GraveToDeck(tc.id); !errors.Is(err, ErrBadDeckMove) {
			t.Errorf("%s: err %v", name, err)
		}
		if len(g.discard[0]) != 4 || len(g.decks[0]) != 3 || len(g.log) != 0 {
			t.Errorf("%s: a refused move changed the zones or logged", name)
		}
	}
}

func TestGraveToDeckAfterGameOverDoesNothing(t *testing.T) {
	g := graveGame(t)
	g.over = true
	if err := perTurnChoice(g).GraveToDeck("a"); err != nil {
		t.Fatal(err)
	}
	if len(g.discard[0]) != 4 || len(g.decks[0]) != 3 || len(g.log) != 0 {
		t.Fatal("moved after game over")
	}
}
