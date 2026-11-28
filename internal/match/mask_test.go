package match

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

var (
	maskArcher  = engine.Card{ID: "elf_archer", Name: "Elf Archer", ATK: 3, DEF: 2}
	maskVine    = engine.Card{ID: "vine_trap", Name: "Vine Trap", Type: engine.CardTypeTrap, Effects: []engine.Effect{{Trigger: "attacked", Text: "x"}}}
	maskPup     = engine.Card{ID: "wolf_pup", Name: "Wolf Pup", ATK: 1, DEF: 2}
	maskWarrior = engine.Card{ID: "goblin_warrior", Name: "Goblin Warrior", ATK: 3, DEF: 3}
	maskPad     = engine.Card{ID: "pad", Name: "Pad", ATK: 1, DEF: 1}
)

func handIdx(m *Match, p engine.PlayerID, id string) int {
	v, _ := m.View(p)
	return slices.IndexFunc(v.Me.Hand, func(c engine.Card) bool { return c.ID == id })
}

// maskMatch is turn 2, the agent's Main 1: the human went first and summoned a Goblin Warrior
// (now public); the agent holds Elf Archer, Vine Trap, Wolf Pup and a Goblin Warrior.
func maskMatch(t *testing.T) *Match {
	t.Helper()
	rules := engine.DefaultRuleset()
	rules.StartHand, rules.MaxHand, rules.DeckSize = 5, 7, 8
	deck := []engine.Card{maskArcher, maskVine, maskPup, maskWarrior, maskPad, maskPad, maskPad, maskPad}
	for seed := int64(1); seed < 3000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{slices.Clone(deck), slices.Clone(deck)}, seed)
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		human := g.Current()
		m, err := New("m-mask", g, human, filepath.Join(t.TempDir(), "run"))
		if err != nil {
			t.Fatal(err)
		}
		w := handIdx(m, human, "goblin_warrior")
		if w < 0 {
			m.Close()
			continue
		}
		mustPlay(t, m, human, "summon:"+itoa(w)+":0:attack")
		mustPlay(t, m, human, "end_turn")
		ok := true
		for _, id := range []string{"elf_archer", "vine_trap", "wolf_pup", "goblin_warrior"} {
			ok = ok && handIdx(m, m.Agent, id) >= 0
		}
		if ok {
			t.Cleanup(func() { m.Close() })
			return m
		}
		m.Close()
	}
	t.Fatal("no seed deals the scenario")
	return nil
}

func itoa(i int) string { return string(rune('0' + i)) }

func TestMaskHiddenHandNamesAndWords(t *testing.T) {
	m := maskMatch(t)
	if got, want := m.MaskHidden("giữ Elf Archer, rồi Archer đánh"), "giữ [lá ẩn], rồi [lá ẩn] đánh"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got := m.MaskHidden("giữ elf archer"); got != "giữ [lá ẩn]" {
		t.Fatalf("mixed case: %q", got)
	}
}

func TestMaskHiddenKeepsPublicAndGeneric(t *testing.T) {
	m := maskMatch(t)
	for in, want := range map[string]string{
		"Goblin Warrior của đối thủ": "Goblin Warrior của đối thủ", // a copy is on the human's field
		"phe Goblin":                 "phe Goblin",                 // stoplist
		"Warrior đánh":               "Warrior đánh",               // a word of a public name
		"Wolf Pup làm mồi":           "[lá ẩn] làm mồi",
		"Wolf chờ":                   "[lá ẩn] chờ", // 4 letters, distinctive
		"Pup chờ":                    "Pup chờ",     // 3 letters
	} {
		if got := m.MaskHidden(in); got != want {
			t.Errorf("MaskHidden(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMaskHiddenFaceDown(t *testing.T) {
	m := maskMatch(t)
	es, err := m.Play(m.Agent, "set:"+itoa(handIdx(m, m.Agent, "vine_trap")), "úp Vine Trap chờ Warrior")
	if err != nil {
		t.Fatal(err)
	}
	if es[0].Reason != "úp [lá ẩn] chờ Warrior" {
		t.Fatalf("stored reason %q", es[0].Reason)
	}
	var seen bool
	for _, e := range m.History(m.Human, 0) {
		if e.Type == engine.EvSet {
			seen = true
			if e.Reason != "úp [lá ẩn] chờ Warrior" {
				t.Fatalf("history reason %q", e.Reason)
			}
		}
	}
	if !seen {
		t.Fatal("no set entry in the human's history")
	}
	es, err = m.Play(m.Agent, "summon:"+itoa(handIdx(m, m.Agent, "elf_archer"))+":0:attack", "Elf Archer ra sân")
	if err != nil {
		t.Fatal(err)
	}
	if es[0].Reason != "Elf Archer ra sân" {
		t.Fatalf("the summoned card was masked: %q", es[0].Reason)
	}
}

// TestHiddenFaceDownWithEmptyHand: the agent's face-down card is hidden even when its hand is
// empty (a nil hand in the view); the opponent's blank face-down card names nothing.
func TestHiddenFaceDownWithEmptyHand(t *testing.T) {
	v := engine.PlayerView{
		Me:       engine.SideView{Spells: []*engine.SpellSlot{{Card: maskVine, EquipTo: -1, FaceDown: true}, nil, nil}},
		Opponent: engine.SideView{Spells: []*engine.SpellSlot{{Card: engine.Card{Type: engine.CardTypeTrap}, EquipTo: -1, FaceDown: true}, nil, nil}},
	}
	hidden, public := hiddenAndPublic(v)
	if !slices.Equal(hidden, []string{"Vine Trap"}) || len(public) != 0 {
		t.Fatalf("hidden %v public %v", hidden, public)
	}
}

func TestMaskHiddenOffAfterGameOver(t *testing.T) {
	m := newTestMatch(t, false)
	v, _ := m.View(m.Agent)
	name := v.Me.Hand[0].Name
	before := m.MaskHidden(name)
	first := m.Agent
	driveToLethal(t, m, first)
	if got := m.MaskHidden(name); got != name {
		t.Fatalf("after game over %q became %q (before it was %q)", name, got, before)
	}
}
