package cards

import (
	"strings"
	"testing"
)

// trapCard is a valid trap with extra lines appended to the card.
func trapCard(extra string) string {
	return spellHeader + `  - id: x
    no: 1
    name: Bẫy thử
    name_vi: Bẫy thử
    type: trap
    rarity: common
    printings: [{style: normal}]
    effects:
      script: x.lua
      list: [{trigger: attacked, text: "Phá quái tấn công.", text_en: en}]
` + extra
}

func TestTrapLoaded(t *testing.T) {
	pool, meta, _, err := LoadPool(tokenDir(t, trapCard("")))
	if err != nil {
		t.Fatal(err)
	}
	c := pool["x"]
	if !c.IsTrap() || c.IsMonster() || c.IsSpell() || c.Type != "trap" || c.ATK != 0 || c.DEF != 0 {
		t.Fatalf("card = %+v", c)
	}
	if m := meta["x"].Effects; m == nil || len(m.Triggers) != 1 || m.Triggers[0] != TriggerAttacked {
		t.Fatalf("effects meta = %+v", m)
	}
}

func TestTrapValidated(t *testing.T) {
	noEffects := strings.Replace(trapCard(""), "    effects:\n      script: x.lua\n      list: [{trigger: attacked, text: \"Phá quái tấn công.\", text_en: en}]\n", "", 1)
	cases := map[string]struct{ yml, want string }{
		"atk":          {trapCard("    atk: 1\n"), "trap"},
		"def":          {trapCard("    def: 1\n"), "trap"},
		"spell kind":   {trapCard("    spell: instant\n"), "trap"},
		"no effects":   {noEffects, "trap"},
		"cast trigger": {strings.Replace(trapCard(""), "trigger: attacked", "trigger: cast", 1), "spells only"},
		"two effects":  {strings.Replace(trapCard(""), "list: [{trigger: attacked, text: \"Phá quái tấn công.\", text_en: en}]", "list: [{trigger: attacked, text: \"a\", text_en: en}, {trigger: kill, text: \"b\", text_en: en}]", 1), "trap"},
		"monster":      {spellHeader + monsterBody + "    effects:\n      script: x.lua\n      list: [{trigger: attacked, text: \"x\", text_en: en}]\n", "traps only"},
		"spell":        {strings.Replace(spellCard(""), "trigger: cast", "trigger: attacked", 1), "lists only it"},
	}
	for name, c := range cases {
		_, _, _, err := LoadPool(tokenDir(t, c.yml))
		if err == nil || !strings.Contains(err.Error(), `card "x"`) || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", name, err, c.want)
		}
	}
	if _, _, _, err := LoadPool(tokenDir(t, strings.Replace(slimeTokenYAML, "    atk: 1\n", "    type: trap\n    atk: 1\n", 1))); err == nil {
		t.Error("a token with type: trap loaded")
	}
}

func TestTrapFactionLoaded(t *testing.T) {
	pool, _, _, err := LoadPool(tokenDir(t, trapCard("    faction: dragon\n")))
	if err != nil {
		t.Fatal(err)
	}
	if got := pool["x"].Faction; got != "dragon" {
		t.Fatalf("faction = %q, want dragon", got)
	}
}

func TestTrapRejectsSpellAndCostKeys(t *testing.T) {
	cases := map[string]string{
		"cost":   "    cost: {hp: 2}\n",
		"equip":  "    equip: {atk: 1}\n",
		"text":   "    text: \"Một dòng chữ.\"\n    text_en: en\n",
		"flying": "    flying: true\n",
	}
	for name, extra := range cases {
		_, _, _, err := LoadPool(tokenDir(t, trapCard(extra)))
		if err == nil || !strings.Contains(err.Error(), `card "x"`) {
			t.Errorf("%s: err = %v, want a load error naming card \"x\"", name, err)
		}
	}
}

// heal (Khi hồi máu) is a monster-only trigger.
func TestHealTriggerMonsterOnly(t *testing.T) {
	ok := spellHeader + monsterBody + "    effects:\n      script: x.lua\n      list: [{trigger: heal, text: \"x\", text_en: en}]\n"
	_, meta, _, err := LoadPool(tokenDir(t, ok))
	if err != nil {
		t.Fatal(err)
	}
	if m := meta["x"].Effects; m == nil || len(m.Triggers) != 1 || m.Triggers[0] != TriggerHeal {
		t.Fatalf("meta = %+v", m)
	}
	for name, yml := range map[string]string{
		"spell": strings.Replace(spellCard(""), "trigger: cast", "trigger: heal", 1),
		"trap":  strings.Replace(trapCard(""), "trigger: attacked", "trigger: heal", 1),
	} {
		if _, _, _, err := LoadPool(tokenDir(t, yml)); err == nil {
			t.Errorf("%s with trigger heal loaded", name)
		}
	}
}

