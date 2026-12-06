package match

import (
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// AGT-015: the cost of the re-mask playLocked adds after every play, with a realistic load of
// masked items. benchRemaskMatch is the agent's Main 1 holding 5 hidden hand cards and 3
// face-down traps, with a small Vietnamese name table.
var benchNamesVI = map[string]string{
	"elf_archer": "Cung Thủ Elf", "wolf_pup": "Sói Con", "dark_elf": "Elf Bóng Tối",
	"battle_mage": "Pháp Sư Chiến Đấu", "stone_golem": "Người Đá",
	"trap_a": "Bẫy Một", "trap_b": "Bẫy Hai", "trap_c": "Bẫy Ba",
}

func benchRemaskMatch(tb testing.TB) *Match {
	tb.Helper()
	monster := func(id, name string) engine.Card { return engine.Card{ID: id, Name: name, ATK: 2, DEF: 2} }
	trap := func(id, name string) engine.Card {
		return engine.Card{ID: id, Name: name, Type: engine.CardTypeTrap, Effects: []engine.Effect{{Trigger: "attacked", Text: "x"}}}
	}
	rules := engine.DefaultRuleset()
	rules.StartHand, rules.MaxHand, rules.DeckMin, rules.DeckMax = 7, 9, 14, 14
	deck := []engine.Card{
		monster("elf_archer", "Elf Archer"), monster("wolf_pup", "Wolf Pup"), monster("dark_elf", "Dark Elf"),
		monster("battle_mage", "Battle Mage"), monster("stone_golem", "Stone Golem"),
		trap("trap_a", "Vine Trap"), trap("trap_b", "Goblin Trap"), trap("trap_c", "Rising Mountain"),
	}
	for len(deck) < 14 {
		deck = append(deck, maskPad)
	}
	for seed := int64(1); seed < 5000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{slices.Clone(deck), slices.Clone(deck)}, seed)
		if err != nil {
			tb.Fatal(err)
		}
		enginetest.Start(tb, g)
		human := g.Current()
		m, err := New("m-bench", g, human, filepath.Join(tb.TempDir(), "run"))
		if err != nil {
			tb.Fatal(err)
		}
		if _, err := m.Play(human, "end_turn", "x"); err != nil {
			tb.Fatal(err)
		}
		ok := true
		for _, id := range []string{"trap_a", "trap_b", "trap_c", "elf_archer", "wolf_pup", "dark_elf"} {
			ok = ok && handIdx(m, m.Agent, id) >= 0
		}
		if !ok {
			m.Close()
			continue
		}
		for _, id := range []string{"trap_a", "trap_b", "trap_c"} {
			if _, err := m.Play(m.Agent, "set:"+strconv.Itoa(handIdx(m, m.Agent, id)), "x"); err != nil {
				tb.Fatal(err)
			}
		}
		m.SetNamesVI(benchNamesVI)
		tb.Cleanup(func() { m.Close() })
		return m
	}
	tb.Fatal("no seed deals the scenario")
	return nil
}

var benchTexts = []string{
	"Giữ Elf Archer và Wolf Pup, còn Vine Trap úp sẵn; Cung Thủ Elf chờ, Sói Con ở lại, Dark Elf nữa.",
	"Bẫy Một và goblin trap, rising_mountain, trap_a: Battle Mage sẽ ra sau, Pháp Sư Chiến Đấu mạnh.",
	"Stone Golem hoặc người đá? Archer, Pup, Mage, Golem — wolf_pup! elf_archer; dark_elf.",
}

// seedRemask loads n reasons and n agent items that all still hide a name.
func seedRemask(tb testing.TB, m *Match, n int) {
	tb.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := 0; i < n; i++ {
		raw := benchTexts[i%len(benchTexts)]
		m.entries = append(m.entries, Entry{Event: engine.Event{Seq: 100000 + i, Player: m.Agent}, Reason: m.maskLocked(raw), raw: raw})
	}
	for i := 0; i < n; i++ {
		raw := benchTexts[i%len(benchTexts)]
		render := func(mask func(string) string) any { return map[string]string{"text": mask(raw)} }
		b := marshalItem(render(func(s string) string { return m.maskLocked(s) }))
		m.agentItems = append(m.agentItems, agentItem{upd: len(m.updates), index: m.agentCount, render: render})
		m.agentCount++
		m.broadcastLocked(Update{Kind: "agent", Agent: b})
	}
}

// BenchmarkRemask300 times remaskLocked, exactly the work playLocked adds, over 150 reasons and
// 150 panel items (300 masked items) that stay masked.
func BenchmarkRemask300(b *testing.B) {
	m := benchRemaskMatch(b)
	seedRemask(b, m, 150)
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.agentItems) != 150 {
		b.Fatalf("%d agent items still hide a name, want 150", len(m.agentItems))
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.remaskLocked()
	}
	if len(m.agentItems) != 150 {
		b.Fatalf("items dropped: %d", len(m.agentItems))
	}
}

// BenchmarkMaskCardsOne times a single maskCards call on the same state.
func BenchmarkMaskCardsOne(b *testing.B) {
	m := benchRemaskMatch(b)
	m.mu.Lock()
	defer m.mu.Unlock()
	v := m.g.View(m.Agent)
	hidden, public := hiddenAndPublic(v)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		maskCards(benchTexts[i%len(benchTexts)], hidden, public, nil, m.namesVI)
	}
}
