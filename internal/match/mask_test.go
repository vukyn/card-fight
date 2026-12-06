package match

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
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
	rules.StartHand, rules.MaxHand, rules.DeckMin, rules.DeckMax = 5, 7, 8, 8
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
		"Pup chờ":                    "[lá ẩn] chờ", // 3 letters count since AGT-012
	} {
		if got := m.MaskHidden(in); got != want {
			t.Errorf("MaskHidden(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMaskHiddenFaceDown(t *testing.T) {
	m := maskMatch(t)
	if _, err := m.Play(m.Agent, "set:"+itoa(handIdx(m, m.Agent, "vine_trap")), "úp Vine Trap chờ Warrior"); err != nil {
		t.Fatal(err)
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
	if _, err := m.Play(m.Agent, "summon:"+itoa(handIdx(m, m.Agent, "elf_archer"))+":0:attack", "Elf Archer ra sân"); err != nil {
		t.Fatal(err)
	}
	h := m.History(m.Human, 0)
	var summoned string
	for _, e := range h {
		if e.Reason != "" && e.Type != engine.EvSet {
			summoned = e.Reason
		}
	}
	if summoned != "Elf Archer ra sân" {
		t.Fatalf("the summoned card was masked for the human: %q", summoned)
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
	if len(hidden) != 1 || hidden[0].ID != "vine_trap" || len(public) != 0 {
		t.Fatalf("hidden %v public %v", hidden, public)
	}
}

// TestExposedFaceDownIsPublic (EFX-063): the agent's own face-down card that is exposed is public,
// so its name is not masked; an opponent's exposed card is public too.
func TestExposedFaceDownIsPublic(t *testing.T) {
	v := engine.PlayerView{
		Me:       engine.SideView{Spells: []*engine.SpellSlot{{Card: maskVine, EquipTo: -1, FaceDown: true, Exposed: true}, nil, nil}},
		Opponent: engine.SideView{Spells: []*engine.SpellSlot{{Card: engine.Card{ID: "promise", Name: "Promise", Type: engine.CardTypeTrap}, EquipTo: -1, FaceDown: true, Exposed: true}, nil, nil}},
	}
	hidden, public := hiddenAndPublic(v)
	if len(hidden) != 0 || len(public) != 2 {
		t.Fatalf("hidden %v public %v", hidden, public)
	}
}

// TestMaskCardsIDs (review C1, M3): a hidden card's id is masked as a whole token too.
func TestMaskCardsIDs(t *testing.T) {
	if got := maskCards("card vine_trap ở ô 2", []engine.Card{maskVine}, nil, nil, nil); got != "card [lá ẩn] ở ô 2" {
		t.Fatalf("got %q", got)
	}
}

// TestMaskCardsKeepsGameWords (review I1): a name word that is everyday game vocabulary stays
// readable ("Vào battle đánh thẳng" must not point at a hidden Battle Mage); the rest still masks.
func TestMaskCardsKeepsGameWords(t *testing.T) {
	mage := engine.Card{ID: "battle_mage", Name: "Battle Mage"}
	for in, want := range map[string]string{
		"Vào battle đánh thẳng": "Vào battle đánh thẳng",
		"Mage chờ":              "[lá ẩn] chờ",
		"giữ Battle Mage":       "giữ [lá ẩn]",
	} {
		if got := maskCards(in, []engine.Card{mage}, nil, nil, nil); got != want {
			t.Errorf("maskCards(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestMaskCardsForcedOverPublic (review I2): the card a set: reason sets face down is masked even
// when another copy is public; without forcing, a public name stays readable.
func TestMaskCardsForcedOverPublic(t *testing.T) {
	if got := maskCards("úp Vine Trap", []engine.Card{maskVine}, []engine.Card{maskVine}, nil, nil); got != "úp Vine Trap" {
		t.Fatalf("unforced public copy masked: %q", got)
	}
	if got := maskCards("úp Vine Trap", []engine.Card{maskVine}, []engine.Card{maskVine}, []engine.Card{maskVine}, nil); got != "úp [lá ẩn]" {
		t.Fatalf("forced: %q", got)
	}
}

// TestSetReasonMaskedWithPublicCopy (review I2): the human shows a card named "Vine Trap" on its
// field, so the name is public; the agent's set: reason naming the trap it sets is still masked.
func TestSetReasonMaskedWithPublicCopy(t *testing.T) {
	twin := engine.Card{ID: "vine_twin", Name: "Vine Trap", ATK: 1, DEF: 1}
	rules := engine.DefaultRuleset()
	rules.StartHand, rules.MaxHand, rules.DeckMin, rules.DeckMax = 5, 7, 8, 8
	human := []engine.Card{twin, twin, twin, twin, maskPad, maskPad, maskPad, maskPad}
	agent := []engine.Card{maskVine, maskVine, maskVine, maskPad, maskPad, maskPad, maskPad, maskPad}
	for seed := int64(1); seed < 3000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{slices.Clone(human), slices.Clone(agent)}, seed)
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		m, err := New("m-twin", g, 0, filepath.Join(t.TempDir(), "run"))
		if err != nil {
			t.Fatal(err)
		}
		w := handIdx(m, 0, "vine_twin")
		if w < 0 {
			m.Close()
			continue
		}
		mustPlay(t, m, 0, "summon:"+itoa(w)+":0:attack")
		mustPlay(t, m, 0, "end_turn")
		v := handIdx(m, m.Agent, "vine_trap")
		if v < 0 {
			m.Close()
			continue
		}
		if _, err := m.Play(m.Agent, "set:"+itoa(v), "úp Vine Trap"); err != nil {
			t.Fatal(err)
		}
		hist := m.History(m.Human, 0)
		m.Close()
		for _, e := range hist {
			if e.Type == engine.EvSet && e.Reason != "úp [lá ẩn]" {
				t.Fatalf("set reason %q, want the set card masked despite the public twin", e.Reason)
			}
		}
		return
	}
	t.Fatal("no seed deals the scenario")
}

// TestAgentReadsOwnReasonRaw (AGT-012): the agent's own seat reads its reasons as written (its
// History and the entries Play returns to it), while the human's History and the log hold the
// masked text.
func TestAgentReadsOwnReasonRaw(t *testing.T) {
	m := maskMatch(t)
	es, err := m.Play(m.Agent, "set:"+itoa(handIdx(m, m.Agent, "vine_trap")), "úp Vine Trap")
	if err != nil {
		t.Fatal(err)
	}
	if es[0].Reason != "úp Vine Trap" {
		t.Fatalf("Play returned %q to the agent", es[0].Reason)
	}
	reasonOf := func(p engine.PlayerID) string {
		for _, e := range m.History(p, 0) {
			if e.Type == engine.EvSet {
				return e.Reason
			}
		}
		return "<none>"
	}
	if got := reasonOf(m.Agent); got != "úp Vine Trap" {
		t.Fatalf("agent history %q", got)
	}
	if got := reasonOf(m.Human); got != "úp [lá ẩn]" {
		t.Fatalf("human history %q", got)
	}
	raw, err := os.ReadFile(filepath.Join(m.RunDir, "log.jsonl"))
	if err != nil || strings.Contains(string(raw), `"reason":"úp Vine Trap"`) || !strings.Contains(string(raw), `"reason":"úp [lá ẩn]"`) {
		t.Fatalf("log.jsonl must hold only the masked reason: %v", err)
	}
}

func TestMaskHiddenOffAfterGameOver(t *testing.T) {
	m := newTestMatch(t, false)
	v, _ := m.View(m.Agent)
	name := v.Me.Hand[0].Name
	if before := m.MaskHidden(name); before != HiddenMark {
		t.Fatalf("before game over %q became %q, want it masked", name, before)
	}
	first := m.Agent
	driveToLethal(t, m, first)
	if got := m.MaskHidden(name); got != name {
		t.Fatalf("after game over %q became %q", name, got)
	}
}

// TestMaskCardsKeepsLongerPublicName (AGT-012): a hidden name inside a longer public name stays
// readable there ("Baby Slime" on the table while a Slime is in hand), and is masked elsewhere.
func TestMaskCardsKeepsLongerPublicName(t *testing.T) {
	slime := engine.Card{ID: "slime", Name: "Slime"}
	baby := engine.Card{ID: "slime_token", Name: "Baby Slime"}
	if got, want := maskCards("Baby Slime chết, Slime chờ", []engine.Card{slime}, []engine.Card{baby}, nil, nil), "Baby Slime chết, [lá ẩn] chờ"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// Vietnamese full-name masking (name_vi).
var (
	viPromise = engine.Card{ID: "promise", Name: "Promise", Type: engine.CardTypeTrap}
	viTable   = map[string]string{"promise": "Lời Hẹn Ước", "rising_mountain": "Núi Dâng", "slime": "Slime", "baby_slime": "Slime Con"}
)

func viMask(text string, hidden, public, forced []engine.Card) string {
	return maskCards(text, hidden, public, forced, viTable)
}

func TestMaskCardsVietnameseName(t *testing.T) {
	got := viMask("Úp Lời Hẹn Ước chờ đòn", []engine.Card{viPromise}, nil, nil)
	if want := "Úp [lá ẩn] chờ đòn"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestMaskCardsVietnameseNameFolded(t *testing.T) {
	for in, want := range map[string]string{
		"loi hen uoc":  "[lá ẩn]",
		"LỜI HẸN ƯỚC":  "[lá ẩn]",
		"Lời hẹn ước!": "[lá ẩn]!",
	} {
		if got := viMask(in, []engine.Card{viPromise}, nil, nil); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestMaskCardsVietnameseBoundary(t *testing.T) {
	h := []engine.Card{viPromise}
	for in, want := range map[string]string{
		"Lời Hẹn Ướcx":    "Lời Hẹn Ướcx",
		"(Lời Hẹn Ước)":   "([lá ẩn])",
		"Ước Lời Hẹn Ước": "Ước [lá ẩn]",
		"x_Lời Hẹn Ước_y": "x_[lá ẩn]_y",
	} {
		if got := viMask(in, h, nil, nil); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
	rising := engine.Card{ID: "rising_mountain", Name: "Rising Mountain"}
	for in, want := range map[string]string{
		"núi dâng":     "[lá ẩn]",
		"gọi Núi Dâng": "gọi [lá ẩn]",
	} {
		if got := viMask(in, []engine.Card{rising}, nil, nil); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestMaskCardsVietnamesePublicKept(t *testing.T) {
	gel := engine.Card{ID: "slime", Name: "Slime"}
	baby := engine.Card{ID: "baby_slime", Name: "Baby Slime"}
	if got := viMask("Slime Con chặn", []engine.Card{gel}, []engine.Card{baby}, nil); got != "Slime Con chặn" {
		t.Errorf("public name masked: %q", got)
	}
	if got := viMask("Slime chặn", []engine.Card{gel}, []engine.Card{baby}, nil); got != "[lá ẩn] chặn" {
		t.Errorf("hidden name kept: %q", got)
	}
	twin := engine.Card{ID: "gel_twin", Name: "Twin"}
	table := map[string]string{"slime": "Slime", "gel_twin": "Slime"}
	if got := maskCards("Slime chặn", []engine.Card{gel}, []engine.Card{twin}, nil, table); got != "Slime chặn" {
		t.Errorf("name shared with a public card masked: %q", got)
	}
}

func TestMaskCardsVietnameseForced(t *testing.T) {
	got := viMask("úp Lời Hẹn Ước", nil, []engine.Card{viPromise}, []engine.Card{viPromise})
	if got != "úp [lá ẩn]" {
		t.Fatalf("got %q", got)
	}
}

func TestMaskCardsNoTableUnchanged(t *testing.T) {
	in := "Promise và Lời Hẹn Ước"
	h := []engine.Card{viPromise}
	english := maskCards(in, h, nil, nil, nil)
	if english != "[lá ẩn] và Lời Hẹn Ước" {
		t.Fatalf("english only: %q", english)
	}
	if got := maskCards(in, h, nil, nil, map[string]string{}); got != english {
		t.Fatalf("empty table: %q", got)
	}
}

func TestMaskCardsVietnameseOddRunes(t *testing.T) {
	in := "😀 ß U\u031b Lời Hẹn Ước 😀ß"
	got := viMask(in, []engine.Card{viPromise}, nil, nil)
	if want := "😀 ß U\u031b [lá ẩn] 😀ß"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestMaskHiddenUsesNamesVI(t *testing.T) {
	rules := engine.DefaultRuleset()
	rules.StartHand, rules.MaxHand, rules.DeckMin, rules.DeckMax = 5, 7, 8, 8
	deck := []engine.Card{viPromise, maskPad, maskPad, maskPad, maskPad, maskPad, maskPad, maskPad}
	var m *Match
	for seed := int64(1); seed < 3000 && m == nil; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{slices.Clone(deck), slices.Clone(deck)}, seed)
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		cand, err := New("m-vi", g, g.Current(), filepath.Join(t.TempDir(), "run"))
		if err != nil {
			t.Fatal(err)
		}
		mustPlay(t, cand, cand.Human, "end_turn")
		if handIdx(cand, cand.Agent, "promise") >= 0 {
			m = cand
		} else {
			cand.Close()
		}
	}
	if m == nil {
		t.Fatal("no seed gives the agent a Promise")
	}
	t.Cleanup(func() { m.Close() })
	m.SetNamesVI(map[string]string{"promise": "Lời Hẹn Ước"})
	if got := m.MaskHidden("giữ Lời Hẹn Ước"); got != "giữ [lá ẩn]" {
		t.Fatalf("got %q", got)
	}
}

func TestMaskCardsVietnameseTieOrderDeterministic(t *testing.T) {
	table := map[string]string{"a": "Núi Cao", "b": "Núi Dâng"}
	h := []engine.Card{{ID: "a", Name: "Aa"}, {ID: "b", Name: "Bb"}}
	for i := 0; i < 20; i++ {
		if got := maskCards("Núi Cao Núi Dâng", h, nil, nil, table); got != "[lá ẩn] [lá ẩn]" {
			t.Fatalf("got %q", got)
		}
	}
}

func TestSetNamesVICopiesTable(t *testing.T) {
	m := maskMatch(t)
	table := map[string]string{"elf_archer": "Cung Thủ"}
	m.SetNamesVI(table)
	table["elf_archer"] = "Khác"
	if got := m.MaskHidden("Cung Thủ"); got != "[lá ẩn]" {
		t.Fatalf("got %q", got)
	}
}

func TestMaskCardsVietnameseKeepsPublicEnglishName(t *testing.T) {
	slime := engine.Card{ID: "slime", Name: "Slime"}
	baby := engine.Card{ID: "baby_slime", Name: "Baby Slime"}
	h, pub := []engine.Card{slime}, []engine.Card{baby}
	if got, want := maskCards("Baby Slime và Slime Con và slime", h, pub, nil, viTable), "Baby Slime và Slime Con và [lá ẩn]"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := maskCards("Baby Slime tấn công", h, pub, nil, viTable); got != "Baby Slime tấn công" {
		t.Errorf("got %q", got)
	}
}

func TestMaskCardsNULInputKeepsKeptText(t *testing.T) {
	slime := engine.Card{ID: "slime", Name: "Slime"}
	baby := engine.Card{ID: "baby_slime", Name: "Baby Slime"}
	got := maskCards("a\x000\x00b Slime Con Baby Slime", []engine.Card{slime}, []engine.Card{baby}, nil, viTable)
	if want := "a0b Slime Con Baby Slime"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMaskCardsVietnameseBeforeEnglishWords(t *testing.T) {
	mai := engine.Card{ID: "mai_an_tiem", Name: "Mai An Tiem"}
	table := map[string]string{"mai_an_tiem": "Mai An Tiêm"}
	if got, want := maskCards("Úp Mai An Tiêm ngay", []engine.Card{mai}, nil, nil, table), "Úp [lá ẩn] ngay"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestMaskCardsVietnameseTokenNameKept(t *testing.T) {
	slime := engine.Card{ID: "slime", Name: "Slime"}
	token := engine.Card{ID: "slime_token", Name: "Slime Token"}
	table := map[string]string{"slime": "Slime", "slime_token": "Slime Con"}
	if got := maskCards("Slime Con chặn", []engine.Card{slime}, []engine.Card{token}, nil, table); got != "Slime Con chặn" {
		t.Fatalf("got %q", got)
	}
}
