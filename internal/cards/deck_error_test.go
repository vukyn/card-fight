package cards

import (
	"errors"
	"reflect"
	"testing"
)

// Every BuildDeck rule carries a stable code and params that name cards by id and
// printings by style, with Msg unchanged.
func TestDeckErrorCodes(t *testing.T) {
	pool, meta := tenCards()
	with := func(f func([]DeckLine) []DeckLine) []DeckLine { return f(legalLines()) }
	cases := []struct {
		name   string
		lines  []DeckLine
		limits Limits
		code   string
		params map[string]any
		msg    string
	}{
		{"unknown id", append(legalLines(), DeckLine{ID: "ghost", Count: 1}), nil,
			"deck_unknown_card", map[string]any{"card": "ghost"}, "Lá không tồn tại: ghost"},
		{"count zero", with(func(l []DeckLine) []DeckLine { l[0].Count = 0; return l }), nil,
			"deck_bad_count", map[string]any{"card": "c0"}, "c0: số lượng phải ≥ 1"},
		{"missing printing", with(func(l []DeckLine) []DeckLine { l[0].Printing = "fullart"; return l }), nil,
			"deck_no_printing", map[string]any{"card": "c0", "printing": "fullart"}, "c0 không có bản in Tràn viền"},
		{"19 cards", with(func(l []DeckLine) []DeckLine { l = l[:7]; l[6].Count = 1; return l }), nil,
			"deck_too_small", map[string]any{"min": 20, "count": 19}, "Deck cần ít nhất 20 lá (đang có 19)"},
		{"31 cards", append(legalLines(), DeckLine{ID: "c0", Count: 1}), nil,
			"deck_too_large", map[string]any{"max": 30, "count": 31}, "Deck tối đa 30 lá (đang có 31)"},
		{"banned", legalLines(), Limits{"c0": 0},
			"deck_banned", map[string]any{"card": "c0"}, "c0 bị cấm"},
		{"4 copies", with(func(l []DeckLine) []DeckLine {
			l[0].Count = 2
			l[9].Count = 2
			return append(l, DeckLine{ID: "c0", Count: 2, Printing: "foil"})
		}), nil, "deck_over_limit", map[string]any{"card": "c0", "limit": 3}, "c0: tối đa 3 bản"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := BuildDeck("D", tc.lines, pool, meta, tc.limits)
			var de *DeckError
			if !errors.As(err, &de) {
				t.Fatalf("err = %v, want *DeckError", err)
			}
			if de.Code != tc.code || !reflect.DeepEqual(de.Params, tc.params) || de.Msg != tc.msg {
				t.Fatalf("got code %q params %v msg %q; want %q %v %q", de.Code, de.Params, de.Msg, tc.code, tc.params, tc.msg)
			}
		})
	}
}
