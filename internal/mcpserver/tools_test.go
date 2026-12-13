package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
	"github.com/vukyn/card-fight/internal/match"
)

type fakeLessons struct {
	id    string
	files map[string]string // scope -> text
}

func (f *fakeLessons) Read(scope string) (string, error) { return f.files[scope], nil }
func (f *fakeLessons) Write(id, scope, t string) error {
	if f.files == nil {
		f.files = map[string]string{}
	}
	f.id, f.files[scope] = id, t
	return nil
}

// Files lists the fake's files in ScopedLessons' order: general, as-*, vs-*, then games.
func (f *fakeLessons) Files() ([]match.LessonFile, error) {
	var out []match.LessonFile
	for _, prefix := range []string{"general", "as-", "vs-", "games"} {
		var names []string
		for name := range f.files {
			if strings.HasPrefix(name, prefix) {
				names = append(names, name)
			}
		}
		slices.Sort(names)
		for _, n := range names {
			out = append(out, match.LessonFile{Name: n, Words: len(strings.Fields(f.files[n]))})
		}
	}
	return out, nil
}

func namedDeck(n int, format, idp string) []engine.Card {
	d := make([]engine.Card, n)
	for i := range d {
		d[i] = engine.Card{ID: fmt.Sprintf("%s%d", idp, i), Name: fmt.Sprintf(format, i), ATK: 5, DEF: 1, Printing: "foil"}
	}
	return d
}

// setup: human seat 0 (secret-named deck), agent seat 1. Picks a seed so the desired seat moves first.
func setup(t *testing.T, agentFirst bool) (*match.Match, *mcp.ClientSession, *fakeLessons) {
	t.Helper()
	return setupRules(t, engine.Ruleset{StartHP: 1, StartHand: 1, MaxField: 3, DeckMin: 5, DeckMax: 5}, agentFirst)
}

// setupRules is setup with a caller-chosen ruleset; decks hold rs.DeckMax cards.
func setupRules(t *testing.T, rs engine.Ruleset, agentFirst bool) (*match.Match, *mcp.ClientSession, *fakeLessons) {
	t.Helper()
	return setupGame(t, rs, [2][]engine.Card{namedDeck(rs.DeckMax, "SECRETx%03d", "s"), namedDeck(rs.DeckMax, "AGENTx%03d", "a")}, agentFirst)
}

// setupGame is setupRules with caller-chosen decks and engine options.
func setupGame(t *testing.T, rs engine.Ruleset, decks [2][]engine.Card, agentFirst bool, opts ...engine.Option) (*match.Match, *mcp.ClientSession, *fakeLessons) {
	t.Helper()
	var g *engine.Game
	for seed := int64(1); seed < 100 && g == nil; seed++ {
		gg, err := engine.New(rs, decks, seed, opts...)
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, gg)
		if (gg.Current() == 1) == agentFirst {
			g = gg
		}
	}
	if g == nil {
		t.Fatal("no seed")
	}
	return connect(t, g)
}

// setupToss is setup left in the setup phase: the seed makes the agent (seat 1) the coin-toss
// winner when agentWins, else the human.
func setupToss(t *testing.T, agentWins bool) (*match.Match, *mcp.ClientSession, *fakeLessons) {
	t.Helper()
	rs := engine.Ruleset{StartHP: 1, StartHand: 1, MaxField: 3, DeckMin: 5, DeckMax: 5}
	decks := [2][]engine.Card{namedDeck(rs.DeckMax, "SECRETx%03d", "s"), namedDeck(rs.DeckMax, "AGENTx%03d", "a")}
	for seed := int64(1); seed < 100; seed++ {
		g, err := engine.New(rs, decks, seed)
		if err != nil {
			t.Fatal(err)
		}
		if (g.Actor() == 1) == agentWins {
			return connect(t, g)
		}
	}
	t.Fatal("no seed")
	return nil, nil, nil
}

// connect wraps g in a match (human seat 0) and an MCP client session for the agent seat.
func connect(t *testing.T, g *engine.Game) (*match.Match, *mcp.ClientSession, *fakeLessons) {
	t.Helper()
	return connectWait(t, g, maxWait)
}

// connectWait is connect with wait_for_my_turn blocking at most wait.
func connectWait(t *testing.T, g *engine.Game, wait time.Duration) (*match.Match, *mcp.ClientSession, *fakeLessons) {
	t.Helper()
	m, err := match.New("m1", g, 0, filepath.Join(t.TempDir(), "run"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close() })
	l := &fakeLessons{}
	ct, st := mcp.NewInMemoryTransports()
	ctx := context.Background()
	ss, err := newServer(m, l, wait).Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ss.Close() })
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "t", Version: "1"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	sessionMatch.Store(cs, m)
	t.Cleanup(func() { sessionMatch.Delete(cs) })
	return m, cs, l
}

