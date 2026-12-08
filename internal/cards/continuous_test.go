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

// EFX-090: opp_heal_to_damage is a lasting effect of its own, alone or beside the attack lock, and
// only on a continuous spell.
func TestContinuousHealCurse(t *testing.T) {
	for data, want := range map[string]engine.ContinuousStats{
		"    continuous: {turns: 5, opp_heal_to_damage: true}\n":                              {Turns: 5, OppHealToDamage: true},
		"    continuous: {turns: 2, lock_opponent_attacks: true, opp_heal_to_damage: true}\n": {Turns: 2, LockOpponentAttacks: true, OppHealToDamage: true},
		"    continuous: {turns: 3, upkeep_hp: 1, opp_heal_to_damage: true}\n":                {Turns: 3, UpkeepHP: 1, OppHealToDamage: true},
	} {
		pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("continuous", data, textLine)))
		if err != nil {
			t.Fatalf("%q: %v", data, err)
		}
		if got := pool["x"].Continuous; got != want {
			t.Errorf("%q: continuous = %+v, want %+v", data, got, want)
		}
	}
	// A continuous spell with effects may carry it too.
	scripted := "    effects:\n      script: x.lua\n      list: [{trigger: turn_end, text: \"Rút 1 lá.\", text_en: en}]\n"
	pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("continuous", "    continuous: {turns: 5, opp_heal_to_damage: true}\n", textLine+scripted)))
	if err != nil {
		t.Fatalf("with effects: %v", err)
	}
	if got := pool["x"].Continuous; got != (engine.ContinuousStats{Turns: 5, OppHealToDamage: true}) {
		t.Errorf("with effects: continuous = %+v", got)
	}
	healCurse := "    continuous: {turns: 5, opp_heal_to_damage: true}\n"
	for name, yml := range map[string]string{
		"curse false":    fieldSpell("continuous", "    continuous: {turns: 5, opp_heal_to_damage: false}\n", textLine),
		"both false":     fieldSpell("continuous", "    continuous: {turns: 5, lock_opponent_attacks: false, opp_heal_to_damage: false}\n", textLine),
		"no turns":       fieldSpell("continuous", "    continuous: {opp_heal_to_damage: true}\n", textLine),
		"on an instant":  spellCard(healCurse),
		"on an equip":    fieldSpell("equip", equipData+healCurse, textLine),
		"on environment": fieldSpell("environment", "    environment: {atk: 1}\n"+healCurse, textLine),
	} {
		_, _, _, err := LoadPool(tokenDir(t, yml))
		if err == nil || !strings.Contains(err.Error(), `"x"`) {
			t.Errorf("%s: err %v, want a load error naming card x", name, err)
		}
	}
}

// EFX-080: negate_monsters is a lasting effect of its own; cast_hp (1-99) is the HP paid to cast.
func TestContinuousNegateMonstersAndCastHP(t *testing.T) {
	for data, want := range map[string]engine.ContinuousStats{
		"    continuous: {turns: 3, cast_hp: 4, negate_monsters: true}\n":       {Turns: 3, CastHP: 4, NegateMonsters: true},
		"    continuous: {turns: 3, negate_monsters: true}\n":                   {Turns: 3, NegateMonsters: true},
		"    continuous: {turns: 2, cast_hp: 1, lock_opponent_attacks: true}\n": {Turns: 2, CastHP: 1, LockOpponentAttacks: true},
	} {
		pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("continuous", data, textLine)))
		if err != nil {
			t.Fatalf("%q: %v", data, err)
		}
		if got := pool["x"].Continuous; got != want {
			t.Errorf("%q: continuous = %+v, want %+v", data, got, want)
		}
	}
	scripted := "    effects:\n      script: x.lua\n      list: [{trigger: turn_end, text: \"Rút 1 lá.\", text_en: en}]\n"
	pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("continuous", "    continuous: {cast_hp: 2, negate_monsters: true}\n", textLine+scripted)))
	if err != nil {
		t.Fatalf("with effects: %v", err)
	}
	if got := pool["x"].Continuous; got != (engine.ContinuousStats{CastHP: 2, NegateMonsters: true}) {
		t.Errorf("with effects: continuous = %+v", got)
	}
	negate := "    continuous: {turns: 3, negate_monsters: true}\n"
	for name, yml := range map[string]string{
		"negate false":      fieldSpell("continuous", "    continuous: {turns: 3, negate_monsters: false}\n", textLine),
		"cast_hp alone":     fieldSpell("continuous", "    continuous: {turns: 3, cast_hp: 4}\n", textLine),
		"cast_hp 0":         fieldSpell("continuous", "    continuous: {turns: 3, cast_hp: 0, negate_monsters: true}\n", textLine),
		"cast_hp 100":       fieldSpell("continuous", "    continuous: {turns: 3, cast_hp: 100, negate_monsters: true}\n", textLine),
		"effects cast_hp 0": fieldSpell("continuous", "    continuous: {cast_hp: 0}\n", textLine+scripted),
		"on an instant":     spellCard(negate),
		"on an equip":       fieldSpell("equip", equipData+negate, textLine),
	} {
		_, _, _, err := LoadPool(tokenDir(t, yml))
		if err == nil || !strings.Contains(err.Error(), `"x"`) {
			t.Errorf("%s: err %v, want a load error naming card x", name, err)
		}
	}
}

