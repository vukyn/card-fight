package cards

import (
	"slices"
	"strings"
	"testing"
)

// TestFromHandMonsterOnly: from_hand (Từ tay, RUL-030) is a monster trigger, beside others too;
// a spell or a trap listing it is a load error.
func TestFromHandMonsterOnly(t *testing.T) {
	ok := spellHeader + monsterBody + "    effects:\n      script: x.lua\n      list: [{trigger: from_hand, text: \"x\", text_en: en}, {trigger: graveyard, text: \"y\", text_en: en}]\n"
	_, meta, _, err := LoadPool(tokenDir(t, ok))
	if err != nil {
		t.Fatal(err)
	}
	if m := meta["x"].Effects; m == nil || !slices.Equal(m.Triggers, []string{TriggerFromHand, TriggerGraveyard}) {
		t.Fatalf("meta = %+v", m)
	}
	for name, yml := range map[string]string{
		"spell": strings.Replace(spellCard(""), "trigger: cast", "trigger: from_hand", 1),
		"trap":  strings.Replace(trapCard(""), "trigger: attacked", "trigger: from_hand", 1),
	} {
		_, _, _, err := LoadPool(tokenDir(t, yml))
		if err == nil || !strings.Contains(err.Error(), `trigger "from_hand" is for monsters only`) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

// TestFromHandKeywordLive: the keyword reads Từ tay / From hand with its own colour token.
func TestFromHandKeywordLive(t *testing.T) {
	for _, k := range LiveKeywords() {
		if k.ID == TriggerFromHand {
			if k.Label != "Từ tay" || k.LabelEN != "From hand" || k.Color != "keyword.from_hand" || k.InText || k.Explain == "" || k.ExplainEN == "" {
				t.Fatalf("keyword %+v", k)
			}
			return
		}
	}
	t.Fatal("from_hand is not a live keyword")
}