func call(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) (string, bool) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	var sb strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			sb.WriteString(tc.Text)
		}
	}
	if name == "play" && !res.IsError {
		if m, ok := sessionMatch.Load(cs); ok {
			assertNoHumanSkipOnlyWindow(t, m.(*match.Match))
		}
	}
	return sb.String(), res.IsError
}

// sessionMatch maps each agent session made by connectWait to its match, so call can check the
// human's side of an agent play (assertNoHumanSkipOnlyWindow).
var sessionMatch sync.Map

// assertNoHumanSkipOnlyWindow fails when the human's open decision is a chain window that offers
// only skip: the match answers such a window for either seat inside the play that opened it
// (RUL-030: one opens on every link while the answerer holds a card), so none may be left open.
func assertNoHumanSkipOnlyWindow(t *testing.T, m *match.Match) {
	t.Helper()
	v, _ := m.View(m.Human)
	if d := v.Decision; d != nil && d.Decider == m.Human && d.Window == engine.ChainWindow && len(d.Options) == 1 && d.Options[0].ID == "skip" {
		t.Fatalf("the human's skip-only chain window was left open: %+v", d)
	}
}

func mustPlay(t *testing.T, m *match.Match, p engine.PlayerID, id string) {
	t.Helper()
	if _, err := m.Play(p, id, "r"); err != nil {
		t.Fatalf("play %d %s: %v", p, id, err)
	}
	assertNoHumanSkipOnlyWindow(t, m)
}

// toGameOver: agent (first) summons, both end turn, agent enters battle and attacks direct for lethal.
func toGameOver(t *testing.T, m *match.Match) {
	mustPlay(t, m, 1, "summon:0:0:attack")
	mustPlay(t, m, 1, "end_turn")
	mustPlay(t, m, 0, "end_turn")
	mustPlay(t, m, 1, "to_battle")
	mustPlay(t, m, 1, "attack:0:direct")
}

func TestToolsListed(t *testing.T) {
	_, cs, _ := setup(t, true)
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, tl := range res.Tools {
		got[tl.Name] = true
	}
	for _, n := range []string{"wait_for_my_turn", "get_state", "legal_actions", "play", "get_history", "submit_lessons", "search_lessons", "my_decklist"} {
		if !got[n] {
			t.Errorf("missing tool %s", n)
		}
	}
	if len(got) != 8 {
		t.Errorf("tools = %v", got)
	}
}

func TestPlayNotYourTurn(t *testing.T) {
	_, cs, _ := setup(t, false) // human first
	txt, isErr := call(t, cs, "play", map[string]any{"action_id": "end_turn", "reason": "x"})
	if !isErr || !strings.Contains(txt, "Legal:") {
		t.Fatalf("isErr=%v txt=%q", isErr, txt)
	}
}

func TestPlayEmptyReason(t *testing.T) {
	m, cs, _ := setup(t, true)
	_, isErr := call(t, cs, "play", map[string]any{"action_id": "end_turn", "reason": "  "})
	if !isErr {
		t.Fatal("want error")
	}
	if v, _ := m.View(1); v.Current != 1 {
		t.Fatalf("state changed: %+v", v)
	}
}

func TestPlayAfterGameOver(t *testing.T) {
	m, cs, _ := setup(t, true)
	toGameOver(t, m)
	before, _ := m.View(1)
	txt, isErr := call(t, cs, "play", map[string]any{"action_id": "end_turn", "reason": "x"})
	if !isErr || !strings.HasSuffix(txt, "Legal: ") {
		t.Fatalf("isErr=%v txt=%q", isErr, txt)
	}
	after, _ := m.View(1)
	b1, _ := json.Marshal(before)
	b2, _ := json.Marshal(after)
	if string(b1) != string(b2) {
		t.Fatal("state changed")
	}
}

func TestPlayValid(t *testing.T) {
	_, cs, _ := setup(t, true)
	txt, isErr := call(t, cs, "play", map[string]any{"action_id": "summon:0:2:attack", "reason": "build board"})
	if isErr {
		t.Fatal(txt)
	}
	var out struct {
		NewEvents []match.Entry `json:"new_events"`
	}
	if err := json.Unmarshal([]byte(txt), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.NewEvents) == 0 || out.NewEvents[0].Reason != "build board" {
		t.Fatalf("%s", txt)
	}
	if e := out.NewEvents[0]; e.Type != engine.EvSummon || e.Slot == nil || *e.Slot != 2 {
		t.Fatalf("summon event %+v", e)
	}
	state, _ := call(t, cs, "get_state", nil)
	if !strings.Contains(state, `"field":[null,null,{`) {
		t.Fatalf("agent field is not slot-indexed: %s", state)
	}
}

