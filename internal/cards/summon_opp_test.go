package cards

import (
	"strings"
	"testing"
)

// RUL-031: summon_opp {sacrifice: 1-3} and special_only, monsters only.
func TestSummonOppParsed(t *testing.T) {
	yml := spellHeader + monsterBody + "    summon_opp: {sacrifice: 2}\n    special_only: true\n"
	pool, _, _, err := LoadPool(tokenDir(t, yml))
	if err != nil {
		t.Fatal(err)
	}
	c := pool["x"]
	if c.SummonOpp == nil || c.SummonOpp.Sacrifice != 2 || !c.SpecialOnly {
		t.Fatalf("summon_opp %+v special_only %v", c.SummonOpp, c.SpecialOnly)
	}
	if pool, _, _, err = LoadPool(tokenDir(t, spellHeader+monsterBody)); err != nil || pool["x"].SummonOpp != nil || pool["x"].SpecialOnly {
		t.Fatalf("default: %v %+v", err, pool["x"])
	}
}

func TestSummonOppInvalid(t *testing.T) {
	for name, yml := range map[string]string{
		"zero":           spellHeader + monsterBody + "    summon_opp: {sacrifice: 0}\n",
		"four":           spellHeader + monsterBody + "    summon_opp: {sacrifice: 4}\n",
		"with summon_to": spellHeader + monsterBody + "    summon_opp: {sacrifice: 1}\n    summon_to: opponent\n",
		"with by_tag":    spellHeader + monsterBody + "    summon_opp: {sacrifice: 1}\n    summon_by_tag: offering\n",
		"no special":     spellHeader + monsterBody + "    summon_opp: {sacrifice: 1}\n    no_special_summon: true\n",
		"on a spell":     spellCard("    summon_opp: {sacrifice: 1}\n"),
		"special spell":  spellCard("    special_only: true\n"),
		"on a trap":      trapCard("    summon_opp: {sacrifice: 1}\n"),
	} {
		if _, _, _, err := LoadPool(tokenDir(t, yml)); err == nil || !strings.Contains(err.Error(), `"x"`) {
			t.Errorf("%s: err %v", name, err)
		}
	}
}

// EFX-076: tag_limit (a tag the card carries) and summon_free {opp_tag}, monsters only.
func TestKaijuDataParsed(t *testing.T) {
	yml := spellHeader + monsterBody + "    tags: [kaiju]\n    tag_limit: kaiju\n    summon_free: {opp_tag: kaiju}\n"
	pool, _, _, err := LoadPool(tokenDir(t, yml))
	if err != nil {
		t.Fatal(err)
	}
	c := pool["x"]
	if c.TagLimit != "kaiju" || c.SummonFree == nil || c.SummonFree.OppTag != "kaiju" {
		t.Fatalf("tag_limit %q summon_free %+v", c.TagLimit, c.SummonFree)
	}
}

func TestKaijuDataInvalid(t *testing.T) {
	for name, yml := range map[string]string{
		"limit not carried":   spellHeader + monsterBody + "    tag_limit: kaiju\n",
		"limit unknown tag":   spellHeader + monsterBody + "    tags: [kaiju]\n    tag_limit: dragon\n",
		"free unknown tag":    spellHeader + monsterBody + "    summon_free: {opp_tag: dragon}\n",
		"free empty":          spellHeader + monsterBody + "    summon_free: {}\n",
		"free with by_tag":    spellHeader + monsterBody + "    summon_free: {opp_tag: kaiju}\n    summon_by_tag: offering\n",
		"free no special":     spellHeader + monsterBody + "    summon_free: {opp_tag: kaiju}\n    no_special_summon: true\n",
		"free with summon_to": spellHeader + monsterBody + "    summon_free: {opp_tag: kaiju}\n    summon_to: opponent\n",
		"limit on a spell":    spellCard("    tags: [kaiju]\n    tag_limit: kaiju\n"),
		"free on a trap":      trapCard("    summon_free: {opp_tag: kaiju}\n"),
	} {
		if _, _, _, err := LoadPool(tokenDir(t, yml)); err == nil || !strings.Contains(err.Error(), `"x"`) {
			t.Errorf("%s: err %v", name, err)
		}
	}
}
