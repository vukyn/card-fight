package effects

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

const goblinQueenText = `Triệu hồi ĐB 1 quái Phe Goblin (trừ King, Queen) từ tay.`

// queenFillers is how many Ogres sit at the bottom of the Queen deck: one for each draw of
// turns 3, 5 and 7.
const queenFillers = 3

// queenOnField builds a game where seat 0's opening hand is exactly a Goblin Warrior (the
// Hiến tế fodder), a Goblin Queen and hand, in some order, with queenFillers Ogres left in
// its deck. Seat 0 summons the Warrior (turn 1), then the Queen in slot 0 sacrificing it
// (turn 3), and the game stops in seat 0's Main 1 of turn 5, its turn summon unused. Seat 0's
// hand is then hand plus two Ogres.
func queenOnField(t *testing.T, r *Runner, pool map[string]engine.Card, hand ...string) *engine.Game {
	t.Helper()
	dealt := append([]string{"goblin_warrior", "goblin_queen"}, hand...)
	rules := engine.DefaultRuleset()
	rules.StartHand = len(dealt)
	rules.DeckSize = len(dealt) + queenFillers
	rules.MaxHand = 10
	deck := make([]engine.Card, 0, rules.DeckSize)
	for _, id := range dealt {
		deck = append(deck, pool[id])
	}
	for range queenFillers {
		deck = append(deck, ogre)
	}
	ogres := make([]engine.Card, rules.DeckSize)
	for i := range ogres {
		ogres[i] = ogre
	}
	want := slices.Sorted(slices.Values(dealt))
	for seed := int64(1); seed < 50000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{deck, ogres}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 || !slices.Equal(slices.Sorted(slices.Values(ids(g.View(0).Me.Hand))), want) {
			continue
		}
		mustApply(t, g, 0, "summon:"+strconv.Itoa(handIndex(g, "goblin_warrior"))+":0:attack")
		mustApply(t, g, 0, "end_turn")
		mustApply(t, g, 1, "end_turn")
		mustApply(t, g, 0, "summon:"+strconv.Itoa(handIndex(g, "goblin_queen"))+":0:attack:0")
		mustApply(t, g, 0, "end_turn")
		mustApply(t, g, 1, "end_turn")
		if u := g.View(0).Me.Field[0]; u == nil || u.Card.ID != "goblin_queen" {
			t.Fatalf("slot 0 = %+v, want the queen", u)
		}
		return g
	}
	t.Fatal("no seed dealing the queen hand to seat 0 first")
	return nil
}

func handIndex(g *engine.Game, id string) int {
	return slices.IndexFunc(g.View(0).Me.Hand, func(c engine.Card) bool { return c.ID == id })
}

// options is the decision's options for seat p, or nil without a decision.
func options(g *engine.Game, p engine.PlayerID) []engine.ChoiceOption {
	if d := g.View(p).Decision; d != nil {
		return d.Options
	}
	return nil
}

func hasSummon(legal []string) bool {
	return slices.ContainsFunc(legal, func(id string) bool { return strings.HasPrefix(id, "summon:") })
}

// TestGoblinQueenTextAndCost is the anti-drift guard for the card data: Mỗi lượt with the
// shipped text, Hiến tế 1 Phe Goblin.
func TestGoblinQueenTextAndCost(t *testing.T) {
	pool, r := loadReal(t)
	q := pool["goblin_queen"]
	if !slices.Equal(q.Effects, []engine.Effect{{Trigger: "per_turn", Text: goblinQueenText}}) || !r.Handles("goblin_queen") {
		t.Fatalf("goblin_queen effects %+v handled %v", q.Effects, r.Handles("goblin_queen"))
	}
	if q.Cost.Sacrifice != 1 || q.Cost.HP != 0 || q.Cost.SacrificeMatch == nil || *q.Cost.SacrificeMatch != (engine.Presence{Faction: "goblin"}) {
		t.Fatalf("goblin_queen cost %+v match %+v", q.Cost, q.Cost.SacrificeMatch)
	}
}