func TestNoLeakAcrossTools(t *testing.T) {
	m, cs, _ := setup(t, true)
	check := func(label, txt string) {
		t.Helper()
		v, _ := m.View(0)
		for _, c := range v.Me.Hand {
			if strings.Contains(txt, c.Name) {
				t.Errorf("%s leaks human hand card %s: %s", label, c.Name, txt)
			}
		}
	}
	if v, _ := m.View(0); len(v.Me.Hand) == 0 {
		t.Fatal("human hand empty; test vacuous")
	}
	txt, _ := call(t, cs, "wait_for_my_turn", nil)
	check("wait", txt)
	txt, _ = call(t, cs, "get_state", nil)
	check("get_state", txt)
	// Control: the agent's own hand names do show up, so the name search can match at
	// all (names with < or > would come back JSON-escaped and never match, SRV-005).
	av, _ := m.View(1)
	if len(av.Me.Hand) == 0 {
		t.Fatal("agent hand empty; control vacuous")
	}
	for _, c := range av.Me.Hand {
		if !strings.Contains(txt, c.Name) {
			t.Fatalf("get_state lacks the agent's own card %s; the leak search cannot match: %s", c.Name, txt)
		}
	}
	txt, _ = call(t, cs, "legal_actions", nil)
	check("legal", txt)
	// ending the agent's turn makes the human draw; play output must hide that card.
	txt, isErr := call(t, cs, "play", map[string]any{"action_id": "end_turn", "reason": "pass"})
	if isErr {
		t.Fatal(txt)
	}
	check("play ok", txt)
	txt, _ = call(t, cs, "play", map[string]any{"action_id": "end_turn", "reason": "again"})
	check("play err", txt)
	txt, _ = call(t, cs, "get_history", map[string]any{"since_turn": 0})
	check("history", txt)
	if !strings.Contains(txt, "draw") {
		t.Fatalf("history unexpectedly lacks draw events: %s", txt)
	}
}

func TestAgentChoosesOrder(t *testing.T) {
	m, cs, _ := setupToss(t, true)
	txt, _ := call(t, cs, "wait_for_my_turn", nil)
	var ti struct {
		Status string `json:"status"`
		Legal  []struct {
			ID string `json:"id"`
		} `json:"legal"`
	}
	if err := json.Unmarshal([]byte(txt), &ti); err != nil {
		t.Fatalf("%v: %s", err, txt)
	}
	var ids []string
	for _, a := range ti.Legal {
		ids = append(ids, a.ID)
	}
	if ti.Status != "your_turn" || !slices.Equal(ids, []string{"order:first", "order:second"}) {
		t.Fatalf("status=%s legal=%v", ti.Status, ids)
	}
	txt, isErr := call(t, cs, "play", map[string]any{"action_id": "order:second", "reason": "draw first"})
	if isErr {
		t.Fatal(txt)
	}
	if !strings.Contains(txt, `"order"`) || !strings.Contains(txt, `"first_player"`) {
		t.Fatalf("play result lacks order/first_player: %s", txt)
	}
	if v, _ := m.View(0); v.Current != 0 || v.Turn != 1 {
		t.Fatalf("after order:second current=%d turn=%d", v.Current, v.Turn)
	}
}

func TestNoLeakDuringSetup(t *testing.T) {
	for _, agentWins := range []bool{true, false} {
		_, cs, _ := setupToss(t, agentWins)
		for _, tool := range []string{"get_state", "legal_actions", "get_history"} {
			args := map[string]any{}
			if tool == "get_history" {
				args["since_turn"] = 0
			}
			txt, _ := call(t, cs, tool, args)
			if strings.Contains(txt, "SECRET") {
				t.Errorf("agentWins=%v %s leaks the human deck: %s", agentWins, tool, txt)
			}
		}
	}
}

// TestAgentNeverSeesPrinting: every deck card carries a printing; no tool result
// may mention one, while the human seat's view still does.
func TestAgentNeverSeesPrinting(t *testing.T) {
	m, cs, _ := setup(t, true)
	if v, _ := m.View(0); len(v.Me.Hand) == 0 || v.Me.Hand[0].Printing != "foil" {
		t.Fatalf("human view lost printing; test vacuous: %+v", v.Me.Hand)
	}
	check := func(label, txt string) {
		t.Helper()
		if strings.Contains(txt, "printing") || strings.Contains(txt, "foil") {
			t.Errorf("%s leaks printing: %s", label, txt)
		}
	}
	txt, _ := call(t, cs, "wait_for_my_turn", nil)
	check("wait", txt)
	txt, _ = call(t, cs, "get_state", nil)
	check("get_state", txt)
	txt, _ = call(t, cs, "legal_actions", nil)
	check("legal", txt)
	txt, isErr := call(t, cs, "play", map[string]any{"action_id": "summon:0:0:attack", "reason": "go"})
	if isErr {
		t.Fatal(txt)
	}
	check("play summon", txt)
	txt, _ = call(t, cs, "play", map[string]any{"action_id": "end_turn", "reason": "pass"})
	check("play end_turn", txt)
	txt, _ = call(t, cs, "get_history", map[string]any{"since_turn": 0})
	check("history", txt)
	if !strings.Contains(txt, "summon") {
		t.Fatalf("history lacks the summon; test vacuous: %s", txt)
	}
}

