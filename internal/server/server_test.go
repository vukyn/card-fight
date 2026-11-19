package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/match"
)

type fakeLauncher struct {
	mu       sync.Mutex
	starts   []*match.Match
	restarts []*match.Match
	stops    []*match.Match
	busy     map[*match.Match]bool
}

func (f *fakeLauncher) Stop(m *match.Match) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stops = append(f.stops, m)
	delete(f.busy, m)
	return nil
}

func (f *fakeLauncher) Busy(m *match.Match) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.busy[m]
}

func (f *fakeLauncher) setBusy(m *match.Match) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.busy == nil {
		f.busy = map[*match.Match]bool{}
	}
	f.busy[m] = true
}

func (f *fakeLauncher) stopped() []*match.Match {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]*match.Match(nil), f.stops...)
}

func (f *fakeLauncher) Start(m *match.Match) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.starts = append(f.starts, m)
	return nil
}

func (f *fakeLauncher) Restart(m *match.Match) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.restarts = append(f.restarts, m)
	return nil
}

func (f *fakeLauncher) counts() (int, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.starts), len(f.restarts)
}

func testDecks() (map[string]engine.Card, map[string]cards.Deck) {
	c := engine.Card{ID: "grunt", Name: "Grunt", ATK: 3, DEF: 2}
	var cs []engine.Card
	for i := 0; i < 30; i++ {
		cs = append(cs, c)
	}
	return map[string]engine.Card{"grunt": c}, map[string]cards.Deck{
		"balanced": {Name: "Balanced", Cards: cs},
		"aggro":    {Name: "Aggro", Cards: cs},
	}
}

// humanFirstSeed finds a seed where seat 0 goes first.
func humanFirstSeed(t *testing.T) int64 {
	_, decks := testDecks()
	for s := int64(1); s < 200; s++ {
		g, err := engine.New(engine.DefaultRuleset(), [2][]engine.Card{decks["balanced"].Cards, decks["aggro"].Cards}, s)
		if err != nil {
			t.Fatal(err)
		}
		if g.Current() == 0 {
			return s
		}
	}
	t.Fatal("no seed")
	return 0
}

func newTestServer(t *testing.T) (*Server, *httptest.Server, *fakeLauncher) {
	pool, decks := testDecks()
	l := &fakeLauncher{}
	seed := humanFirstSeed(t)
	s := New(Config{RunsDir: filepath.Join(t.TempDir(), "runs"), Seed: func() int64 { return seed }}, pool, decks, l)
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	t.Cleanup(s.Close)
	return s, ts, l
}

func createMatch(t *testing.T, ts *httptest.Server) (int, string) {
	code, id, _ := postMatch(t, ts, `{"human_deck":"balanced","agent_deck":"aggro"}`)
	return code, id
}

