package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/uptrace/bun"

	"github.com/vukyn/card-fight/internal/auth"
	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/collection"
	"github.com/vukyn/card-fight/internal/decks"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/store"
)

// deckEnv is a server with account decks, two logged-in accounts and a pool of
// ten "m0".."m9" cards (normal + foil) beside the shipped grunt decks.
type deckEnv struct {
	db         *bun.DB
	s          *Server
	ts         *httptest.Server
	alice, bob *http.Client
	aliceID    int64
	bobID      int64
}

func deckServer(t *testing.T) deckEnv {
	t.Helper()
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	pool, shipped := testDecks()
	meta := map[string]cards.CardMeta{"grunt": {Printings: []cards.Printing{{Style: "normal"}}}}
	for i := range 10 {
		id := fmt.Sprintf("m%d", i)
		pool[id] = engine.Card{ID: id, Name: fmt.Sprintf("Mine %d", i), ATK: 1, DEF: 1, Printing: "normal"}
		meta[id] = cards.CardMeta{Printings: []cards.Printing{{Style: "normal"}, {Style: "foil"}}}
	}
	authSvc := auth.New(db)
	col := collection.New(db)
	cfg := Config{RunsDir: filepath.Join(t.TempDir(), "runs"), UI: fakeUI(), Auth: authSvc, Collection: col,
		Decks: decks.New(db, pool, meta, cards.Limits{}, col)}
	s := New(cfg, pool, shipped, &fakeLauncher{})
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	t.Cleanup(s.Close)
	env := deckEnv{db: db, s: s, ts: ts}
	login := func(name string) (*http.Client, int64) {
		user, token, err := authSvc.Register(context.Background(), name, fixturePassword)
		if err != nil {
			t.Fatal(err)
		}
		jar, _ := cookiejar.New(nil)
		u, _ := url.Parse(ts.URL)
		jar.SetCookies(u, []*http.Cookie{{Name: sessionCookie, Value: token, Path: "/"}})
		return &http.Client{Jar: jar}, user.ID
	}
	env.alice, env.aliceID = login("alice")
	env.bob, env.bobID = login("bobby")
	for _, id := range []int64{env.aliceID, env.bobID} {
		for i := range 10 {
			env.own(t, id, fmt.Sprintf("m%d", i), "normal", 3)
		}
	}
	return env
}

func (e deckEnv) own(t *testing.T, userID int64, cardID, printing string, count int) {
	t.Helper()
	if _, err := e.db.ExecContext(context.Background(),
		`INSERT INTO collection (user_id, card_id, printing, count) VALUES (?, ?, ?, ?)
		ON CONFLICT (user_id, card_id, printing) DO UPDATE SET count = excluded.count`,
		userID, cardID, printing, count); err != nil {
		t.Fatal(err)
	}
}

// legalDeckJSON is three normal copies of m0..m9 under name.
func legalDeckJSON(name string) string {
	var lines []string
	for i := range 10 {
		lines = append(lines, fmt.Sprintf(`{"card_id":"m%d","printing":"normal","count":3}`, i))
	}
	return fmt.Sprintf(`{"name":%q,"cards":[%s]}`, name, strings.Join(lines, ","))
}

func deckDo(t *testing.T, c *http.Client, method, u, contentType, body string) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, u, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, out
}

func errorOf(t *testing.T, body []byte) string {
	t.Helper()
	var out struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("body %q: %v", body, err)
	}
	return out.Error
}

func (e deckEnv) create(t *testing.T, c *http.Client, name string) int64 {
	t.Helper()
	code, body := deckDo(t, c, http.MethodPost, e.ts.URL+"/api/my-decks", "application/json", legalDeckJSON(name))
	if code != http.StatusCreated {
		t.Fatalf("create %q = %d %s", name, code, body)
	}
	var out struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(body, &out); err != nil || out.ID <= 0 {
		t.Fatalf("create body %s: %v", body, err)
	}
	return out.ID
}