// addAll is one submit_lessons field that appends text at the end of the file (AGT-024).
func addAll(text string) []map[string]any {
	return []map[string]any{{"op": "add", "text": text}}
}

func TestSubmitLessonsBeforeGameOver(t *testing.T) {
	_, cs, l := setup(t, true)
	_, isErr := call(t, cs, "submit_lessons", map[string]any{"general": addAll("hi")})
	if !isErr || len(l.files) != 0 {
		t.Fatalf("isErr=%v written=%v", isErr, l.files)
	}
}

func TestSubmitLessonsTooLong(t *testing.T) {
	m, cs, l := setup(t, true)
	toGameOver(t, m)
	_, isErr := call(t, cs, "submit_lessons", map[string]any{"general": addAll(strings.Repeat("w ", match.GeneralLessonsWords+1))})
	if !isErr || len(l.files) != 0 || m.LessonsSaved() {
		t.Fatalf("isErr=%v saved=%v", isErr, m.LessonsSaved())
	}
	txt, isErr := call(t, cs, "submit_lessons", map[string]any{"general": addAll(strings.Repeat("w ", match.GeneralLessonsWords))})
	if isErr || txt != "saved (general: 1 added, 0 replaced, 0 deleted)" || l.id != "m1" || l.files["general"] == "" {
		t.Fatalf("isErr=%v txt=%q id=%q", isErr, txt, l.id)
	}
	if !m.LessonsSaved() {
		t.Fatal("a saved submit_lessons must mark the match (AGT-005)")
	}
}

// AGT-018, AGT-024: over the cap, the reply asks to compress with replace and delete with a why.
func TestSubmitLessonsTooLongSaysCompress(t *testing.T) {
	m, cs, _ := setup(t, true)
	toGameOver(t, m)
	txt, isErr := call(t, cs, "submit_lessons", map[string]any{"general": addAll(strings.Repeat("w ", match.GeneralLessonsWords+1))})
	if !isErr || !strings.Contains(txt, "1 over") || !strings.Contains(txt, "never drop the field") || !strings.Contains(txt, "all the old lessons") {
		t.Fatalf("isErr=%v txt=%q", isErr, txt)
	}
}

// AGT-019: each scope file goes to its own stem, with its own cap.
func TestSubmitLessonsScopes(t *testing.T) {
	m, cs, l := setup(t, true)
	m.SetLessonScopes(match.LessonScopes{AsDeck: "knight", VsFaction: "dragon"})
	toGameOver(t, m)
	for _, f := range []string{"as_deck", "vs_faction"} {
		if _, isErr := call(t, cs, "submit_lessons", map[string]any{f: addAll(strings.Repeat("w ", match.ScopedLessonsWords+1))}); !isErr || len(l.files) != 0 {
			t.Fatalf("%s over the cap accepted: %v", f, l.files)
		}
	}
	txt, isErr := call(t, cs, "submit_lessons", map[string]any{
		"general": addAll("G"), "as_deck": addAll(strings.Repeat("a ", match.ScopedLessonsWords)), "vs_faction": addAll("V"),
	})
	if isErr || !strings.HasPrefix(txt, "saved (general: 1 added") || !strings.Contains(txt, "vs_faction: 1 added") {
		t.Fatalf("isErr=%v txt=%q", isErr, txt)
	}
	if l.files["general"] != "G\n" || l.files["vs-dragon"] != "V\n" || !strings.HasPrefix(l.files["as-knight"], "a a") {
		t.Fatalf("files = %v", l.files)
	}
}

// An empty field keeps that file; all empty is an error.
func TestSubmitLessonsEmptyFieldKeepsFile(t *testing.T) {
	m, cs, l := setup(t, true)
	m.SetLessonScopes(match.LessonScopes{AsDeck: "knight", VsFaction: "dragon"})
	toGameOver(t, m)
	l.files = map[string]string{"general": "OLD"}
	if txt, isErr := call(t, cs, "submit_lessons", map[string]any{}); !isErr || !strings.Contains(txt, "nothing") || m.LessonsSaved() {
		t.Fatalf("empty submit: isErr=%v txt=%q", isErr, txt)
	}
	if txt, isErr := call(t, cs, "submit_lessons", map[string]any{"vs_faction": addAll("V")}); isErr || !strings.HasPrefix(txt, "saved") {
		t.Fatalf("isErr=%v txt=%q", isErr, txt)
	}
	if l.files["general"] != "OLD" || l.files["vs-dragon"] != "V\n" {
		t.Fatalf("files = %v", l.files)
	}
}