func postMatch(t *testing.T, ts *httptest.Server, body string) (int, string, string) {
	t.Helper()
	resp, err := http.Post(ts.URL+"/api/matches", "application/json", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out struct {
		ID    string `json:"id"`
		Error string `json:"error"`
	}
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out.ID, out.Error
}

// finish plays end_turn for whoever is current until the match is over.
func finish(t *testing.T, m *match.Match) {
	t.Helper()
	for i := 0; i < 200; i++ {
		v, _ := m.View(humanSeat)
		if v.Over {
			return
		}
		id := "end_turn"
		_, legal := m.View(v.Current)
		for _, a := range legal {
			if a.ID == "discard:0" {
				id = a.ID
			}
		}
		if _, err := m.Play(v.Current, id, ""); err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("match did not end")
}

func dial(t *testing.T, ts *httptest.Server, id string) (*websocket.Conn, context.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	c, _, err := websocket.Dial(ctx, "ws"+ts.URL[4:]+"/ws/matches/"+id, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.CloseNow() })
	return c, ctx
}

func readMsg(t *testing.T, ctx context.Context, c *websocket.Conn) map[string]json.RawMessage {
	_, b, err := c.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func msgType(m map[string]json.RawMessage) string {
	var s string
	json.Unmarshal(m["type"], &s)
	return s
}

func TestDecksEndpoint(t *testing.T) {
	_, ts, _ := newTestServer(t)
	resp, err := http.Get(ts.URL + "/api/decks")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out []map[string]string
	json.NewDecoder(resp.Body).Decode(&out)
	if len(out) != 2 || out[0]["key"] != "aggro" || out[1]["key"] != "balanced" || out[1]["name"] != "Balanced" {
		t.Fatalf("decks = %v", out)
	}
}

func TestCreateMatchStartsAgent(t *testing.T) {
	s, ts, l := newTestServer(t)
	code, id := createMatch(t, ts)
	if code != 200 || id == "" {
		t.Fatalf("code=%d id=%q", code, id)
	}
	if n, _ := l.counts(); n != 1 {
		t.Fatalf("starts = %d", n)
	}
	if s.Match(id) == nil {
		t.Fatal("Match(id) nil")
	}
}

func TestCreateMatchConflict(t *testing.T) {
	_, ts, _ := newTestServer(t)
	createMatch(t, ts)
	if code, _ := createMatch(t, ts); code != http.StatusConflict {
		t.Fatalf("code = %d", code)
	}
}

// Ruling R15: force replaces an unfinished match, stopping its agent first.
func TestCreateMatchForceReplacesUnfinished(t *testing.T) {
	s, ts, l := newTestServer(t)
	_, old := createMatch(t, ts)
	code, id, _ := postMatch(t, ts, `{"human_deck":"balanced","agent_deck":"aggro","force":false}`)
	if code != http.StatusConflict || id != "" {
		t.Fatalf("without force: code=%d id=%q", code, id)
	}
	if len(l.stopped()) != 0 {
		t.Fatal("Stop called without force")
	}
	code, id, _ = postMatch(t, ts, `{"human_deck":"balanced","agent_deck":"aggro","force":true}`)
	if code != 200 || id == "" || id == old {
		t.Fatalf("with force: code=%d id=%q old=%q", code, id, old)
	}
	if st := l.stopped(); len(st) != 1 || st[0] != s.Match(old) {
		t.Fatalf("stops = %v", st)
	}
	if n, _ := l.counts(); n != 2 {
		t.Fatalf("starts = %d", n)
	}
}

func TestCreateMatchAfterGameOver(t *testing.T) {
	s, ts, l := newTestServer(t)
	_, old := createMatch(t, ts)
	finish(t, s.Match(old))
	if code, _ := createMatch(t, ts); code != 200 {
		t.Fatalf("code = %d", code)
	}
	if len(l.stopped()) != 0 {
		t.Fatal("Stop called for a finished, idle match")
	}
}

// A finished match whose review still runs blocks a new one unless forced.
func TestCreateMatchWhileReviewRuns(t *testing.T) {
	s, ts, l := newTestServer(t)
	_, old := createMatch(t, ts)
	m := s.Match(old)
	finish(t, m)
	l.setBusy(m)
	code, _, msg := postMatch(t, ts, `{"human_deck":"balanced","agent_deck":"aggro"}`)
	if code != http.StatusConflict || msg != "review đang chạy" {
		t.Fatalf("code=%d msg=%q", code, msg)
	}
	code, id, _ := postMatch(t, ts, `{"human_deck":"balanced","agent_deck":"aggro","force":true}`)
	if code != 200 || id == "" {
		t.Fatalf("force: code=%d", code)
	}
	if st := l.stopped(); len(st) != 1 || st[0] != m {
		t.Fatalf("stops = %v", st)
	}
}

func TestWSSnapshotOnConnect(t *testing.T) {
	_, ts, _ := newTestServer(t)
	_, id := createMatch(t, ts)
	c, ctx := dial(t, ts, id)
	m := readMsg(t, ctx, c)
	if msgType(m) != "snapshot" {
		t.Fatalf("type = %s", msgType(m))
	}
	var v engine.PlayerView
	json.Unmarshal(m["view"], &v)
	if len(v.Me.Hand) != 3 {
		t.Fatalf("hand = %d", len(v.Me.Hand))
	}
	var legal []engine.Action
	json.Unmarshal(m["legal"], &legal)
	if len(legal) == 0 {
		t.Fatal("no legal actions for human who moves first")
	}
}

func TestWSPlayUpdatesState(t *testing.T) {
	_, ts, _ := newTestServer(t)
	_, id := createMatch(t, ts)
	c, ctx := dial(t, ts, id)
	readMsg(t, ctx, c)
	c.Write(ctx, websocket.MessageText, []byte(`{"type":"play","action_id":"end_turn"}`))
	m := readMsg(t, ctx, c)
	if msgType(m) != "entries" {
		t.Fatalf("type = %s", msgType(m))
	}
	m = readMsg(t, ctx, c)
	if msgType(m) != "state" {
		t.Fatalf("type = %s", msgType(m))
	}
	var v engine.PlayerView
	json.Unmarshal(m["view"], &v)
	if v.Current != 1 {
		t.Fatalf("current = %d", v.Current)
	}
}

func TestWSIllegalPlayReturnsError(t *testing.T) {
	_, ts, _ := newTestServer(t)
	_, id := createMatch(t, ts)
	c, ctx := dial(t, ts, id)
	readMsg(t, ctx, c)
	c.Write(ctx, websocket.MessageText, []byte(`{"type":"play","action_id":"xxx"}`))
	if got := msgType(readMsg(t, ctx, c)); got != "error" {
		t.Fatalf("type = %s", got)
	}
	if got := msgType(readMsg(t, ctx, c)); got != "state" {
		t.Fatalf("type = %s", got)
	}
}

func TestWSReconnectGetsBacklog(t *testing.T) {
	s, ts, _ := newTestServer(t)
	_, id := createMatch(t, ts)
	m := s.Match(id)
	m.PublishAgent("agent", map[string]string{"kind": "text", "text": "a"})
	m.PublishAgent("agent", map[string]string{"kind": "text", "text": "b"})
	m.PublishAgent("agent_status", map[string]string{"state": "running"})
	c, ctx := dial(t, ts, id)
	snap := readMsg(t, ctx, c)
	var agent []json.RawMessage
	json.Unmarshal(snap["agent"], &agent)
	if len(agent) != 2 {
		t.Fatalf("agent backlog = %d", len(agent))
	}
	if !bytes.Contains(snap["agent_status"], []byte("running")) {
		t.Fatalf("agent_status = %s", snap["agent_status"])
	}
}

func TestWSAgentLiveAndRestart(t *testing.T) {
	s, ts, l := newTestServer(t)
	_, id := createMatch(t, ts)
	c, ctx := dial(t, ts, id)
	readMsg(t, ctx, c)
	s.Match(id).PublishAgent("agent", map[string]string{"kind": "text"})
	if got := msgType(readMsg(t, ctx, c)); got != "agent" {
		t.Fatalf("type = %s", got)
	}
	c.Write(ctx, websocket.MessageText, []byte(`{"type":"restart_agent"}`))
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, r := l.counts(); r == 1 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("Restart not called")
}

func TestStaticIndex(t *testing.T) {
	_, ts, _ := newTestServer(t)
	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("code = %d", resp.StatusCode)
	}
}

func TestMCPMount(t *testing.T) {
	s, ts, _ := newTestServer(t)
	_ = ts
	s.SetMCPHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	ts2 := httptest.NewServer(s.Handler())
	defer ts2.Close()
	resp, err := http.Get(ts2.URL + "/mcp/x")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 204 {
		t.Fatalf("code = %d", resp.StatusCode)
	}
}

func TestCreateMatchRejectsNonJSON(t *testing.T) {
	_, ts, l := newTestServer(t)
	resp, err := http.Post(ts.URL+"/api/matches", "text/plain", bytes.NewBufferString(`{"human_deck":"balanced","agent_deck":"aggro"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("code = %d", resp.StatusCode)
	}
	if n, _ := l.counts(); n != 0 {
		t.Fatalf("starts = %d", n)
	}
}

func TestCreateMatchRejectsOversizedBody(t *testing.T) {
	_, ts, l := newTestServer(t)
	// Valid JSON with known decks: without the body cap this would start a match.
	body := `{"human_deck":"balanced","agent_deck":"aggro","pad":"` + strings.Repeat("x", maxCreateBody) + `"}`
	code, id, _ := postMatch(t, ts, body)
	if code != http.StatusRequestEntityTooLarge || id != "" {
		t.Fatalf("code = %d id = %q", code, id)
	}
	if n, _ := l.counts(); n != 0 {
		t.Fatalf("starts = %d", n)
	}
}

func TestWSRejectsForeignOrigin(t *testing.T) {
	_, ts, _ := newTestServer(t)
	_, id := createMatch(t, ts)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, _, err := websocket.Dial(ctx, "ws"+ts.URL[4:]+"/ws/matches/"+id, &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": {"http://evil.example"}},
	})
	if err == nil {
		c.CloseNow()
		t.Fatal("foreign origin accepted")
	}
}

func TestHostAllowList(t *testing.T) {
	_, ts, _ := newTestServer(t)
	for host, want := range map[string]int{
		"evil.example":    403,
		"evil.example:80": 403,
		"localhost:8080":  200,
		"127.0.0.1:9":     200,
		"[::1]:8080":      200,
		"[::1]":           200,
	} {
		req, _ := http.NewRequest("GET", ts.URL+"/api/decks", nil)
		req.Host = host
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Errorf("Host %q: code %d want %d", host, resp.StatusCode, want)
		}
	}
	// httptest's own 127.0.0.1 host passes
	resp, err := http.Get(ts.URL + "/api/decks")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("default host code %d", resp.StatusCode)
	}
}
