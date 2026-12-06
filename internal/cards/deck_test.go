package cards

import (
	"errors"
	"fmt"
	"math"
	"testing"
)

// legalLines is 3 copies of each of c0..c9.
func legalLines() []DeckLine {
	var l []DeckLine
	for i := 0; i < 10; i++ {
		l = append(l, DeckLine{ID: fmt.Sprintf("c%d", i), Count: 3})
	}
	return l
}

func TestBuildDeckLegalKeepsOrder(t *testing.T) {
	pool, meta := tenCards()
	lines := legalLines()
	lines[0] = DeckLine{ID: "c0", Count: 2, Printing: "foil"}
	lines[1] = DeckLine{ID: "c1", Count: 3}
	lines = append(lines, DeckLine{ID: "c0", Count: 1})
	d, err := BuildDeck("D", lines, pool, meta, nil)
	if err != nil {
		t.Fatal(err)
	}
	if d.Name != "D" || len(d.Cards) != 30 {
		t.Fatalf("deck %q len %d", d.Name, len(d.Cards))
	}
	if d.Cards[0].Printing != "foil" || d.Cards[1].Printing != "foil" || d.Cards[2].ID != "c1" || d.Cards[29].ID != "c0" || d.Cards[29].Printing != "normal" {
		t.Fatalf("order/printing wrong: %+v", d.Cards)
	}
}

// TestBuildDeckSizeRange (RUL-033): 20 to 30 cards build.
func TestBuildDeckSizeRange(t *testing.T) {
	pool, meta := tenCards()
	for _, lines := range [][]DeckLine{
		append(legalLines()[:6:6], DeckLine{ID: "c6", Count: 2}),
		legalLines()[:9],
		legalLines(),
	} {
		d, err := BuildDeck("D", lines, pool, meta, nil)
		if err != nil {
			t.Fatal(err)
		}
		if n := len(d.Cards); n < 20 || n > 30 {
			t.Fatalf("len %d", n)
		}
	}
}

func TestBuildDeckMessages(t *testing.T) {
	pool, meta := tenCards()
	with := func(f func([]DeckLine) []DeckLine) []DeckLine { return f(legalLines()) }
	cases := []struct {
		name   string
		lines  []DeckLine
		limits Limits
		want   string
	}{
		{"size 18", legalLines()[:6], nil, "Deck cần ít nhất 20 lá (đang có 18)"},
		{"size 19", with(func(l []DeckLine) []DeckLine { l = l[:7]; l[6].Count = 1; return l }), nil, "Deck cần ít nhất 20 lá (đang có 19)"},
		{"size 31", append(legalLines(), DeckLine{ID: "c0", Count: 1}), nil, "Deck tối đa 30 lá (đang có 31)"},
		{"four copies across printings", with(func(l []DeckLine) []DeckLine {
			l[0].Count = 2
			l[9].Count = 2
			return append(l, DeckLine{ID: "c0", Count: 2, Printing: "foil"})
		}), nil, "c0: tối đa 3 bản"},
		{"limit 2", legalLines(), Limits{"c0": 2}, "c0: tối đa 2 bản"},
		{"ban", legalLines(), Limits{"c0": 0}, "c0 bị cấm"},
		{"unknown printing", with(func(l []DeckLine) []DeckLine { l[0].Printing = "manga"; return l }), nil, "c0 không có bản in Manga"},
		{"unknown id", append(legalLines(), DeckLine{ID: "ghost", Count: 1}), nil, "Lá không tồn tại: ghost"},
		{"token id", append(legalLines(), DeckLine{ID: "slime_token", Count: 1}), nil, "Lá không tồn tại: slime_token"},
		{"huge count", append(legalLines(), DeckLine{ID: "c0", Count: 1_000_000_000}), nil, "Deck tối đa 30 lá (đang có 1000000030)"},
		{"count overflow", append(legalLines(), DeckLine{ID: "c0", Count: math.MaxInt}), nil, fmt.Sprintf("Deck tối đa 30 lá (đang có %d)", math.MaxInt)},
		{"count zero", with(func(l []DeckLine) []DeckLine { l[0].Count = 0; return l }), nil, "c0: số lượng phải ≥ 1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := BuildDeck("D", tc.lines, pool, meta, tc.limits)
			var de *DeckError
			if !errors.As(err, &de) || de.Msg != tc.want {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
		})
	}
}

// Printings add: 2 foil + 1 normal of a 3-limit card is legal, 2 foil + 2 normal is not.
func TestBuildDeckPrintingsAdd(t *testing.T) {
	pool, meta := tenCards()
	rest := legalLines()[1:]
	ok := append([]DeckLine{{ID: "c0", Count: 2, Printing: "foil"}, {ID: "c0", Count: 1}}, rest...)
	if _, err := BuildDeck("D", ok, pool, meta, nil); err != nil {
		t.Fatal(err)
	}
	rest[8].Count = 2
	bad := append([]DeckLine{{ID: "c0", Count: 2, Printing: "foil"}, {ID: "c0", Count: 2}}, rest...)
	if _, err := BuildDeck("D", bad, pool, meta, nil); err == nil || err.Error() != "c0: tối đa 3 bản" {
		t.Fatalf("err = %v", err)
	}
}

func TestPrintingLabel(t *testing.T) {
	for s, want := range map[string]string{"normal": "Thường", "foil": "Foil", "fullart": "Tràn viền", "colorless": "Không màu", "manga": "Manga"} {
		if got := PrintingLabel(s); got != want {
			t.Errorf("%s = %q, want %q", s, got, want)
		}
	}
}
