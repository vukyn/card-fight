package match

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// TestPlayGuardedRefusesAndChangesNothing (AGT-012): the guard runs under the lock on p's view
// and legal actions at apply time; an error refuses the play and records nothing.
func TestPlayGuardedRefusesAndChangesNothing(t *testing.T) {
	m := newTestMatch(t, false)
	before := len(m.History(m.Human, 0))
	var sawLegal bool
	refuse := errors.New("refused")
	_, err := m.PlayGuarded(m.Agent, "end_turn", "r", func(v engine.PlayerView, legal []engine.Action) error {
		for _, a := range legal {
			sawLegal = sawLegal || (a.ID == "end_turn" && v.You == m.Agent)
		}
		return refuse
	})
	if !errors.Is(err, refuse) || !sawLegal {
		t.Fatalf("err %v, guard saw legal %v", err, sawLegal)
	}
	if got := len(m.History(m.Human, 0)); got != before {
		t.Fatalf("history grew from %d to %d", before, got)
	}
	if _, err := m.PlayGuarded(m.Agent, "end_turn", "r", func(engine.PlayerView, []engine.Action) error { return nil }); err != nil {
		t.Fatalf("a passing guard refused: %v", err)
	}
}

func smallRules() engine.Ruleset {
	return engine.Ruleset{StartHP: 1, StartHand: 1, MaxField: 3, DeckMin: 5, DeckMax: 5}
}

func smallDeck() []engine.Card {
	d := make([]engine.Card, 5)
	for i := range d {
		d[i] = engine.Card{ID: fmt.Sprintf("c%d", i), Name: fmt.Sprintf("Card %d", i), ATK: 5, DEF: 1}
	}
	return d
}

// newTestMatch builds a deterministic match; human is the seat that does NOT move first,
// so the agent (first player) acts first unless humanFirst is true.
func newTestMatch(t *testing.T, humanFirst bool) *Match {
	t.Helper()
	g, err := engine.New(smallRules(), [2][]engine.Card{smallDeck(), smallDeck()}, 7)
	if err != nil {
		t.Fatal(err)
	}
	enginetest.Start(t, g)
	first := g.Current()
	human := first
	if !humanFirst {
		human = 1 - first
	}
	m, err := New("m1", g, human, filepath.Join(t.TempDir(), "run"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close() })
	return m
}

func mustPlay(t *testing.T, m *Match, p engine.PlayerID, id string) []Entry {
	t.Helper()
	es, err := m.Play(p, id, "because")
	if err != nil {
		t.Fatalf("Play(%d,%s): %v", p, id, err)
	}
	return es
}

// driveToLethal plays real actions: first player summons, both end turn, first player enters battle and attacks direct (HP 1).
func driveToLethal(t *testing.T, m *Match, first engine.PlayerID) {
	t.Helper()
	mustPlay(t, m, first, "summon:0:0:attack")
	mustPlay(t, m, first, "end_turn")
	mustPlay(t, m, 1-first, "end_turn")
	mustPlay(t, m, first, "to_battle")
	mustPlay(t, m, first, "attack:0:direct")
}

func TestPlayAppendsLog(t *testing.T) {
	m := newTestMatch(t, true)
	mustPlay(t, m, m.Human, "end_turn")
	f, err := os.Open(filepath.Join(m.RunDir, "log.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var endTurn Entry
	n := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		n++
		var e Entry
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			t.Fatal(err)
		}
		if e.Type == engine.EvEndTurn {
			endTurn = e
		}
	}
	if n < 1 || endTurn.Reason != "because" {
		t.Fatalf("n=%d end_turn=%+v", n, endTurn)
	}
	raw, _ := os.ReadFile(filepath.Join(m.RunDir, "log.jsonl"))
	var generic map[string]any
	line := raw[:indexNL(raw)]
	_ = json.Unmarshal(line, &generic)
	if _, ok := generic["type"]; !ok {
		t.Fatalf("event fields not flattened: %s", line)
	}
	if _, ok := generic["reason"]; ok {
		t.Fatalf("setup entry should omit reason: %s", line)
	}
}

func indexNL(b []byte) int {
	for i, c := range b {
		if c == '\n' {
			return i
		}
	}
	return len(b)
}