// A field for a scope the match lacks is refused, and nothing is written.
func TestSubmitLessonsFieldWithoutScope(t *testing.T) {
	m, cs, l := setup(t, true)
	toGameOver(t, m)
	txt, isErr := call(t, cs, "submit_lessons", map[string]any{"general": addAll("G"), "as_deck": addAll("A")})
	if !isErr || !strings.Contains(txt, "as_deck") || len(l.files) != 0 {
		t.Fatalf("isErr=%v txt=%q files=%v", isErr, txt, l.files)
	}
}

// Every field is checked before any file is written.
func TestSubmitLessonsValidatesAllBeforeWriting(t *testing.T) {
	m, cs, l := setup(t, true)
	m.SetLessonScopes(match.LessonScopes{AsDeck: "knight", VsFaction: "dragon"})
	toGameOver(t, m)
	txt, isErr := call(t, cs, "submit_lessons", map[string]any{"general": addAll("G"), "vs_faction": addAll(strings.Repeat("v ", match.ScopedLessonsWords+1))})
	if !isErr || !strings.Contains(txt, "vs_faction") || len(l.files) != 0 || m.LessonsSaved() {
		t.Fatalf("isErr=%v txt=%q files=%v", isErr, txt, l.files)
	}
	// A bad edit in one field stops the other too.
	txt, isErr = call(t, cs, "submit_lessons", map[string]any{"general": addAll("G"), "vs_faction": []map[string]any{{"op": "delete", "line": 1, "why": "x"}}})
	if !isErr || !strings.Contains(txt, "vs_faction edit 1") || len(l.files) != 0 {
		t.Fatalf("isErr=%v txt=%q files=%v", isErr, txt, l.files)
	}
}

// AGT-024: lines no edit names stay word for word; replace, delete and add land where they say.
func TestSubmitLessonsEditsLines(t *testing.T) {
	m, cs, l := setup(t, true)
	toGameOver(t, m)
	l.files = map[string]string{"general": "TITLE (3 games)\n1. keep me\n2. outdated\n3. fix me\n"}
	txt, isErr := call(t, cs, "submit_lessons", map[string]any{"general": []map[string]any{
		{"op": "replace", "line": 1, "old": "TITLE (3 games)", "text": "TITLE (4 games)"},
		{"op": "delete", "line": 3, "old": "2. outdated", "why": "the card changed"},
		{"op": "replace", "line": 4, "old": "3. FIX me", "text": "3. fixed"},
		{"op": "add", "line": 2, "text": "1b. after keep"},
		{"op": "add", "text": "4. new\n5. newer"},
	}})
	if isErr || txt != "saved (general: 2 added, 2 replaced, 1 deleted)" {
		t.Fatalf("isErr=%v txt=%q", isErr, txt)
	}
	want := "TITLE (4 games)\n1. keep me\n1b. after keep\n3. fixed\n4. new\n5. newer\n"
	if got := l.files["general"]; got != want {
		t.Fatalf("file = %q, want %q", got, want)
	}
}

// AGT-027: a replace or delete quotes the first words of its line; a wrong line number (a lesson's
// own number taken for the line number, g48) is refused and the reply shows what that line holds.
func TestSubmitLessonsOldGuardsLineNumber(t *testing.T) {
	m, cs, l := setup(t, true)
	toGameOver(t, m)
	old := "TITLE (2 games)\nA. Section\n1. keep two bodies on the field\n2. kill the recall source first\n"
	for _, tc := range []struct {
		edit map[string]any
		want string
	}{
		{map[string]any{"op": "replace", "line": 2, "old": "2. kill the", "text": "2. new"}, "that line starts \"a. section\""},
		{map[string]any{"op": "delete", "line": 3, "old": "2. kill the", "why": "x"}, "not a lesson's own number"},
		{map[string]any{"op": "replace", "line": 3, "text": "1. new"}, "old is required"},
		{map[string]any{"op": "replace", "line": 3, "old": "1. keep", "text": "1. new"}, "first 3 words"},
	} {
		l.files = map[string]string{"general": old}
		txt, isErr := call(t, cs, "submit_lessons", map[string]any{"general": []map[string]any{tc.edit}})
		if !isErr || !strings.Contains(txt, tc.want) || l.files["general"] != old || m.LessonsSaved() {
			t.Errorf("%v: isErr=%v txt=%q", tc.edit, isErr, txt)
		}
	}
	// Case and spacing are ignored; the right quote saves.
	txt, isErr := call(t, cs, "submit_lessons", map[string]any{"general": []map[string]any{
		{"op": "replace", "line": 4, "old": "2.  KILL the recall", "text": "2. kill the recall source first, keep 2 bodies"}}})
	if isErr || !strings.Contains(l.files["general"], "keep 2 bodies") {
		t.Fatalf("isErr=%v txt=%q file=%q", isErr, txt, l.files["general"])
	}
}

