package engine

import (
	"reflect"
	"slices"
	"testing"
)

// CRD-040: Xuống theo quân. A FollowSummon card in the hand is asked to come down beside another
// own monster of its faction that lands on its owner's field (any summon). Owner decisions 2026-12-10.

// followGeneral is a Tây Du monster with no rule of its own.
func followGeneral(id string) Card {
	return Card{ID: id, Name: id, ATK: 2, DEF: 2, Faction: "tay_du"}
}

// followSoldier is a Tây Du monster that follows Tây Du summons down from the hand.
func followSoldier() Card {
	return Card{ID: "soldier", Name: "Soldier", ATK: 4, DEF: 2, Faction: "tay_du", FollowSummon: &FollowSummon{Faction: "tay_du"}}
}

func isFollow(d *Decision) bool { return d != nil && d.Window == followWindow }

// countFollowOpens counts the follow decision-open events in evs.
func countFollowOpens(evs []Event) int {
	n := 0
	for _, e := range evs {
		if e.Type == EvDecision && e.Detail == "open" && e.Trigger == FollowSummonKeyword {
			n++
		}
	}
	return n
}

func followGame(t *testing.T, hand ...Card) *Game {
	t.Helper()
	g := setup(t)
	g.effects = &hookFake{}
	g.setField(0)
	g.setField(1)
	g.hands[0] = slices.Clone(hand)
	return g
}

// TestFollowAsksOnNormalSummon: a Tây Du Normal Summon asks the owner holding a Soldier; the
// question is private, names no hand index and offers every free slot in both stances, then skip.
// Yes is a Special Summon from the hand: counted, no Triệu hồi thường, the turn's summon untouched.
func TestFollowAsksOnNormalSummon(t *testing.T) {
	g := followGame(t, followGeneral("tang"), plainCard("keep"), followSoldier())
	evs := mustApply(t, g, 0, "summon:0:0:attack")
	d := g.decision
	if !isFollow(d) || d.Decider != 0 || !d.Private || d.Card.ID != "soldier" || d.Trigger != FollowSummonKeyword {
		t.Fatalf("decision %+v, want seat 0's private follow question on the soldier", d)
	}
	want := []string{"follow:1:attack", "follow:1:defense", "follow:2:attack", "follow:2:defense", "skip"}
	if got := optionIDs(d); !reflect.DeepEqual(got, want) {
		t.Fatalf("options %v, want %v", got, want)
	}
	if countFollowOpens(evs) != 1 {
		t.Fatalf("follow opens %d, want 1", countFollowOpens(evs))
	}
	if v := g.View(1).Decision; v == nil || len(v.Options) != 0 {
		t.Fatalf("opponent sees %+v, want the decision with no options", v)
	}
	if g.specialSummons[0] != 0 || g.SummonCount(0) != 1 {
		t.Fatalf("counts special %d summons %d before the answer", g.specialSummons[0], g.SummonCount(0))
	}
	evs = mustApply(t, g, 0, "choose:follow:2:defense")
	u := g.fields[0][2]
	if u == nil || u.Card.ID != "soldier" || u.Stance != StanceDefense || u.Foreign {
		t.Fatalf("slot 2 %+v, want the soldier in defense", u)
	}
	if got := handIDs(g.hands[0]); !reflect.DeepEqual(got, []string{"keep"}) {
		t.Fatalf("hand %v", got)
	}
	if g.specialSummons[0] != 1 || g.SummonCount(0) != 2 {
		t.Fatalf("counts special %d summons %d, want 1 and 2", g.specialSummons[0], g.SummonCount(0))
	}
	if !g.summoned {
		t.Fatal("the Normal Summon mark was lost")
	}
	var sum *Event
	for i := range evs {
		if evs[i].Type == EvSummon {
			sum = &evs[i]
		}
	}
	if sum == nil || sum.Normal || sum.Card.ID != "soldier" || *sum.Slot != 2 {
		t.Fatalf("summon event %+v", sum)
	}
	// The answer event is public and carries no hand index.
	for _, e := range evs {
		if e.Type == EvDecision && e.Detail != "follow:2:defense" {
			t.Fatalf("answer event %+v", e)
		}
	}
	if g.decision != nil {
		t.Fatalf("a Soldier landing asked again: %+v", g.decision)
	}
}