// TestOppEffectTrapOnly: opp_effect (RUL-018) is a trap trigger, alone or paired only with attacked (EFX-065).
func TestOppEffectTrapOnly(t *testing.T) {
	ok := strings.Replace(trapCard(""), "trigger: attacked", "trigger: opp_effect", 1)
	if _, meta, _, err := LoadPool(tokenDir(t, ok)); err != nil {
		t.Fatal(err)
	} else if m := meta["x"].Effects; m == nil || len(m.Triggers) != 1 || m.Triggers[0] != TriggerOppEffect {
		t.Fatalf("effects meta = %+v", m)
	}
	cases := map[string]struct{ yml, want string }{
		"monster": {spellHeader + monsterBody + "    effects:\n      script: x.lua\n      list: [{trigger: opp_effect, text: \"x\"}]\n", "traps only"},
		"spell":   {strings.Replace(spellCard(""), "trigger: cast", "trigger: opp_effect", 1), "lists only it"},
		"two":     {strings.Replace(trapCard(""), "list: [{trigger: attacked, text: \"Phá quái tấn công.\", text_en: en}]", "list: [{trigger: attacked, text: \"a\", text_en: a}, {trigger: opp_summon, text: \"b\", text_en: b}]", 1), "needs effects with exactly one"},
	}
	for name, c := range cases {
		_, _, _, err := LoadPool(tokenDir(t, c.yml))
		if err == nil || !strings.Contains(err.Error(), `card "x"`) || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", name, err, c.want)
		}
	}
}

func TestAllyBattleDestroyedTrapOnly(t *testing.T) {
	ok := strings.Replace(trapCard(""), "trigger: attacked", "trigger: ally_battle_destroyed", 1)
	if _, meta, _, err := LoadPool(tokenDir(t, ok)); err != nil {
		t.Fatal(err)
	} else if m := meta["x"].Effects; m == nil || len(m.Triggers) != 1 || m.Triggers[0] != TriggerAllyBattleDestroyed {
		t.Fatalf("effects meta = %+v", m)
	}
	cases := map[string]struct{ yml, want string }{
		"monster": {spellHeader + monsterBody + "    effects:\n      script: x.lua\n      list: [{trigger: ally_battle_destroyed, text: \"x\"}]\n", "traps only"},
		"spell":   {strings.Replace(spellCard(""), "trigger: cast", "trigger: ally_battle_destroyed", 1), "lists only it"},
		"two":     {strings.Replace(trapCard(""), "list: [{trigger: attacked, text: \"Phá quái tấn công.\", text_en: en}]", "list: [{trigger: attacked, text: \"a\", text_en: a}, {trigger: ally_battle_destroyed, text: \"b\", text_en: b}]", 1), "trap"},
	}
	for name, c := range cases {
		_, _, _, err := LoadPool(tokenDir(t, c.yml))
		if err == nil || !strings.Contains(err.Error(), `card "x"`) || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", name, err, c.want)
		}
	}
	// The trap error lists every allowed trigger.
	_, _, _, err := LoadPool(tokenDir(t, strings.Replace(trapCard(""), "trigger: attacked", "trigger: kill", 1)))
	if err == nil || !strings.Contains(err.Error(), TriggerAllyBattleDestroyed) {
		t.Errorf("trap trigger error = %v, want it to list %s", err, TriggerAllyBattleDestroyed)
	}
}

const trapListOne = `list: [{trigger: attacked, text: "Phá quái tấn công.", text_en: en}]`

func trapWithList(list string) string {
	return strings.Replace(trapCard(""), trapListOne, "list: "+list, 1)
}

// TestTrapTwoTriggersAttackedAndOppEffect: a trap may list exactly attacked + opp_effect (EFX-065).
func TestTrapTwoTriggersAttackedAndOppEffect(t *testing.T) {
	for _, list := range []string{
		`[{trigger: attacked, text: "a", text_en: en}, {trigger: opp_effect, text: "a", text_en: en}]`,
		`[{trigger: opp_effect, text: "a", text_en: en}, {trigger: attacked, text: "a", text_en: en}]`,
	} {
		pool, meta, _, err := LoadPool(tokenDir(t, trapWithList(list)))
		if err != nil {
			t.Fatal(err)
		}
		m := meta["x"].Effects
		if !pool["x"].IsTrap() || m == nil || len(m.Triggers) != 2 || !pool["x"].HasTrigger(TriggerAttacked) || !pool["x"].HasTrigger(TriggerOppEffect) {
			t.Fatalf("card %+v meta %+v", pool["x"], m)
		}
	}
}

// TestTrapOtherTriggerPairsRejected: every other multi-effect trap stays a load error.
func TestTrapOtherTriggerPairsRejected(t *testing.T) {
	e := func(trigger string) string { return `{trigger: ` + trigger + `, text: "a", text_en: en}` }
	for name, list := range map[string]string{
		"attacked+opp_summon":            "[" + e("attacked") + ", " + e("opp_summon") + "]",
		"opp_effect+opp_summon":          "[" + e("opp_effect") + ", " + e("opp_summon") + "]",
		"attacked+ally_battle_destroyed": "[" + e("attacked") + ", " + e("ally_battle_destroyed") + "]",
		"attacked twice":                 "[" + e("attacked") + ", " + e("attacked") + "]",
		"opp_effect twice":               "[" + e("opp_effect") + ", " + e("opp_effect") + "]",
		"three":                          "[" + e("attacked") + ", " + e("opp_effect") + ", " + e("opp_summon") + "]",
	} {
		_, _, _, err := LoadPool(tokenDir(t, trapWithList(list)))
		if err == nil || !strings.Contains(err.Error(), `card "x"`) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}
