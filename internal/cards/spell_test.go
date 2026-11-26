package cards

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

const spellHeader = "series: {code: T, name: Test}\ncards:\n"

// spellCard is a valid instant spell with extra lines appended to the card.
func spellCard(extra string) string {
	return spellHeader + `  - id: x
    no: 1
    name: Phép thử
    type: spell
    spell: instant
    rarity: common
    printings: [{style: normal}]
    effects:
      script: x.lua
      list: [{trigger: cast, text: "Rút 1 lá."}]
` + extra
}

func TestSpellLoaded(t *testing.T) {
	pool, meta, _, err := LoadPool(tokenDir(t, spellCard("    faction: forest\n")))
	if err != nil {
		t.Fatal(err)
	}
	c := pool["x"]
	if !c.IsSpell() || c.Spell != "instant" || c.Type != "spell" || c.ATK != 0 || c.DEF != 0 || c.Faction != "forest" {
		t.Fatalf("card = %+v", c)
	}
	if m := meta["x"].Effects; m == nil || len(m.Triggers) != 1 || m.Triggers[0] != TriggerCast {
		t.Fatalf("effects meta = %+v", m)
	}
	if (engine.Card{}).IsSpell() {
		t.Fatal("a monster is a spell")
	}
}

func TestSpellRejectsMonsterKeys(t *testing.T) {
	for _, extra := range []string{
		"    atk: 1\n",
		"    def: 0\n",
		"    cost: {hp: 1}\n",
		"    self_destruct: [after_attack]\n",
		"    taunt: true\n",
		"    undying: 1\n",
		"    recall: true\n",
	} {
		_, _, _, err := LoadPool(tokenDir(t, spellCard(extra)))
		if err == nil || !strings.Contains(err.Error(), `card "x"`) {
			t.Errorf("%q: err = %v", extra, err)
		}
	}
}

const monsterBody = `  - id: x
    no: 1
    name: Quái
    atk: 1
    def: 1
    rarity: common
    printings: [{style: normal}]
`

func TestSpellKindValidated(t *testing.T) {
	cases := map[string]struct{ yml, want string }{
		"no spell kind":    {strings.Replace(spellCard(""), "    spell: instant\n", "", 1), "needs spell"},
		"equip":            {strings.Replace(spellCard(""), "spell: instant", "spell: equip", 1), "not supported yet"},
		"environment":      {strings.Replace(spellCard(""), "spell: instant", "spell: environment", 1), "not supported yet"},
		"bogus kind":       {strings.Replace(spellCard(""), "spell: instant", "spell: bogus", 1), "bogus"},
		"spell on monster": {spellHeader + monsterBody + "    spell: instant\n", "not a spell"},
		"bogus type":       {spellHeader + monsterBody + "    type: bogus\n", "bogus"},
		"non-cast trigger": {strings.Replace(spellCard(""), "trigger: cast", "trigger: kill", 1), "spells only"},
		"cast on monster":  {spellHeader + monsterBody + "    effects:\n      script: x.lua\n      list: [{trigger: cast, text: \"x\"}]\n", "spells only"},
		"no effects":       {strings.Replace(spellCard(""), "    effects:\n      script: x.lua\n      list: [{trigger: cast, text: \"Rút 1 lá.\"}]\n", "", 1), "needs effects"},
	}
	for name, c := range cases {
		_, _, _, err := LoadPool(tokenDir(t, c.yml))
		if err == nil || !strings.Contains(err.Error(), `card "x"`) || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", name, err, c.want)
		}
	}
}

func TestTokenCannotBeSpell(t *testing.T) {
	_, _, _, err := LoadPool(tokenDir(t, strings.Replace(slimeTokenYAML, "    atk: 1\n", "    type: spell\n    atk: 1\n", 1)))
	if err == nil {
		t.Fatal("a token with type: spell loaded")
	}
}

func TestCastKeyword(t *testing.T) {
	for _, k := range LiveKeywords() {
		if k.ID == "cast" {
			if k.Label != "Kích hoạt" || k.Color != "keyword.cast" {
				t.Fatalf("cast = %+v", k)
			}
			return
		}
	}
	t.Fatal("cast keyword not live")
}