// TestFollowSkipMovesNothing: skip closes the question; the Soldier stays in the hand.
func TestFollowSkipMovesNothing(t *testing.T) {
	g := followGame(t, followGeneral("tang"), followSoldier())
	mustApply(t, g, 0, "summon:0:0:attack")
	mustApply(t, g, 0, "choose:skip")
	if g.decision != nil || occupied(g, 0) != 1 || !reflect.DeepEqual(handIDs(g.hands[0]), []string{"soldier"}) {
		t.Fatalf("decision %+v field %d hand %v", g.decision, occupied(g, 0), handIDs(g.hands[0]))
	}
}

// TestFollowOpensOnlyWithASoldierInHand pins the owner-approved leak (2026-12-10): the question
// opens only while the owner holds a card that may follow and has a free slot, so it never opens
// for a hand without one, a full field, another faction, a token, a copy of the follower, the
// opponent's landing or a unit that lands on the opponent's field.
func TestFollowOpensOnlyWithASoldierInHand(t *testing.T) {
	t.Run("no soldier", func(t *testing.T) {
		g := followGame(t, followGeneral("tang"), plainCard("keep"))
		if evs := mustApply(t, g, 0, "summon:0:0:attack"); countFollowOpens(evs) != 0 || g.decision != nil {
			t.Fatalf("opened without a Soldier: %+v", g.decision)
		}
	})
	t.Run("full field", func(t *testing.T) {
		g := followGame(t, followGeneral("tang"), followSoldier())
		g.setField(0, nil, unit(1, 1, StanceAttack, 1), unit(1, 1, StanceAttack, 1))
		if mustApply(t, g, 0, "summon:0:0:attack"); g.decision != nil {
			t.Fatalf("opened with no free slot: %+v", g.decision)
		}
		if len(g.follows) != 0 {
			t.Fatalf("follows left %v", g.follows)
		}
	})
	t.Run("other faction", func(t *testing.T) {
		other := followGeneral("lord")
		other.Faction = "lac_hong"
		g := followGame(t, other, followSoldier())
		if mustApply(t, g, 0, "summon:0:0:attack"); g.decision != nil {
			t.Fatalf("opened for another faction: %+v", g.decision)
		}
	})
	t.Run("token", func(t *testing.T) {
		g := followGame(t, followSoldier())
		summonToken(t, g, 0, 0)
		g.settle()
		if g.decision != nil {
			t.Fatalf("opened for a token: %+v", g.decision)
		}
	})
	t.Run("a soldier never pulls a soldier", func(t *testing.T) {
		g := followGame(t, followSoldier(), followSoldier())
		if mustApply(t, g, 0, "summon:0:0:attack"); g.decision != nil {
			t.Fatalf("a Soldier pulled a Soldier: %+v", g.decision)
		}
	})
	t.Run("opponent's landing", func(t *testing.T) {
		g := followGame(t, followGeneral("tang"))
		g.hands[1] = []Card{followSoldier()}
		if mustApply(t, g, 0, "summon:0:0:attack"); g.decision != nil {
			t.Fatalf("the opponent was asked: %+v", g.decision)
		}
	})
	t.Run("lands on the opponent's field", func(t *testing.T) {
		gift := followGeneral("gift")
		gift.SummonTo = SummonToOpponent
		g := followGame(t, gift, followSoldier())
		g.hands[1] = []Card{followSoldier()}
		if mustApply(t, g, 0, "summon:0:0:attack"); g.decision != nil {
			t.Fatalf("a foreign landing asked: %+v", g.decision)
		}
	})
	t.Run("refused special summon", func(t *testing.T) {
		s := followSoldier()
		s.OnePerField = true
		g := followGame(t, followGeneral("tang"), s)
		g.setField(0, nil, &Unit{Card: s, Stance: StanceAttack, SummonedTurn: 1})
		if mustApply(t, g, 0, "summon:0:0:attack"); g.decision != nil {
			t.Fatalf("opened for a Soldier that may not land: %+v", g.decision)
		}
	})
}

