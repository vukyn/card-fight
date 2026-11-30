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
	if err := os.WriteFile(filepath.Join(dir, "lessons.md"), []byte("LESSON-MARK do not attack into defense"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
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
	for _, s := range []string{"STRAT-MARK", "LESSON-MARK", "## Chiến thuật", "## Bài học từ các ván trước",
		"wait_for_my_turn", "summon:<hand>:<slot>:<attack|defense>", "attack:<a>:direct", "end_turn", "người chơi 1"} {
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
	os.WriteFile(filepath.Join(ad, "lessons.md"), []byte("# Bài học từ các ván trước\n\n"), 0o644)
	dir, err := PrepareWorkdir(Config{AgentDir: ad, ServerURL: "http://x"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, _ := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if strings.Contains(string(md), "# Bài học từ các ván trước\n\n# ") || !strings.Contains(string(md), "## Bài học từ các ván trước\n(chưa có)") {
		t.Errorf("title-only lessons should render as (chưa có):\n%s", md)
	}
}

// TestPromptExplainsCardText: the agent learns what a card's `text` means, with the
// Goblin Scout example and the empty-deck rule.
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
	if i, j := strings.Index(rules, "## Luật chơi"), strings.Index(rules, "## Field trong `view`"); i < 0 || j < i {
		t.Fatal("rules section not found")
	} else {
		rules = rules[i:j]
	}
	for _, s := range []string{"`effects`", "`trigger`", "`text`", "nhiều hiệu ứng", "rút 1 lá.", "engine tự áp dụng", "deck rỗng", "không thua"} {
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
		"lượt của đối thủ",
		"`play(action_id=\"choose:",
		"`view.decision`",
		"`decision`",
		"không phải người quyết định",
		"`legal` rỗng mà ván chưa kết thúc",
		"Đối thủ đọc được mọi chữ bạn viết ra và mọi `reason`",
		"lá trên tay hoặc trong deck mà bạn **chưa chơi**",
		"gọi `wait_for_my_turn`",
		"**không** `end_turn`",
		"Baby Slime",
		"Dragon Egg",
		// Special summon rules are stated once, in the keyword's explain.
		"Triệu hồi ĐB",
		"Triệu hồi thường",
		"tấn công được ngay trong lượt đó",
		"không trả giá",
		"Không dùng lượt summon",
		"`Từ tay`",
		"`private`",
		"từng bước",
		"Goblin Queen",
		`Hiến tế (1 Phe Goblin)`,
	} {
		if !strings.Contains(prompt, s) {
			t.Errorf("prompt missing %q", s)
		}
	}
	if strings.Contains(prompt, "đối thủ biết tay và deck") {
		t.Error("prompt still says the opponent learns the Whelp from the options")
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
		if !strings.Contains(md, k.Label) || !strings.Contains(md, k.Explain) {
			t.Errorf("CLAUDE.md missing keyword %q", k.ID)
		}
	}
	if strings.Contains(md, "Khi bị phá") {
		t.Error("CLAUDE.md must not quote the old \"Khi bị phá:\" effect prefix")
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
	for _, s := range []string{"**Bất tử**", "`undying`", "`undying_used`", "**Thu hồi**", "`recall`"} {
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
	for _, s := range []string{"vị trí ngẫu nhiên trên tay", "`hand_idx`"} {
		if !strings.Contains(string(b), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestWorkdirRulesFromRuleset: the prompt's rule numbers come from the match's Ruleset, not
// fixed text (AGT-007).
func TestWorkdirRulesFromRuleset(t *testing.T) {
	rules := engine.Ruleset{StartHP: 25, StartHand: 4, MaxField: 4, DeckSize: 20, MaxHand: 6, SpellSlots: 2,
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
		"HP khởi đầu **25**", "Deck: 20 lá", "mỗi người rút **4** lá", "tay > **6** lá", "tay còn 6",
		"đúng **4** ô cố định (id ô 0, 1, 2, 3)", "**2 ô Phép/Bẫy**", "Tay tối đa 6 lá",
		"**Người đi trước cũng rút ở lượt 1.**", "**Lá vừa summon không tấn công được trong lượt đó**",
	} {
		if !strings.Contains(md, s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
	for _, s := range []string{"Deck: 30 lá", "đúng **3** ô", "**3 ô Phép/Bẫy**", "tay > **5**", "Người đi trước không rút ở lượt 1", "được tấn công ngay"} {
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
	for _, s := range []string{"`setup`", "order:first", "order:second", "thắng xu"} {
		if !strings.Contains(md, s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
	if strings.Contains(md, "Tung đồng xu chọn người đi trước") {
		t.Error("CLAUDE.md still states the old automatic first player")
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
	for _, s := range []string{"Mỗi lượt", "Dưới mộ", "activate:field:<slot>", "activate:grave:<idx>", "Main 1", "Main 2", "một lần mỗi lượt", "vẫn nằm lại trong mộ", "`activated`"} {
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
	wants := []string{"Hiến tế", "Trả máu", "Hiện diện", "`presence`", "ít nhất một quái khớp điều kiện", "Tự huỷ", "Khiêu khích", "chỉ được chọn quái có Khiêu khích", "trường `taunt`", "Tiêu diệt", "atk_bonus", "`card.atk` + `atk_bonus` + `atk_aura`", "Trên sân", "ngoại trừ bản thân", "summon:<hand>:<slot>:<stance>:<s1>,<s2>", "vừa trống sau khi hiến tế"}
	for _, c := range cards.LiveKeywords() {
		for _, cond := range c.Conditions {
			wants = append(wants, cond.Label)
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
	for _, s := range []string{"counters", "Cuối lượt", "turn_end", "Trưởng thành", "Thiện", "Ác", "Dragon Whelp", "Squire",
		"Legendary Dragon", "Elite Swordsman", "Dark Knight"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
	if strings.Contains(string(md), "mỗi quái tối đa 2 loại") {
		t.Error("CLAUDE.md claims a unit holds at most 2 kinds of counter")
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
	for _, s := range []string{"Khi tấn công", "extra_attacks", "Elite Swordsman", "Dark Knight", "Từ mộ", "mọi quái khác", "phí mất 2 HP"} {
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
	for _, s := range []string{"Elf Archer", "-3 DEF", "Phòng thủ", "Dark Elf", "activate:grave:<idx>", "3 HP", "HP lớn hơn 3", "mỗi lượt", "lãng phí"} {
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
	capText := fmt.Sprintf("tối đa **%d**", engine.DefaultRuleset().StartHP)
	for _, s := range []string{"`heal`", "hồi máu", "không bao giờ vượt", capText, "chỉ hồi HP cho chủ lá", "sát thương của trận được tính trước, rồi mới tới hiệu ứng Bị phá và Xuống mộ của quái bị phá trong trận đó", "không bao giờ cứu được ai khỏi một đòn chí mạng", "chỉ chạy sau khi trận đã xong"} {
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
	for _, s := range []string{"Sylvan Sovereign", "Khi hồi máu", "hai con cộng lại", "HP đã đầy không gây gì", "Forest Guardian", "Treant", "choose:heal", "choose:skip", "choose:slot:<ô>", "HP đã đầy", "hiến tế chính nó", "DEF in trên lá", "quân bài token", "Bất tử"} {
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
	for _, s := range []string{"Battle Mage", "chưa tấn công", "2 sát thương", "kết thúc trận", "không thể tấn công nữa", "đòn đánh thêm", "`damage` có `card`", "`player` vẫn là bên mất HP", "Mỗi lượt: gây 2 sát thương cho đối phương; lượt đó quái này không được tấn công."} {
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
	for _, s := range []string{"Wolf Pup", "choose:summon", "choose:skip", "Bỏ qua", "Stone Golem", "Rubble", "0/2", "Phòng thủ"} {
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
		"Dragon Matriarch", "choose:hand", "choose:deck", "rồi engine hỏi ô",
		"Fire Dragonkin", "Goblin Elder", "choose:slot:<ô>", "Forest Cleric", "Thornbush", "Forest Rain",
		"Knight's Page", "Squire", "Cavalier", "mất 3 DEF",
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
		"Baby Goblin", "Khi được Triệu hồi thường", "choose:hand", "choose:deck", "choose:slot:<ô>", "không có dây chuyền",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptTurnStart: the agent learns Đầu lượt (EFX-050) and the Goblin Drummer line.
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
		`**Đầu lượt** (id "turn_start")`, "sau khi rút bài, trước Main 1", "Goblin Drummer", "Gây 1 sát thương cho đối thủ.",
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
		"Saint Giong", "tối đa +8", "Golden Bamboo", "+5 ATK lượt này", "Fifty Up, Fifty Down", "`choose:up`", "`choose:sea`",
		"Rising Mountain", "+3 DEF trong trận", "Sơn Tinh",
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
		"`ally_battle_destroyed`", "`choose:trap:<ô>`", "`choose:skip`", "ngay trong lượt của bạn",
		"Promise", "`promise`", "quái đã phá nó cũng bị phá", "`ward`", "Không bao giờ nêu tên lá Bẫy úp của chính bạn",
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
	for _, s := range []string{"Wandering Scholar", "Hiến tế quái này, rút 2 lá.", "không mở quyết định"} {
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
	for _, s := range []string{"Cataclysm", "cả hai bên", "Arcane Ward", "`effect_immune`", "sự kiện `ward`"} {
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
	for _, s := range []string{"Grave Calling", "Wayfinding", "`choose:card:<id>`", "sự kiện `search`", "sự kiện `mill`"} {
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
		"**Bay**", "`flying`", "attack:<i>:direct", "không có quái Khiêu khích nào", "Celestial Dragonkin", "Hiện diện Phe Rồng", "trừ quái Bay", "quái Bay còn được đánh thẳng",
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
		"Seed of Life", "Khi quái được gắn bị phá", "hồi 4 HP", "Hiến tế", "Thu hồi (trả về tay)", "chỉ gắn được cho quái Phe Rừng",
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
		"**Liên tục**", "`turns_left`", "`attacks_locked`", "Forest Labyrinth", "mất 3 HP", "HP ≤ 3", "Gust", "Goblin Village",
		// AGT-009: the side lock carries the same Dark Knight warning as Bị trói.
		"kích hoạt Dark Knight khi bên bạn đang `attacks_locked` là phí 2 HP",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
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
		"Binding Roots", "`attack_locked`", "không tấn công được", "lượt tới", "lượt của chủ nó kết thúc", "vẫn đổi thế", "phí 2 HP", "choose:slot:<ô>",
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
		"`faction`", "Rồng", "Goblin", "Rừng", "Hiệp sĩ", "Lạc Hồng", "Tây Du",
		`{"faction": "goblin"}`, "quái Phe Goblin",
	} {
		if !strings.Contains(prompt, s) {
			t.Errorf("prompt missing %q", s)
		}
	}
	if strings.Contains(prompt, "Đánh thuê") {
		t.Error("prompt names a label for a card without a faction")
	}
	for _, f := range engine.Factions {
		if !strings.Contains(prompt, f.Label) || !strings.Contains(prompt, `"`+f.ID+`"`) {
			t.Errorf("prompt missing faction %s", f.ID)
		}
	}
	if strings.Contains(prompt, `tên có chữ "Goblin"`) {
		t.Error("prompt still describes Goblin Queen by name")
	}
}

// TestPromptSpells: the agent learns spell cards, the cast action, when it is legal,
// that it uses no summon, the graveyard rule, Lucky Rummage's private choice and the
// "trên sân" wording.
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
	for _, s := range []string{"cast:<hand>", "Lá Phép", "Main 1", "không dùng lượt triệu hồi", "xuống mộ", "Lucky Rummage", "trên sân của bạn"} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
}

// TestPromptFieldSpells: equip and environment spells, the Phép/Bẫy row in the view,
// Gust's public choice and the "trên sân" wording.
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
		"cast:<hand>:<ô>", "Trang bị", "Môi trường", "ô Phép/Bẫy", "`spells`", "`env`", "`equip_to`",
		"Gust", "Iron Sword", "Ancient Forest", "trên sân", "`atk_aura`", "`undying_bonus`", "Phe", "`taunt_granted`", "Knight's Shield", "Trang bị Khiêu khích",
		"`activate:env`", "`env_activated`", "Goblin Village", "`sac:<ô>`",
		"góc nhìn của người quyết định", "chỉ lá Phép Trang bị / Môi trường mới có `zone`",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
	if strings.Contains(string(md), "Không bao giờ nằm trên field") {
		t.Error("prompt still says a spell never sits on the field")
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
	for _, s := range []string{"Dragon Sanctuary", "tính là 2 vật hiến tế", "`sacrifice_weight`", "không thừa quái nào"} {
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
	for _, s := range []string{"`sacrifice_all`", "`no_special_summon`", "Knight Commander", "mỗi yêu cầu một quái khác nhau", "Chỉ Triệu hồi thường"} {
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
	for _, s := range []string{"Dragon Tomb", "`choose:<id lá>`", "engine hỏi ô và thế", "mộ của bạn có quái Phe Rồng"} {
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
	for _, s := range []string{"Blood Resurrection", "Main 1", "`to_battle` biến mất khỏi `legal`", "5 HP", "lá thứ hai là tuỳ chọn"} {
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
	for _, s := range []string{"Fortune Reading", "ít nhất 3 lá", "cả hai người chơi", "`choose:top:<vị trí>`", "`choose:skip`", "xáo"} {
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
	for _, s := range []string{"`[lá ẩn]`", "chỉ được nêu tên lá mà chính lần `play` đó dùng", "\"một lá\""} {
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
	for _, s := range []string{"`card`", "`name`", "luôn truyền `card`", "`hand_idx` ≥ 0"} {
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
		"`set:<hand>`", "Lá Bẫy", "Khi bị tấn công", "`choose:trap:<ô>`", "`choose:skip`", "không kích hoạt trong lượt úp",
		"Ancient Oath", "`attacker_mod`", "wait_for_my_turn", "`cast:*`, `set:*`", "Không bao giờ nêu tên lá Bẫy úp của chính bạn",
		// EFX-033: the summon window.
		"`opp_summon`", "Khi đối thủ Triệu hồi thường", "Goblin Trap", "khi bạn Triệu hồi thường mà đối thủ dừng lại quyết định",
		// EFX-035: a redirected attack.
		"Knight's Challenge", "`window` `redirect`", "`choose:slot:<ô>`", "mục tiêu mới",
		// EFX-035: the extra-attack spell.
		"Declaration of War", "tấn công thêm 1 lần lượt này", "Main 1",
		// EFX-034: a cancelled attack.
		"Vine Trap", "`vine_trap`", "`attack_cancel`", "huỷ đòn tấn công", "vẫn tính là đã tấn công",
	} {
		if !strings.Contains(string(md), s) {
			t.Errorf("CLAUDE.md missing %q", s)
		}
	}
	// A trap may now cancel the attack, so the prompt must not promise that it always goes on.
	if strings.Contains(string(md), "Đòn tấn công vẫn diễn ra, chỉ với ATK thấp hơn") {
		t.Error("CLAUDE.md still says every trapped attack goes on")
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
	for _, s := range []string{"**Đặt quái bằng hiệu ứng**", "`\"place\"`", "`choose:slot:<ô>`", "`choose:attack`", "`choose:defense`", "không có `Bỏ qua`"} {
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
		`window: "chain"`, "`choose:trap:<ô>`", "`choose:skip`", "Sealing Rune", "`opp_effect`",
		"last-in-first-out", "vẫn mất phí đã trả", "Không bao giờ nêu tên lá Bẫy úp của chính bạn",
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
		"về deck", "không phải bị phá", "Princess Iron Fan", "Purple-Gold Gourd",
		"deck của chủ nó", "Không bao giờ nêu tên lá Bẫy úp của chính bạn",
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
	if len(namesVI) != 28 {
		t.Fatalf("found %d Tây Du Vietnamese names, want 28 (25 cards + 3 tokens)", len(namesVI))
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
		"Guardian Veil", "`guardian_veil`", "Warding Charm", "`warding_charm`", "cả hai cửa sổ", "hết lượt đó", "lượt đang diễn ra", "field `wards`", "\"destroy\" và/hoặc \"damage\"",
		"Lượt này, quái của bạn không bị phá huỷ.", "Lượt này, bạn không nhận sát thương.", "phí HP tự trả", "Thu hồi (trả về tay)", "Không bao giờ nêu tên lá Bẫy úp của chính bạn",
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
	const sentence = "Bạn có 45 giây cho mỗi lượt của mình (tính cả lúc chọn `order:*` khi thắng xu) và 45 giây cho mỗi quyết định phải trả lời trong lượt đối thủ. Hết giờ server tự chơi thay: trả lời quyết định đang mở (Bỏ qua nếu có, không thì lựa chọn đầu tiên); không có quyết định thì kết thúc lượt (ở End phase thì bỏ lá đầu tiên; lúc chọn thứ tự thì chọn `order:first`). Lệnh bạn gửi sau đó bị từ chối."
	if !strings.Contains(read(45*time.Second), sentence) {
		t.Errorf("CLAUDE.md missing %q", sentence)
	}
	if md := read(0); strings.Contains(md, "hết giờ server") {
		t.Error("limit 0 still mentions the time limit")
	}
}
