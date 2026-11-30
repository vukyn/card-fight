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
		{"board: fifty_mountains_fifty_sea", "fifty_mountains_fifty_sea", &recAPI{step: "u:1", ownField: []engine.FieldUnit{{Slot: 1, ID: "goblin_king", Name: "Goblin King"}}}, []string{"goblin_king", "goblin_king"}, cards.TriggerCast, false},
		{"knighting_ceremony", "knighting_ceremony", &recAPI{ownField: []engine.FieldUnit{{Slot: 0, ID: "squire", Name: "Squire"}}}, []string{"squire", "squire"}, cards.TriggerCast, false},
		{"jade_emperor", "jade_emperor", &recAPI{private: true, free: []int{0}, has: map[string]bool{"hand:" + jadeFirstTarget(t): true}}, nil, cards.TriggerPerTurn, true},
		{"squire", "squire", &recAPI{private: true, counters: map[string]int{"good": 2}, has: map[string]bool{"hand:elite_swordsman": true, "deck:elite_swordsman": true}}, []string{"elite_swordsman", "elite_swordsman"}, cards.TriggerPerTurn, true},
	}
	pool, r := loadReal(t)
	_, _, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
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
				if _, isCard := pool[o.Card]; !isCard {
					if _, isToken := tokens[o.Card]; !isToken {
						t.Errorf("option %+v names %q, neither a pool card nor a token", o, o.Card)
					}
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

// TestGustFaceDownOptionHasNoCard: a face-down trap's option names no card even if the spell ref
// carried an id (the guard is `not spell.face_down`, not an empty id). That the engine hides the id
// from the opponent's view is covered by TestGustLabelsFaceDownTrapWithoutName (internal/mcpserver/trap_test.go).
func TestGustFaceDownOptionHasNoCard(t *testing.T) {
	pool, r := loadReal(t)
	api := &recAPI{spellCards: []engine.SpellRef{
		{Player: 1, Zone: "2", FaceDown: true, ID: "ancient_oath"},
		{Player: 1, Zone: "1", ID: "iron_sword", Name: "Iron Sword"},
	}}
	got := r.ChoiceOptions(api, 0, pool["gust"], cards.TriggerCast)
	if len(got) != 2 || got[0].Card != "" || got[1].Card != "iron_sword" {
		t.Fatalf("options %+v, want no card on the face-down one and iron_sword on the other", got)
	}
}

// optionSources are the Lua calls that list cards or units. A script reading any of them builds
// card-naming options, so every option table in it must set `card` (WEB-024).
var optionSources = regexp.MustCompile(`\b(own_field|opp_field|hand_cards|deck_cards|grave_cards|revealed|spell_cards)\(`)

// optionTable matches the start of an option table: `{ id = <expr>`.
var optionTable = regexp.MustCompile(`\{\s*id\s*=\s*([^,}]*)`)

// labelOnlyOptions is the allow-list of option ids that are real step or zone labels, never a card:
// the skip, Goblin Village's summon / destroy choice, and Dragon Matriarch's hand / deck source choice. The face-down branch is not listed here:
// it sets `card` to nil in the script, and the guard below insists on the face-up check.
var labelOnlyOptions = map[string]bool{`"skip"`: true, `"summon"`: true, `"destroy"`: true, `"hand"`: true, `"deck"`: true,
	`"heal"`: true, `"atk"`: true, `"fire"`: true} // EFX-062: Alchemy Furnace's mode step and Divine Crossbow's single fire step

// TestEveryNamedOptionHasCard guards the scripts structurally: in any script that reads own_field,
// opp_field, hand_cards, deck_cards, grave_cards, revealed or spell_cards, every option table
// (`{ id = ...` with a label, brace-matched, multi-line included) must contain `card =`, unless its id is one of
// labelOnlyOptions. A label built through a helper or a local variable is caught the same way.
// A table that takes `card` from `spell.id` must also guard it with `not spell.face_down`.
func TestEveryNamedOptionHasCard(t *testing.T) {
	files, err := filepath.Glob("../../data/cards/effects/*.lua")
	if err != nil || len(files) == 0 {
		t.Fatalf("no scripts: %v", err)
	}
	for _, f := range files {
		base := filepath.Base(f)
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var kept []string
		for _, line := range strings.Split(string(raw), "\n") {
			code, _, _ := strings.Cut(line, "--")
			kept = append(kept, code)
		}
		src := strings.Join(kept, "\n")
		if !strings.Contains(src, "function choice_options") || !optionSources.MatchString(src) {
			continue
		}
		for _, m := range optionTable.FindAllStringSubmatchIndex(src, -1) {
			id := strings.TrimSpace(src[m[2]:m[3]])
			depth, end := 0, m[0]
			for end < len(src) {
				if src[end] == '{' {
					depth++
				} else if src[end] == '}' {
					depth--
					if depth == 0 {
						break
					}
				}
				end++
			}
			table := src[m[0] : end+1]
			if !strings.Contains(table, "label") {
				continue // a data table (Goblin Rally's id list), not an option
			}
			line := strings.Count(src[:m[0]], "\n") + 1
			if strings.Contains(table, "card =") {
				if strings.Contains(table, "spell.id") && !strings.Contains(table, "not spell.face_down") {
					t.Errorf("%s:%d sets card from a spell without the face-up guard", base, line)
				}
				continue
			}
			if labelOnlyOptions[id] {
				continue
			}
			t.Errorf("%s:%d option %s sets no card (script reads cards or units; allow-list it only if it is a step label)", base, line, id)
		}
	}
}
