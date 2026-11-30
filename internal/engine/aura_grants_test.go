package engine

import "testing"

// grantFake gives each source unit (by card id) the FieldBonus configured for it.
type grantFake struct {
	kingFake
	bonus map[string]FieldBonus
}

func (f *grantFake) Handles(id string) bool {
	_, ok := f.bonus[id]
	return ok
}

func (f *grantFake) OnField(_ EffectAPI, _ PlayerID, c Card) FieldBonus { return f.bonus[c.ID] }

func srcUnit(id string) *Unit {
	return &Unit{Card: Card{ID: id, Name: "Source " + id, ATK: 1, DEF: 1, Effects: []Effect{{Trigger: TriggerOnField}}}, Stance: StanceAttack, SummonedTurn: 1}
}

func grantUnit(name, faction string, atk int) *Unit {
	return &Unit{Card: Card{ID: "t-" + name, Name: name, Faction: faction, ATK: atk, DEF: 1}, Stance: StanceAttack, SummonedTurn: 1}
}

func grantToken(name string) *Unit {
	u := grantUnit(name, "", 1)
	u.Card.Token = true
	return u
}

func grantGame(t *testing.T, bonus map[string]FieldBonus, humanUnits ...*Unit) *Game {
	t.Helper()
	return auraGame(t, &grantFake{bonus: bonus}, []*Unit{unit(9, 0, StanceAttack, 1), unit(9, 0, StanceAttack, 1)}, humanUnits)
}

var tayDu = AuraTarget{Presence: Presence{Faction: "tay_du"}}

func TestGrantTargets(t *testing.T) {
	src := func(to AuraTarget, atk int) map[string]FieldBonus {
		return map[string]FieldBonus{"src": {Grants: []AuraGrant{{To: to, ATK: atk}}}}
	}
	t.Run("faction", func(t *testing.T) {
		g := grantGame(t, src(tayDu, 2), srcUnit("src"), grantUnit("A", "tay_du", 3), grantUnit("B", "", 3))
		for slot, want := range map[int]int{1: 2, 2: 0} {
			if got := g.atkAura(human, slot); got != want {
				t.Fatalf("slot %d aura %d, want %d", slot, got, want)
			}
		}
	})
	t.Run("faction skips tokens", func(t *testing.T) {
		g := grantGame(t, src(tayDu, 2), srcUnit("src"), grantToken("Tok"))
		if got := g.atkAura(human, 1); got != 0 {
			t.Fatalf("token aura %d, want 0", got)
		}
	})
	t.Run("token", func(t *testing.T) {
		g := grantGame(t, src(AuraTarget{Token: true}, 1), srcUnit("src"), grantUnit("A", "tay_du", 3), grantToken("Tok"))
		if g.atkAura(human, 1) != 0 || g.atkAura(human, 2) != 1 {
			t.Fatalf("auras %d %d, want 0 1", g.atkAura(human, 1), g.atkAura(human, 2))
		}
	})
	t.Run("names", func(t *testing.T) {
		g := grantGame(t, src(AuraTarget{Names: []string{"Sun Wukong", "Lac Viet Child"}}, 2),
			srcUnit("src"), grantUnit("Sun Wukong", "tay_du", 3), grantToken("Lac Viet Child"))
		for slot, want := range map[int]int{1: 2, 2: 2} {
			if got := g.atkAura(human, slot); got != want {
				t.Fatalf("slot %d aura %d, want %d", slot, got, want)
			}
		}
	})
	t.Run("names skip others", func(t *testing.T) {
		g := grantGame(t, src(AuraTarget{Names: []string{"Sun Wukong"}}, 2), srcUnit("src"), grantUnit("Other", "tay_du", 3))
		if got := g.atkAura(human, 1); got != 0 {
			t.Fatalf("other aura %d, want 0", got)
		}
	})
	t.Run("source gets nothing from itself", func(t *testing.T) {
		s := srcUnit("src")
		s.Card.Faction = "tay_du"
		g := grantGame(t, src(tayDu, 2), s)
		if got := g.atkAura(human, 0); got != 0 {
			t.Fatalf("source aura %d, want 0", got)
		}
	})
}

