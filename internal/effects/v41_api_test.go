package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
)

// optionCardRunner loads a probe whose choice_options returns opts, with one known card
// (goblin_warrior) beside the probe and the probe tokens.
func optionCardRunner(t *testing.T, opts string) (*Runner, *logs) {
	t.Helper()
	meta := probeMeta("s.lua")
	meta["goblin_warrior"] = cards.CardMeta{}
	r, err := Load(writeScript(t, "s.lua", choiceScript(opts, "")), meta, probeTokens)
	if err != nil {
		t.Fatal(err)
	}
	l := &logs{}
	r.logf = l.logf
	return r, l
}

func TestOptionCardRead(t *testing.T) {
	r, l := optionCardRunner(t, `{ { id = "a", label = "A", label_en = "A", card = "goblin_warrior" }, { id = "b", label = "B", label_en = "B" } }`)
	got := r.ChoiceOptions(&recAPI{}, 0, probe, "destroyed")
	if len(got) != 2 || got[0].Card != "goblin_warrior" || got[1].Card != "" || l.text() != "" {
		t.Fatalf("options %+v, log %q", got, l.text())
	}
}

func TestOptionCardNonString(t *testing.T) {
	r, l := optionCardRunner(t, `{ { id = "a", label = "A", label_en = "A", card = 3 } }`)
	if got := r.ChoiceOptions(&recAPI{}, 0, probe, "destroyed"); got != nil {
		t.Fatalf("options %+v, want the offer dropped", got)
	}
	if !strings.Contains(l.text(), "option 1") || !strings.Contains(l.text(), "card") {
		t.Fatalf("log %q, want the option and card named", l.text())
	}
}

func TestOptionCardUnknownDropped(t *testing.T) {
	r, l := optionCardRunner(t, `{ { id = "a", label = "A", label_en = "A", card = "no_such_card" } }`)
	if got := r.ChoiceOptions(&recAPI{}, 0, probe, "destroyed"); got != nil {
		t.Fatalf("options %+v, want the offer dropped", got)
	}
	if !strings.Contains(l.text(), `"a"`) || !strings.Contains(l.text(), "no_such_card") {
		t.Fatalf("log %q, want the option and the id named", l.text())
	}
}

func TestOptionCardTokenAccepted(t *testing.T) {
	r, l := optionCardRunner(t, `{ { id = "a", label = "A", label_en = "A", card = "probe_token" } }`)
	got := r.ChoiceOptions(&recAPI{}, 0, probe, "destroyed")
	if len(got) != 1 || got[0].Card != "probe_token" || l.text() != "" {
		t.Fatalf("options %+v, log %q", got, l.text())
	}
}