func TestMyDecksCRUD(t *testing.T) {
	e := deckServer(t)
	base := e.ts.URL + "/api/my-decks"

	code, body := deckDo(t, e.alice, http.MethodGet, base, "", "")
	if code != http.StatusOK || strings.TrimSpace(string(body)) != "[]" {
		t.Fatalf("empty list = %d %s, want 200 []", code, body)
	}
	id := e.create(t, e.alice, "Goblin")

	code, body = deckDo(t, e.alice, http.MethodGet, base, "", "")
	var list []struct {
		ID        int64  `json:"id"`
		Name      string `json:"name"`
		UpdatedAt string `json:"updated_at"`
		Size      int    `json:"size"`
	}
	if err := json.Unmarshal(body, &list); err != nil || code != http.StatusOK {
		t.Fatalf("list = %d %s: %v", code, body, err)
	}
	if len(list) != 1 || list[0].ID != id || list[0].Name != "Goblin" || list[0].Size != 30 || list[0].UpdatedAt == "" {
		t.Fatalf("list = %+v", list)
	}

	code, body = deckDo(t, e.alice, http.MethodGet, fmt.Sprintf("%s/%d", base, id), "", "")
	var detail struct {
		ID    int64  `json:"id"`
		Name  string `json:"name"`
		Cards []struct {
			CardID   string `json:"card_id"`
			Printing string `json:"printing"`
			Count    int    `json:"count"`
		} `json:"cards"`
	}
	if err := json.Unmarshal(body, &detail); err != nil || code != http.StatusOK {
		t.Fatalf("get = %d %s: %v", code, body, err)
	}
	if detail.ID != id || detail.Name != "Goblin" || len(detail.Cards) != 10 || detail.Cards[0].CardID != "m0" ||
		detail.Cards[0].Printing != "normal" || detail.Cards[0].Count != 3 {
		t.Fatalf("detail = %+v", detail)
	}

	code, body = deckDo(t, e.alice, http.MethodPut, fmt.Sprintf("%s/%d", base, id), "application/json", legalDeckJSON("Rồng"))
	if code != http.StatusOK || !strings.Contains(string(body), fmt.Sprintf(`"id":%d`, id)) {
		t.Fatalf("put = %d %s", code, body)
	}
	_, body = deckDo(t, e.alice, http.MethodGet, fmt.Sprintf("%s/%d", base, id), "", "")
	if !strings.Contains(string(body), `"name":"Rồng"`) {
		t.Fatalf("after rename get = %s", body)
	}

	code, body = deckDo(t, e.alice, http.MethodDelete, fmt.Sprintf("%s/%d", base, id), "application/json", "")
	if code != http.StatusNoContent {
		t.Fatalf("delete = %d %s", code, body)
	}
	code, body = deckDo(t, e.alice, http.MethodGet, fmt.Sprintf("%s/%d", base, id), "", "")
	if code != http.StatusNotFound || errorOf(t, body) != "Không tìm thấy deck" {
		t.Fatalf("get after delete = %d %s", code, body)
	}
}

func TestMyDecksErrors(t *testing.T) {
	e := deckServer(t)
	base := e.ts.URL + "/api/my-decks"
	e.create(t, e.alice, "Goblin")

	cases := []struct {
		name, body string
		code       int
		msg        string
	}{
		{"duplicate name", legalDeckJSON(" Goblin "), http.StatusConflict, "Tên deck đã có"},
		{"blank name", legalDeckJSON("  "), http.StatusBadRequest, "Tên deck 1–40 ký tự"},
		{"long name", legalDeckJSON(strings.Repeat("a", 41)), http.StatusBadRequest, "Tên deck 1–40 ký tự"},
		{"short deck", `{"name":"Short","cards":[{"card_id":"m0","printing":"normal","count":3}]}`, http.StatusBadRequest, "Deck cần ít nhất 20 lá (đang có 3)"},
		{"not owned", strings.Replace(legalDeckJSON("Foil"), `"m0","printing":"normal"`, `"m0","printing":"foil"`, 1),
			http.StatusBadRequest, "Mine 0 (Foil): bạn chỉ có 0 bản"},
		{"unknown field", `{"name":"X","cards":[],"extra":1}`, http.StatusBadRequest, "bad json"},
		{"unknown line field", `{"name":"X","cards":[{"card_id":"m0","count":3,"x":1}]}`, http.StatusBadRequest, "bad json"},
		{"bad json", `{`, http.StatusBadRequest, "bad json"},
		{"too many lines", `{"name":"X","cards":[` + strings.Repeat(`{"card_id":"m0","count":1},`, maxDeckLines) + `{"card_id":"m0","count":1}]}`,
			http.StatusBadRequest, "too many cards"},
	}
	for _, tc := range cases {
		code, body := deckDo(t, e.alice, http.MethodPost, base, "application/json", tc.body)
		if code != tc.code || errorOf(t, body) != tc.msg {
			t.Errorf("%s: = %d %s, want %d %q", tc.name, code, body, tc.code, tc.msg)
		}
	}
	for _, path := range []string{"/0", "/-1", "/abc", "/1.5", "/99999999999999999999"} {
		code, body := deckDo(t, e.alice, http.MethodGet, base+path, "", "")
		if code != http.StatusNotFound || errorOf(t, body) != "Không tìm thấy deck" {
			t.Errorf("GET %s = %d %s, want 404", path, code, body)
		}
	}
}