func TestGrantsAddUp(t *testing.T) {
	g := grantGame(t, map[string]FieldBonus{
		"src":  {Grants: []AuraGrant{{To: tayDu, ATK: 2}}},
		"src2": {Grants: []AuraGrant{{To: tayDu, ATK: 2}}, Others: 1},
	}, srcUnit("src"), srcUnit("src2"), grantUnit("A", "tay_du", 3))
	if got := g.atkAura(human, 2); got != 5 {
		t.Fatalf("aura %d, want 5", got)
	}
	if got, _ := g.grantsFor(human, 2); got != 4 {
		t.Fatalf("grantsFor atk %d, want 4", got)
	}
}

func TestGrantATKClamp(t *testing.T) {
	g := grantGame(t, map[string]FieldBonus{"src": {Grants: []AuraGrant{{To: tayDu, ATK: 9}}}},
		srcUnit("src"), grantUnit("A", "tay_du", 95))
	if got := g.effectiveATK(human, 1); got != MaxATK {
		t.Fatalf("effective ATK %d, want %d", got, MaxATK)
	}
}

func TestGrantUndyingInBattle(t *testing.T) {
	g := grantGame(t, map[string]FieldBonus{"src": {Grants: []AuraGrant{{To: tayDu, Undying: 1}}}},
		srcUnit("src"), grantUnit("A", "tay_du", 1))
	if got := g.effectiveUndying(human, 1); got != 1 {
		t.Fatalf("undying %d, want 1", got)
	}
	evs := mustApply(t, g, agent, "attack:0:1")
	if len(eventsOf(evs, EvProtect)) != 1 || g.fields[human][1] == nil {
		t.Fatalf("first battle: events %v, target %+v", typesOf(evs), g.fields[human][1])
	}
	mustApply(t, g, agent, "attack:1:1")
	if g.fields[human][1] != nil {
		t.Fatal("target survived the second battle")
	}
}

func TestGrantStopsWhenSourceLeaves(t *testing.T) {
	g := grantGame(t, map[string]FieldBonus{"src": {Grants: []AuraGrant{{To: tayDu, ATK: 2, Undying: 1}}}},
		srcUnit("src"), grantUnit("A", "tay_du", 3))
	target := g.fields[human][1]
	target.UndyingUsed = 1
	if g.atkAura(human, 1) != 2 || g.effectiveUndying(human, 1) != 1 {
		t.Fatal("grant missing while the source stands")
	}
	g.fields[human][0] = nil
	if g.atkAura(human, 1) != 0 || g.effectiveUndying(human, 1) != 0 {
		t.Fatalf("grant stayed: aura %d undying %d", g.atkAura(human, 1), g.effectiveUndying(human, 1))
	}
	if target.UndyingUsed != 1 {
		t.Fatalf("UndyingUsed %d, want 1 kept", target.UndyingUsed)
	}
}

func TestGrantFromTokenIgnored(t *testing.T) {
	tok := srcUnit("src")
	tok.Card.Token = true
	g := grantGame(t, map[string]FieldBonus{"src": {Grants: []AuraGrant{{To: tayDu, ATK: 2, Undying: 1}}}},
		tok, grantUnit("A", "tay_du", 3))
	if a, u := g.grantsFor(human, 1); a != 0 || u != 0 {
		t.Fatalf("token granted %d %d", a, u)
	}
}

func TestGrantOwnSideOnly(t *testing.T) {
	g := grantGame(t, map[string]FieldBonus{"src": {Grants: []AuraGrant{{To: tayDu, ATK: 2, Undying: 1}}}},
		srcUnit("src"), grantUnit("A", "tay_du", 3))
	g.setField(agent, grantUnit("E", "tay_du", 3))
	if a, u := g.grantsFor(agent, 0); a != 0 || u != 0 {
		t.Fatalf("opponent unit got %d %d", a, u)
	}
}

func TestGrantViewMatchesBattle(t *testing.T) {
	g := grantGame(t, map[string]FieldBonus{"src": {Grants: []AuraGrant{{To: tayDu, ATK: 2, Undying: 1}}}},
		srcUnit("src"), grantUnit("A", "tay_du", 90))
	for _, v := range []*Unit{g.View(human).Me.Field[1], g.View(agent).Opponent.Field[1]} {
		if got := v.Card.ATK + v.ATKBonus + v.ATKAura; got != g.effectiveATK(human, 1) {
			t.Fatalf("view ATK %d, battle %d", got, g.effectiveATK(human, 1))
		}
		if got := v.Card.Undying + v.UndyingBonus; got != g.effectiveUndying(human, 1) {
			t.Fatalf("view undying %d, battle %d", got, g.effectiveUndying(human, 1))
		}
	}
}