func TestWaitForTurnWakesOnEndTurn(t *testing.T) {
	m := newTestMatch(t, true)
	done := make(chan TurnInfo, 1)
	go func() {
		ti, err := m.WaitForTurn(context.Background(), m.Agent, 5*time.Second)
		if err != nil {
			t.Error(err)
		}
		done <- ti
	}()
	time.Sleep(50 * time.Millisecond)
	mustPlay(t, m, m.Human, "end_turn")
	select {
	case ti := <-done:
		if ti.Status != "your_turn" {
			t.Fatalf("status %s", ti.Status)
		}
		found := false
		for _, e := range ti.NewEvents {
			if e.Type == engine.EvEndTurn {
				found = true
			}
		}
		if !found || len(ti.Legal) == 0 {
			t.Fatalf("missing end_turn / legal: %+v", ti)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("not woken")
	}
}

func TestWaitForTurnTimeout(t *testing.T) {
	m := newTestMatch(t, true)
	ti, err := m.WaitForTurn(context.Background(), m.Agent, 50*time.Millisecond)
	if err != nil || ti.Status != "still_waiting" {
		t.Fatalf("%v %+v", err, ti.Status)
	}
}

// When the state change and the timeout are both ready, select may take the timer: the
// answer must still reflect the new state, never still_waiting on the agent's own turn.
func TestWaitForTurnTimerRechecksState(t *testing.T) {
	t.Cleanup(func() { beforeWaitSelect = nil })
	for i := range 40 {
		m := newTestMatch(t, true)
		fired := false
		beforeWaitSelect = func() {
			if fired {
				return
			}
			fired = true
			mustPlay(t, m, m.Human, "end_turn") // the agent's turn now
			time.Sleep(5 * time.Millisecond)    // and the 1 ms timer has fired too
		}
		ti, err := m.WaitForTurn(context.Background(), m.Agent, time.Millisecond)
		if err != nil || ti.Status != "your_turn" {
			t.Fatalf("run %d: status %q err %v, want your_turn", i, ti.Status, err)
		}
	}
}

func TestWaitForTurnCtxCancel(t *testing.T) {
	m := newTestMatch(t, true)
	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(30 * time.Millisecond); cancel() }()
	_, err := m.WaitForTurn(ctx, m.Agent, 5*time.Second)
	if err != context.Canceled {
		t.Fatalf("err %v", err)
	}
}

