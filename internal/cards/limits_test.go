package cards

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// tenCards is a pool of c0..c9 (normal and foil) so a legal 30-card deck is 3 of each.
func tenCards() (map[string]engine.Card, map[string]CardMeta) {
	pool := map[string]engine.Card{}
	meta := map[string]CardMeta{}
	for i := 0; i < 10; i++ {
		id := fmt.Sprintf("c%d", i)
		pool[id] = engine.Card{ID: id, Name: id, ATK: 1, DEF: 1, Printing: "normal"}
		meta[id] = CardMeta{Printings: []Printing{{Style: "normal"}, {Style: "foil"}}}
	}
	return pool, meta
}

// loadDeckText loads one deck file over the c0..c9 pool.
func loadDeckText(t *testing.T, text string, limits Limits) error {
	t.Helper()
	pool, meta := tenCards()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "d.yaml"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := LoadDecks(dir, pool, meta, limits)
	return err
}

// deckText is a deck file with the given lines.
func deckText(lines ...string) string {
	var b strings.Builder
	b.WriteString("name: D\ncards:\n")
	for _, l := range lines {
		b.WriteString("  - " + l + "\n")
	}
	return b.String()
}

func TestDeckThreeCopiesAllowed(t *testing.T) {
	lines := []string{}
	for i := 0; i < 10; i++ {
		lines = append(lines, fmt.Sprintf("{ id: c%d, count: 3 }", i))
	}
	if err := loadDeckText(t, deckText(lines...), nil); err != nil {
		t.Fatal(err)
	}
}

// Copies are counted per card id across lines, printings included.
func TestDeckFourthCopyRejectedAcrossPrintings(t *testing.T) {
	lines := []string{"{ id: c0, count: 2 }", "{ id: c0, count: 2, printing: foil }"}
	for i := 1; i < 9; i++ {
		lines = append(lines, fmt.Sprintf("{ id: c%d, count: 3 }", i))
	}
	lines = append(lines, "{ id: c9, count: 2 }")
	err := loadDeckText(t, deckText(lines...), nil)
	wantErr(t, err, `"c0"`, "4 copies", "at most 3")
}

func TestDeckLimitListLowersTheCap(t *testing.T) {
	limited := []string{"{ id: c0, count: 2 }", "{ id: c1, count: 1 }"}
	for i := 2; i < 10; i++ {
		limited = append(limited, fmt.Sprintf("{ id: c%d, count: 3 }", i))
	}
	limited = append(limited, "{ id: c1, count: 2, printing: foil }", "{ id: c0, count: 1, printing: foil }")
	// c0: 3, c1: 3, c2..c9: 24 -> 30 cards.
	if err := loadDeckText(t, deckText(limited...), Limits{"c0": 2}); err == nil {
		t.Fatal("c0 x3 accepted with limit 2")
	} else {
		wantErr(t, err, `"c0"`, "3 copies", "at most 2")
	}
	if err := loadDeckText(t, deckText(limited...), Limits{"c0": 0}); err == nil {
		t.Fatal("banned c0 accepted")
	} else {
		wantErr(t, err, `"c0"`, "banned")
	}
	if err := loadDeckText(t, deckText(limited...), Limits{"c5": 0, "c0": 3}); err == nil {
		t.Fatal("banned c5 accepted")
	}
	if err := loadDeckText(t, deckText(limited...), Limits{"unused": 0}); err != nil {
		t.Fatalf("limit on a card not in the deck: %v", err)
	}
}

func writeLimits(t *testing.T, text string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "limits.yaml")
	if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadLimits(t *testing.T) {
	pool, _ := tenCards()
	l, err := LoadLimits(writeLimits(t, "limits:\n  c0: 1\n  c1: 2\n  c2: ban\n"), pool)
	if err != nil {
		t.Fatal(err)
	}
	if l.Max("c0") != 1 || l.Max("c1") != 2 || l.Max("c2") != 0 || l.Max("c3") != MaxCopies {
		t.Fatalf("limits %v", l)
	}
	for _, tc := range []struct{ text, want string }{
		{"limits:\n  nope: 1\n", `unknown card id "nope"`},
		{"limits:\n  c0: 3\n", `want 1, 2 or ban`},
		{"limits:\n  c0: 0\n", `want 1, 2 or ban`},
		{"limits:\n  c0: banned\n", `want 1, 2 or ban`},
		{"banned:\n  - c0\n", "banned"},
	} {
		if _, err := LoadLimits(writeLimits(t, tc.text), pool); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: err %v, want %q", tc.text, err, tc.want)
		}
	}
	l, err = LoadLimits(filepath.Join(t.TempDir(), "missing.yaml"), pool)
	if err != nil || len(l) != 0 {
		t.Fatalf("missing file: %v %v", l, err)
	}
}

// The shipped limit list loads and the shipped decks obey it.
func TestShippedLimitsAndDecks(t *testing.T) {
	pool, meta, _, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	limits, err := LoadLimits("../../data/limits.yaml", pool)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LoadDecks("../../data/decks", pool, meta, limits); err != nil {
		t.Fatal(err)
	}
}
