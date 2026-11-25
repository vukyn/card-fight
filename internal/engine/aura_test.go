package engine

import (
	"testing"
)

// kingFake mirrors goblin_king.lua with id "king": +1 ATK per other "Goblin" on its owner's
// field. excludeSelf false counts the king itself too (the default convention).
type kingFake struct {
	includeSelf bool
}

func (f *kingFake) Handles(cardID string) bool                                     { return cardID == "king" }
func (f *kingFake) OnDestroyed(EffectAPI, PlayerID, Card)                          {}
func (f *kingFake) OnGraveyard(EffectAPI, PlayerID, Card)                          {}
func (f *kingFake) OnKill(EffectAPI, PlayerID, Card)                               {}
func (f *kingFake) OnTurnEnd(EffectAPI, PlayerID, Card)                            {}
func (f *kingFake) OnActivate(EffectAPI, PlayerID, Card, string)                   {}
func (f *kingFake) ChoiceOptions(EffectAPI, PlayerID, Card, string) []ChoiceOption { return nil }
func (f *kingFake) OnChoice(EffectAPI, PlayerID, Card, string, string)             {}

func (f *kingFake) OnField(api EffectAPI, _ PlayerID, _ Card) int {
	return api.CountOwnField("", "Goblin", !f.includeSelf)
}

func king(atk int, st Stance) *Unit {
	return &Unit{Card: Card{ID: "king", Name: "Goblin King", ATK: atk, DEF: 6, Effects: []Effect{{Trigger: TriggerOnField}}}, Stance: st, SummonedTurn: 1}
}

func goblinUnit(st Stance) *Unit {
	return &Unit{Card: Card{ID: "gs", Name: "Goblin Scout", ATK: 1, DEF: 1}, Stance: st, SummonedTurn: 1}
}

// auraGame: turn 3, the agent to act in Battle; fields as given; effects f.
func auraGame(t *testing.T, f Effects, agentUnits, humanUnits []*Unit) *Game {
	t.Helper()
	return slimeDuel(t, f, agentUnits, humanUnits)
}

func TestAuraCountsOwnGoblins(t *testing.T) {
	g := auraGame(t, &kingFake{}, []*Unit{goblinUnit(StanceDefense)}, []*Unit{king(8, StanceAttack), goblinUnit(StanceDefense), goblinUnit(StanceAttack)})
	if got := g.effectiveATK(human, 0); got != 10 {
		t.Fatalf("king effective ATK %d, want 10", got)
	}
	if u := g.View(human).Me.Field[0]; u.ATKAura != 2 || u.Card.ATK != 8 {
		t.Fatalf("own view king %+v", u)
	}
	if u := g.View(agent).Opponent.Field[0]; u.ATKAura != 2 {
		t.Fatalf("opponent view king %+v", u)
	}
	if u := g.View(human).Me.Field[1]; u.ATKAura != 0 {
		t.Fatalf("goblin has an aura %+v", u)
	}
}

func TestAuraExcludeSelfFlag(t *testing.T) {
	g := auraGame(t, &kingFake{includeSelf: true}, nil, []*Unit{king(8, StanceAttack), goblinUnit(StanceDefense), goblinUnit(StanceAttack)})
	if got := g.atkAura(human, 0); got != 3 {
		t.Fatalf("aura %d, want 3 (self included)", got)
	}
}

func TestAuraZeroForTokenAndOtherTrigger(t *testing.T) {
	tok := king(8, StanceAttack)
	tok.Card.Token = true
	other := king(8, StanceAttack)
	other.Card.Effects = []Effect{{Trigger: "kill"}}
	g := auraGame(t, &kingFake{}, nil, []*Unit{tok, other, goblinUnit(StanceAttack)})
	if a, b := g.atkAura(human, 0), g.atkAura(human, 1); a != 0 || b != 0 {
		t.Fatalf("auras %d %d, want 0 0", a, b)
	}
	if g := auraGame(t, nil, nil, []*Unit{king(8, StanceAttack), goblinUnit(StanceAttack)}); g.atkAura(human, 0) != 0 {
		t.Fatal("aura without effects")
	}
}

