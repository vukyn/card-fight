package cards

import (
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

func TestSacrificeAllParsed(t *testing.T) {
	pool, _, err := poolFrom(t, slimeWith("    cost: { sacrifice_all: [{ name: \" Elite Swordsman \" }, { faction: knight }] }\n    no_special_summon: true\n"))
	if err != nil {
		t.Fatal(err)
	}
	c := pool["slime"]
	want := []engine.Presence{{Name: "Elite Swordsman"}, {Faction: "knight"}}
	if c.Cost.Sacrifice != 2 || !slices.Equal(c.Cost.Requirements(), want) {
		t.Fatalf("cost=%+v requirements=%+v", c.Cost, c.Cost.Requirements())
	}
	if !c.NoSpecialSummon {
		t.Fatal("no_special_summon not loaded")
	}
}

func TestSacrificeAllInvalid(t *testing.T) {
	four := "[{ name: A }, { name: B }, { name: C }, { name: D }]"
	for _, c := range []struct{ name, yml string }{
		{"empty", "    cost: { sacrifice_all: [] }\n"},
		{"over 3", "    cost: { sacrifice_all: " + four + " }\n"},
		{"with sacrifice", "    cost: { sacrifice: 2, sacrifice_all: [{ name: A }, { name: B }] }\n"},
		{"with match", "    cost: { sacrifice_match: { name: A }, sacrifice_all: [{ name: A }] }\n"},
		{"two keys", "    cost: { sacrifice_all: [{ name: A, contains: B }] }\n"},
		{"bad faction", "    cost: { sacrifice_all: [{ faction: nope }] }\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, _, err := poolFrom(t, slimeWith(c.yml))
			wantErr(t, err, "slime")
		})
	}
}

func TestNoSpecialSummonOnSpellRejected(t *testing.T) {
	_, _, _, err := LoadPool(tokenDir(t, spellCard("    no_special_summon: true\n")))
	if err == nil || !strings.Contains(err.Error(), "no_special_summon") {
		t.Fatalf("err = %v", err)
	}
}
