package effects

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestOptionsNameTheirCard (WEB-024): a shipped script whose option names a card sets `card` to
// that card's id, so the UI can show its face. One case per family of source: hand, deck, grave,
// revealed, board and spell zone.
func TestOptionsNameTheirCard(t *testing.T) {
	warrior := engine.Card{ID: "goblin_warrior", Name: "Goblin Warrior"}
	whelp := engine.Card{ID: "dragon_whelp", Name: "Dragon Whelp"}
	sword := engine.Card{ID: "iron_sword", Name: "Iron Sword"}
	cases := []struct {
		name   string
		card   string
		api    *recAPI
		cards  []string // the card id each non-skip option names, in order
		trig   string
		skipOK bool
	}{
		{"hand: goblin_queen", "goblin_queen", &recAPI{private: true, free: []int{0}, hand: []engine.Card{warrior}}, []string{"goblin_warrior"}, cards.TriggerPerTurn, true},
		{"deck: wayfinding", "wayfinding", &recAPI{private: true, deck: []engine.Card{sword}}, []string{"iron_sword"}, cards.TriggerCast, true},
		{"grave: dragon_tomb", "dragon_tomb", &recAPI{free: []int{0}, graveCards: []engine.Card{whelp}}, []string{"dragon_whelp"}, cards.TriggerCast, true},
		{"deck: grave_calling", "grave_calling", &recAPI{private: true, deck: []engine.Card{whelp}}, []string{"dragon_whelp"}, cards.TriggerCast, true},
		{"revealed: fortune_reading", "fortune_reading", &recAPI{revealed: []engine.RevealedCard{{Pos: 0, Card: warrior}, {Pos: 1, Card: sword}}}, []string{"goblin_warrior", "iron_sword"}, cards.TriggerCast, true},
		{"board: binding_roots", "binding_roots", &recAPI{oppField: []engine.FieldUnit{{Slot: 1, ID: "goblin_king", Name: "Goblin King"}, {Slot: 3, ID: "slime_token", Name: "Baby Slime"}}}, []string{"goblin_king", "slime_token"}, cards.TriggerCast, false},
		{"board: taishang_laojun", "taishang_laojun", &recAPI{selfSlot: 2, ownField: []engine.FieldUnit{{Slot: 0, ID: "goblin_king", Name: "Goblin King"}, {Slot: 1, ID: "slime_token", Name: "Baby Slime"}, {Slot: 2, ID: "taishang_laojun", Name: "Taishang Laojun"}}}, []string{"goblin_king", "slime_token"}, cards.TriggerPerTurn, true},
		{"spell zone: gust face-up", "gust", &recAPI{spellCards: []engine.SpellRef{{Player: 1, Zone: "0", ID: "iron_sword", Name: "Iron Sword"}}}, []string{"iron_sword"}, cards.TriggerCast, false},
		{"knighting_ceremony", "knighting_ceremony", &recAPI{ownField: []engine.FieldUnit{{Slot: 0, ID: "squire", Name: "Squire"}}}, []string{"squire", "squire"}, cards.TriggerCast, false},
		{"jade_emperor", "jade_emperor", &recAPI{private: true, free: []int{0}, has: map[string]bool{"hand:" + jadeFirstTarget(t): true}}, nil, cards.TriggerPerTurn, true},
		{"squire", "squire", &recAPI{private: true, counters: map[string]int{"good": 2}, has: map[string]bool{"hand:elite_swordsman": true, "deck:elite_swordsman": true}}, []string{"elite_swordsman", "elite_swordsman"}, cards.TriggerPerTurn, true},
	}
	pool, r := loadReal(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := &logs{}
			r.logf = l.logf
			got := r.ChoiceOptions(tc.api, 0, pool[tc.card], tc.trig)
			if l.text() != "" {
				t.Fatalf("log %q", l.text())
			}
			var named []string
			for _, o := range got {
				if o.ID == "skip" {
					if o.Card != "" {
						t.Errorf("skip option names %q", o.Card)
					}
					continue
				}
				if o.Card == "" {
					t.Errorf("option %+v names no card", o)
				}
				if _, ok := pool[o.Card]; !ok && !strings.HasSuffix(o.Card, "_token") {
					t.Errorf("option %+v names %q, which is not a pool card", o, o.Card)
				}
				named = append(named, o.Card)
			}
			if tc.cards != nil && strings.Join(named, ",") != strings.Join(tc.cards, ",") {
				t.Fatalf("cards %v, want %v (options %+v)", named, tc.cards, got)
			}
			if len(named) == 0 {
				t.Fatalf("no named option in %+v", got)
			}
		})
	}
}

