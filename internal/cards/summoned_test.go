package cards

import (
	"strings"
	"testing"
)

func summonedMonster(trigger string) string {
	return spellHeader + monsterBody + "    effects:\n      script: x.lua\n      list: [{trigger: " + trigger + ", text: \"Rút 1 lá.\"}]\n"
}

func TestSummonedLoadsOnMonsterOnly(t *testing.T) {
	pool, meta, _, err := LoadPool(tokenDir(t, summonedMonster("summoned")))
	if err != nil {
		t.Fatal(err)
	}
	if !pool["x"].HasTrigger(TriggerSummoned) || meta["x"].Effects.Triggers[0] != "summoned" {
		t.Fatalf("card %+v meta %+v", pool["x"], meta["x"].Effects)
	}
	if _, _, _, err := LoadPool(tokenDir(t, strings.Replace(spellCard(""), "trigger: cast", "trigger: summoned", 1))); err == nil {
		t.Fatal("summoned on a spell loaded")
	}
	if _, _, _, err := LoadPool(tokenDir(t, strings.Replace(trapCard(""), "trigger: attacked", "trigger: summoned", 1))); err == nil {
		t.Fatal("summoned on a trap loaded")
	}
}
