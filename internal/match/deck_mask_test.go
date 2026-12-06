package match

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

var deckOgre = engine.Card{ID: "stone_ogre", Name: "Stone Ogre", ATK: 2, DEF: 2}

// deckMaskMatch is turn 1, the human's Main 1 (the human went first): the agent's deck holds Elf
// Archer, which is not in its one-card hand. humanDeck is the human seat's deck (6 cards).
func deckMaskMatch(t *testing.T, humanDeck []engine.Card) *Match {
	t.Helper()
	rules := engine.DefaultRuleset()
	rules.StartHand, rules.MaxHand, rules.DeckMin, rules.DeckMax = 1, 7, 6, 6
	agentDeck := []engine.Card{maskPad, maskArcher, maskPad, maskPad, maskPad, maskPad}
	for seed := int64(1); seed < 3000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{slices.Clone(humanDeck), slices.Clone(agentDeck)}, seed)
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		m, err := New("m-deck-mask", g, 0, filepath.Join(t.TempDir(), "run"))
		if err != nil {
			t.Fatal(err)
		}
		if handIdx(m, m.Agent, "elf_archer") < 0 {
			t.Cleanup(func() { m.Close() })
			return m
		}
		m.Close()
	}
	t.Fatal("no seed deals the scenario")
	return nil
}

func padDeck(extra ...engine.Card) []engine.Card {
	d := slices.Clone(extra)
	for len(d) < 6 {
		d = append(d, maskPad)
	}
	return d
}

// AGT-022: a card in the agent's deck is hidden like a hand card: masked in what the human reads
// while it sits in the deck or the hand, readable once it is public, and every reason that named
// it is patched then.
func TestDeckCardMaskedUntilPublic(t *testing.T) {
	m := deckMaskMatch(t, padDeck())
	if got, want := m.MaskHidden("Elf Archer is still in my deck, Archer later"), "[lá ẩn] is still in my deck, [lá ẩn] later"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	mustPlay(t, m, m.Human, "end_turn")
	if _, err := m.Play(m.Agent, "end_turn", "waiting for Elf Archer"); err != nil {
		t.Fatal(err)
	}
	var target Entry
	for _, e := range m.History(m.Human, 0) {
		if e.Reason != "" {
			target = e
		}
	}
	if target.Reason != "waiting for [lá ẩn]" {
		t.Fatalf("while in the deck the human reads %q", target.Reason)
	}
	for handIdx(m, m.Agent, "elf_archer") < 0 {
		mustPlay(t, m, m.Human, "end_turn")
		if handIdx(m, m.Agent, "elf_archer") >= 0 {
			break
		}
		mustPlay(t, m, m.Agent, "end_turn")
	}
	if got := m.MaskHidden("Elf Archer"); got != HiddenMark {
		t.Fatalf("in hand: %q", got)
	}
	mustPlay(t, m, m.Agent, "summon:"+itoa(handIdx(m, m.Agent, "elf_archer"))+":0:attack")
	if got := m.MaskHidden("Elf Archer"); got != "Elf Archer" {
		t.Fatalf("on the field: %q", got)
	}
	for _, e := range m.History(m.Human, 0) {
		if e.Seq == target.Seq && e.Reason != "waiting for Elf Archer" {
			t.Fatalf("after the summon the human reads %q", e.Reason)
		}
	}
}

// AGT-022: a deck card whose name is public on the table (here a copy the human summoned) stays
// readable; a name only in the human's own deck is never masked.
func TestDeckCardPublicCopyAndHumanDeck(t *testing.T) {
	m := deckMaskMatch(t, padDeck(maskArcher, deckOgre))
	if got := m.MaskHidden("Stone Ogre"); got != "Stone Ogre" {
		t.Fatalf("the human seat's deck is masked: %q", got)
	}
	idx := handIdx(m, m.Human, "elf_archer")
	for idx < 0 {
		mustPlay(t, m, m.Human, "end_turn")
		mustPlay(t, m, m.Agent, "end_turn")
		idx = handIdx(m, m.Human, "elf_archer")
	}
	if handIdx(m, m.Agent, "elf_archer") >= 0 {
		t.Skip("the agent drew its copy first")
	}
	mustPlay(t, m, m.Human, "summon:"+itoa(idx)+":0:attack")
	if got := m.MaskHidden("Elf Archer"); got != "Elf Archer" {
		t.Fatalf("a public copy is masked: %q", got)
	}
}

// AGT-022: after game over a deck card reads plainly.
func TestDeckCardUnmaskedAtGameOver(t *testing.T) {
	m := deckMaskMatch(t, padDeck())
	if _, err := m.Play(m.Human, "concede", "done"); err != nil {
		t.Fatal(err)
	}
	if got := m.MaskHidden("Elf Archer"); got != "Elf Archer" {
		t.Fatalf("after game over: %q", got)
	}
}

// AGT-022: the agent's decklist as the match starts and as it is now, one line per distinct card,
// sorted by name then id.
func TestAgentDecklist(t *testing.T) {
	m := deckMaskMatch(t, padDeck(deckOgre))
	want := []DeckLine{{Count: 1, ID: "elf_archer", Name: "Elf Archer"}, {Count: 5, ID: "pad", Name: "Pad"}}
	if got := m.AgentStartDeck(); !slices.Equal(got, want) {
		t.Fatalf("start deck %+v, want %+v", got, want)
	}
	now := []DeckLine{{Count: 1, ID: "elf_archer", Name: "Elf Archer"}, {Count: 4, ID: "pad", Name: "Pad"}}
	if got := m.AgentDeckNow(); !slices.Equal(got, now) {
		t.Fatalf("deck now %+v, want %+v", got, now)
	}
	mustPlay(t, m, m.Human, "end_turn")
	if got := m.AgentStartDeck(); !slices.Equal(got, want) {
		t.Fatalf("start deck changed after a draw: %+v", got)
	}
}

// AGT-022: an agent panel item naming a deck card is published masked and patched once the card is
// public.
func TestDeckCardAgentItemMasked(t *testing.T) {
	m := deckMaskMatch(t, padDeck())
	type item struct {
		Text string `json:"text"`
	}
	m.PublishAgentMasked(func(mask func(string) string) any { return item{Text: mask("hoping to draw Elf Archer")} })
	items := kindUpdates(m, "agent")
	if len(items) != 1 || string(items[0].Agent) != `{"text":"hoping to draw [lá ẩn]"}` {
		t.Fatalf("published items: %+v", items)
	}
	mustPlay(t, m, m.Human, "end_turn")
	for handIdx(m, m.Agent, "elf_archer") < 0 {
		mustPlay(t, m, m.Agent, "end_turn")
		mustPlay(t, m, m.Human, "end_turn")
	}
	if n := len(kindUpdates(m, "agent_patch")); n != 0 {
		t.Fatalf("%d patches while the card is still hidden", n)
	}
	mustPlay(t, m, m.Agent, "summon:"+itoa(handIdx(m, m.Agent, "elf_archer"))+":0:attack")
	patches := kindUpdates(m, "agent_patch")
	if len(patches) != 1 || string(patches[0].Agent) != `{"text":"hoping to draw Elf Archer"}` {
		t.Fatalf("agent_patch updates: %+v", patches)
	}
}
