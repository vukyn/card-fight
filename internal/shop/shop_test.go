package shop

import (
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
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
printing: { normal: 55, foil: 33, fullart: 11, manga: 1 }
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
	series, err := cards.LoadSeries(filepath.Join("..", "..", "data", "cards"))
	if err != nil {
		t.Fatal(err)
	}
	c, err := LoadPacks(filepath.Join("..", "..", "data", "packs"), meta, series...)
	if err != nil {
		t.Fatal(err)
	}
	packs := c.Packs()
	if len(packs) != 2 {
		t.Fatalf("want 2 packs, got %d", len(packs))
	}
	// MYT's pack is for sale (CRD-014) with the same size, tables, printing and price as BAS.
	m := packs[1]
	if m.ID != "myt_booster" || m.Name != "Gói Miền Cổ Tích" || m.Series != "MYT" || m.SeriesName != "Miền Cổ Tích" ||
		m.ComingSoon || m.Image != "pack_myt_booster.webp" || m.Price != 100 || m.Size != 5 {
		t.Fatalf("myt pack = %+v", m)
	}
	p := packs[0]
	if !reflect.DeepEqual(m.Slots, p.Slots) || !reflect.DeepEqual(m.Printing, p.Printing) {
		t.Fatalf("myt tables = %+v %+v, want the BAS tables %+v %+v", m.Slots, m.Printing, p.Slots, p.Printing)
	}
	mytListed := 0
	for _, list := range c.Cards("myt_booster") {
		mytListed += len(list)
	}
	myt := 0
	for _, cm := range meta {
		if cm.Series.Code == "MYT" {
			myt++
		}
	}
	if mytListed != myt || myt == 0 {
		t.Fatalf("myt pack lists %d cards, MYT has %d", mytListed, myt)
	}
	if p.ComingSoon {
		t.Fatal("bas_booster must be on sale")
	}
	if p.ID != "bas_booster" || p.Name != "Gói Thế giới Huyền ảo" || p.Series != "BAS" || p.SeriesName != "Thế giới Huyền ảo" ||
		p.Size != 5 || p.Image != "pack_bas_booster.webp" || p.Price != 100 ||
		!reflect.DeepEqual(p.Printing, map[string]int{"normal": 55, "foil": 33, "fullart": 11, "manga": 1}) {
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
	bas := 0
	for _, m := range meta {
		if m.Series.Code == "BAS" {
			bas++
		}
	}
	if total != bas {
		t.Fatalf("pack lists %d cards, BAS has %d", total, bas)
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

func TestPrintingWeightsMustSumTo100(t *testing.T) {
	wantLoadErr(t, strings.Replace(validBody, "normal: 55", "normal: 56", 1), "printing: weights sum to 101", fixtureMeta())
}

func TestPrintingUnknownStyleRejected(t *testing.T) {
	wantLoadErr(t, strings.Replace(validBody, "manga: 1", "holo: 1", 1), "unknown style", fixtureMeta())
}

func TestPrintingNeedsNormal(t *testing.T) {
	wantLoadErr(t, strings.Replace(validBody, "normal: 55, foil: 33", "foil: 88", 1), "needs a normal", fixtureMeta())
}

func TestPrintingTableRequired(t *testing.T) {
	wantLoadErr(t, strings.Replace(validBody, "printing: { normal: 55, foil: 33, fullart: 11, manga: 1 }\n", "", 1), "printing table", fixtureMeta())
}

func TestCardPrintingWithoutWeightRejected(t *testing.T) {
	// A colorless printing the table gives no weight could never be pulled.
	meta := fixtureMeta()
	m := meta["r2"]
	m.Printings = append(m.Printings, cards.Printing{Style: "colorless"})
	meta["r2"] = m
	wantLoadErr(t, validBody, `card "r2" has printing "colorless"`, meta)
}

// A card without one of the table's special printings has that share split evenly
// over the special printings it has; the normal share does not move.
func TestMissingPrintingShareSplitOverOwned(t *testing.T) {
	weights := map[string]int{"normal": 55, "foil": 33, "fullart": 11, "manga": 1}
	rng := rand.New(rand.NewPCG(5, 6))
	const n = 40000
	cases := []struct {
		name      string
		weights   map[string]int // nil: the BAS table above
		printings []string
		want      map[string]float64
	}{
		{"no manga", nil, []string{"normal", "foil", "fullart"}, map[string]float64{"normal": 0.55, "foil": 0.335, "fullart": 0.115}},
		{"all four", nil, []string{"normal", "foil", "fullart", "manga"}, map[string]float64{"normal": 0.55, "foil": 0.33, "fullart": 0.11, "manga": 0.01}},
		{"manga only", nil, []string{"normal", "manga"}, map[string]float64{"normal": 0.55, "manga": 0.45}},
		{"normal only", nil, []string{"normal"}, map[string]float64{"normal": 1}},
		// Evenly, not in proportion: the missing 50 gives 25 to each (in proportion it would be 12.5 / 37.5).
		{"even split", map[string]int{"normal": 10, "foil": 10, "fullart": 30, "manga": 50}, []string{"normal", "foil", "fullart"},
			map[string]float64{"normal": 0.10, "foil": 0.35, "fullart": 0.55}},
	}
	for _, tc := range cases {
		card := CardChoice{ID: "x", Printings: tc.printings}
		table := weights
		if tc.weights != nil {
			table = tc.weights
		}
		got := map[string]int{}
		for i := 0; i < n; i++ {
			got[rollPrinting(card, table, rng)]++
		}
		for st, count := range got {
			if _, ok := tc.want[st]; !ok {
				t.Errorf("%s: pulled %q %d times, which the card does not have", tc.name, st, count)
			}
		}
		for st, want := range tc.want {
			obs := float64(got[st]) / n
			if want == 1 && got[st] != n || want < 1 && !within(obs, want, n) {
				t.Errorf("%s %s: observed %.4f, want %.3f", tc.name, st, obs, want)
			}
		}
	}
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
	// c1 has normal, foil and fullart: the manga share (1%) is split over foil and fullart.
	for st, want := range map[string]float64{"normal": 0.55, "foil": 0.335, "fullart": 0.115} {
		obs := float64(c1Special[st]) / float64(c1Draws)
		if !within(obs, want, c1Draws) {
			t.Errorf("c1 %s: observed %.4f, want %.3f", st, obs, want)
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
	series, err := cards.LoadSeries(filepath.Join("..", "..", "data", "cards"))
	if err != nil {
		t.Fatal(err)
	}
	c, err := LoadPacks(filepath.Join("..", "..", "data", "packs"), meta, series...)
	if err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(3, 4))
	for _, p := range c.Packs() {
		if p.ComingSoon {
			continue // never opens
		}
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

// TestMythBoosterOpens: the shipped MYT pack opens, rolls only MYT cards (faction-less ones
// included) and never a token.
func TestMythBoosterOpens(t *testing.T) {
	pool, meta, tokens, err := cards.LoadPool(filepath.Join("..", "..", "data", "cards"))
	if err != nil {
		t.Fatal(err)
	}
	series, err := cards.LoadSeries(filepath.Join("..", "..", "data", "cards"))
	if err != nil {
		t.Fatal(err)
	}
	c, err := LoadPacks(filepath.Join("..", "..", "data", "packs"), meta, series...)
	if err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(5, 6))
	factionless, rarities := 0, map[string]bool{}
	for i := 0; i < 2000; i++ {
		pulls, err := c.Open("myt_booster", rng)
		if err != nil {
			t.Fatal(err)
		}
		if len(pulls) != 5 {
			t.Fatalf("pulls = %d, want 5", len(pulls))
		}
		for _, pull := range pulls {
			if _, isToken := tokens[pull.ID]; isToken {
				t.Fatalf("myt pack rolled token %s", pull.ID)
			}
			m, ok := meta[pull.ID]
			if !ok || m.Series.Code != "MYT" || m.Rarity != pull.Rarity {
				t.Fatalf("pull %+v: meta %+v", pull, m)
			}
			if pool[pull.ID].Faction == "" {
				factionless++
			}
			rarities[pull.Rarity] = true
		}
	}
	if factionless == 0 {
		t.Fatal("myt pack never rolled a faction-less card")
	}
	if len(rarities) != 4 {
		t.Fatalf("rolled rarities %v, want all four", rarities)
	}
}

func TestNegativePriceRejected(t *testing.T) {
	wantLoadErr(t, validBody+"price: -1\n", "price", fixtureMeta())
}

func TestPriceOptional(t *testing.T) {
	c, err := LoadPacks(writePack(t, validBody), fixtureMeta())
	if err != nil {
		t.Fatal(err)
	}
	if p := c.Packs()[0]; p.Price != 0 {
		t.Fatalf("price without a price line = %d, want 0", p.Price)
	}
	c, err = LoadPacks(writePack(t, validBody+"price: 7\n"), fixtureMeta())
	if err != nil {
		t.Fatal(err)
	}
	if p := c.Packs()[0]; p.Price != 7 {
		t.Fatalf("price = %d, want 7", p.Price)
	}
}

// A coming-soon pack of a series with no cards yet loads (its name comes from the series list),
// keeps its other checks, and never opens (CRD-006).
func TestComingSoonPackLoadsWithoutCards(t *testing.T) {
	body := strings.Replace(validBody, "series: FIX", "series: NEW", 1) + "price: 100\ncoming_soon: true\n"
	c, err := LoadPacks(writePack(t, body), fixtureMeta(), cards.Series{Code: "NEW", Name: "New Series"})
	if err != nil {
		t.Fatal(err)
	}
	p := c.Packs()[0]
	if !p.ComingSoon || p.SeriesName != "New Series" || p.Price != 100 {
		t.Fatalf("pack = %+v", p)
	}
	if len(c.Cards("fix")) != 0 {
		t.Fatalf("cards = %v", c.Cards("fix"))
	}
	if _, err := c.Open("fix", rand.New(rand.NewPCG(1, 1))); err != ErrComingSoon {
		t.Fatalf("open err = %v, want ErrComingSoon", err)
	}
}

func TestComingSoonKeepsOtherChecks(t *testing.T) {
	body := strings.Replace(validBody, "common: 60", "common: 61", 1) + "coming_soon: true\n"
	wantLoadErr(t, body, "sum to 101", fixtureMeta())
}

func TestSeriesWithoutCardsStillNeedsCardsOnSale(t *testing.T) {
	body := strings.Replace(validBody, "series: FIX", "series: NEW", 1)
	_, err := LoadPacks(writePack(t, body), fixtureMeta(), cards.Series{Code: "NEW", Name: "New Series"})
	if err == nil || !strings.Contains(err.Error(), "series NEW has no") {
		t.Fatalf("err = %v", err)
	}
}

func TestPackNameENLoads(t *testing.T) {
	c, err := LoadPacks(writePack(t, strings.Replace(validBody, "name: Fixture\n", "name: Fixture\nname_en: \"  Fixture Pack \"\n", 1)), fixtureMeta())
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Packs()[0].NameEN; got != "Fixture Pack" {
		t.Fatalf("NameEN = %q, want trimmed", got)
	}
	c, err = LoadPacks(writePack(t, validBody), fixtureMeta())
	if err != nil || c.Packs()[0].NameEN != "" {
		t.Fatalf("absent name_en: %v %q", err, c.Packs()[0].NameEN)
	}
	for _, v := range []string{`"   "`, strings.Repeat("x", 41)} {
		wantLoadErr(t, strings.Replace(validBody, "name: Fixture\n", "name: Fixture\nname_en: "+v+"\n", 1), "name_en", fixtureMeta())
	}
}
