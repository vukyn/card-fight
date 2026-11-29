package cards

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

const continuousData = "    continuous: {turns: 3, upkeep_hp: 3, lock_opponent_attacks: true}\n"

func TestContinuousLoaded(t *testing.T) {
	pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("continuous", continuousData, textLine)))
	if err != nil {
		t.Fatal(err)
	}
	c := pool["x"]
	if c.Spell != engine.SpellContinuous || c.Continuous != (engine.ContinuousStats{Turns: 3, UpkeepHP: 3, LockOpponentAttacks: true}) || c.Text == "" {
		t.Fatalf("card = %+v", c)
	}
	// upkeep_hp is optional
	pool, _, _, err = LoadPool(tokenDir(t, fieldSpell("continuous", "    continuous: {turns: 2, lock_opponent_attacks: true}\n", textLine)))
	if err != nil {
		t.Fatal(err)
	}
	if got := pool["x"].Continuous; got != (engine.ContinuousStats{Turns: 2, LockOpponentAttacks: true}) {
		t.Fatalf("continuous = %+v", got)
	}
}

func TestContinuousValidated(t *testing.T) {
	monster := spellHeader + `  - id: x
    no: 1
    name: Quái thử
    name_vi: Quái thử
    atk: 1
    def: 1
    rarity: common
    printings: [{style: normal}]
` + continuousData
	effects := "    effects:\n      script: x.lua\n      list: [{trigger: cast, text: \"Rút 1 lá.\", text_en: en}]\n"
	for name, yml := range map[string]string{
		"no continuous": fieldSpell("continuous", "", textLine),
		"turns 0":       fieldSpell("continuous", "    continuous: {turns: 0, lock_opponent_attacks: true}\n", textLine),
		"turns 10":      fieldSpell("continuous", "    continuous: {turns: 10, lock_opponent_attacks: true}\n", textLine),
		"upkeep 0":      fieldSpell("continuous", "    continuous: {turns: 3, upkeep_hp: 0, lock_opponent_attacks: true}\n", textLine),
		"upkeep 100":    fieldSpell("continuous", "    continuous: {turns: 3, upkeep_hp: 100, lock_opponent_attacks: true}\n", textLine),
		"no lasting":    fieldSpell("continuous", "    continuous: {turns: 3, upkeep_hp: 3}\n", textLine),
		"lock false":    fieldSpell("continuous", "    continuous: {turns: 3, lock_opponent_attacks: false}\n", textLine),
		"effects":       fieldSpell("continuous", continuousData, textLine+effects),
		"no text":       fieldSpell("continuous", continuousData, ""),
		"on an instant": spellCard(continuousData),
		"on an equip":   fieldSpell("equip", equipData+continuousData, textLine),
		"on a monster":  monster,
	} {
		_, _, _, err := LoadPool(tokenDir(t, yml))
		if err == nil || !strings.Contains(err.Error(), `"x"`) {
			t.Errorf("%s: err %v, want a load error naming card x", name, err)
		}
	}
	// Strict decoding refuses an unknown sub-key (its error names the field, not the card).
	if _, _, _, err := LoadPool(tokenDir(t, fieldSpell("continuous", "    continuous: {turns: 3, lock_opponent_attacks: true, aura: 1}\n", textLine))); err == nil || !strings.Contains(err.Error(), "aura") {
		t.Errorf("unknown sub-key: err %v", err)
	}
}
