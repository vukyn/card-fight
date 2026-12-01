package cards

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// RUL-021: summon_to: opponent (monsters only; a Triệu hồi thường onto the opponent's field).
func TestSummonToParsed(t *testing.T) {
	yml := spellHeader + monsterBody + "    summon_to: opponent\n"
	pool, _, _, err := LoadPool(tokenDir(t, yml))
	if err != nil {
		t.Fatal(err)
	}
	c := pool["x"]
	if c.SummonTo != engine.SummonToOpponent || !c.NoSpecialSummon {
		t.Fatalf("summon_to %q no_special_summon %v: it is never a Triệu hồi ĐB", c.SummonTo, c.NoSpecialSummon)
	}
	if pool, _, _, err = LoadPool(tokenDir(t, spellHeader+monsterBody)); err != nil || pool["x"].SummonTo != "" {
		t.Fatalf("default: %v %q", err, pool["x"].SummonTo)
	}
}

func TestSummonToInvalid(t *testing.T) {
	for name, yml := range map[string]string{
		"bad value":  spellHeader + monsterBody + "    summon_to: me\n",
		"sacrifice":  spellHeader + monsterBody + "    cost: {sacrifice: 1}\n    summon_to: opponent\n",
		"presence":   spellHeader + monsterBody + "    cost: {presence: {name: A}}\n    summon_to: opponent\n",
		"on a spell": spellCard("    summon_to: opponent\n"),
		"on a trap":  trapCard("    summon_to: opponent\n"),
	} {
		if _, _, _, err := LoadPool(tokenDir(t, yml)); err == nil || !strings.Contains(err.Error(), `"x"`) {
			t.Errorf("%s: err %v", name, err)
		}
	}
}

func TestSummonToAllowsHPCost(t *testing.T) {
	yml := spellHeader + monsterBody + "    cost: {hp: 2}\n    summon_to: opponent\n"
	if _, _, _, err := LoadPool(tokenDir(t, yml)); err != nil {
		t.Fatal(err)
	}
}