// TestFollowOnSpecialSummonsWithoutLimit: a Special Summon counts as a landing too (summon_free and
// an effect's summon), and there is no per-turn limit: each landing may pull one Soldier.
func TestFollowOnSpecialSummonsWithoutLimit(t *testing.T) {
	g := followGame(t, followSoldier(), followSoldier())
	g.rules.MaxField = 5
	g.setField(0)
	free := followGeneral("free")
	free.SummonFree = &SummonFree{OppTag: "kaiju"}
	g.hands[0] = append(g.hands[0], free)
	g.setField(1, kaijuUnit("theirs"))
	mustApply(t, g, 0, "summon_free:2:0:attack")
	if !isFollow(g.decision) {
		t.Fatalf("decision %+v after a summon_free, want the follow question", g.decision)
	}
	mustApply(t, g, 0, "choose:follow:1:attack")
	// An effect's Special Summon of a Tây Du card from the graveyard asks again.
	g.discard[0] = []Card{followGeneral("monk")}
	g.placeEffectUnit(0, 2, StanceAttack, followGeneral("monk"), string(ZoneGrave), 0)
	g.settle()
	if !isFollow(g.decision) {
		t.Fatalf("decision %+v after an effect summon, want the follow question", g.decision)
	}
	mustApply(t, g, 0, "choose:follow:3:attack")
	if n := occupied(g, 0); n != 4 || len(g.hands[0]) != 0 {
		t.Fatalf("field %d hand %v, want 4 units and an empty hand", n, handIDs(g.hands[0]))
	}
}

// TestFollowOneQuestionPerLanding: a batch of two Tây Du landings asks twice, one at a time.
func TestFollowOneQuestionPerLanding(t *testing.T) {
	g := followGame(t, followSoldier(), followSoldier())
	g.rules.MaxField = 5
	g.setField(0)
	g.placeEffectUnit(0, 0, StanceAttack, followGeneral("a"), "", 0)
	g.placeEffectUnit(0, 1, StanceAttack, followGeneral("b"), "", 0)
	g.settle()
	if !isFollow(g.decision) {
		t.Fatalf("decision %+v", g.decision)
	}
	mustApply(t, g, 0, "choose:skip")
	if !isFollow(g.decision) {
		t.Fatalf("second landing: decision %+v", g.decision)
	}
	mustApply(t, g, 0, "choose:follow:2:attack")
	if g.decision != nil || len(g.follows) != 0 {
		t.Fatalf("decision %+v follows %v", g.decision, g.follows)
	}
}

// TestFollowBeforeThirdSummonWindow pins the order: the follow question opens once the landing
// settled and before the third-summon window, which then counts the Soldier too.
func TestFollowBeforeThirdSummonWindow(t *testing.T) {
	var calls []string
	g, f := handGame(t, &calls, false, cometCard())
	tf := &thirdFake{handFake: f}
	g.effects = tf
	g.setField(0)
	g.hands[0] = []Card{followGeneral("tang"), followSoldier()}
	g.summons[0] = 2 // the Normal Summon is the third: both are due at once
	mustApply(t, g, 0, "summon:0:0:attack")
	if !isFollow(g.decision) {
		t.Fatalf("decision %+v, want the follow question first", g.decision)
	}
	evs := mustApply(t, g, 0, "choose:follow:1:attack")
	if !isThirdSummon(g.decision) || g.decision.Decider != 1 || countOpens(evs) != 1 {
		t.Fatalf("decision %+v after the Soldier, want seat 1's third-summon window", g.decision)
	}
	if len(tf.gates) == 0 || tf.gates[0].Count != 4 {
		t.Fatalf("third-summon gates %+v, want count 4", tf.gates)
	}
}

// TestFollowNeverAfterGameOver: game over drops every noted landing and notes no new one.
func TestFollowNeverAfterGameOver(t *testing.T) {
	g := followGame(t, followSoldier())
	g.follows = []followDue{{player: 0, card: followGeneral("tang")}}
	g.gameOver(1, "test")
	if g.openFollow() || g.decision != nil || g.follows != nil {
		t.Fatalf("opened after game over: %+v %v", g.decision, g.follows)
	}
	g = followGame(t, followSoldier())
	g.over = true
	g.noteFollow(0, 0, followGeneral("tang"), false)
	if len(g.follows) != 0 {
		t.Fatalf("noted after game over: %v", g.follows)
	}
}

// TestFollowStaleAnswerMovesNothing: a slot filled or the Soldier gone before the answer moves nothing.
func TestFollowStaleAnswerMovesNothing(t *testing.T) {
	g := followGame(t, followGeneral("tang"), followSoldier())
	mustApply(t, g, 0, "summon:0:0:attack")
	g.hands[0] = nil
	mustApply(t, g, 0, "choose:follow:1:attack")
	if occupied(g, 0) != 1 || g.decision != nil {
		t.Fatalf("field %d decision %+v", occupied(g, 0), g.decision)
	}
}
