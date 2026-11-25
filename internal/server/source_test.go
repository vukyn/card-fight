package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

const (
	testScriptBody = "function on_graveyard(ctx)\n  ctx.draw(ctx.owner, 1)\nend\n"
	testArtBody    = "# goblin_scout\n\n```\nprompt text\n```\n"
)

// sourceServer wires a card with a script and record, a card with neither,
// a card whose script file is missing, and a token with a record.
func sourceServer(t *testing.T) (*httptest.Server, string, string) {
	t.Helper()
	effectsDir, artDir := t.TempDir(), t.TempDir()
	write := func(dir, name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(effectsDir, "goblin_scout.lua", testScriptBody)
	write(artDir, "goblin_scout.md", testArtBody)
	write(artDir, "pup_token.md", "# pup\n")
	write(effectsDir, "big.lua", strings.Repeat("x", maxSourceBytes+1))
	write(artDir, "big.md", strings.Repeat("x", maxSourceBytes+1))
	if err := os.Mkdir(filepath.Join(artDir, "dir.md"), 0o750); err != nil {
		t.Fatal(err)
	}
	pool := map[string]engine.Card{}
	meta := map[string]cards.CardMeta{}
	for id, script := range map[string]string{"goblin_scout": "goblin_scout.lua", "plain": "", "ghost": "ghost.lua", "big": "big.lua", "dir": ""} {
		pool[id] = engine.Card{ID: id, Name: id}
		m := bas(1, "common", cards.Printing{Style: "normal"})
		if script != "" {
			m.Effects = &cards.EffectsMeta{Script: script, Triggers: []string{"graveyard"}}
		}
		meta[id] = m
	}
	tokens := map[string]cards.Token{"pup_token": {ID: "pup_token", Name: "Pup"}}
	s := New(Config{RunsDir: t.TempDir(), EffectsDir: effectsDir, ArtDir: artDir, Meta: meta, Tokens: tokens}, pool, map[string]cards.Deck{}, &fakeLauncher{})
	ts := serve(t, s)
	t.Cleanup(s.Close)
	return ts, effectsDir, artDir
}

func getBody(t *testing.T, ts *httptest.Server, path string) (*http.Response, string) {
	t.Helper()
	resp, err := ts.Client().Get(ts.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

func TestCardScriptServed(t *testing.T) {
	ts, _, _ := sourceServer(t)
	resp, body := getBody(t, ts, "/api/cards/goblin_scout/script")
	if resp.StatusCode != 200 || body != testScriptBody {
		t.Fatalf("status %d body %q", resp.StatusCode, body)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/plain; charset=utf-8" {
		t.Fatalf("content-type %q", ct)
	}
	if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("missing nosniff")
	}
}

func TestCardArtServed(t *testing.T) {
	ts, _, _ := sourceServer(t)
	for id, want := range map[string]string{"goblin_scout": testArtBody, "pup_token": "# pup\n"} {
		resp, body := getBody(t, ts, "/api/cards/"+id+"/art")
		if resp.StatusCode != 200 || body != want {
			t.Fatalf("%s: status %d body %q", id, resp.StatusCode, body)
		}
		if ct := resp.Header.Get("Content-Type"); ct != "text/plain; charset=utf-8" {
			t.Fatalf("%s: content-type %q", id, ct)
		}
	}
}

func TestCardSourceNotFound(t *testing.T) {
	ts, _, _ := sourceServer(t)
	for _, p := range []string{
		"/api/cards/nope/script", "/api/cards/nope/art",
		"/api/cards/plain/script", "/api/cards/plain/art",
		"/api/cards/ghost/script", "/api/cards/pup_token/script",
		"/api/cards/..%2Fx/script", "/api/cards/..%2Fx/art",
		"/api/cards/a%2Fb/script", "/api/cards/a%2Fb/art",
		"/api/cards/big/script", "/api/cards/big/art", "/api/cards/dir/art",
	} {
		resp, body := getBody(t, ts, p)
		var out map[string]string
		if resp.StatusCode != 404 || json.Unmarshal([]byte(body), &out) != nil || out["error"] == "" {
			t.Fatalf("%s: status %d body %q", p, resp.StatusCode, body)
		}
		if !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
			t.Fatalf("%s: content-type %q", p, resp.Header.Get("Content-Type"))
		}
	}
}

func TestCardSourceDirsUnset(t *testing.T) {
	pool := map[string]engine.Card{"goblin_scout": {ID: "goblin_scout", Name: "G"}}
	m := bas(1, "common", cards.Printing{Style: "normal"})
	m.Effects = &cards.EffectsMeta{Script: "goblin_scout.lua", Triggers: []string{"graveyard"}}
	s := New(Config{RunsDir: t.TempDir(), Meta: map[string]cards.CardMeta{"goblin_scout": m}}, pool, map[string]cards.Deck{}, &fakeLauncher{})
	ts := serve(t, s)
	t.Cleanup(s.Close)
	for _, p := range []string{"/api/cards/goblin_scout/script", "/api/cards/goblin_scout/art"} {
		if resp, _ := getBody(t, ts, p); resp.StatusCode != 404 {
			t.Fatalf("%s: status %d", p, resp.StatusCode)
		}
	}
}

func TestCardSourceNeedsSession(t *testing.T) {
	_, ts, c := authServer(t)
	for _, p := range []string{"/api/cards/goblin_scout/script", "/api/cards/goblin_scout/art"} {
		resp, err := c.Get(ts.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != 401 {
			t.Fatalf("%s: status %d", p, resp.StatusCode)
		}
	}
}