// EFX-085: faction_limit (one_each | one_faction) is a lasting effect of its own, on a continuous
// spell only.
func TestContinuousFactionLimit(t *testing.T) {
	for data, want := range map[string]engine.ContinuousStats{
		"    continuous: {turns: 5, faction_limit: one_each}\n":    {Turns: 5, FactionLimit: engine.FactionLimitOneEach},
		"    continuous: {turns: 5, faction_limit: one_faction}\n": {Turns: 5, FactionLimit: engine.FactionLimitOneFaction},
	} {
		pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("continuous", data, textLine)))
		if err != nil {
			t.Fatalf("%q: %v", data, err)
		}
		if got := pool["x"].Continuous; got != want {
			t.Errorf("%q: continuous = %+v, want %+v", data, got, want)
		}
	}
	limit := "    continuous: {turns: 5, faction_limit: one_each}\n"
	for name, yml := range map[string]string{
		"unknown value": fieldSpell("continuous", "    continuous: {turns: 5, faction_limit: two_each}\n", textLine),
		"empty value":   fieldSpell("continuous", "    continuous: {turns: 5, faction_limit: \"\"}\n", textLine),
		"on an instant": spellCard(limit),
		"on an equip":   fieldSpell("equip", equipData+limit, textLine),
	} {
		_, _, _, err := LoadPool(tokenDir(t, yml))
		if err == nil || !strings.Contains(err.Error(), `"x"`) {
			t.Errorf("%s: err %v, want a load error naming card x", name, err)
		}
	}
}

// EFX-085: Law of One and Single Banner ship as faction-less BAS continuous spells, 5 turns.
func TestShippedFactionLimitSpells(t *testing.T) {
	pool, meta, _, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	for id, limit := range map[string]string{"law_of_one": engine.FactionLimitOneEach, "single_banner": engine.FactionLimitOneFaction} {
		c := pool[id]
		want := engine.ContinuousStats{Turns: 5, FactionLimit: limit}
		if c.Spell != engine.SpellContinuous || c.Faction != "" || c.Continuous != want || meta[id].Series.Code != "BAS" {
			t.Errorf("%s: spell %q faction %q continuous %+v series %q", id, c.Spell, c.Faction, c.Continuous, meta[id].Series.Code)
		}
	}
}

// EFX-089: opp_effect_damage_bonus (1-9) is a lasting effect of its own, on a continuous spell only.
func TestContinuousEffectDamageBonus(t *testing.T) {
	for data, want := range map[string]engine.ContinuousStats{
		"    continuous: {turns: 5, opp_effect_damage_bonus: 1}\n":                           {Turns: 5, OppEffectDamageBonus: 1},
		"    continuous: {turns: 2, opp_effect_damage_bonus: 9, opp_heal_to_damage: true}\n": {Turns: 2, OppEffectDamageBonus: 9, OppHealToDamage: true},
	} {
		pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("continuous", data, textLine)))
		if err != nil {
			t.Fatalf("%q: %v", data, err)
		}
		if got := pool["x"].Continuous; got != want {
			t.Errorf("%q: continuous = %+v, want %+v", data, got, want)
		}
	}
	scripted := "    effects:\n      script: x.lua\n      list: [{trigger: turn_end, text: \"Rút 1 lá.\", text_en: en}]\n"
	pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("continuous", "    continuous: {turns: 5, opp_effect_damage_bonus: 2}\n", textLine+scripted)))
	if err != nil {
		t.Fatalf("with effects: %v", err)
	}
	if got := pool["x"].Continuous; got != (engine.ContinuousStats{Turns: 5, OppEffectDamageBonus: 2}) {
		t.Errorf("with effects: continuous = %+v", got)
	}
	bonus := "    continuous: {turns: 5, opp_effect_damage_bonus: 1}\n"
	for name, yml := range map[string]string{
		"zero":           fieldSpell("continuous", "    continuous: {turns: 5, opp_effect_damage_bonus: 0}\n", textLine),
		"too big":        fieldSpell("continuous", "    continuous: {turns: 5, opp_effect_damage_bonus: 10}\n", textLine),
		"scripted zero":  fieldSpell("continuous", "    continuous: {turns: 5, opp_effect_damage_bonus: 0}\n", textLine+scripted),
		"no turns":       fieldSpell("continuous", "    continuous: {opp_effect_damage_bonus: 1}\n", textLine),
		"on an instant":  spellCard(bonus),
		"on an equip":    fieldSpell("equip", equipData+bonus, textLine),
		"on environment": fieldSpell("environment", "    environment: {atk: 1}\n"+bonus, textLine),
	} {
		_, _, _, err := LoadPool(tokenDir(t, yml))
		if err == nil || !strings.Contains(err.Error(), `"x"`) {
			t.Errorf("%s: err %v, want a load error naming card x", name, err)
		}
	}
}
