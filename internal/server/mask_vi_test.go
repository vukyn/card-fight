package server

import (
	"path/filepath"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
)

// TestMatchMasksVietnameseName pins that a created match hides a hidden card's Vietnamese name
// as well as its English one (AGT-017): the server hands its meta's name_vi table to the match.
func TestMatchMasksVietnameseName(t *testing.T) {
	pool, decks := testDecks()
	seed := humanFirstSeed(t)
	meta := map[string]cards.CardMeta{"grunt": {NameVI: "Lính Gác"}}
	s := New(Config{RunsDir: filepath.Join(t.TempDir(), "runs"), Seed: func() int64 { return seed }, UI: fakeUI(), Meta: meta}, pool, decks, &fakeLauncher{})
	ts := serve(t, s)
	t.Cleanup(s.Close)
	code, id := createMatch(t, ts)
	if code != 201 && code != 200 {
		t.Fatalf("create status %d", code)
	}
	s.mu.Lock()
	m := s.matches[id]
	s.mu.Unlock()
	if m == nil {
		t.Fatal("match not found")
	}
	startMatch(t, m) // hands are dealt once the opening order is chosen
	if got, want := m.MaskHidden("Úp Lính Gác"), "Úp "+"[lá ẩn]"; got != want {
		t.Fatalf("MaskHidden = %q, want %q", got, want)
	}
}