// AGT-024: each malformed edit is refused with its number, and nothing is written.
func TestSubmitLessonsRefusesBadEdits(t *testing.T) {
	m, cs, l := setup(t, true)
	toGameOver(t, m)
	old := "a\nb\n"
	for _, tc := range []struct {
		edits []map[string]any
		want  string
	}{
		{[]map[string]any{{"op": "rewrite", "line": 1, "text": "x"}}, "op must be"},
		{[]map[string]any{{"op": "replace", "line": 3, "text": "x"}}, "line must be 1..2"},
		{[]map[string]any{{"op": "replace", "line": 0, "text": "x"}}, "line must be 1..2"},
		{[]map[string]any{{"op": "add", "line": 3, "text": "x"}}, "line must be 0..2"},
		{[]map[string]any{{"op": "delete", "line": 1, "old": "a"}}, "why is required"},
		{[]map[string]any{{"op": "replace", "line": 1, "old": "a", "text": " "}}, "text is empty"},
		{[]map[string]any{{"op": "add", "text": ""}}, "text is empty"},
		{[]map[string]any{{"op": "add", "text": "ok"}, {"op": "replace", "line": 2, "old": "b", "text": "x"}, {"op": "delete", "line": 2, "old": "b", "why": "y"}}, "general edit 3"},
	} {
		l.files = map[string]string{"general": old}
		txt, isErr := call(t, cs, "submit_lessons", map[string]any{"general": tc.edits})
		if !isErr || !strings.Contains(txt, tc.want) || l.files["general"] != old || m.LessonsSaved() {
			t.Errorf("%v: isErr=%v txt=%q file=%q", tc.edits, isErr, txt, l.files["general"])
		}
	}
	many := make([]map[string]any, maxLessonEdits+1)
	for i := range many {
		many[i] = map[string]any{"op": "add", "text": "x"}
	}
	if txt, isErr := call(t, cs, "submit_lessons", map[string]any{"general": many}); !isErr || !strings.Contains(txt, "edits (max") {
		t.Fatalf("isErr=%v txt=%q", isErr, txt)
	}
}

// AGT-026: general refuses a per-game line (one opening with a game label), in an add or a replace;
// a game cited inside a lesson is fine, and a scoped file still takes per-game lines.
func TestSubmitLessonsGeneralRefusesGameDiary(t *testing.T) {
	m, cs, l := setup(t, true)
	m.SetLessonScopes(match.LessonScopes{AsDeck: "knight", VsFaction: "dragon"})
	toGameOver(t, m)
	old := "TITLE\n1. keep two bodies\n"
	for _, edits := range [][]map[string]any{
		{{"op": "add", "text": "g45 WIN t15 vs Fairy Tale: four attacks a turn"}},
		{{"op": "add", "text": "ok line\ng47: keep a body"}},
		{{"op": "add", "text": "- G12 lost"}},
		{{"op": "replace", "line": 2, "old": "1. keep two", "text": "g44 LOSS: one body"}},
	} {
		l.files = map[string]string{"general": old}
		txt, isErr := call(t, cs, "submit_lessons", map[string]any{"general": edits, "as_deck": addAll("A")})
		if !isErr || !strings.Contains(txt, "no game diary") || l.files["general"] != old || len(l.files) != 1 || m.LessonsSaved() {
			t.Errorf("%v: isErr=%v txt=%q files=%v", edits, isErr, txt, l.files)
		}
	}
	l.files = map[string]string{"general": old}
	txt, isErr := call(t, cs, "submit_lessons", map[string]any{
		"general": []map[string]any{{"op": "replace", "line": 2, "old": "1. keep two", "text": "1. keep two bodies (g44, g47); good habits beat gambits"}},
		"as_deck": addAll("g45 WIN: four attacks a turn"),
	})
	if isErr {
		t.Fatalf("refused: %q", txt)
	}
	if !strings.Contains(l.files["general"], "(g44, g47)") || !strings.Contains(l.files["as-knight"], "g45 WIN") {
		t.Fatalf("files = %v", l.files)
	}
}

