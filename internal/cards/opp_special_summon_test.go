package cards

import (
	"strings"
	"testing"
)

// EFX-082: a continuous spell may list opp_special_summon (Khi đối thủ Triệu hồi ĐB), beside its
// other triggers; no other card may.
func TestOppSpecialSummonLoadsOnContinuous(t *testing.T) {
	yml := fieldSpell("continuous", "", textLine+effectsOf("opp_special_summon"))
	pool, meta, _, err := LoadPool(tokenDir(t, yml))
	if err != nil {
		t.Fatal(err)
	}
	if c := pool["x"]; !c.HasTrigger(TriggerOppSpecialSummon) {
		t.Fatalf("card = %+v", c)
	}
	if got := meta["x"].Effects.Triggers; len(got) != 1 || got[0] != TriggerOppSpecialSummon {
		t.Fatalf("meta triggers = %v", got)
	}
}

func TestOppSpecialSummonContinuousOnly(t *testing.T) {
	cases := map[string]string{
		"monster":     summonedMonster("opp_special_summon"),
		"instant":     strings.Replace(spellCard(""), "trigger: cast", "trigger: opp_special_summon", 1),
		"trap":        strings.Replace(trapCard(""), "trigger: attacked", "trigger: opp_special_summon", 1),
		"environment": fieldSpell("environment", envData, textLine+effectsOf("opp_special_summon")),
	}
	for name, yml := range cases {
		_, _, _, err := LoadPool(tokenDir(t, yml))
		if err == nil || !strings.Contains(err.Error(), `trigger "opp_special_summon" is for continuous spells only`) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestOppSpecialSummonKeywordLive(t *testing.T) {
	for _, k := range LiveKeywords() {
		if k.ID == TriggerOppSpecialSummon {
			if k.Label != "Khi đối thủ Triệu hồi ĐB" || k.LabelEN != "When the Opponent Special Summons" || k.Color != "keyword.opp_special_summon" || k.InText || k.Explain == "" || k.ExplainEN == "" {
				t.Fatalf("keyword = %+v", k)
			}
			return
		}
	}
	t.Fatal("opp_special_summon is not a live keyword")
}
