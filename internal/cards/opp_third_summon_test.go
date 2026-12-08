package cards

import (
	"slices"
	"strings"
	"testing"
)

// EFX-078: a trap may list opp_third_summon (Khi đối thủ Triệu hồi lá thứ 3); no other card may.
func TestOppThirdSummonLoadsOnTrap(t *testing.T) {
	yml := strings.Replace(trapCard(""), "trigger: attacked", "trigger: opp_third_summon", 1)
	pool, meta, _, err := LoadPool(tokenDir(t, yml))
	if err != nil {
		t.Fatal(err)
	}
	if c := pool["x"]; !c.HasTrigger(TriggerOppThirdSummon) {
		t.Fatalf("card = %+v", c)
	}
	if got := meta["x"].Effects.Triggers; len(got) != 1 || got[0] != TriggerOppThirdSummon {
		t.Fatalf("meta triggers = %v", got)
	}
	if !slices.Contains(Triggers, TriggerOppThirdSummon) {
		t.Fatalf("not a trigger: %v", Triggers)
	}
}

func TestOppThirdSummonTrapOnly(t *testing.T) {
	cases := map[string]string{
		"monster": `trigger "opp_third_summon" is for traps only`,
		// An instant spell lists only cast, which the spell check reports first.
		"instant": `trigger "opp_third_summon" is for spells only`,
	}
	ymls := map[string]string{
		"monster": summonedMonster("opp_third_summon"),
		"instant": strings.Replace(spellCard(""), "trigger: cast", "trigger: opp_third_summon", 1),
	}
	for name, want := range cases {
		_, _, _, err := LoadPool(tokenDir(t, ymls[name]))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestOppThirdSummonKeywordLive(t *testing.T) {
	for _, k := range LiveKeywords() {
		if k.ID == TriggerOppThirdSummon {
			if k.Label != "Khi đối thủ Triệu hồi lá thứ 3" || k.LabelEN != "On Opponent's Third Summon" || k.Color != "keyword.opp_third_summon" || k.InText || k.Explain == "" || k.ExplainEN == "" {
				t.Fatalf("keyword = %+v", k)
			}
			return
		}
	}
	t.Fatal("opp_third_summon is not a live keyword")
}