// AGT-024, AGT-025: a saved file's line numbers no longer match the prompt, so it takes no more
// edits this match; a file not saved yet (its field was refused) can still be saved later.
func TestSubmitLessonsOncePerFile(t *testing.T) {
	m, cs, l := setup(t, true)
	m.SetLessonScopes(match.LessonScopes{AsDeck: "knight", VsFaction: "dragon"})
	toGameOver(t, m)
	// The whole call is refused (general over the cap): nothing saved.
	txt, isErr := call(t, cs, "submit_lessons", map[string]any{"general": addAll(strings.Repeat("w ", match.GeneralLessonsWords+1)), "vs_faction": addAll("V")})
	if !isErr || len(l.files) != 0 || m.LessonsSaved() {
		t.Fatalf("isErr=%v txt=%q files=%v", isErr, txt, l.files)
	}
	if _, isErr := call(t, cs, "submit_lessons", map[string]any{"vs_faction": addAll("V")}); isErr {
		t.Fatal("vs_faction refused")
	}
	// vs_faction is saved: resending it is refused, and nothing else in that call is written.
	txt, isErr = call(t, cs, "submit_lessons", map[string]any{"general": addAll("G"), "vs_faction": addAll("V2")})
	if !isErr || !strings.Contains(txt, "vs_faction already saved") || l.files["general"] != "" || l.files["vs-dragon"] != "V\n" {
		t.Fatalf("isErr=%v txt=%q files=%v", isErr, txt, l.files)
	}
	// general and as_deck were never saved: they still can be.
	txt, isErr = call(t, cs, "submit_lessons", map[string]any{"general": addAll("G"), "as_deck": addAll("A")})
	if isErr || l.files["general"] != "G\n" || l.files["as-knight"] != "A\n" {
		t.Fatalf("isErr=%v txt=%q files=%v", isErr, txt, l.files)
	}
	if _, isErr := call(t, cs, "submit_lessons", map[string]any{"general": addAll("G2")}); !isErr {
		t.Fatal("general saved twice")
	}
}

// AGT-018 still guards a run of deletes.
func TestSubmitLessonsRefusesLosingOldLessons(t *testing.T) {
	m, cs, l := setup(t, true)
	toGameOver(t, m)
	old := strings.Repeat("o o o o o o o o o o\n", 100) // 100 lines, 1000 words
	l.files = map[string]string{"general": old}
	del := func(n int) []map[string]any {
		var out []map[string]any
		for i := 1; i <= n; i++ {
			out = append(out, map[string]any{"op": "delete", "line": i, "old": "o o o", "why": "stale"})
		}
		return out
	}
	// 41 lines deleted leaves 590 words < 60% of 1000: refused, the old text stays.
	txt, isErr := call(t, cs, "submit_lessons", map[string]any{"general": del(41)})
	if !isErr || l.files["general"] != old || m.LessonsSaved() || !strings.Contains(txt, "1000") {
		t.Fatalf("isErr=%v txt=%q saved=%v", isErr, txt, m.LessonsSaved())
	}
	// 40 lines deleted leaves 600 words = 60%: saved.
	txt, isErr = call(t, cs, "submit_lessons", map[string]any{"general": del(40)})
	if isErr || txt != "saved (general: 0 added, 0 replaced, 40 deleted)" {
		t.Fatalf("isErr=%v txt=%q", isErr, txt)
	}
}

// The shrink guard applies per scope file, against that file's own old text.
func TestSubmitLessonsShrinkGuardPerScope(t *testing.T) {
	m, cs, l := setup(t, true)
	m.SetLessonScopes(match.LessonScopes{AsDeck: "knight", VsFaction: "dragon"})
	toGameOver(t, m)
	l.files = map[string]string{"as-knight": strings.Repeat("o ", 600)}
	shrink := func(n int) []map[string]any {
		return []map[string]any{{"op": "replace", "line": 1, "old": "o o o", "text": strings.Repeat("n ", n)}}
	}
	if txt, isErr := call(t, cs, "submit_lessons", map[string]any{"as_deck": shrink(359)}); !isErr || !strings.Contains(txt, "as_deck") {
		t.Fatalf("359 of 600 accepted: isErr=%v txt=%q", isErr, txt)
	}
	if txt, isErr := call(t, cs, "submit_lessons", map[string]any{"as_deck": shrink(360)}); isErr || !strings.HasPrefix(txt, "saved") {
		t.Fatalf("isErr=%v txt=%q", isErr, txt)
	}
}

func TestSubmitLessonsShrinkGuardNeedsOldText(t *testing.T) {
	m, cs, l := setup(t, true)
	toGameOver(t, m)
	l.files = map[string]string{"general": strings.Repeat("o ", match.GeneralLessonsWords/3-1)}
	txt, isErr := call(t, cs, "submit_lessons", map[string]any{"general": []map[string]any{{"op": "replace", "line": 1, "old": "o o o", "text": "one short lesson"}}})
	if isErr || !strings.HasPrefix(txt, "saved") {
		t.Fatalf("a short old file must not guard: isErr=%v txt=%q", isErr, txt)
	}
}

func TestSubmitLessonsShrinkFloorWithinCap(t *testing.T) {
	m, cs, l := setup(t, true)
	toGameOver(t, m)
	l.files = map[string]string{"general": strings.Repeat("o ", 4000)} // over the cap: edited by hand
	txt, isErr := call(t, cs, "submit_lessons", map[string]any{"general": []map[string]any{{"op": "replace", "line": 1, "old": "o o o", "text": strings.Repeat("n ", match.GeneralLessonsWords*minKeptLessonsPercent/100)}}})
	if isErr || !strings.HasPrefix(txt, "saved") {
		t.Fatalf("60%% of the cap must pass: isErr=%v txt=%q", isErr, txt)
	}
}