func TestMyDecksGuards(t *testing.T) {
	e := deckServer(t)
	base := e.ts.URL + "/api/my-decks"
	id := e.create(t, e.alice, "Goblin")
	one := fmt.Sprintf("%s/%d", base, id)
	huge := `{"name":"` + strings.Repeat("a", maxCreateBody) + `"}`
	for _, rq := range []struct{ method, url string }{
		{http.MethodPost, base}, {http.MethodPut, one}, {http.MethodDelete, one},
	} {
		for _, ct := range []string{"", "text/plain", "application/x-www-form-urlencoded"} {
			if code, body := deckDo(t, e.alice, rq.method, rq.url, ct, legalDeckJSON("Other")); code != http.StatusUnsupportedMediaType {
				t.Errorf("%s %q = %d %s, want 415", rq.method, ct, code, body)
			}
		}
		if code, body := deckDo(t, e.alice, rq.method, rq.url, "application/json", huge); code != http.StatusRequestEntityTooLarge {
			t.Errorf("%s huge = %d %s, want 413", rq.method, code, body)
		}
	}
	// Nothing above changed the deck.
	if code, _ := deckDo(t, e.alice, http.MethodGet, one, "", ""); code != http.StatusOK {
		t.Fatalf("deck gone after guarded requests: %d", code)
	}
	// Logged out: 401.
	if code, _ := deckDo(t, http.DefaultClient, http.MethodGet, base, "", ""); code != http.StatusUnauthorized {
		t.Fatalf("anonymous list = %d, want 401", code)
	}
}

func TestMyDecksOtherAccount(t *testing.T) {
	e := deckServer(t)
	id := e.create(t, e.alice, "Goblin")
	one := fmt.Sprintf("%s/api/my-decks/%d", e.ts.URL, id)
	for _, rq := range []struct{ method, ct, body string }{
		{http.MethodGet, "", ""},
		{http.MethodPut, "application/json", legalDeckJSON("Mine now")},
		{http.MethodDelete, "application/json", ""},
	} {
		code, body := deckDo(t, e.bob, rq.method, one, rq.ct, rq.body)
		if code != http.StatusNotFound || errorOf(t, body) != "Không tìm thấy deck" {
			t.Errorf("bob %s = %d %s, want 404", rq.method, code, body)
		}
	}
	if _, body := deckDo(t, e.bob, http.MethodGet, e.ts.URL+"/api/my-decks", "", ""); strings.TrimSpace(string(body)) != "[]" {
		t.Fatalf("bob's list = %s, want []", body)
	}
	_, body := deckDo(t, e.alice, http.MethodGet, one, "", "")
	if !strings.Contains(string(body), `"name":"Goblin"`) {
		t.Fatalf("alice's deck changed: %s", body)
	}
}

type deckItem struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	Mine bool   `json:"mine"`
}

func listDecks(t *testing.T, c *http.Client, ts *httptest.Server) []deckItem {
	t.Helper()
	code, body := deckDo(t, c, http.MethodGet, ts.URL+"/api/decks", "", "")
	var out []deckItem
	if err := json.Unmarshal(body, &out); err != nil || code != http.StatusOK {
		t.Fatalf("/api/decks = %d %s: %v", code, body, err)
	}
	return out
}

func TestDecksListsOwnDecks(t *testing.T) {
	e := deckServer(t)
	zeta := e.create(t, e.alice, "Zeta")
	alpha := e.create(t, e.alice, "Alpha")
	want := []deckItem{
		{Key: "aggro", Name: "Aggro"},
		{Key: "balanced", Name: "Balanced"},
		{Key: fmt.Sprintf("my:%d", alpha), Name: "Alpha", Mine: true},
		{Key: fmt.Sprintf("my:%d", zeta), Name: "Zeta", Mine: true},
	}
	if got := listDecks(t, e.alice, e.ts); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("alice /api/decks = %+v, want %+v", got, want)
	}
	if got := listDecks(t, e.bob, e.ts); fmt.Sprint(got) != fmt.Sprint(want[:2]) {
		t.Fatalf("bob /api/decks = %+v, want shipped only", got)
	}
	// "mine" is omitted on shipped decks.
	_, body := deckDo(t, e.alice, http.MethodGet, e.ts.URL+"/api/decks", "", "")
	if !strings.HasPrefix(string(body), `[{"key":"aggro","name":"Aggro"},`) {
		t.Fatalf("shipped item shape: %s", body)
	}
}

