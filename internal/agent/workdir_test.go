package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
	"github.com/vukyn/card-fight/internal/match"
)

func testDeck() []engine.Card {
	d := make([]engine.Card, 30)
	for i := range d {
		d[i] = engine.Card{ID: fmt.Sprintf("c%02d", i), Name: fmt.Sprintf("Card %d", i), ATK: 10 + i%5, DEF: 5 + i%7}
	}
	return d
}

func newTestMatch(t *testing.T, id string) *match.Match {
	t.Helper()
	g, err := engine.New(engine.DefaultRuleset(), [2][]engine.Card{testDeck(), testDeck()}, 1)
	if err != nil {
		t.Fatal(err)
	}
	enginetest.Start(t, g)
	m, err := match.New(id, g, 0, filepath.Join(t.TempDir(), "runs", id))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close() })
	return m
}

func testAgentDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "strategy.md"), []byte("STRAT-MARK keep the field full"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeScope(t, dir, "general", "LESSON-MARK do not attack into defense")
	writeScope(t, dir, "as-knight", "AS-MARK pay Dark Knight in Main 1")
	writeScope(t, dir, "vs-dragon", "VS-MARK kill the egg early")
	writeScope(t, dir, "as-goblin", "OTHER-MARK goblin lessons")
	return dir
}

// AGT-020: the prompt tells the agent that search_lessons reaches its other lesson files and the game log.
func TestPromptSearchLessons(t *testing.T) {
	m := newTestMatch(t, "m-search-lessons")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://x"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, _ := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	for _, s := range []string{"`search_lessons`", "`games`"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// AGT-019: the prompt merges general + as-<agent deck> + vs-<human faction>, never another scope.
func TestPrepareWorkdirMergesLessonScopes(t *testing.T) {
	m := newTestMatch(t, "m-scopes")
	m.SetLessonScopes(match.LessonScopes{AsDeck: "knight", VsFaction: "dragon"})
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://x"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, _ := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	for _, s := range []string{"### General\nLESSON-MARK", "### Playing this deck (knight)\nAS-MARK", "### Against Dragon decks\nVS-MARK"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
	if strings.Contains(string(md), "OTHER-MARK") {
		t.Error("CLAUDE.md holds another deck's lessons")
	}
}

// A scope with no file yet reads (none yet); a match without scopes reads general only.
func TestPrepareWorkdirScopeWithoutFile(t *testing.T) {
	m := newTestMatch(t, "m-scope-new")
	m.SetLessonScopes(match.LessonScopes{AsDeck: "lac_hong_water", VsFaction: "mixed"})
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://x"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, _ := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	for _, s := range []string{"### Playing this deck (lac_hong_water)\n(none yet)", "### Against mixed decks\n(none yet)"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
	m2 := newTestMatch(t, "m-scope-zero")
	dir, err = PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://x"}, m2)
	if err != nil {
		t.Fatal(err)
	}
	md, _ = os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if !strings.Contains(string(md), "LESSON-MARK") || strings.Contains(string(md), "### Playing this deck") || strings.Contains(string(md), "AS-MARK") {
		t.Errorf("zero scopes should give general only:\n%s", md)
	}
}

func TestPrepareWorkdirFiles(t *testing.T) {
	m := newTestMatch(t, "m-1")
	cfg := Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}
	dir, err := PrepareWorkdir(cfg, m)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(m.RunDir, "agent"); dir != want {
		t.Fatalf("dir = %q, want %q", dir, want)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"STRAT-MARK", "LESSON-MARK", "## Strategy", "## Lessons from previous games",
		"wait_for_my_turn", "summon:<hand>:<slot>:<attack|defense>", "attack:<a>:direct", "end_turn", "player 1"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
	raw, err := os.ReadFile(filepath.Join(dir, ".mcp.json"))
	if err != nil {
		t.Fatal(err)
	}
	var mc struct {
		MCPServers map[string]struct {
			Type, URL string
			Headers   map[string]string
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal(raw, &mc); err != nil {
		t.Fatal(err)
	}
	cf := mc.MCPServers["cardfight"]
	if cf.Type != "http" || cf.URL != "http://127.0.0.1:9999/mcp/m-1" {
		t.Errorf("mcp server = %+v", cf)
	}
	if got, want := cf.Headers["Authorization"], "Bearer "+m.MCPToken(); got != want || len(cf.Headers) != 1 {
		t.Errorf("mcp headers = %v, want only Authorization %q", cf.Headers, want)
	}
	ents, _ := os.ReadDir(dir)
	var names []string
	for _, e := range ents {
		names = append(names, e.Name())
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{".mcp.json", "CLAUDE.md"}) {
		t.Errorf("workdir contains %v, want only .mcp.json and CLAUDE.md", names)
	}
}

func TestPrepareWorkdirMissingLessons(t *testing.T) {
	m := newTestMatch(t, "m-2")
	ad := t.TempDir()
	os.WriteFile(filepath.Join(ad, "strategy.md"), []byte("S"), 0o644)
	if _, err := PrepareWorkdir(Config{AgentDir: ad, ServerURL: "http://x"}, m); err != nil {
		t.Fatalf("missing lessons.md should be treated as empty: %v", err)
	}
}

func TestBuildArgsNoBuiltinTools(t *testing.T) {
	args := BuildArgs(Config{Model: "sonnet", Effort: "high"}, "PROMPT", "")
	i := slices.Index(args, "--tools")
	if i < 0 || i+1 >= len(args) || args[i+1] != "" {
		t.Fatalf("want --tools \"\" adjacent: %q", args)
	}
	for _, f := range []string{"--strict-mcp-config", "--verbose", "--setting-sources"} {
		if !slices.Contains(args, f) {
			t.Errorf("missing %s: %q", f, args)
		}
	}
	if slices.Contains(args, "--bare") {
		t.Errorf("must not contain --bare: %q", args)
	}
	if slices.Contains(args, "--resume") {
		t.Errorf("no resume expected: %q", args)
	}
	pairs := map[string]string{
		"-p":                          "PROMPT",
		"--output-format":             "stream-json",
		"--model":                     "sonnet",
		"--effort":                    "high",
		"--mcp-config":                ".mcp.json",
		"--allowedTools":              "mcp__cardfight__*",
		"--settings":                  `{"alwaysThinkingEnabled":true}`,
		"--setting-sources":           "project",
		"--append-system-prompt-file": "CLAUDE.md",
	}
	for k, v := range pairs {
		i := slices.Index(args, k)
		if i < 0 || i+1 >= len(args) || args[i+1] != v {
			t.Errorf("want %s %q in %q", k, v, args)
		}
	}
}

func TestBuildArgsDefaults(t *testing.T) {
	args := BuildArgs(Config{}, "P", "")
	for k, v := range map[string]string{"--model": "sonnet", "--effort": "high"} {
		i := slices.Index(args, k)
		if i < 0 || args[i+1] != v {
			t.Errorf("default %s should be %q: %q", k, v, args)
		}
	}
}

func TestBuildArgsResume(t *testing.T) {
	args := BuildArgs(Config{Model: "m", Effort: "e"}, "P", "abc")
	i := slices.Index(args, "--resume")
	if i < 0 || i+1 >= len(args) || args[i+1] != "abc" {
		t.Fatalf("want --resume abc: %q", args)
	}
}

func TestPrepareWorkdirEmptyLessonsTitleOnly(t *testing.T) {
	m := newTestMatch(t, "m-3")
	ad := t.TempDir()
	writeScope(t, ad, "general", "# Lessons from previous games\n\n")
	dir, err := PrepareWorkdir(Config{AgentDir: ad, ServerURL: "http://x"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, _ := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if strings.Contains(string(md), "# Lessons from previous games\n\n# ") || !strings.Contains(string(md), "## Lessons from previous games\nLessons written before may be in Vietnamese; read them, but write in English.\n\n(none yet)") {
		t.Errorf("title-only lessons should render as (none yet):\n%s", md)
	}
}

// TestPromptExplainsCardText: the agent learns what a card's `text` means, with the
// Goblin Scout example and the empty-deck rule.
// TestPromptThirdSummon: the agent learns the third-summon window and its two cards (EFX-078, EFX-079).
func TestPromptThirdSummon(t *testing.T) {
	m := newTestMatch(t, "m-third")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Third-summon window", "third_summon", "opp_third_summon", "sacrifice_board", "destroy_summoned", "Omen Comet", "Falling Stars", "omen_comet", "falling_stars"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("prompt missing %q", s)
		}
	}
}

// TestPromptHandTraps: the agent learns the hand window, its limits, the two hand-only
// effects, the special-summon trigger and the four cards (RUL-030, EFX-082).
func TestPromptHandTraps(t *testing.T) {
	m := newTestMatch(t, "m-hand")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"choose:hand:<idx>", "From hand", "once per turn", "graveyard", "skip-only", "deck_lock", "summon_draw", "opp_special_summon", "Moth Spirit", "Hush Crow", "Night Owl", "Lookout Tower", "Keeping a hand trap"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("prompt missing %q", s)
		}
	}
	// The result keys act on the side the engine applies them to: deck_lock locks the hand trap
	// owner's opponent, and summon_draw draws for the owner on the opponent's Special Summons. The
	// rule line must agree with the card lines (Hush Crow applies it "to them").
	for _, s := range []string{
		"`deck_lock` (the **opponent** of the hand trap's owner cannot draw",
		"each time the **opponent** Special Summons a monster, the hand trap's **owner** draws 1",
		"discard it to apply `deck_lock` to them",
		"you draw 1 each time the opponent Special Summons a monster",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("prompt missing the direction %q", s)
		}
	}
	for _, s := range []string{"`deck_lock` (the owner cannot", "each time its owner Special Summons"} {
		if strings.Contains(string(md), s) {
			t.Errorf("prompt has the reversed direction %q", s)
		}
	}
}

