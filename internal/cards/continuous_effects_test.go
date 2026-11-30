package cards

import (
	"strings"
	"testing"
)

// effectsOf builds an effects block listing the given triggers.
func effectsOf(triggers ...string) string {
	var list []string
	for _, trigger := range triggers {
		list = append(list, "{trigger: "+trigger+", text: \"Hiệu ứng.\", text_en: en}")
	}
	return "    effects:\n      script: x.lua\n      list: [" + strings.Join(list, ", ") + "]\n"
}

func TestContinuousWithEffectsLoads(t *testing.T) {
	yml := fieldSpell("continuous", "", textLine+effectsOf("turn_start", "turn_end", "per_turn"))
	pool, meta, _, err := LoadPool(tokenDir(t, yml))
	if err != nil {
		t.Fatal(err)
	}
	c := pool["x"]
	if len(c.Effects) != 3 || c.Continuous.Turns != 0 || c.Continuous.UpkeepHP != 0 || meta["x"].Effects == nil {
		t.Fatalf("card = %+v", c)
	}
	// turns and upkeep are still honoured beside effects
	yml = fieldSpell("continuous", "    continuous: {turns: 4, upkeep_hp: 2}\n", textLine+effectsOf("per_turn"))
	pool, _, _, err = LoadPool(tokenDir(t, yml))
	if err != nil {
		t.Fatal(err)
	}
	if got := pool["x"].Continuous; got.Turns != 4 || got.UpkeepHP != 2 {
		t.Fatalf("continuous = %+v", got)
	}
}

func TestContinuousEffectTriggersValidated(t *testing.T) {
	for name, effects := range map[string]string{
		"cast":      effectsOf("cast"),
		"attacked":  effectsOf("attacked"),
		"kill":      effectsOf("kill"),
		"mixed":     effectsOf("per_turn", "cast"),
		"duplicate": effectsOf("turn_end", "turn_end"),
	} {
		_, _, _, err := LoadPool(tokenDir(t, fieldSpell("continuous", "", textLine+effects)))
		if err == nil || !strings.Contains(err.Error(), `"x"`) {
			t.Errorf("%s: err %v, want a load error naming card x", name, err)
		}
	}
	// script is required
	noScript := "    effects:\n      list: [{trigger: per_turn, text: \"Hiệu ứng.\", text_en: en}]\n"
	if _, _, _, err := LoadPool(tokenDir(t, fieldSpell("continuous", "", textLine+noScript))); err == nil {
		t.Error("no script: want a load error")
	}
}

func TestContinuousNoTurnsOnlyWithEffects(t *testing.T) {
	for name, data := range map[string]string{
		"no continuous": "",
		"no turns":      "    continuous: {upkeep_hp: 3, lock_opponent_attacks: true}\n",
		"no lasting":    "    continuous: {turns: 3}\n",
	} {
		if _, _, _, err := LoadPool(tokenDir(t, fieldSpell("continuous", data, textLine))); err == nil {
			t.Errorf("%s without effects: want a load error", name)
		}
	}
	// with effects, an out-of-range turns is still refused
	if _, _, _, err := LoadPool(tokenDir(t, fieldSpell("continuous", "    continuous: {turns: 10}\n", textLine+effectsOf("per_turn")))); err == nil {
		t.Error("turns 10 with effects: want a load error")
	}
}

func TestOnePerFieldParsed(t *testing.T) {
	yml := fieldSpell("continuous", "    one_per_field: true\n", textLine+effectsOf("per_turn"))
	pool, _, _, err := LoadPool(tokenDir(t, yml))
	if err != nil {
		t.Fatal(err)
	}
	if !pool["x"].OnePerField {
		t.Fatalf("OnePerField not set: %+v", pool["x"])
	}
	pool, _, _, err = LoadPool(tokenDir(t, fieldSpell("continuous", "", textLine+effectsOf("per_turn"))))
	if err != nil || pool["x"].OnePerField {
		t.Fatalf("default: err %v card %+v", err, pool["x"])
	}
}

func TestCountersStartValidated(t *testing.T) {
	with := func(counters string) string {
		return fieldSpell("continuous", "    counters_start: "+counters+"\n", textLine+effectsOf("per_turn"))
	}
	pool, _, _, err := LoadPool(tokenDir(t, with("{bolt: 5, elixir: 1}")))
	if err != nil {
		t.Fatal(err)
	}
	if got := pool["x"].CountersStart; len(got) != 2 || got["bolt"] != 5 || got["elixir"] != 1 {
		t.Fatalf("counters_start = %v", got)
	}
	for name, yml := range map[string]string{
		"unknown kind":               with("{rage: 1}"),
		"unit kind":                  with("{growth: 1}"),
		"zero":                       with("{bolt: 0}"),
		"above bolt max":             with("{bolt: 6}"),
		"above elixir max":           with("{elixir: 4}"),
		"continuous without effects": fieldSpell("continuous", continuousData+"    counters_start: {bolt: 1}\n", textLine),
		"instant":                    spellCard("    counters_start: {bolt: 1}\n"),
		"equip":                      fieldSpell("equip", equipData+"    counters_start: {bolt: 1}\n", textLine),
	} {
		_, _, _, err := LoadPool(tokenDir(t, yml))
		if err == nil || !strings.Contains(err.Error(), `"x"`) {
			t.Errorf("%s: err %v, want a load error naming card x", name, err)
		}
	}
}