// jadeFirstTarget reads the id Jade Emperor's first target uses, so the case follows the script.
func jadeFirstTarget(t *testing.T) string {
	t.Helper()
	src, err := os.ReadFile("../../data/cards/effects/jade_emperor.lua")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`id = "([a-z_]+)"`).FindSubmatch(src)
	if m == nil {
		t.Fatal("jade_emperor.lua names no target id")
	}
	return string(m[1])
}

// TestGustFaceDownOptionHasNoCard: a face-down trap's option names no card, and the engine's view
// of the decision for the opponent carries no trap id.
func TestGustFaceDownOptionHasNoCard(t *testing.T) {
	pool, r := loadReal(t)
	api := &recAPI{spellCards: []engine.SpellRef{
		{Player: 1, Zone: "2", FaceDown: true},
		{Player: 1, Zone: "1", ID: "iron_sword", Name: "Iron Sword"},
	}}
	got := r.ChoiceOptions(api, 0, pool["gust"], cards.TriggerCast)
	if len(got) != 2 || got[0].Card != "" || got[1].Card != "iron_sword" {
		t.Fatalf("options %+v, want no card on the face-down one and iron_sword on the other", got)
	}
}

// TestEveryNamedOptionHasCard guards the scripts: an option table whose label is built from a card
// or unit name must set `card`. Matches every line in data/cards/effects/*.lua that has an option
// table (`{ id = ..., label = ...`) or a `label =` line, where the label expression uses `.name`
// or the local `name`. Allowed without `card`: nothing but the face-down branch, where `name` is
// the "Lá úp (ô N)" zone label, never a card name (the lines are listed below and each must
// still use `name` from that branch).
func TestEveryNamedOptionHasCard(t *testing.T) {
	files, err := filepath.Glob("../../data/cards/effects/*.lua")
	if err != nil || len(files) == 0 {
		t.Fatalf("no scripts: %v", err)
	}
	// file -> the face-down branch must say so on the line that defines `name`.
	faceDown := map[string]bool{"gust.lua": true, "goblin_village.lua": true}
	label := regexp.MustCompile(`label\s*=\s*([^,}]*)`)
	uses := regexp.MustCompile(`(\.name\b|\bname\b)`)
	for _, f := range files {
		base := filepath.Base(f)
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(string(src), "\n")
		for i, line := range lines {
			code, _, _ := strings.Cut(line, "--")
			m := label.FindStringSubmatch(code)
			if m == nil || !uses.MatchString(m[1]) {
				continue
			}
			// The option table: from the line holding its `{` to the line holding its closing `}`.
			start, end := i, i
			for start > 0 && !strings.Contains(lines[start], "{") {
				start--
			}
			for end < len(lines)-1 && !strings.Contains(lines[end], "}") {
				end++
			}
			table := strings.Join(lines[start:end+1], "\n")
			if strings.Contains(table, "card =") {
				if strings.Contains(table, "spell.id") && !strings.Contains(table, "not spell.face_down") {
					t.Errorf("%s:%d sets card from a spell without the face-up guard", base, i+1)
				}
				continue
			}
			t.Errorf("%s:%d label %q names a card or unit but the option sets no card", base, i+1, strings.TrimSpace(m[1]))
		}
	}
	// The face-down branches: the script must set card only when the spell is face up.
	for base := range faceDown {
		src, _ := os.ReadFile("../../data/cards/effects/" + base)
		if !strings.Contains(string(src), "not spell.face_down") {
			t.Errorf("%s: no `not spell.face_down` guard around card", base)
		}
	}
}
