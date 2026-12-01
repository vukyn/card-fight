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

// wantLoadError loads yml and checks the error names card x and holds substr.
func wantLoadError(t *testing.T, name, yml, substr string) {
	t.Helper()
	_, _, _, err := LoadPool(tokenDir(t, yml))
	if err == nil || !strings.Contains(err.Error(), `"x"`) || !strings.Contains(err.Error(), substr) {
		t.Errorf("%s: err %v, want a load error naming card x with %q", name, err, substr)
	}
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

func TestContinuousEffectsNoTurnsMeansZero(t *testing.T) {
	for name, data := range map[string]string{
		"no block":        "",
		"block, no turns": "    continuous: {upkeep_hp: 2}\n",
	} {
		pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("continuous", data, textLine+effectsOf("per_turn"))))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := pool["x"].Continuous.Turns; got != 0 {
			t.Errorf("%s: Turns = %d, want 0 (never expires)", name, got)
		}
	}
}

func TestContinuousEffectTriggersValidated(t *testing.T) {
	for name, effects := range map[string]string{
		"cast":     effectsOf("cast"),
		"attacked": effectsOf("attacked"),
		"kill":     effectsOf("kill"),
		"mixed":    effectsOf("per_turn", "cast"),
	} {
		wantLoadError(t, name, fieldSpell("continuous", "", textLine+effects), "may only use")
	}
	wantLoadError(t, "duplicate", fieldSpell("continuous", "", textLine+effectsOf("turn_end", "turn_end")), "twice")
	noScript := "    effects:\n      list: [{trigger: per_turn, text: \"Hiệu ứng.\", text_en: en}]\n"
	wantLoadError(t, "no script", fieldSpell("continuous", "", textLine+noScript), "needs a script")
}

func TestContinuousNoTurnsOnlyWithEffects(t *testing.T) {
	wantLoadError(t, "no continuous", fieldSpell("continuous", "", textLine), "needs continuous")
	wantLoadError(t, "no turns", fieldSpell("continuous", "    continuous: {upkeep_hp: 3, lock_opponent_attacks: true}\n", textLine), "needs continuous")
	wantLoadError(t, "no lasting", fieldSpell("continuous", "    continuous: {turns: 3}\n", textLine), "needs continuous")
	// with effects, an out-of-range value is still refused
	wantLoadError(t, "turns 10", fieldSpell("continuous", "    continuous: {turns: 10}\n", textLine+effectsOf("per_turn")), "out of range 1-9")
	wantLoadError(t, "upkeep 100", fieldSpell("continuous", "    continuous: {upkeep_hp: 100}\n", textLine+effectsOf("per_turn")), "out of range 1-99")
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

func TestOnePerFieldRefused(t *testing.T) {
	const key = "one_per_field: true\n"
	monster := spellHeader + `  - id: x
    no: 1
    name: Quái thử
    name_vi: Quái thử
    atk: 1
    def: 1
    rarity: common
    printings: [{style: normal}]
    ` + key
	for name, yml := range map[string]string{
		"continuous without effects": fieldSpell("continuous", continuousData+"    "+key, textLine),
		"instant":                    spellCard("    " + key),
		"equip":                      fieldSpell("equip", equipData+"    "+key, textLine),
		"trap":                       trapCard("    " + key),
	} {
		wantLoadError(t, name, yml, "has one_per_field but is not a monster or a continuous spell with effects")
	}
	// A monster may carry it (EFX-061).
	pool, _, _, err := LoadPool(tokenDir(t, monster))
	if err != nil || !pool["x"].OnePerField {
		t.Fatalf("monster: err %v card %+v", err, pool["x"])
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
	const notContinuous = "has counters_start but is not a continuous spell with effects"
	for name, c := range map[string]struct{ yml, want string }{
		"unknown kind":               {with("{rage: 1}"), "must be one of bolt, elixir"},
		"unit kind":                  {with("{growth: 1}"), "must be one of bolt, elixir"},
		"zero":                       {with("{bolt: 0}"), "out of range 1-5"},
		"above bolt max":             {with("{bolt: 6}"), "out of range 1-5"},
		"above elixir max":           {with("{elixir: 4}"), "out of range 1-3"},
		"continuous without effects": {fieldSpell("continuous", continuousData+"    counters_start: {bolt: 1}\n", textLine), notContinuous},
		"instant":                    {spellCard("    counters_start: {bolt: 1}\n"), notContinuous},
		"equip":                      {fieldSpell("equip", equipData+"    counters_start: {bolt: 1}\n", textLine), notContinuous},
	} {
		wantLoadError(t, name, c.yml, c.want)
	}
}