func postMatchAs(t *testing.T, c *http.Client, ts *httptest.Server, body string) (int, string, string) {
	t.Helper()
	resp, err := c.Post(ts.URL+"/api/matches", "application/json", bytes.NewBufferString(body))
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

func TestMatchWithOwnDeck(t *testing.T) {
	e := deckServer(t)
	id := e.create(t, e.alice, "Goblin")
	code, matchID, msg := postMatchAs(t, e.alice, e.ts, fmt.Sprintf(`{"human_deck":"my:%d","agent_deck":"aggro"}`, id))
	if code != http.StatusOK {
		t.Fatalf("start with own deck = %d %q", code, msg)
	}
	m := e.s.Match(matchID)
	startMatch(t, m)
	human, _ := m.View(humanSeat)
	if len(human.Me.Hand) == 0 {
		t.Fatal("human hand empty")
	}
	for _, c := range human.Me.Hand {
		if !strings.HasPrefix(c.ID, "m") {
			t.Fatalf("human hand holds %q, want only the saved deck's m* cards", c.ID)
		}
	}
	agent, _ := m.View(agentSeat)
	for _, c := range agent.Me.Hand {
		if c.ID != "grunt" {
			t.Fatalf("agent hand holds %q, want the shipped grunt deck", c.ID)
		}
	}
}

func TestMatchOwnDeckRefused(t *testing.T) {
	e := deckServer(t)
	id := e.create(t, e.alice, "Goblin")
	key := fmt.Sprintf("my:%d", id)
	cases := []struct {
		name   string
		client *http.Client
		body   string
		msg    string
	}{
		{"another account's deck", e.bob, fmt.Sprintf(`{"human_deck":%q,"agent_deck":"aggro"}`, key), "unknown deck"},
		{"agent seat", e.alice, fmt.Sprintf(`{"human_deck":"balanced","agent_deck":%q}`, key), "unknown deck"},
		{"unknown id", e.alice, `{"human_deck":"my:999","agent_deck":"aggro"}`, "unknown deck"},
		{"bad id", e.alice, `{"human_deck":"my:abc","agent_deck":"aggro"}`, "unknown deck"},
	}
	for _, tc := range cases {
		if code, _, msg := postMatchAs(t, tc.client, e.ts, tc.body); code != http.StatusBadRequest || msg != tc.msg {
			t.Errorf("%s: = %d %q, want 400 %q", tc.name, code, msg, tc.msg)
		}
	}
	// The account no longer owns enough copies: match start re-checks ownership.
	e.own(t, e.aliceID, "m3", "normal", 1)
	code, _, msg := postMatchAs(t, e.alice, e.ts, fmt.Sprintf(`{"human_deck":%q,"agent_deck":"aggro"}`, key))
	if code != http.StatusBadRequest || msg != "Mine 3 (Thường): bạn chỉ có 1 bản" {
		t.Fatalf("start with an unowned deck = %d %q", code, msg)
	}
}

// Without Config.Decks the routes are absent and my: keys are unknown.
func TestNoDecksService(t *testing.T) {
	_, ts, _ := newTestServer(t)
	if code, _ := deckDo(t, ts.Client(), http.MethodGet, ts.URL+"/api/my-decks", "", ""); code != http.StatusNotFound {
		t.Fatalf("/api/my-decks without service = %d, want 404", code)
	}
	if code, _, msg := postMatch(t, ts, `{"human_deck":"my:1","agent_deck":"aggro"}`); code != http.StatusBadRequest || msg != "unknown deck" {
		t.Fatalf("my: key without service = %d %q", code, msg)
	}
}

func TestDecksServeNameEN(t *testing.T) {
	e := deckServer(t)
	e.s.decks["aggro"] = cards.Deck{Name: "Aggro", NameEN: "Aggro EN", Cards: e.s.decks["aggro"].Cards}
	mine := e.create(t, e.alice, "Zeta")
	_, body := deckDo(t, e.alice, http.MethodGet, e.ts.URL+"/api/decks", "", "")
	var raw []map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		t.Fatal(err)
	}
	for _, it := range raw {
		switch it["key"] {
		case "aggro":
			if it["name"] != "Aggro" || it["name_en"] != "Aggro EN" {
				t.Fatalf("aggro = %v", it)
			}
		case "balanced":
			if _, has := it["name_en"]; has {
				t.Fatalf("deck without name_en carries the key: %v", it)
			}
		case fmt.Sprintf("my:%d", mine):
			if _, has := it["name_en"]; has {
				t.Fatalf("my: deck carries name_en: %v", it)
			}
		}
	}
}
