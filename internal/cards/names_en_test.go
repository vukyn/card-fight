package cards

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestDeckNameENLoads(t *testing.T) {
	load := func(extra string) (map[string]Deck, error) {
		pool, meta := tenCards()
		dir := t.TempDir()
		text := strings.Replace(deckText(tenCardLines()...), "name: D\n", "name: D\n"+extra, 1)
		if err := os.WriteFile(filepath.Join(dir, "d.yaml"), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return LoadDecks(dir, pool, meta, nil)
	}
	decks, err := load("name_en: \"  Dee \"\n")
	if err != nil || decks["d"].NameEN != "Dee" {
		t.Fatalf("name_en: %v %+v", err, decks["d"])
	}
	decks, err = load("")
	if err != nil || decks["d"].NameEN != "" {
		t.Fatalf("absent: %v %+v", err, decks["d"])
	}
	for _, v := range []string{`"   "`, strings.Repeat("x", 41)} {
		if _, err := load("name_en: " + v + "\n"); err == nil || !strings.Contains(err.Error(), "name_en") {
			t.Fatalf("name_en %q: want a name_en error, got %v", v, err)
		}
	}
}

// TestShippedNamesEN: the loaders treat name_en as optional, every shipped file must carry it.
// Packs are read as raw YAML because package shop imports cards.
func TestShippedNamesEN(t *testing.T) {
	pool, meta, _, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	decks, err := LoadDecks("../../data/decks", pool, meta, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(decks) != 13 {
		t.Fatalf("want 13 decks, got %d", len(decks))
	}
	for key, d := range decks {
		if strings.TrimSpace(d.NameEN) == "" {
			t.Errorf("deck %s has no name_en", key)
		}
	}
	files, err := filepath.Glob("../../data/packs/*.yaml")
	if err != nil || len(files) != 2 {
		t.Fatalf("want 2 pack files, got %d (%v)", len(files), err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var y struct {
			NameEN string `yaml:"name_en"`
		}
		if err := yaml.Unmarshal(b, &y); err != nil {
			t.Fatal(err)
		}
		if strings.TrimSpace(y.NameEN) == "" {
			t.Errorf("%s has no name_en", f)
		}
	}
}

// tenCardLines is a legal 20-card deck over the c0..c9 pool: two copies of each.
func tenCardLines() []string {
	var lines []string
	for i := range 10 {
		lines = append(lines, fmt.Sprintf("{ id: c%d, count: 2 }", i))
	}
	return lines
}
