package cards

import (
	"strings"
	"testing"
)

// EFX-071: an environment may list turn_start (its owner's turn start) and opp_turn_start (the
// opponent's), beside per_turn; opp_turn_start belongs to environments and (EFX-084) continuous spells only.
const envTurnEffects = "    effects:\n      script: x.lua\n      list:\n" +
	"        - {trigger: per_turn, text: \"Rút 1 lá.\", text_en: en}\n" +
	"        - {trigger: turn_start, text: \"Hồi 1 HP.\", text_en: en}\n" +
	"        - {trigger: opp_turn_start, text: \"Gây 1 sát thương cho đối thủ.\", text_en: en}\n"

func TestEnvTurnStartLoads(t *testing.T) {
	pool, meta, _, err := LoadPool(tokenDir(t, fieldSpell("environment", envData, textLine+envTurnEffects)))
	if err != nil {
		t.Fatal(err)
	}
	c := pool["x"]
	for _, tr := range []string{TriggerPerTurn, TriggerTurnStart, TriggerOppTurnStart} {
		if !c.HasTrigger(tr) {
			t.Errorf("trigger %s missing: %+v", tr, c)
		}
	}
	if got := meta["x"].Effects.Triggers; len(got) != 3 || got[2] != "opp_turn_start" {
		t.Fatalf("meta triggers = %v", got)
	}
}

func TestOppTurnStartEnvOnly(t *testing.T) {
	cases := map[string]string{
		"monster": summonedMonster("opp_turn_start"),
		"instant": strings.Replace(spellCard(""), "trigger: cast", "trigger: opp_turn_start", 1),
		"trap":    strings.Replace(trapCard(""), "trigger: attacked", "trigger: opp_turn_start", 1),
	}
	for name, yml := range cases {
		if _, _, _, err := LoadPool(tokenDir(t, yml)); err == nil {
			t.Errorf("%s: opp_turn_start loaded", name)
		}
	}
}

func TestOppTurnStartKeywordLive(t *testing.T) {
	for _, k := range LiveKeywords() {
		if k.ID == "opp_turn_start" {
			if k.Label != "Đầu lượt của đối thủ" || k.LabelEN != "Start of Opponent's Turn" || k.Color != "keyword.opp_turn_start" {
				t.Fatalf("keyword = %+v", k)
			}
			return
		}
	}
	t.Fatal("opp_turn_start is not a live keyword")
}
