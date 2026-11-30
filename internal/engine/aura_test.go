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
func (f *kingFake) OnAttack(EffectAPI, PlayerID, Card) AttackMod                   { return AttackMod{} }
func (f *kingFake) OnCast(EffectAPI, PlayerID, Card)                               {}
func (f *kingFake) OnTurnEnd(EffectAPI, PlayerID, Card)                            {}
func (f *kingFake) OnActivate(EffectAPI, PlayerID, Card, string)                   {}
func (f *kingFake) ChoiceOptions(EffectAPI, PlayerID, Card, string) []ChoiceOption { return nil }
func (f *kingFake) OnChoice(EffectAPI, PlayerID, Card, string, string)             {}

func (f *kingFake) OnField(api EffectAPI, _ PlayerID, _ Card) FieldBonus {
	return FieldBonus{Self: api.CountOwnField(Presence{Contains: "Goblin"}, !f.includeSelf)}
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
	if got := api.CountOwnField(Presence{Name: "Goblin Scout"}, true); got != 1 {
		t.Fatalf("count by name %d", got)
	}
	// The aura is public on every view, so on_field must not see hidden cards.
	g.hands[human] = []Card{{ID: "secret", Name: "Secret"}}
	if api.HasCard(ZoneHand, "secret") || api.HasCard(ZoneDeck, "a") {
		t.Fatal("HasCard answered inside on_field")
	}
	choice := effectAPI{g: g, hook: hookChoice, owner: human, slot: -1}
	if got := choice.CountOwnField(Presence{Contains: "Goblin"}, false); got != 0 {
		t.Fatalf("CountOwnField outside on_field = %d", got)
	}
}

// eliteFake mirrors the Elite Swordsman's Trên sân with id "elite": +others to every other
// unit on its owner's field, nothing to itself.
type eliteFake struct {
	kingFake
	others int
}

func (f *eliteFake) Handles(cardID string) bool { return cardID == "elite" || cardID == "king" }

func (f *eliteFake) OnField(api EffectAPI, owner PlayerID, card Card) FieldBonus {
	if card.ID == "king" {
		return f.kingFake.OnField(api, owner, card)
	}
	return FieldBonus{Others: f.others}
}

func elite(atk int) *Unit {
	return &Unit{Card: Card{ID: "elite", Name: "Elite Swordsman", ATK: atk, DEF: 5, Effects: []Effect{{Trigger: TriggerOnField}}}, Stance: StanceAttack, SummonedTurn: 1}
}

// TestAuraOthersTwoSources: two Elites each get +1 from the other and none from themselves; a
// plain unit beside them gets +2; the opponent's field gets nothing.
func TestAuraOthersTwoSources(t *testing.T) {
	g := auraGame(t, &eliteFake{others: 1}, []*Unit{unit(3, 3, StanceAttack, 1)}, []*Unit{elite(6), elite(6), unit(2, 2, StanceAttack, 1)})
	for slot, want := range []int{1, 1, 2} {
		if got := g.atkAura(human, slot); got != want {
			t.Errorf("slot %d aura %d, want %d", slot, got, want)
		}
	}
	if got := g.atkAura(agent, 0); got != 0 {
		t.Errorf("opponent aura %d, want 0", got)
	}
	if u := g.View(agent).Opponent.Field[2]; u.ATKAura != 2 {
		t.Errorf("opponent view aura %d, want 2", u.ATKAura)
	}
	if got := g.effectiveATK(human, 2); got != 4 {
		t.Errorf("effective ATK %d, want 4", got)
	}
}

// TestAuraOthersExcludesSelf: a lone Elite gets nothing from its own others bonus.
func TestAuraOthersExcludesSelf(t *testing.T) {
	g := auraGame(t, &eliteFake{others: 1}, nil, []*Unit{elite(6)})
	if got := g.atkAura(human, 0); got != 0 {
		t.Fatalf("aura %d, want 0", got)
	}
}

// TestAuraOthersReachesTokens: a token receives others' aura but never gives one, even when its
// card has an on_field effect; the Goblin King's own aura is unchanged beside an Elite.
func TestAuraOthersReachesTokens(t *testing.T) {
	tok := elite(1)
	tok.Card.Token = true
	g := auraGame(t, &eliteFake{others: 1}, nil, []*Unit{elite(6), tok, king(8, StanceAttack)})
	if got := g.atkAura(human, 1); got != 1 {
		t.Fatalf("token aura %d, want 1", got)
	}
	if got := g.atkAura(human, 0); got != 0 {
		t.Fatalf("elite aura %d, want 0 (the king gives no others; the elite token gives none)", got)
	}
	// King: self 0 Goblins besides itself (exclude self) + 1 from the Elite.
	if got := g.atkAura(human, 2); got != 1 {
		t.Fatalf("king aura %d, want 1", got)
	}
}

// TestAuraOthersCap: the summed aura keeps effective ATK at most MaxATK, and the view shows
// only the part that fits, so card.atk + atk_bonus + atk_aura is what battle uses.
func TestAuraOthersCap(t *testing.T) {
	big := unit(97, 1, StanceAttack, 1)
	g := auraGame(t, &eliteFake{others: 99}, nil, []*Unit{elite(6), elite(6), big})
	if got := g.atkAura(human, 2); got != MaxATK {
		t.Fatalf("aura %d, want capped at %d", got, MaxATK)
	}
	if got := g.effectiveATK(human, 2); got != MaxATK {
		t.Fatalf("effective ATK %d, want %d", got, MaxATK)
	}
	u := g.View(human).Me.Field[2]
	if sum := u.Card.ATK + u.ATKBonus + u.ATKAura; u.ATKAura != 2 || sum != MaxATK {
		t.Fatalf("view aura %d, sum %d, want aura 2 and sum %d", u.ATKAura, sum, MaxATK)
	}
}

func TestCountOwnTokensOnlyInOnField(t *testing.T) {
	tok := &Unit{Card: Card{ID: "x_token", Name: "X", ATK: 1, DEF: 1, Token: true}, Stance: StanceAttack}
	g := auraGame(t, &kingFake{}, nil, []*Unit{king(8, StanceAttack), tok, tok, goblinUnit(StanceDefense)})
	field := effectAPI{g: g, hook: hookField, owner: human, card: g.fields[human][0].Card, slot: 0, unit: g.fields[human][0]}
	if got := field.CountOwnTokens(); got != 2 {
		t.Fatalf("CountOwnTokens in on_field = %d, want 2", got)
	}
	choice := effectAPI{g: g, hook: hookChoice, owner: human, slot: -1}
	if got := choice.CountOwnTokens(); got != 0 {
		t.Fatalf("CountOwnTokens outside on_field = %d, want 0", got)
	}
}