func TestWaitForTurnGameOver(t *testing.T) {
	m := newTestMatch(t, false) // agent moves first; human is waiting seat
	first := m.Agent
	mustPlay(t, m, first, "summon:0:0:attack")
	mustPlay(t, m, first, "end_turn")
	done := make(chan TurnInfo, 1)
	// human has turn now; make agent wait while human ends turn, then agent kills... agent's turn returns your_turn,
	// so wait on the human seat instead after the agent attacks.
	mustPlay(t, m, m.Human, "end_turn")
	go func() {
		ti, _ := m.WaitForTurn(context.Background(), m.Human, 5*time.Second)
		done <- ti
	}()
	time.Sleep(50 * time.Millisecond)
	mustPlay(t, m, first, "to_battle")
	mustPlay(t, m, first, "attack:0:direct")
	select {
	case ti := <-done:
		if ti.Status != "game_over" || !ti.View.Over {
			t.Fatalf("status %s", ti.Status)
		}
		last := ti.NewEvents[len(ti.NewEvents)-1]
		if last.Type != engine.EvGameOver {
			t.Fatalf("last %+v", last)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("not woken")
	}
}

func TestNewEventsFilteredForAgent(t *testing.T) {
	m := newTestMatch(t, true)
	mustPlay(t, m, m.Human, "end_turn") // agent draws; human's setup draw is in backlog
	ti, err := m.WaitForTurn(context.Background(), m.Agent, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	seenOwn := false
	for _, e := range ti.NewEvents {
		if e.Type == engine.EvDraw {
			if e.Player == m.Human && e.Card != nil {
				t.Fatalf("human draw leaked: %+v", e)
			}
			if e.Player == m.Agent && e.Card != nil {
				seenOwn = true
			}
		}
	}
	if !seenOwn {
		t.Fatal("agent should see own draw")
	}
	for _, e := range m.History(m.Agent, 0) {
		if e.Type == engine.EvDraw && e.Player == m.Human && e.Card != nil {
			t.Fatalf("history leaked: %+v", e)
		}
	}
	// unfiltered log keeps card
	un := false
	for _, u := range backlogEntries(m) {
		if u.Type == engine.EvDraw && u.Player == m.Human && u.Card != nil {
			un = true
		}
	}
	if !un {
		t.Fatal("backlog should be unfiltered")
	}
}

func backlogEntries(m *Match) []Entry {
	_, cancel, bl := m.Subscribe()
	defer cancel()
	var out []Entry
	for _, u := range bl {
		out = append(out, u.Entries...)
	}
	return out
}

func TestConcurrentPlayOnlyOnce(t *testing.T) {
	m := newTestMatch(t, true)
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok := 0
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := m.Play(m.Human, "summon:0:0:attack", "x"); err == nil {
				mu.Lock()
				ok++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if ok != 1 {
		t.Fatalf("successes %d", ok)
	}
}

func TestSubscribeBacklog(t *testing.T) {
	m := newTestMatch(t, true)
	mustPlay(t, m, m.Human, "summon:0:0:attack")
	mustPlay(t, m, m.Human, "end_turn")
	ch, cancel, bl := m.Subscribe()
	defer cancel()
	total := 0
	for _, u := range bl {
		total += len(u.Entries)
	}
	if total != len(m.History(m.Human, 0)) || total < 5 {
		t.Fatalf("backlog entries %d", total)
	}
	mustPlay(t, m, m.Agent, "end_turn")
	select {
	case u := <-ch:
		if u.Kind != "entries" || len(u.Entries) == 0 {
			t.Fatalf("%+v", u)
		}
	case <-time.After(time.Second):
		t.Fatal("no live update")
	}
	m.PublishAgent("agent_status", map[string]string{"s": "thinking"})
	u := <-ch
	if u.Kind != "agent_status" || string(u.Agent) != `{"s":"thinking"}` {
		t.Fatalf("%+v", u)
	}
}

func TestOnGameOverOnce(t *testing.T) {
	m := newTestMatch(t, true)
	var mu sync.Mutex
	n := 0
	m.OnGameOver(func() { mu.Lock(); n++; mu.Unlock() })
	driveToLethal(t, m, m.Human)
	if _, err := m.Play(m.Human, "end_turn", ""); err == nil {
		t.Fatal("expected game over error")
	}
	mu.Lock()
	defer mu.Unlock()
	if n != 1 {
		t.Fatalf("fired %d", n)
	}
}

func TestPlayReasonOnlyOnActionEntry(t *testing.T) {
	m := newTestMatch(t, true)
	es := mustPlay(t, m, m.Human, "end_turn")
	if len(es) < 2 {
		t.Fatalf("end_turn produced %d entries, want follow-on turn_start/draw", len(es))
	}
	if es[0].Type != engine.EvEndTurn || es[0].Reason != "because" {
		t.Fatalf("first entry = %+v", es[0])
	}
	for _, e := range es[1:] {
		if e.Reason != "" {
			t.Errorf("follow-on entry %s carries reason %q", e.Type, e.Reason)
		}
	}
	for _, e := range m.History(m.Human, 0) {
		if e.Reason != "" && e.Type != engine.EvEndTurn {
			t.Errorf("history entry %s carries reason %q", e.Type, e.Reason)
		}
	}
	raw, err := os.ReadFile(filepath.Join(m.RunDir, "log.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(raw), `"reason"`); n != 1 {
		t.Fatalf("log.jsonl has %d reason fields, want 1:\n%s", n, raw)
	}
}

func TestChatLogFilePerms(t *testing.T) {
	m := newTestMatch(t, true)
	line, err := m.AddChat("me", "gg nhé")
	if err != nil {
		t.Fatal(err)
	}
	if line.From != "me" || line.Text != "gg nhé" || line.Seq != 1 || line.Turn != m.Turn() {
		t.Fatalf("line = %+v", line)
	}
	if _, err := m.AddChat("claude", "còn lâu"); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(m.RunDir, "chat.jsonl")
	info, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	// Windows has no Unix permission bits (Go reports 0666), so the mode is checked on Unix only.
	if perm := info.Mode().Perm(); runtime.GOOS != "windows" && perm != 0o600 {
		t.Fatalf("chat.jsonl perm = %o, want 600", perm)
	}
	b, _ := os.ReadFile(p)
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) != 2 {
		t.Fatalf("chat.jsonl lines = %d: %s", len(lines), b)
	}
	var got ChatLine
	if err := json.Unmarshal([]byte(lines[1]), &got); err != nil || got.From != "claude" || got.Seq != 2 {
		t.Fatalf("second line = %+v (%v)", got, err)
	}
	if hist := m.Chat(); len(hist) != 2 || hist[0].Text != "gg nhé" {
		t.Fatalf("Chat() = %+v", hist)
	}
	// Chat stays out of the game log and the per-seat history.
	logBytes, _ := os.ReadFile(filepath.Join(m.RunDir, "log.jsonl"))
	if strings.Contains(string(logBytes), "gg nhé") {
		t.Fatal("chat text leaked into log.jsonl")
	}
	for _, p := range []engine.PlayerID{m.Human, m.Agent} {
		b, _ := json.Marshal(m.History(p, 0))
		if strings.Contains(string(b), "gg nhé") {
			t.Fatalf("chat text in History(%d)", p)
		}
	}
}

func TestChatUpdatesBroadcast(t *testing.T) {
	m := newTestMatch(t, true)
	ch, cancel, _ := m.Subscribe()
	defer cancel()
	if !m.ChatEnabled() {
		t.Fatal("chat should be enabled by default")
	}
	m.AddChat("me", "hi")
	m.SetChatEnabled(false)
	u := <-ch
	if u.Kind != "chat" || u.Chat == nil || u.Chat.Text != "hi" {
		t.Fatalf("update = %+v", u)
	}
	u = <-ch
	if u.Kind != "chat_status" || u.Status == nil || u.Status.On {
		t.Fatalf("update = %+v", u)
	}
	if m.ChatEnabled() {
		t.Fatal("chat still enabled")
	}
	m.SetChatActivity(true, 2)
	m.SetChatActivity(true, 2) // unchanged: no broadcast
	m.SetChatActivity(false, 2)
	u = <-ch
	if u.Status == nil || *u.Status != (ChatStatus{On: false, Busy: true, Left: 2}) {
		t.Fatalf("update = %+v", u.Status)
	}
	u = <-ch
	if u.Status == nil || *u.Status != (ChatStatus{Busy: false, Left: 2}) {
		t.Fatalf("update = %+v", u.Status)
	}
	select {
	case u := <-ch:
		t.Fatalf("extra update %+v", u)
	default:
	}
}

func TestOnEntriesFiresAfterPlay(t *testing.T) {
	m := newTestMatch(t, true)
	var got []Entry
	m.OnEntries(func(es []Entry) { got = append(got, es...) })
	mustPlay(t, m, m.Human, "end_turn")
	found := false
	for _, e := range got {
		found = found || e.Type == engine.EvEndTurn
	}
	if !found {
		t.Fatalf("got = %+v", got)
	}
}

// A closed match (replaced by a forced new match) refuses plays and chat instead of
// changing the game and then failing to write its closed log.
func TestClosedMatchRejectsPlayAndChat(t *testing.T) {
	m := newTestMatch(t, true)
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	before := len(m.History(m.Human, 0))
	if _, err := m.Play(m.Human, "end_turn", ""); !errors.Is(err, ErrClosed) {
		t.Fatalf("Play err = %v, want ErrClosed", err)
	}
	if got := len(m.History(m.Human, 0)); got != before {
		t.Fatalf("entries %d -> %d after a refused play", before, got)
	}
	if _, err := m.AddChat("human", "hi"); !errors.Is(err, ErrClosed) {
		t.Fatalf("AddChat err = %v, want ErrClosed", err)
	}
	if len(m.Chat()) != 0 {
		t.Fatal("chat line stored on a closed match")
	}
	if err := m.Close(); err != nil {
		t.Fatalf("second Close = %v, want nil", err)
	}
}

// Each match gets its own random MCP token; only that exact token passes.
func TestMCPTokenPerMatch(t *testing.T) {
	a, b := newTestMatch(t, true), newTestMatch(t, true)
	ta, tb := a.MCPToken(), b.MCPToken()
	if len(ta) != 64 || strings.Trim(ta, "0123456789abcdef") != "" {
		t.Fatalf("token %q, want 64 lowercase hex chars", ta)
	}
	if ta == tb {
		t.Fatal("two matches share a token")
	}
	if !a.CheckMCPToken(ta) {
		t.Fatal("own token rejected")
	}
	for _, bad := range []string{"", tb, ta[:63], ta + "0", strings.ToUpper(ta)} {
		if a.CheckMCPToken(bad) {
			t.Fatalf("token %q accepted", bad)
		}
	}
}