func TestGoblinQueenFlow(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	g := queenOnField(t, r, pool, "goblin_scout", "goblin_king", "goblin_warrior", "goblin_queen", "slime")
	mustApply(t, g, 0, "activate:field:0")
	d := g.View(0).Decision
	if d == nil || !d.Private || d.Decider != 0 {
		t.Fatalf("decision %+v, want a private one for seat 0", d)
	}
	// The options follow the hand's first-appearance order, labelled with the card names.
	scout := engine.ChoiceOption{ID: "card:goblin_scout", Label: "Goblin Scout"}
	warrior := engine.ChoiceOption{ID: "card:goblin_warrior", Label: "Goblin Warrior"}
	want := []engine.ChoiceOption{scout, warrior}
	if handIndex(g, "goblin_warrior") < handIndex(g, "goblin_scout") {
		want = []engine.ChoiceOption{warrior, scout}
	}
	want = append(want, engine.ChoiceOption{ID: "skip", Label: "Bỏ qua"})
	if !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("card options %+v, want %+v", d.Options, want)
	}
	if len(options(g, 1)) != 0 {
		t.Fatalf("opponent sees %+v", options(g, 1))
	}
	handBefore := len(g.View(0).Me.Hand)

	mustApply(t, g, 0, "choose:card:goblin_warrior")
	d = g.View(0).Decision
	want = []engine.ChoiceOption{{ID: "slot:1", Label: "Ô 2"}, {ID: "slot:2", Label: "Ô 3"}}
	if d == nil || d.Private || !reflect.DeepEqual(d.Options, want) || !reflect.DeepEqual(options(g, 1), want) {
		t.Fatalf("slot decision %+v", d)
	}

	mustApply(t, g, 0, "choose:slot:2")
	want = []engine.ChoiceOption{{ID: "attack", Label: "Tấn công"}, {ID: "defense", Label: "Phòng thủ"}}
	if d = g.View(0).Decision; d == nil || d.Private || !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("stance decision %+v", d)
	}

	mustApply(t, g, 0, "choose:defense")
	v := g.View(0)
	if u := v.Me.Field[2]; u == nil || u.Card.ID != "goblin_warrior" || u.Stance != engine.StanceDefense {
		t.Fatalf("slot 2 = %+v", u)
	}
	if v.Decision != nil || len(v.Me.Hand) != handBefore-1 || slices.Contains(ids(v.Me.Hand), "goblin_warrior") {
		t.Fatalf("decision %+v, hand %v", v.Decision, ids(v.Me.Hand))
	}
	legal := actionIDs(g.LegalActions(0))
	if !hasSummon(legal) {
		t.Fatalf("turn summon used: legal %v", legal)
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

func TestGoblinQueenNoSoldier(t *testing.T) {
	pool, r := loadReal(t)
	g := queenOnField(t, r, pool, "goblin_king", "slime")
	mustApply(t, g, 0, "activate:field:0")
	want := []engine.ChoiceOption{{ID: "skip", Label: "Bỏ qua"}}
	if d := g.View(0).Decision; d == nil || !d.Private || !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("decision %+v", d)
	}
	mustApply(t, g, 0, "choose:skip")
	if d := g.View(0).Decision; d != nil {
		t.Fatalf("decision %+v after skip", d)
	}
}

func TestGoblinQueenNoFreeSlot(t *testing.T) {
	pool, r := loadReal(t)
	g := queenOnField(t, r, pool, "slime")
	mustApply(t, g, 0, "summon:"+strconv.Itoa(handIndex(g, "ogre"))+":1:attack")
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "summon:"+strconv.Itoa(handIndex(g, "ogre"))+":2:attack")
	mustApply(t, g, 0, "activate:field:0")
	if d := g.View(0).Decision; d != nil {
		t.Fatalf("decision %+v with a full field", d)
	}
	if legal := actionIDs(g.LegalActions(0)); slices.Contains(legal, "activate:field:0") {
		t.Fatalf("activate still legal: %v", legal)
	}
}

func TestGoblinQueenOncePerTurn(t *testing.T) {
	pool, r := loadReal(t)
	g := queenOnField(t, r, pool, "goblin_scout", "slime")
	mustApply(t, g, 0, "activate:field:0")
	mustApply(t, g, 0, "choose:card:goblin_scout")
	mustApply(t, g, 0, "choose:slot:1")
	mustApply(t, g, 0, "choose:attack")
	if legal := actionIDs(g.LegalActions(0)); slices.Contains(legal, "activate:field:0") {
		t.Fatalf("activate legal twice in a turn: %v", legal)
	}
	mustApply(t, g, 0, "end_turn")
	if legal := actionIDs(g.LegalActions(1)); slices.Contains(legal, "activate:field:0") {
		t.Fatalf("opponent may activate: %v", legal)
	}
	mustApply(t, g, 1, "end_turn")
	if legal := actionIDs(g.LegalActions(0)); !slices.Contains(legal, "activate:field:0") {
		t.Fatalf("activate not legal on the owner's next turn: %v", legal)
	}
}

// TestGoblinQueenSoldierIDsFitStepCap: stance:<id>:<n> must fit the 32-char step cap, so every
// soldier id in the shipped pool is at most 23 characters.
func TestGoblinQueenSoldierIDsFitStepCap(t *testing.T) {
	pool, _ := loadReal(t)
	n := 0
	for id, c := range pool {
		if !strings.Contains(c.Name, "Goblin") || c.Name == "Goblin King" || c.Name == "Goblin Queen" {
			continue
		}
		n++
		if len(id) > 23 {
			t.Errorf("soldier id %q is %d chars, want at most 23", id, len(id))
		}
	}
	if n == 0 {
		t.Fatal("no soldier in the pool")
	}
}

// TestMonsterIDsFitPlaceStepCap: Blood Resurrection's place1:<id> and Dragon Tomb's place:<id> must
// fit the 32-char step cap, so every monster id in the shipped pool is at most 25 characters.
func TestMonsterIDsFitPlaceStepCap(t *testing.T) {
	pool, _ := loadReal(t)
	n := 0
	for id, c := range pool {
		if !c.IsMonster() {
			continue
		}
		n++
		if len(id) > 25 {
			t.Errorf("monster id %q is %d chars, want at most 25", id, len(id))
		}
	}
	if n == 0 {
		t.Fatal("no monster in the pool")
	}
}

// TestGoblinQueenDuplicateSoldiersOneOption: two Goblin Scouts in hand give one card option.
func TestGoblinQueenDuplicateSoldiersOneOption(t *testing.T) {
	pool, r := loadReal(t)
	g := queenOnField(t, r, pool, "goblin_scout", "goblin_scout", "slime")
	mustApply(t, g, 0, "activate:field:0")
	count := 0
	for _, o := range options(g, 0) {
		if o.ID == "card:goblin_scout" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("card:goblin_scout options %d in %+v, want 1", count, options(g, 0))
	}
}
