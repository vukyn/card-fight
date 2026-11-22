package shop

import (
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
)

// fixtureMeta: series FIX with one card per rarity except where a test removes it.
// c1 has two special printings, c2 only normal, the others one special.
func fixtureMeta() map[string]cards.CardMeta {
	s := cards.Series{Code: "FIX", Name: "Fixture"}
	pr := func(styles ...string) []cards.Printing {
		out := []cards.Printing{}
		for _, st := range styles {
			out = append(out, cards.Printing{Style: st})
		}
		return out
	}
	return map[string]cards.CardMeta{
		"c1": {Series: s, No: 1, Rarity: "common", Printings: pr("normal", "foil", "fullart")},
		"c2": {Series: s, No: 2, Rarity: "common", Printings: pr("normal")},
		"r1": {Series: s, No: 3, Rarity: "rare", Printings: pr("normal", "foil")},
		"r2": {Series: s, No: 4, Rarity: "rare", Printings: pr("normal")},
		"e1": {Series: s, No: 5, Rarity: "epic", Printings: pr("normal", "foil")},
		"l1": {Series: s, No: 6, Rarity: "legendary", Printings: pr("normal", "manga")},
	}
}

func writePack(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "p.yaml"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

const validBody = `id: fix
name: Fixture
series: FIX
size: 5
slots:
  - count: 4
    rarity: { common: 60, rare: 28, epic: 10, legendary: 2 }
  - count: 1
    rarity: { rare: 75, epic: 20, legendary: 5 }
printing:
  special: 5
`

func mustLoad(t *testing.T) *Catalog {
	t.Helper()
	c, err := LoadPacks(filepath.Join("testdata"), fixtureMeta())
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func wantLoadErr(t *testing.T, body, contains string, meta map[string]cards.CardMeta) {
	t.Helper()
	_, err := LoadPacks(writePack(t, body), meta)
	if err == nil {
		t.Fatalf("want an error containing %q, got none", contains)
	}
	if !strings.Contains(err.Error(), contains) || !strings.Contains(err.Error(), "p.yaml") {
		t.Fatalf("error %q should name the file and contain %q", err, contains)
	}
}

func TestLoadBasBooster(t *testing.T) {
	_, meta, _, err := cards.LoadPool(filepath.Join("..", "..", "data", "cards"))
	if err != nil {
		t.Fatal(err)
	}
	c, err := LoadPacks(filepath.Join("..", "..", "data", "packs"), meta)
	if err != nil {
		t.Fatal(err)
	}
	packs := c.Packs()
	if len(packs) != 1 {
		t.Fatalf("want 1 pack, got %d", len(packs))
	}
	p := packs[0]
	if p.ID != "bas_booster" || p.Name != "Gói Cơ bản" || p.Series != "BAS" || p.SeriesName != "Cơ bản" ||
		p.Size != 5 || p.Special != 5 || p.Image != "" {
		t.Fatalf("pack = %+v", p)
	}
	if len(p.Slots) != 2 || p.Slots[0].Count != 4 || p.Slots[1].Count != 1 {
		t.Fatalf("slots = %+v", p.Slots)
	}
	want0 := map[string]int{"common": 60, "rare": 28, "epic": 10, "legendary": 2}
	want1 := map[string]int{"rare": 75, "epic": 20, "legendary": 5}
	for r, w := range want0 {
		if p.Slots[0].Rarity[r] != w {
			t.Fatalf("slot 1 %s = %d", r, p.Slots[0].Rarity[r])
		}
	}
	for r, w := range want1 {
		if p.Slots[1].Rarity[r] != w {
			t.Fatalf("slot 2 %s = %d", r, p.Slots[1].Rarity[r])
		}
	}
	if len(p.Slots[0].Rarity) != 4 || len(p.Slots[1].Rarity) != 3 {
		t.Fatalf("unexpected extra rarities: %+v", p.Slots)
	}
	total := 0
	for _, list := range c.Cards("bas_booster") {
		total += len(list)
	}
	if total != len(meta) {
		t.Fatalf("pack lists %d cards, pool has %d", total, len(meta))
	}
}

func TestWeightsMustSumTo100(t *testing.T) {
	wantLoadErr(t, strings.Replace(validBody, "common: 60", "common: 61", 1), "sum to 101", fixtureMeta())
}

func TestSizeMustEqualSlotCounts(t *testing.T) {
	wantLoadErr(t, strings.Replace(validBody, "size: 5", "size: 6", 1), "size 6", fixtureMeta())
}

func TestUnknownSeriesRejected(t *testing.T) {
	wantLoadErr(t, strings.Replace(validBody, "series: FIX", "series: NOPE", 1), "unknown series", fixtureMeta())
}

func TestRarityWithNoCardsRejected(t *testing.T) {
	meta := fixtureMeta()
	delete(meta, "l1")
	wantLoadErr(t, validBody, "no legendary card", meta)
}

func TestUnknownRarityRejected(t *testing.T) {
	wantLoadErr(t, strings.Replace(validBody, "common: 60", "mythic: 60", 1), "unknown rarity", fixtureMeta())
}

func TestUnknownKeyRejected(t *testing.T) {
	wantLoadErr(t, validBody+"extra: 1\n", "extra", fixtureMeta())
}

func TestSpecialOver100Rejected(t *testing.T) {
	// c1 has 2 special printings: 2 x 51 > 100.
	wantLoadErr(t, strings.Replace(validBody, "special: 5", "special: 51", 1), "exceed 100", fixtureMeta())
}

func TestImageMustBeBareName(t *testing.T) {
	for _, img := range []string{"../x.png", "a/b.png", "x.gif"} {
		wantLoadErr(t, validBody+"image: "+img+"\n", "bare", fixtureMeta())
	}
	if _, err := LoadPacks(writePack(t, validBody+"image: pack.webp\n"), fixtureMeta()); err != nil {
		t.Fatal(err)
	}
}

func TestOpenSlotOrderAndSize(t *testing.T) {
	c := mustLoad(t)
	rng := rand.New(rand.NewPCG(7, 8))
	for i := 0; i < 2000; i++ {
		pulls, err := c.Open("fix", rng)
		if err != nil {
			t.Fatal(err)
		}
		if len(pulls) != 5 {
			t.Fatalf("got %d pulls", len(pulls))
		}
		if pulls[4].Rarity == "common" {
			t.Fatalf("pack %d: guaranteed slot rolled common", i)
		}
	}
}

func TestRevealOrderStable(t *testing.T) {
	in := []Pull{{ID: "e", Rarity: "epic"}, {ID: "c1", Rarity: "common"}, {ID: "r", Rarity: "rare"}, {ID: "c2", Rarity: "common"}}
	got := RevealOrder(in)
	want := []string{"c1", "c2", "r", "e"}
	for i, id := range want {
		if got[i].ID != id {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	if in[0].ID != "e" {
		t.Fatal("input was mutated")
	}
}

func TestOnlyNormalCardAlwaysNormal(t *testing.T) {
	only := fixtureMeta()
	for id, m := range only {
		only[id] = cards.CardMeta{Series: m.Series, No: m.No, Rarity: m.Rarity, Printings: []cards.Printing{{Style: "normal"}}}
	}
	c, err := LoadPacks("testdata", only)
	if err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(3, 4))
	for i := 0; i < 2000; i++ {
		pulls, _ := c.Open("fix", rng)
		for _, p := range pulls {
			if p.Printing != "normal" {
				t.Fatalf("got printing %q", p.Printing)
			}
		}
	}
}

func TestOpenUnknownPack(t *testing.T) {
	if _, err := mustLoad(t).Open("nope", rand.New(rand.NewPCG(1, 1))); err != ErrUnknownPack {
		t.Fatalf("err = %v", err)
	}
}

func within(obs, p float64, n int) bool {
	return math.Abs(obs-p) <= 4*math.Sqrt(p*(1-p)/float64(n))
}

func TestOpenDistributionMatchesTable(t *testing.T) {
	c := mustLoad(t)
	pack := c.Packs()[0]
	const packs = 20000
	rng := rand.New(rand.NewPCG(1, 2))
	slotCount := make([]map[string]int, len(pack.Slots))
	for i := range slotCount {
		slotCount[i] = map[string]int{}
	}
	c1Draws, c1Special := 0, map[string]int{}
	for i := 0; i < packs; i++ {
		pulls, err := c.Open("fix", rng)
		if err != nil {
			t.Fatal(err)
		}
		idx := 0
		for si, s := range pack.Slots {
			for n := 0; n < s.Count; n++ {
				slotCount[si][pulls[idx].Rarity]++
				idx++
			}
		}
		for _, p := range pulls {
			if p.ID == "c1" {
				c1Draws++
				c1Special[p.Printing]++
			}
		}
	}
	for si, s := range pack.Slots {
		n := packs * s.Count
		for rarity, w := range s.Rarity {
			obs := float64(slotCount[si][rarity]) / float64(n)
			if !within(obs, float64(w)/100, n) {
				t.Errorf("slot %d %s: observed %.4f, want %.2f", si+1, rarity, obs, float64(w)/100)
			}
		}
	}
	if c1Draws == 0 {
		t.Fatal("c1 never drawn")
	}
	for _, st := range []string{"foil", "fullart"} {
		obs := float64(c1Special[st]) / float64(c1Draws)
		if !within(obs, 0.05, c1Draws) {
			t.Errorf("c1 %s: observed %.4f, want 0.05", st, obs)
		}
	}
}

// TestPackNeverRollsToken: with the shipped data (which declares tokens) no pack ever
// yields a token id.
func TestPackNeverRollsToken(t *testing.T) {
	_, meta, tokens, err := cards.LoadPool(filepath.Join("..", "..", "data", "cards"))
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) == 0 {
		t.Fatal("shipped data declares no token; test vacuous")
	}
	c, err := LoadPacks(filepath.Join("..", "..", "data", "packs"), meta)
	if err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(3, 4))
	for _, p := range c.Packs() {
		for i := 0; i < 500; i++ {
			pulls, err := c.Open(p.ID, rng)
			if err != nil {
				t.Fatal(err)
			}
			for _, pull := range pulls {
				if _, isToken := tokens[pull.ID]; isToken {
					t.Fatalf("pack %s rolled token %s", p.ID, pull.ID)
				}
			}
		}
	}
}