func TestSubmitLessonsTooManyBytes(t *testing.T) {
	m, cs, l := setup(t, true)
	toGameOver(t, m)
	// One word, so only the byte cap can reject it; the file adds a newline.
	txt, isErr := call(t, cs, "submit_lessons", map[string]any{"general": addAll(strings.Repeat("w", maxLessonsBytes))})
	if !isErr || len(l.files) != 0 || !strings.Contains(txt, "bytes") {
		t.Fatalf("isErr=%v txt=%q written=%v", isErr, txt, len(l.files))
	}
	txt, isErr = call(t, cs, "submit_lessons", map[string]any{"general": addAll(strings.Repeat("w", maxLessonsBytes-1))})
	if isErr || !strings.HasPrefix(txt, "saved") || len(l.files["general"]) != maxLessonsBytes {
		t.Fatalf("isErr=%v txt=%q written=%d bytes", isErr, txt, len(l.files["general"]))
	}
}

func TestHandlerHTTP(t *testing.T) {
	m, _, l := setup(t, true)
	h := Handler(func(id string) *match.Match {
		if id == "m1" {
			return m
		}
		return nil
	}, l)
	ts := httptest.NewServer(h)
	defer ts.Close()
	resp, err := http.Post(ts.URL+"/mcp/nope", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 404 {
		t.Fatalf("unknown match status %d", resp.StatusCode)
	}
	for name, auth := range map[string]string{
		"none":         "",
		"wrong token":  "Bearer " + strings.Repeat("0", 64),
		"no bearer":    m.MCPToken(),
		"other scheme": "Basic " + m.MCPToken(),
	} {
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/mcp/m1", strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("%s: status %d, want 401", name, resp.StatusCode)
		}
	}
	client := &http.Client{Transport: bearer{token: m.MCPToken()}}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "t", Version: "1"}, nil).
		Connect(context.Background(), &mcp.StreamableClientTransport{Endpoint: ts.URL + "/mcp/m1", HTTPClient: client}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	txt, isErr := call(t, cs, "get_state", nil)
	if isErr || !strings.Contains(txt, `"legal"`) {
		t.Fatalf("%v %s", isErr, txt)
	}
}

func TestWaitReturnsYourTurnDuringDiscard(t *testing.T) {
	rs := engine.Ruleset{StartHP: 1, StartHand: 3, MaxField: 3, DeckMin: 10, DeckMax: 10, MaxHand: 5}
	m, cs, _ := setupRules(t, rs, false)
	// human first: the agent draws on turns 2, 4 and 6 and reaches 6 cards before the human does.
	for range 3 {
		mustPlay(t, m, 0, "end_turn")
		mustPlay(t, m, 1, "end_turn")
	}
	txt, isErr := call(t, cs, "wait_for_my_turn", nil)
	if isErr {
		t.Fatal(txt)
	}
	var out struct {
		Status string          `json:"status"`
		Legal  []engine.Action `json:"legal"`
	}
	if err := json.Unmarshal([]byte(txt), &out); err != nil {
		t.Fatal(err)
	}
	if out.Status != "your_turn" || len(out.Legal) == 0 {
		t.Fatalf("%s", txt)
	}
	for _, a := range out.Legal {
		if !strings.HasPrefix(a.ID, "discard:") && a.ID != engine.ActionConcede { // RUL-023
			t.Fatalf("non-discard legal action %s", a.ID)
		}
	}
	txt, isErr = call(t, cs, "play", map[string]any{"action_id": "discard:0", "reason": "hand limit"})
	if isErr {
		t.Fatal(txt)
	}
	var played struct {
		NewEvents []match.Entry `json:"new_events"`
	}
	if err := json.Unmarshal([]byte(txt), &played); err != nil {
		t.Fatal(err)
	}
	if len(played.NewEvents) == 0 || played.NewEvents[0].Reason != "hand limit" || played.NewEvents[0].Type != engine.EvDiscard {
		t.Fatalf("%s", txt)
	}
}

// bearer adds the agent's MCP token, the way the CLI sends the .mcp.json headers.
type bearer struct{ token string }

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+b.token)
	return http.DefaultTransport.RoundTrip(r)
}

// applySkip is g.Apply followed by enginetest.SkipEmptyChainWindowsErr (RUL-030), for a game
// driven by hand before it is wrapped in a match; events joined.
func applySkip(g *engine.Game, p engine.PlayerID, id string) ([]engine.Event, error) {
	evts, err := g.Apply(p, id)
	if err != nil {
		return evts, err
	}
	more, err := enginetest.SkipEmptyChainWindowsErr(g)
	return append(evts, more...), err
}
