package cards

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadPoolOK(t *testing.T) {
	p, err := LoadPool("testdata/ok")
	if err != nil {
		t.Fatal(err)
	}
	if len(p) != 2 || p["a"].ATK != 2 || p["a"].DEF != 1 || p["b"].ATK != 3 || p["b"].DEF != 4 {
		t.Fatalf("bad pool %+v", p)
	}
}

func TestLoadPoolDuplicateID(t *testing.T) {
	_, err := LoadPool("testdata/dup")
	if err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("err=%v", err)
	}
}

func TestLoadPoolStatOutOfRange(t *testing.T) {
	_, err := LoadPool("testdata/range")
	if err == nil || !strings.Contains(err.Error(), "big") {
		t.Fatalf("err=%v", err)
	}
}

func decksFrom(t *testing.T, file string) error {
	t.Helper()
	pool, err := LoadPool("testdata/ok")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	b, err := os.ReadFile(filepath.Join("testdata/decks", file))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, file), b, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = LoadDecks(dir, pool)
	return err
}

func TestLoadDeckUnknownCard(t *testing.T) {
	err := decksFrom(t, "unknown.yaml")
	if err == nil || !strings.Contains(err.Error(), "ghost") {
		t.Fatalf("err=%v", err)
	}
}

func TestLoadDeckWrongSize(t *testing.T) {
	err := decksFrom(t, "size.yaml")
	if err == nil || !strings.Contains(err.Error(), "30") {
		t.Fatalf("err=%v", err)
	}
}

func TestShippedDataLoads(t *testing.T) {
	pool, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	if len(pool) != 20 {
		t.Fatalf("pool=%d", len(pool))
	}
	decks, err := LoadDecks("../../data/decks", pool)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"balanced", "aggro"} {
		d, ok := decks[k]
		if !ok || len(d.Cards) != 30 {
			t.Fatalf("deck %s: %v", k, d)
		}
	}
}

func TestLoadImages(t *testing.T) {
	dir := t.TempDir()
	yml := "- {id: wolf, name: Wolf, atk: 3, def: 2, image: wolf.webp}\n- {id: grunt, name: Grunt, atk: 1, def: 1}\n"
	if err := os.WriteFile(filepath.Join(dir, "a.yaml"), []byte(yml), 0o644); err != nil {
		t.Fatal(err)
	}
	imgs, err := LoadImages(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(imgs) != 1 || imgs["wolf"] != "wolf.webp" {
		t.Fatalf("imgs = %v", imgs)
	}
}
