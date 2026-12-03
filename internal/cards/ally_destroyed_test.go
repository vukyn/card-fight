package cards

import (
	"strings"
	"testing"
)

// EFX-069: a continuous spell may list ally_destroyed (beside turn_start, turn_end, per_turn);
// no other card may.
func TestAllyDestroyedLoadsOnContinuous(t *testing.T) {
	yml := fieldSpell("continuous", "", textLine+effectsOf("ally_destroyed"))
	pool, meta, _, err := LoadPool(tokenDir(t, yml))
	if err != nil {
		t.Fatal(err)
	}
	if c := pool["x"]; !c.HasTrigger(TriggerAllyDestroyed) || c.Continuous.Turns != 0 {
		t.Fatalf("card = %+v", c)
	}
	if got := meta["x"].Effects.Triggers; len(got) != 1 || got[0] != "ally_destroyed" {
		t.Fatalf("meta triggers = %v", got)
	}
}

func TestAllyDestroyedContinuousOnly(t *testing.T) {
	cases := map[string]string{
		"monster":     summonedMonster("ally_destroyed"),
		"instant":     strings.Replace(spellCard(""), "trigger: cast", "trigger: ally_destroyed", 1),
		"trap":        strings.Replace(trapCard(""), "trigger: attacked", "trigger: ally_destroyed", 1),
		"environment": fieldSpell("environment", envData, textLine+effectsOf("ally_destroyed")),
	}
	for name, yml := range cases {
		if _, _, _, err := LoadPool(tokenDir(t, yml)); err == nil {
			t.Errorf("%s: ally_destroyed loaded", name)
		}
	}
}

func TestAllyDestroyedKeywordLive(t *testing.T) {
	for _, k := range LiveKeywords() {
		if k.ID == "ally_destroyed" {
			if k.Label != "Khi quái của bạn bị phá" || k.LabelEN != "When Your Monster Is Destroyed" || k.Color != "keyword.ally_destroyed" || k.ExplainEN == "" {
				t.Fatalf("keyword = %+v", k)
			}
			return
		}
	}
	t.Fatal("ally_destroyed is not a live keyword")
}
