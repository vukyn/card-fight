package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
	"github.com/vukyn/card-fight/internal/match"
)

// AGT-022: the prompt lists the agent's deck as the match started, one line per distinct card
// (count, English name, id) sorted by name then id, never in deck order, with the rule never to
// name an unplayed card from it. The human's deck is never listed.
func TestPromptDecklist(t *testing.T) {
	var agentDeck, humanDeck []engine.Card
	for i := range 30 {
		humanDeck = append(humanDeck, engine.Card{ID: fmt.Sprintf("h%02d", i), Name: fmt.Sprintf("Human Secret %d", i), ATK: 1, DEF: 1})
	}
	add := func(n int, id, name string) {
		for range n {
			agentDeck = append(agentDeck, engine.Card{ID: id, Name: name, ATK: 1, DEF: 1})
		}
	}
	add(3, "zephyr", "Zephyr Hawk")
	add(1, "bramble_b", "Bramble")
	add(2, "oak", "Old Oak")
	add(1, "bramble_a", "Bramble")
	add(23, "pad", "Pad")
	g, err := engine.New(engine.DefaultRuleset(), [2][]engine.Card{humanDeck, agentDeck}, 1)
	if err != nil {
		t.Fatal(err)
	}
	// The real flow prepares the workdir in setup, before any hand is dealt.
	m, err := match.New("m-decklist", g, 0, filepath.Join(t.TempDir(), "runs", "m-decklist"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close() })
	enginetest.Start(t, g) // a later workdir (a restart) still lists the starting deck
	dir, err := PrepareWorkdir(Config{AgentDir: t.TempDir(), ServerURL: "http://x"}, m)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	md := string(b)
	want := "## Your deck\n" +
		"Your deck as this match started (30 cards), one line per card: count × name (`id`).\n" +
		"- 1 × Bramble (`bramble_a`)\n" +
		"- 1 × Bramble (`bramble_b`)\n" +
		"- 2 × Old Oak (`oak`)\n" +
		"- 23 × Pad (`pad`)\n" +
		"- 3 × Zephyr Hawk (`zephyr`)\n"
	if !strings.Contains(md, want) {
		i := strings.Index(md, "## Your deck")
		t.Fatalf("CLAUDE.md deck section:\n%s", md[max(0, i):min(len(md), max(0, i)+600)])
	}
	for _, s := range []string{
		"The order of your deck is random and hidden",
		"Never name a card from this list that you have not played",
		"`my_decklist`",
	} {
		if !strings.Contains(md, s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
	if strings.Contains(md, "Human Secret") || strings.Contains(md, "`h0") {
		t.Fatal("the prompt lists the human's deck")
	}
}