func TestPromptExplainsCardText(t *testing.T) {
	m := newTestMatch(t, "m-text")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	rules := string(md)
	if i, j := strings.Index(rules, "## Game rules"), strings.Index(rules, "## Field in `view`"); i < 0 || j < i {
		t.Fatal("rules section not found")
	} else {
		rules = rules[i:j]
	}
	for _, s := range []string{"`effects`", "`trigger`", "`text`", "several effects", "draw 1 card.", "applied by the engine automatically", "the deck is empty", "**loses** (deck-out)"} {
		if !strings.Contains(rules, s) {
			t.Errorf("rules section missing %q", s)
		}
	}
}

// TestPromptExplainsDecisions: the agent learns that an effect can ask it to decide, even
// on the opponent's turn, how to answer, to wait while the opponent decides, and that
// the Slime token may attack, but not change stance, in the turn it appears; and what a card an
// effect summons from hand or deck costs and reveals (EFX-006).
func TestPromptExplainsDecisions(t *testing.T) {
	m := newTestMatch(t, "m-decision")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	prompt := string(md)
	for _, s := range []string{
		"`choose:<id>`",
		"`your_turn`",
		"the opponent's turn",
		"`play(action_id=\"choose:",
		"`view.decision`",
		"`decision`",
		"not the one deciding",
		"`legal` is empty while the game is not over",
		"The opponent reads every word you write and every `reason`",
		"cards in your hand or deck that you have **not played**",
		"call `wait_for_my_turn`",
		"**do not** `end_turn`",
		"Baby Slime",
		"Dragon Egg",
		// Special summon rules are stated once, in the keyword's explain.
		"Special Summon",
		"Normal Summon",
		"can attack in that turn",
		"pays no cost",
		"does not use the turn's summon",
		"`From hand`",
		"`private`",
		"step by step",
		"Goblin Queen",
		`Sacrifice (1 Goblin)`,
	} {
		if !strings.Contains(prompt, s) {
			t.Errorf("prompt missing %q", s)
		}
	}
}

func TestWorkdirKeywords(t *testing.T) {
	m := newTestMatch(t, "m-kw")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	md := string(b)
	for _, k := range cards.LiveKeywords() {
		if !strings.Contains(md, k.LabelEN) || !strings.Contains(md, k.ExplainEN) {
			t.Errorf("CLAUDE.md missing keyword %q", k.ID)
		}
	}
}