func TestBattleUsesAura(t *testing.T) {
	t.Run("attacker", func(t *testing.T) {
		g := auraGame(t, &kingFake{}, []*Unit{king(8, StanceAttack), goblinUnit(StanceDefense), goblinUnit(StanceDefense)}, []*Unit{unit(9, 0, StanceAttack, 1)})
		hp := g.hp[human]
		mustApply(t, g, agent, "attack:0:0")
		if g.fields[human][0] != nil || g.hp[human] != hp-1 || g.fields[agent][0] == nil {
			t.Fatalf("defender %+v, hp %d -> %d, king %+v", g.fields[human][0], hp, g.hp[human], g.fields[agent][0])
		}
	})
	t.Run("defender in attack stance", func(t *testing.T) {
		g := auraGame(t, &kingFake{}, []*Unit{unit(9, 0, StanceAttack, 1)}, []*Unit{king(8, StanceAttack), goblinUnit(StanceDefense), goblinUnit(StanceDefense)})
		mustApply(t, g, agent, "attack:0:0")
		if g.fields[agent][0] != nil || g.fields[human][0] == nil {
			t.Fatalf("attacker %+v, king %+v", g.fields[agent][0], g.fields[human][0])
		}
	})
}

func TestAuraFollowsFieldWithinTurn(t *testing.T) {
	g := auraGame(t, &kingFake{}, []*Unit{unit(5, 0, StanceAttack, 1)}, []*Unit{king(8, StanceDefense), goblinUnit(StanceAttack), goblinUnit(StanceAttack)})
	if got := g.effectiveATK(human, 0); got != 10 {
		t.Fatalf("before %d", got)
	}
	before := len(g.log)
	mustApply(t, g, agent, "attack:0:1")
	if g.fields[human][1] != nil {
		t.Fatal("goblin survived")
	}
	if got := g.effectiveATK(human, 0); got != 9 {
		t.Fatalf("after a goblin died: %d, want 9", got)
	}
	if got := typesOf(g.log[before:], EvBuff); len(got) != 0 {
		t.Fatalf("aura change emitted %v", got)
	}
}

func TestAuraCapped(t *testing.T) {
	k := king(95, StanceAttack)
	k.ATKBonus = 3
	g := auraGame(t, &kingFake{}, nil, []*Unit{k, goblinUnit(StanceAttack), goblinUnit(StanceAttack)})
	if got := g.effectiveATK(human, 0); got != MaxATK {
		t.Fatalf("effective ATK %d, want %d", got, MaxATK)
	}
	// The view sends only the part of the aura that fits under the cap, so card.atk +
	// atk_bonus + atk_aura in the view is the ATK battle uses.
	u := g.View(human).Me.Field[0]
	if sum := u.Card.ATK + u.ATKBonus + u.ATKAura; u.ATKAura != 1 || sum != MaxATK {
		t.Fatalf("view aura %d, sum %d, want aura 1 and sum %d", u.ATKAura, sum, MaxATK)
	}
	// Already at the cap without the aura: the view shows none.
	k.ATKBonus = 4
	if u := g.View(human).Me.Field[0]; u.ATKAura != 0 {
		t.Fatalf("view aura %d at the cap, want 0", u.ATKAura)
	}
}

func TestFieldHookReadOnly(t *testing.T) {
	g := auraGame(t, &kingFake{}, nil, []*Unit{king(8, StanceAttack), goblinUnit(StanceAttack)})
	g.decks[human] = []Card{{ID: "a", Name: "A"}}
	api := effectAPI{g: g, hook: hookField, owner: human, card: g.fields[human][0].Card, slot: 0, unit: g.fields[human][0]}
	before := len(g.log)
	if n := api.Draw(human, 1); n != 0 || len(g.log) != before {
		t.Fatalf("draw %d in on_field", n)
	}
	if err := api.SummonToken(human, 2, StanceAttack, Card{ID: "x_token", Name: "X", ATK: 1, DEF: 1}); err == nil {
		t.Fatal("summon_token allowed in on_field")
	}
	if got := api.CountOwnField("Goblin Scout", "", true); got != 1 {
		t.Fatalf("count by name %d", got)
	}
	// The aura is public on every view, so on_field must not see hidden cards.
	g.hands[human] = []Card{{ID: "secret", Name: "Secret"}}
	if api.HasCard(ZoneHand, "secret") || api.HasCard(ZoneDeck, "a") {
		t.Fatal("HasCard answered inside on_field")
	}
	choice := effectAPI{g: g, hook: hookChoice, owner: human, slot: -1}
	if got := choice.CountOwnField("", "Goblin", false); got != 0 {
		t.Fatalf("CountOwnField outside on_field = %d", got)
	}
}
