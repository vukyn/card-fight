package engine

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestValidateOptionsCard(t *testing.T) {
	good := [][]ChoiceOption{
		{{ID: "card:x", Label: "X", LabelEN: "X", Card: "goblin_warrior"}},
		{{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}},
	}
	for _, opts := range good {
		if err := ValidateOptions(opts); err != nil {
			t.Errorf("%+v: %v", opts, err)
		}
	}
	bad := []string{"Bad Id", strings.Repeat("a", 33)}
	for _, card := range bad {
		err := ValidateOptions([]ChoiceOption{{ID: "card:x", Label: "X", LabelEN: "X", Card: card}})
		if !errors.Is(err, ErrBadOptions) {
			t.Errorf("card %q: err %v, want ErrBadOptions", card, err)
		}
	}
}

func TestChoiceOptionCardOmitEmpty(t *testing.T) {
	plain, _ := json.Marshal(ChoiceOption{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"})
	if strings.Contains(string(plain), `"card"`) {
		t.Errorf("plain option has a card key: %s", plain)
	}
	carded, _ := json.Marshal(ChoiceOption{ID: "card:x", Label: "X", LabelEN: "X", Card: "goblin_warrior"})
	if !strings.Contains(string(carded), `"card":"goblin_warrior"`) {
		t.Errorf("carded option lacks the card: %s", carded)
	}
}