// TestWorkdirUndyingRecall: the rules name Bất tử and Thu hồi with their view fields (EFX-012, EFX-014).
func TestWorkdirUndyingRecall(t *testing.T) {
	m := newTestMatch(t, "m-undying")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"**Undying**", "`undying`", "`undying_used`", "**Recall**", "`recall`"} {
		if !strings.Contains(string(b), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptRecallPosition: the rules say a Thu hồi card returns to a random hand position and that
// only the owner's own `return` event carries `hand_idx` (EFX-021).
func TestPromptRecallPosition(t *testing.T) {
	m := newTestMatch(t, "m-recall-pos")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"random position in its owner's hand", "`hand_idx`"} {
		if !strings.Contains(string(b), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestWorkdirRulesFromRuleset: the prompt's rule numbers come from the match's Ruleset, not
// fixed text (AGT-007).
func TestWorkdirRulesFromRuleset(t *testing.T) {
	rules := engine.Ruleset{StartHP: 25, StartHand: 4, MaxField: 4, DeckMin: 20, DeckMax: 25, MaxHand: 6, SpellSlots: 2,
		FirstPlayerDrawsTurn1: true, SummonedCanAttack: false}
	deck := testDeck()[:20]
	g, err := engine.New(rules, [2][]engine.Card{deck, deck}, 1)
	if err != nil {
		t.Fatal(err)
	}
	enginetest.Start(t, g)
	m, err := match.New("m-rules", g, 0, filepath.Join(t.TempDir(), "runs", "m-rules"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close() })
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	md := string(b)
	for _, s := range []string{
		"Starting HP **25**", "Deck: 20 to 25 cards", "each player draws **4** cards", "more than **6** cards", "the hand holds 6",
		"exactly **4** fixed slots (slot ids 0, 1, 2, 3)", "**2 Spell/Trap slots**", "At most 6 cards in hand",
		"**The first player also draws in turn 1.**", "**A card just summoned cannot attack in that turn**",
	} {
		if !strings.Contains(md, s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
	for _, s := range []string{"Deck: 20 to 30 cards", "exactly **3** fixed slots", "**3 Spell/Trap slots**", "more than **5**", "The first player does not draw in turn 1", "can attack right away"} {
		if strings.Contains(md, s) {
			t.Errorf("CLAUDE.md still states the fixed rule %q", s)
		}
	}
}

func TestWorkdirSetupPhase(t *testing.T) {
	m := newTestMatch(t, "m-setup")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	md := string(b)
	for _, s := range []string{"`setup`", "order:first", "order:second", "win the toss"} {
		if !strings.Contains(md, s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

func TestWorkdirActivated(t *testing.T) {
	m := newTestMatch(t, "m-act")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	md := string(b)
	for _, s := range []string{"Once per Turn", "In Graveyard", "activate:field:<slot>", "activate:grave:<idx>", "Main 1", "Main 2", "once per turn", "stays in the graveyard", "`activated`"} {
		if !strings.Contains(md, s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

func TestWorkdirCosts(t *testing.T) {
	m := newTestMatch(t, "m-costs")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	md := string(b)
	wants := []string{"Sacrifice", "Pay Life", "Presence", "`presence`", "at least one matching monster", "Self-Destruct", "Taunt", "may only target Taunt monsters", "a `taunt` field", "Slay", "atk_bonus", "`card.atk` + `atk_bonus` + `atk_aura`", "On Field", "except itself", "summon:<hand>:<slot>:<stance>:<s1>,<s2>", "just freed by the sacrifice"}
	for _, c := range cards.LiveKeywords() {
		for _, cond := range c.Conditions {
			wants = append(wants, cond.LabelEN)
		}
	}
	for _, w := range wants {
		if !strings.Contains(md, w) {
			t.Errorf("CLAUDE.md missing %q", w)
		}
	}
}

func TestPromptCountersAndEvolutions(t *testing.T) {
	m := newTestMatch(t, "m-counters")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"counters", "End of Turn", "turn_end", "Growth", "Good", "Evil", "Dragon Whelp", "Squire",
		"Legendary Dragon", "Elite Swordsman", "Dark Knight"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

func TestPromptEliteAndDarkKnight(t *testing.T) {
	m := newTestMatch(t, "m-elite")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"On Attack", "extra_attacks", "Elite Swordsman", "Dark Knight", "From graveyard", "all your other monsters", "wastes 3 HP"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptElves: the agent learns Elf Archer's DEF cut and Dark Elf's graveyard revival.
func TestPromptElves(t *testing.T) {
	m := newTestMatch(t, "m-elves")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Elf Archer", "-3 DEF", "Defense", "Dark Elf", "activate:grave:<idx>", "3 HP", "HP is above 3", "every turn", "wasting"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptHeal: the agent learns the heal event and the HP cap, the cap taken from the Ruleset.
func TestPromptHeal(t *testing.T) {
	m := newTestMatch(t, "m-heal")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	prompt := string(md)
	capText := fmt.Sprintf("maximum **%d**", engine.DefaultRuleset().StartHP)
	for _, s := range []string{"a public `heal` event", "never goes above", capText, "heals the owner of the card with the effect, unless its text says the opponent heals", "the battle's damage comes first, then the Destroyed and Sent to Graveyard effects of the monsters destroyed in that battle", "never saves anyone from a lethal attack", "runs only after the battle is over"} {
		if !strings.Contains(prompt, s) {
			t.Errorf("prompt missing %q", s)
		}
	}
}

// TestPromptHealers: the agent learns Forest Guardian's and Treant's activations, gates and decision ids.
func TestPromptHealers(t *testing.T) {
	m := newTestMatch(t, "m-healers")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Sylvan Sovereign", "On Heal", "two of them add up", "Healing at full HP deals nothing", "Forest Guardian", "Treant", "choose:heal", "choose:skip", "choose:slot:<slot>", "at full HP", "sacrifice itself", "DEF printed on the card", "sacrifice a token", "Undying"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptBattleMage: the agent learns Battle Mage's activation gate, the damage that
// always reaches HP, the attack ban afterwards and the damage event's card field (EFX-028).
func TestPromptBattleMage(t *testing.T) {
	m := newTestMatch(t, "m-battle-mage")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Battle Mage", "has not attacked", "2 damage", "end the game", "cannot attack any more", "extra attacks", "`damage` event with `card`", "`player` is still the side losing HP", "Once per Turn: deal 2 damage to the opponent; this monster cannot attack that turn."} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptWolfGolem: the agent learns Wolf Pup's private one-step decision and Stone
// Golem's compulsory Rubble tokens.
func TestPromptWolfGolem(t *testing.T) {
	m := newTestMatch(t, "m-wolf-golem")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Wolf Pup", "choose:summon", "choose:skip", "Skip", "Stone Golem", "Rubble", "0/2", "Defense"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptReadyFactionCards: the agent learns the eight ready faction cards (EFX-032..035) and the
// decision ids of the two private steps (Dragon Matriarch, Knight's Page).
func TestPromptReadyFactionCards(t *testing.T) {
	m := newTestMatch(t, "m-ready-faction")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		"Dragon Matriarch", "choose:hand", "choose:deck", "then the engine asks for the slot",
		"Fire Dragonkin", "Goblin Elder", "choose:slot:<slot>", "Forest Cleric", "Thornbush", "Forest Rain",
		"Knight's Page", "Squire", "Cavalier", "−3 DEF",
		"Dragon Scale Armor", "Dragon Heart", "Goblin Axe", "Goblin Rally", "Knighting Ceremony",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptBabyGoblin: the agent learns the on-summon trigger fires only for a Triệu hồi
// thường, and the three private steps of Baby Goblin (EFX-039).
func TestPromptBabyGoblin(t *testing.T) {
	m := newTestMatch(t, "m-baby-goblin")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		"Baby Goblin", "On Normal Summon", "choose:hand", "choose:deck", "choose:slot:<slot>", "no chain reaction",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptTurnStart: the agent learns Đầu lượt (EFX-050) and the Goblin Drummer line.
// TestPromptCreatedAndAsleep: the agent learns created cards (EFX-065, Lang Lieu) and attack_needs (EFX-072).
// TestPromptHatchDeflect (EFX-057, EFX-067): the agent learns the hatching egg sac and Cuoi's deflect.
func TestPromptHatchDeflect(t *testing.T) {
	m := newTestMatch(t, "m-hatch")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Au Co (`au_co`", "Hundred-Egg Sac", "`hatch` event", "Cuoi (`cuoi`", "`deflect` window"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptAllyDestroyed (EFX-069): the agent learns the ally_destroyed trigger and the retire event.
func TestPromptAllyDestroyed(t *testing.T) {
	m := newTestMatch(t, "m-ally-destroyed")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Eighty-One Tribulations (`eighty_one_tribulations`", "Tribulation counter", "`retire` event", "Sacrifice"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptExposedSets (EFX-063): the agent learns that a face-down card can be exposed and still fires.
func TestPromptExposedSets(t *testing.T) {
	m := newTestMatch(t, "m-exposed")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"My Chau (`my_chau`", "Fiery Golden Eyes (`fiery_golden_eyes`", "`exposed`", "`expose` event"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

func TestPromptCreatedAndAsleep(t *testing.T) {
	m := newTestMatch(t, "m-created")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Lang Lieu (`lang_lieu`", "`created`", "`create` event", "`attack_needs`", "`attack_asleep`"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

func TestPromptTurnStart(t *testing.T) {
	m := newTestMatch(t, "m-turn-start")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		`**Start of Turn** (id "turn_start")`, "after the draw, before Main 1", "Goblin Drummer", "Deal 1 damage to the opponent.",
		// EFX-071: an Environment's Start of Turn and Start of Opponent's Turn, and Flaming Mountains.
		`**Start of Opponent's Turn** (id "opp_turn_start")`, "Flaming Mountains", "`zone` `env`",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptDefMods (EFX-059): the agent learns DEF buffs and the four Lạc Hồng cards that use them.
func TestPromptDefMods(t *testing.T) {
	m := newTestMatch(t, "m-def-mods")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		"`def_bonus`", "`def_aura`", "`mods`", "`card.def + def_bonus + def_aura`",
		"Saint Giong", "up to +8", "Golden Bamboo", "+5 ATK this turn", "Fifty Up, Fifty Down", "`choose:up`", "`choose:sea`",
		"Rising Mountain", "+3 DEF for the battle", "Son Tinh",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptBattleDestroyTrap (EFX-064): the agent learns the battle-destroy window (it can open in
// its own turn), Promise, and still never names its own face-down trap.
func TestPromptBattleDestroyTrap(t *testing.T) {
	m := newTestMatch(t, "m-battle-destroy")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		"`ally_battle_destroyed`", "`choose:trap:<slot>`", "`choose:skip`", "right in your own turn",
		"Promise", "`promise`", "the monster that destroyed it is destroyed too", "`ward`", "Never name your own face-down Trap card",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptWanderingScholar (EFX-055): the agent learns the Scholar activates with no decision.
func TestPromptWanderingScholar(t *testing.T) {
	m := newTestMatch(t, "m-scholar")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Wandering Scholar", "Sacrifice this monster, draw 2 cards.", "with no decision"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptCataclysmWard (EFX-055): the agent learns Cataclysm hits both sides and Arcane Ward survives it.
func TestPromptCataclysmWard(t *testing.T) {
	m := newTestMatch(t, "m-cataclysm")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Cataclysm", "both sides", "Arcane Ward", "`effect_immune`", "`ward` event"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptDeckSpells (EFX-055): the agent learns Grave Calling and Wayfinding read its own deck privately.
func TestPromptDeckSpells(t *testing.T) {
	m := newTestMatch(t, "m-deck-spells")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Grave Calling", "Wayfinding", "`choose:card:<id>`", "a `search` event", "a public `mill` event"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptDeckSearchMonsters: the agent learns the monster searches (a private step from
// Sent to Graveyard / Normal Summon / Once per Turn), the card tags and Hung King XVIII (EFX-058).
func TestPromptDeckSearchMonsters(t *testing.T) {
	m := newTestMatch(t, "m-deck-search")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Monster searches (EFX-058)", "when they are Destroyed", "`choose:skip`", "becomes public", "`tags`", "Offering", "Hung King XVIII", "pay 2 HP"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptFlying: the agent learns Bay (direct attack past monsters, capped by Khiêu khích)
// and the Celestial Dragonkin line (RUL-013).
func TestPromptFlying(t *testing.T) {
	m := newTestMatch(t, "m-flying")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		"**Flying**", "`flying`", "attack:<i>:direct", "no Taunt monster", "Celestial Dragonkin", "Presence Dragon", "except Flying monsters", "a Flying monster may also attack directly",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptEquipDestroyed: the agent learns Seed of Life and the equip trigger: when it fires
// (the equipped monster destroyed) and when it does not (Hiến tế, Thu hồi, the equip destroyed alone).
func TestPromptEquipDestroyed(t *testing.T) {
	m := newTestMatch(t, "m-equip-trigger")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		"Seed of Life", "Equipped Monster Destroyed", "heal 4 HP", "Sacrifice", "Recall (return to hand)", "can only be attached to your Forest monsters",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptEquipAttach: the agent learns the equip DEF and Flying grants, When attached, the gift
// step (private hand / deck / skip, then placement) and Mi Nuong's restriction (EFX-061).
func TestPromptEquipAttach(t *testing.T) {
	m := newTestMatch(t, "m-equip-attach")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		"Wedding gifts (EFX-061)", "When attached", "`flying_granted`", "adds DEF", "Nine-Tusk Elephant", "Iron Horse",
		"`choose:hand`", "`choose:deck`", "`choose:skip`", "Mi Nuong", "only enters the field", "One copy per field",
		"one effect of its own (CRD-022)", "`water_immune_granted`", "you draw 1 card", "attack 1 more time this turn",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptConcede: the agent learns when it may concede (RUL-023): a certain loss, or a lost position that has
// lasted two of its turns (AGT-023), checked each turn start, and to play on otherwise.
func TestPromptConcede(t *testing.T) {
	m := newTestMatch(t, "m-concede")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Conceding (RUL-023)", "`concede`", "The loss is certain", "A lost position that has lasted", "2 of your turns in a row", "at the start of each of your turns", "play on", "`detail` `concede`"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptOpponentEquip: the agent learns Golden Headband, an equip cast on the opponent's
// monster with a negative ATK floored at 0 and a lock while Tang Sanzang is on its field (EFX-068).
func TestPromptOpponentEquip(t *testing.T) {
	m := newTestMatch(t, "m-opp-equip")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		"Golden Headband", "`equip_opp: true`", "negative `atk_aura`", "no ATK ever goes below 0", "`attack_lock_while`",
		"Tang Sanzang", "goes to **your** graveyard", "opponent's monster in slot",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptContinuousSpells: the agent learns the Liên tục kind (turns_left, the upkeep at its
// own End phase), the side lock (attacks_locked) and Forest Labyrinth (RUL-015, EFX-046).
func TestPromptContinuousSpells(t *testing.T) {
	m := newTestMatch(t, "m-continuous")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		"**Continuous**", "`turns_left`", "`attacks_locked`", "Forest Labyrinth", "loses 3 HP", "HP ≤ 3", "Gust", "Goblin Village",
		// EFX-083: Barren Waste locks the side with more monsters.
		"Barren Waste", "more monsters",
		// AGT-009: the side lock carries the same Dark Knight warning as Bị trói.
		"activating Dark Knight while your side is `attacks_locked` wastes 3 HP",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptSpellCounters (EFX-062): the agent learns that a Continuous Spell may hold zone
// counters (Bolt, Elixir), be activated with `activate:zone:<n>`, and the four cards, by English name.
func TestPromptSpellCounters(t *testing.T) {
	m := newTestMatch(t, "m-spell-counters")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		"`activate:zone:<n>`", "Bolt", "Elixir", "Divine Crossbow", "Golden Turtle", "An Duong Vuong", "Alchemy Furnace",
		"once per turn", "negated",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
	for _, s := range []string{"Nỏ Thần", "Thần Kim Quy", "An Dương Vương", "Lò Luyện Đan", "Lẫy", "Kim Đan"} {
		if strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md names a card or counter in Vietnamese: %q", s)
		}
	}
}

// TestPromptBindingRoots: the agent learns Binding Roots and the attack lock (EFX-038, EFX-046):
// what attack_locked means, when it ends, what a locked unit still may do, and the Dark Knight waste.
func TestPromptBindingRoots(t *testing.T) {
	m := newTestMatch(t, "m-binding-roots")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		"Binding Roots", "`attack_locked`", "cannot attack", "next turn", "its owner's turn ends", "still changes stance", "wastes 3 HP", "choose:slot:<slot>",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptFactions: the agent learns the faction field, the listed factions, the
// absence of any label for a card without one, and the faction form of Hiện diện /
// Hiến tế (CRD-005).
func TestPromptFactions(t *testing.T) {
	m := newTestMatch(t, "m-faction")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	prompt := string(md)
	for _, s := range []string{
		"`faction`", "Dragon", "Goblin", "Forest", "Knight", "Lac Hong", "Journey West",
		`{"faction": "goblin"}`, "Goblin monster",
	} {
		if !strings.Contains(prompt, s) {
			t.Errorf("prompt missing %q", s)
		}
	}
	for _, f := range engine.Factions {
		if !strings.Contains(prompt, f.LabelEN) || !strings.Contains(prompt, `"`+f.ID+`"`) {
			t.Errorf("prompt missing faction %s", f.ID)
		}
	}
}

// TestPromptSpells: the agent learns spell cards, the cast action, when it is legal,
// that it uses no summon, the graveyard rule, Lucky Rummage's private choice and the
// "on the field" wording.
func TestPromptSpells(t *testing.T) {
	m := newTestMatch(t, "m-spells")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"cast:<hand>", "Spell card", "Main 1", "uses no summon", "to the graveyard", "Lucky Rummage", "on your field"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptFieldSpells: equip and environment spells, the Phép/Bẫy row in the view,
// Gust's public choice and the "on the field" wording.
func TestPromptFieldSpells(t *testing.T) {
	m := newTestMatch(t, "m-field-spells")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		"cast:<hand>:<slot>", "Equip", "Environment", "Spell/Trap slot", "`spells`", "`env`", "`equip_to`",
		"Gust", "Iron Sword", "Ancient Forest", "on the field", "`atk_aura`", "`undying_bonus`", "faction", "`taunt_granted`", "Knight's Shield", "Equip Taunt",
		"`activate:env`", "`env_activated`", "Goblin Village", "`sac:<slot>`",
		"the decider's point of view", "only an Equip / Environment Spell has `zone`",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

func TestPromptSacrificeWeight(t *testing.T) {
	m := newTestMatch(t, "m-sacrifice-weight")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Dragon Sanctuary", "count as 2 sacrifices", "`sacrifice_weight`", "without any spare monster"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

func TestPromptNamedSacrifice(t *testing.T) {
	m := newTestMatch(t, "m-named-sacrifice")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"`sacrifice_all`", "`no_special_summon`", "Knight Commander", "each requirement is paid by a different monster", "Normal Summon only"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

func TestPromptDragonTomb(t *testing.T) {
	m := newTestMatch(t, "m-dragon-tomb")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Dragon Tomb", "`choose:<card id>`", "the engine asks for the slot and stance", "your graveyard holds a Dragon monster"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptBloodResurrection (EFX-055 card 6): the prompt names the Main 1 only gate, the lost
// to_battle action, the public steps and the 5 HP price per revive.
func TestPromptBloodResurrection(t *testing.T) {
	m := newTestMatch(t, "m-blood-resurrection")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Blood Resurrection", "Main 1", "`to_battle` disappears from `legal`", "5 HP", "optional second card"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptFortuneReading (EFX-055 card 11): the prompt names the three-card gate, that both
// players see the three, the public decision ids and the shuffle.
func TestPromptFortuneReading(t *testing.T) {
	m := newTestMatch(t, "m-fortune-reading")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Fortune Reading", "at least 3 cards", "both players", "`choose:top:<position>`", "`choose:skip`", "reshuffled"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptHiddenCards (AGT-010): the loop section limits the sentences before a play to the card
// that play uses, never a card being set, and says hidden names are masked for the opponent.
func TestPromptHiddenCards(t *testing.T) {
	m := newTestMatch(t, "m-hidden")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"masked by a hidden-card mark", "may only name the card that very `play` uses", "\"a card\""} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptHandCard (AGT-011): the prompt tells the agent that legal names hand cards and to
// pass card with every hand action.
func TestPromptHandCard(t *testing.T) {
	m := newTestMatch(t, "m-handcard")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"`card`", "`name`", "always pass `card`", "`hand_idx` ≥ 0"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

func TestPromptTraps(t *testing.T) {
	m := newTestMatch(t, "m-traps")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		"`set:<hand>`", "Trap card", "When Attacked", "`choose:trap:<slot>`", "`choose:skip`", "does not fire in the turn it was set",
		"Ancient Oath", "`attacker_mod`", "wait_for_my_turn", "`cast:*`, `set:*`", "Never name your own face-down Trap card",
		// EFX-033: the summon window.
		"`opp_summon`", "On Opponent's Normal Summon", "Goblin Trap", "when you Normal Summon and the opponent stops to decide",
		// EFX-035: a redirected attack.
		"Knight's Challenge", "`window` `redirect`", "`choose:slot:<slot>`", "new target",
		// EFX-035: the extra-attack spell.
		"Declaration of War", "attack 1 more time this turn", "Main 1",
		// EFX-034: a cancelled attack.
		"Vine Trap", "`vine_trap`", "`attack_cancel`", "cancel that attack", "still counts as having attacked",
		// EFX-070: traps that act after firing.
		"Traps that act after firing", "place a token after it fires", "locks the attacker through its owner's next turn",
		"`summon_source`", "`choose:hand`", "`choose:deck`", "Cursed Spindle", "sends the monster just Normal Summoned to Defense",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// WEB-023: the prompt explains the engine's public placement steps: window "place", the slot then the stance.
func TestPromptPlacementWindow(t *testing.T) {
	m := newTestMatch(t, "m-place")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"**Placing monsters by effect**", "`\"place\"`", "`choose:slot:<slot>`", "`choose:attack`", "`choose:defense`", "with no `Skip`"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptChains: the prompt teaches the chain window (RUL-018) and keeps the hidden-trap rule.
func TestPromptChains(t *testing.T) {
	m := newTestMatch(t, "m-chains")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		`window: "chain"`, "`choose:trap:<slot>`", "`choose:skip`", "Sealing Rune", "`opp_effect`",
		"last in, first out", "still loses the cost it paid", "Never name your own face-down Trap card",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("prompt lacks %q", s)
		}
	}
}

// TestPromptNullify (EFX-055 card 9): the prompt names Nullify, its any-link window and its draw.
func TestPromptNullify(t *testing.T) {
	m := newTestMatch(t, "m-nullify")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		"Nullify (`nullify`", "answers any link", "`opp_draw`", "neither negates nor draws",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("prompt lacks %q", s)
		}
	}
}

// TestPromptRecall (EFX-060, EFX-073): the agent learns Thu hồi as one general term (hand or deck),
// Princess Iron Fan's Mỗi lượt and the Purple-Gold Gourd's trap window, names both cards in English
// only, and still never names its own face-down trap.
func TestPromptRecall(t *testing.T) {
	m := newTestMatch(t, "m-recall")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	md := string(b)
	for _, s := range []string{
		"to the deck", "it is not a destroy", "Princess Iron Fan", "Purple-Gold Gourd",
		"to its owner's deck", "Never name your own face-down Trap card",
	} {
		if !strings.Contains(md, s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
	for _, s := range []string{"Thiết Phiến Công Chúa", "Bình Hồ Lô"} {
		if strings.Contains(md, s) {
			t.Errorf("CLAUDE.md names a card in Vietnamese: %q", s)
		}
	}
}

// TestPromptTayDu (CRD-016): the agent learns the Tây Du cards that open decisions, names them in
// English only, and no longer reads that Celestial Dragonkin is the only Bay card.
func TestPromptTayDu(t *testing.T) {
	m := newTestMatch(t, "m-tay-du")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	md := string(b)
	for _, s := range []string{
		"Jade Emperor", "Erlang Shen", "Nezha", "Flowing Sand River", "Sha Wujing", "Guanyin",
		"Heaven's Net", "White Bone Demon", "Sun Wukong",
	} {
		if !strings.Contains(md, s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
	// The agent calls cards by English name only: no Tây Du card or token may appear by name_vi.
	pool, meta, tokens, err := cards.LoadPool(filepath.Join("..", "..", "data", "cards"))
	if err != nil {
		t.Fatal(err)
	}
	var namesVI []string
	for id, card := range pool {
		if card.Faction == "tay_du" {
			namesVI = append(namesVI, meta[id].NameVI)
		}
	}
	for id, token := range tokens {
		switch id {
		case "monkey_clone_token", "celestial_hound_token", "heavenly_guard_token":
			namesVI = append(namesVI, token.NameVI)
		}
	}
	if len(namesVI) != 36 { // EFX-062: Alchemy Furnace; EFX-070: Spider Web; EFX-058: Golden & Silver Horn Kings; EFX-063: Fiery Golden Eyes; EFX-068: Golden Headband; EFX-069: Eighty-One Tribulations; EFX-092: Book of Life and Death
		t.Fatalf("found %d Tây Du Vietnamese names, want 36 (33 cards + 3 tokens)", len(namesVI))
	}
	for _, nameVI := range namesVI {
		if strings.Contains(md, nameVI) {
			t.Errorf("CLAUDE.md names a Tây Du card in Vietnamese: %q", nameVI)
		}
	}
}

// TestPromptWards (EFX-055 cards 3 and 4): the agent learns both ward traps, that they fire from
// either window, how long they last and what they do not block.
func TestPromptWards(t *testing.T) {
	m := newTestMatch(t, "m-wards")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		"Guardian Veil", "`guardian_veil`", "Warding Charm", "`warding_charm`", "both windows", "end of that turn", "turn in progress", "field `wards`", "\"destroy\" and/or \"damage\"",
		"This turn, your monsters cannot be destroyed.", "This turn, you take no damage.", "HP costs you pay yourself", "Recall (return to hand)", "Never name your own face-down Trap card",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptAuraGrants (EFX-056): the agent learns that a Trên sân aura can grant ATK / Bất tử to
// named cards, tokens or a faction, and that the Ruyi equip adds more on Sun Wukong.
func TestPromptAuraGrants(t *testing.T) {
	m := newTestMatch(t, "m-aura-grants")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	md := string(b)
	for _, s := range []string{"Tang Sanzang", "Bull Demon King", "Lac Lord", "Bo Chinh", "Ruyi Jingu Bang"} {
		if !strings.Contains(md, s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptTurnTimeout (AGT-006): the prompt names the per-turn limit only when one is set.
func TestPromptTurnTimeout(t *testing.T) {
	read := func(limit time.Duration) string {
		m := newTestMatch(t, fmt.Sprintf("m-tt-%d", limit))
		m.SetAgentTurnTimeout(limit)
		dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
		if err != nil {
			t.Fatal(err)
		}
		md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
		if err != nil {
			t.Fatal(err)
		}
		return string(md)
	}
	const sentence = "You have 45 seconds for each of your turns (including choosing `order:*` after winning the coin toss) and 45 seconds for each decision you must answer in the opponent's turn. When time runs out the server plays for you: it answers the open decision (Skip if there is one, otherwise the first option); with no decision it ends your turn (in the End phase it discards the first card; when choosing the order it picks `order:first`; in the opening redraw it plays `keep`). Any command you send after that is refused."
	if !strings.Contains(read(45*time.Second), sentence) {
		t.Errorf("CLAUDE.md missing %q", sentence)
	}
	if md := read(0); strings.Contains(md, "hết giờ server") {
		t.Error("limit 0 still mentions the time limit")
	}
}

// TestPromptCardSacrificeWeight: the card-level sacrifice weight (RUL-019) is explained, and the
// listed summons already include the cheaper sets.
func TestPromptCardSacrificeWeight(t *testing.T) {
	m := newTestMatch(t, "m-card-sacrifice-weight")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Lac Long Quan", "`cost` with `sacrifice_weight`", "for that card only", "already include the cheaper sets"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptOpeningAndDefense: RUL-026 (a won battle against a Defense monster deals no HP damage,
// and the rule overrides older lessons), RUL-028 (four opening cards) and RUL-027 (opening redraw).
func TestPromptOpeningAndDefense(t *testing.T) {
	m := newTestMatch(t, "m-opening")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		"deals **no** HP damage", "overrides any older lesson", "draws **4** cards",
		"opening redraw", "`redraw`", "`keep`", "at the same time", "brick",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
	if strings.Contains(string(md), "even when the defender is in Defense") {
		t.Error("CLAUDE.md still says a win over Defense damages the owner")
	}
}

// TestPromptStrategyStatesDefenseRule: the generated CLAUDE.md merges agent/strategy.md, so the
// hand-written strategy must not still say a win over a Defense target damages its owner (RUL-026).
func TestPromptStrategyStatesDefenseRule(t *testing.T) {
	m := newTestMatch(t, "m-strategy-defense")
	ad := t.TempDir()
	strategy, err := os.ReadFile(filepath.Join("..", "..", "agent", "strategy.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ad, "strategy.md"), strategy, 0o644); err != nil {
		t.Fatal(err)
	}
	dir, err := PrepareWorkdir(Config{AgentDir: ad, ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(md), "`diff > 0`: the opponent loses `diff` HP and the target is destroyed") {
		t.Error("strategy still says every diff > 0 win damages the opponent")
	}
	for _, s := range []string{"against an Attack target: the opponent loses `diff` HP", "against a Defense target: the target is destroyed but its owner loses **no** HP"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptOwnership (RUL-021): the agent learns ownership vs control, Trong Thuy's summon, steal and
// leave draw, in English only.
func TestPromptOwnership(t *testing.T) {
	m := newTestMatch(t, "m-ownership")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	md := string(b)
	for _, s := range []string{
		"**Ownership and control**", "`foreign: true`", "owner's** graveyard, hand or deck", "draws 1 card", "**Trong Thuy**", "`steal` event",
		"public to both players", "opponent's** field", "on **your** field", "suicide-attack", "cannot be merged",
	} {
		if !strings.Contains(md, s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
	for _, s := range []string{"Trọng Thủy", "Rời sân", "Phe Lạc Hồng"} {
		if strings.Contains(md, s) {
			t.Errorf("CLAUDE.md names a card or term in Vietnamese: %q", s)
		}
	}
}

// TestPromptMerge (RUL-022): the agent learns the merge rules in English only: the view's material, the
// printed stats, effects off, the event and both cards leaving together.
func TestPromptMerge(t *testing.T) {
	m := newTestMatch(t, "m-merge")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	md := string(b)
	for _, s := range []string{
		"**Merge (material)**", "Hundred-Knot Bamboo", "`material`", "**printed** ATK and DEF", "`atk_aura`", "are **off**", "`merge` event",
		"`target_slot`", "both cards go together", "`detail` `material`", "cannot be merged again",
	} {
		if !strings.Contains(md, s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
	for _, s := range []string{"Khắc nhập", "Cây Tre Trăm Đốt", "nguyên liệu"} {
		if strings.Contains(md, s) {
			t.Errorf("CLAUDE.md names a card or term in Vietnamese: %q", s)
		}
	}
}

// TestPromptWaterLevel (RUL-020): the agent learns the shared Mực nước in English only: the view field,
// the rise rule that recalls monsters of both fields, the immune card and Son Tinh's DEF.
func TestPromptWaterLevel(t *testing.T) {
	m := newTestMatch(t, "m-water")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	md := string(b)
	for _, s := range []string{
		"**Water Level**", "`water_level`", "starts at 0", "`water` event", "both** fields", "lower than the new level", "The water recedes", "`recede`",
		"`water_immune: true`", "Thuy Tinh", "Son Tinh's DEF", "`def_aura`", "Lowering moves nothing", "Tsunami",
	} {
		if !strings.Contains(md, s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
	for _, s := range []string{"Mực nước", "Thủy Tinh", "Sơn Tinh", "Sóng Thần", "Văn Lang", "Lạc Hầu"} {
		if strings.Contains(md, s) {
			t.Errorf("CLAUDE.md names a card or term in Vietnamese: %q", s)
		}
	}
}

// TestPromptHungTemple (EFX-066): an Environment may give DEF, and Hung Temple's activation
// shuffles a graveyard monster back into the deck.
func TestPromptHungTemple(t *testing.T) {
	m := newTestMatch(t, "m-hung-temple")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	md := string(b)
	for _, s := range []string{
		"Environment DEF bonus", "`environment.def`", "`def_aura`", "Hung Temple", "`grave_to_deck` event", "no skip", "heals 2 HP",
	} {
		if !strings.Contains(md, s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
	if strings.Contains(md, "Đền Hùng") {
		t.Error("CLAUDE.md names Hung Temple in Vietnamese")
	}
}

// TestPromptPalace (CRD-017): the agent learns the palace cards' steps and the two traps' conditions.
func TestPromptPalace(t *testing.T) {
	m := newTestMatch(t, "m-palace")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, _ := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	for _, s := range []string{"Fairy Godmother", "Evil Queen", "Cinderella", "Prince Charming", "Sleeping Beauty", "Snow White", "Dwarf", "Frog Prince", "Glass Slipper", "Poisoned Apple", "Magic Mirror"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptDeepForest: the agent learns the Deep Forest private steps, Dark Forest and the battle mods.
func TestPromptDeepForest(t *testing.T) {
	m := newTestMatch(t, "m-deep-forest")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Little Red Riding Hood", "choose:hand", "choose:card:<id>", "choose:skip", "Dark Forest", "Wolf Cub", "activate:env", "Big Bad Wolf", "-4 DEF", "The Huntsman", "-2 ATK"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptDeckOutByEffect (RUL-032): the prompt says every draw from an empty deck loses, an
// effect's too, and no longer says an effect draw never loses.
func TestPromptDeckOutByEffect(t *testing.T) {
	m := newTestMatch(t, "m-deckout")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, _ := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if strings.Contains(string(md), "does not lose") {
		t.Error("CLAUDE.md still says an effect draw from an empty deck does not lose")
	}
	if !strings.Contains(string(md), "any draw from an empty deck, by an effect too") {
		t.Error("CLAUDE.md missing the RUL-032 deck-out line")
	}
}

// TestPromptSummonOpp (RUL-031): the prompt explains summon_opp actions.
func TestPromptSummonOpp(t *testing.T) {
	m := newTestMatch(t, "m-summonopp")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, _ := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	for _, s := range []string{"summon_opp:<hand>:<slot>:<stance>:<sacrificed slots>", "special_only", "does not use your summon"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptKaiju (EFX-076, EFX-077): the prompt explains summon_free, tag_limit and controller_turn_start.
func TestPromptKaiju(t *testing.T) {
	m := newTestMatch(t, "m-kaiju")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, _ := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	for _, s := range []string{"summon_free:<hand>:<slot>:<stance>", "tag_limit", "controller_turn_start"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptFollowSummon (CRD-040): the prompt explains the follow question and its answer ids.
func TestPromptFollowSummon(t *testing.T) {
	m := newTestMatch(t, "m-follow")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, _ := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	for _, s := range []string{"follow_summon", "choose:follow:<slot>:<stance>", "before the third-summon window"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptBitterFruit: the agent learns that an opponent's Bitter Fruit turns its heals into
// damage, capped at the missing HP, with no heal event and no On Heal trigger (EFX-090).
func TestPromptBitterFruit(t *testing.T) {
	m := newTestMatch(t, "m-bitter-fruit")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Bitter Fruit", "`continuous.opp_heal_to_damage`", "only what is missing", "no `heal` event", "On Heal effects do not trigger", "a damage ward stops it", "your own Bitter Fruit never"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptNightmareRoom: the agent learns that an opponent's Nightmare Room adds to each effect
// damage it takes and its own adds to the opponent's, and what does not count (EFX-089).
func TestPromptNightmareRoom(t *testing.T) {
	m := newTestMatch(t, "m-nightmare-room")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Nightmare Room", "`continuous.opp_effect_damage_bonus`", "1 more", "second `damage` event", "Battle damage", "HP you pay as a cost", "a damage ward", "copies stack", "yours adds"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptBottomlessWell: the agent learns that its draw and search effects can be answered by
// Bottomless Well, and what that costs (EFX-086).
func TestPromptBottomlessWell(t *testing.T) {
	m := newTestMatch(t, "m-bottomless-well")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"`opp_draw_effect`", "Bottomless Well", "makes **that opponent** draw or search", "only makes the other player draw (Heaven's Bounty, Nullify's draw)", "top 3", "before** the draw resolves", "the Draw phase", "stealing from a hand"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptNegation: the agent learns what a negated monster loses and keeps, Silencing Seal's
// cost and reach, and Royal Edict's battle-damage drawback (EFX-080).
func TestPromptNegation(t *testing.T) {
	m := newTestMatch(t, "m-negation")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"`\"negated\": true`", "its effects **and** its keywords off", "printed ATK/DEF", "everything its equips grant", "Its leave effects still run",
		"Silencing Seal", "`continuous.negate_monsters`", "every monster on **both** fields is negated",
		"Royal Edict", "including monsters that arrive later that turn", "**no battle damage**", "`\"no_battle_damage\": true`", "Effect damage still hits them", "never for damage"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptOpponentDecides: the agent learns that an opponent's card may give it a step to
// answer (decision.by_opponent, EFX-081, Scales of Fate).
func TestPromptOpponentDecides(t *testing.T) {
	m := newTestMatch(t, "m-by-opponent")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, _ := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	for _, s := range []string{"by_opponent", "Scales of Fate"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// EFX-085: the prompt explains the faction-limit purge window and the summon limit.
func TestPromptFactionLimit(t *testing.T) {
	m := newTestMatch(t, "m-faction-limit")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, _ := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	for _, s := range []string{`"purge"`, "faction_limit", "Law of One", "Single Banner"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptOathOfTwoBlades: the agent learns that Knight Commander may be Special Summoned by an
// Oath card only (special_by_tag), what Oath of Two Blades does, and how to answer its private steps
// (EFX-093).
func TestPromptOathOfTwoBlades(t *testing.T) {
	m := newTestMatch(t, "m-oath")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"`special_by_tag`", "Oath of Two Blades", "only by an Oath card", "Blood Resurrection", "`choose:slot:<n>`", "`choose:hand`", "`choose:deck`", "Battle phase"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}
