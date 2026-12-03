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
    name_vi: Phép thử
    type: spell
    spell: instant
    rarity: common
    printings: [{style: normal}]
    effects:
      script: x.lua
      list: [{trigger: cast, text: "Rút 1 lá.", text_en: en}]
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
		"    flying: true\n",
		"    water_immune: true\n", // RUL-020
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
    name_vi: Quái
    atk: 1
    def: 1
    rarity: common
    printings: [{style: normal}]
`

func TestSpellKindValidated(t *testing.T) {
	cases := map[string]struct{ yml, want string }{
		"no spell kind": {strings.Replace(spellCard(""), "    spell: instant\n", "", 1), "needs spell"},
		// An equip may carry only an equip_destroyed effect (EFX-048), so a cast effect is refused there.
		"equip":            {strings.Replace(spellCard(""), "spell: instant", "spell: equip", 1), `may only use triggers "equip_attached", "equip_destroyed" and "kill", not "cast"`},
		"environment":      {strings.Replace(spellCard(""), "spell: instant", "spell: environment", 1), "may only use trigger"},
		"bogus kind":       {strings.Replace(spellCard(""), "spell: instant", "spell: bogus", 1), "bogus"},
		"spell on monster": {spellHeader + monsterBody + "    spell: instant\n", "not a spell"},
		"bogus type":       {spellHeader + monsterBody + "    type: bogus\n", "bogus"},
		"non-cast trigger": {strings.Replace(spellCard(""), "trigger: cast", "trigger: kill", 1), "spells only"},
		"cast on monster":  {spellHeader + monsterBody + "    effects:\n      script: x.lua\n      list: [{trigger: cast, text: \"x\", text_en: en}]\n", "spells only"},
		"no effects":       {strings.Replace(spellCard(""), "    effects:\n      script: x.lua\n      list: [{trigger: cast, text: \"Rút 1 lá.\", text_en: en}]\n", "", 1), "needs effects"},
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

// fieldSpell is a valid field spell of the given kind with extra lines appended.
func fieldSpell(kind, data, extra string) string {
	return spellHeader + `  - id: x
    no: 1
    name: Phép thử
    name_vi: Phép thử
    type: spell
    spell: ` + kind + `
    rarity: common
    printings: [{style: normal}]
` + data + extra
}

const (
	equipData = "    equip: {atk: 2}\n"
	envData   = "    environment: {atk: 1, faction: forest}\n"
	textLine  = "    text: \"Quái được trang bị +2 ATK.\"\n    text_en: en\n"
)

func TestEquipLoaded(t *testing.T) {
	pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("equip", equipData, textLine)))
	if err != nil {
		t.Fatal(err)
	}
	c := pool["x"]
	if !c.IsSpell() || c.Spell != engine.SpellEquip || c.Equip.ATK != 2 || c.Text != "en" {
		t.Fatalf("card = %+v", c)
	}
}

func TestEnvironmentLoaded(t *testing.T) {
	pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("environment", envData, textLine)))
	if err != nil {
		t.Fatal(err)
	}
	c := pool["x"]
	if c.Spell != engine.SpellEnvironment || c.Environment.ATK != 1 || c.Environment.Faction != "forest" {
		t.Fatalf("card = %+v", c)
	}
	// faction is optional
	if _, _, _, err := LoadPool(tokenDir(t, fieldSpell("environment", "    environment: {atk: 9}\n", textLine))); err != nil {
		t.Fatal(err)
	}
}

const perTurnEffects = "    effects:\n      script: x.lua\n      list: [{trigger: per_turn, text: \"Rút 1 lá.\", text_en: en}]\n"

func TestEnvironmentWithEffectLoaded(t *testing.T) {
	// per_turn effect, no environment block at all
	pool, meta, _, err := LoadPool(tokenDir(t, fieldSpell("environment", "", textLine+perTurnEffects)))
	if err != nil {
		t.Fatal(err)
	}
	if c := pool["x"]; c.Environment.ATK != 0 || !c.HasTrigger(TriggerPerTurn) {
		t.Fatalf("card = %+v", c)
	}
	if m := meta["x"].Effects; m == nil || m.Script != "x.lua" {
		t.Fatalf("meta = %+v", m)
	}
	// atk and effect together
	pool, _, _, err = LoadPool(tokenDir(t, fieldSpell("environment", envData, textLine+perTurnEffects)))
	if err != nil || pool["x"].Environment.ATK != 1 {
		t.Fatalf("both: %v %+v", err, pool["x"])
	}
}

func TestEnvironmentEffectsValidated(t *testing.T) {
	cases := map[string]string{
		"kill trigger":     fieldSpell("environment", "", textLine+strings.Replace(perTurnEffects, "per_turn", "kill", 1)),
		"cast trigger":     fieldSpell("environment", "", textLine+strings.Replace(perTurnEffects, "per_turn", "cast", 1)),
		"no script":        fieldSpell("environment", "", textLine+strings.Replace(perTurnEffects, "script: x.lua\n      ", "", 1)),
		"effects atk 0":    fieldSpell("environment", "    environment: {atk: 0}\n", textLine+perTurnEffects),
		"effects atk 10":   fieldSpell("environment", "    environment: {atk: 10}\n", textLine+perTurnEffects),
		"no atk no effect": fieldSpell("environment", "    environment: {faction: forest}\n", textLine),
	}
	for name, yml := range cases {
		_, _, _, err := LoadPool(tokenDir(t, yml))
		if err == nil || !strings.Contains(err.Error(), `card "x"`) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestFieldSpellValidated(t *testing.T) {
	long := "    text: \"" + strings.Repeat("a", 201) + "\"\n    text_en: en\n"
	cases := map[string]string{
		"equip without data":      fieldSpell("equip", "", textLine),
		"equip atk 0":             fieldSpell("equip", "    equip: {atk: 0}\n", textLine),
		"equip atk 10":            fieldSpell("equip", "    equip: {atk: 10}\n", textLine),
		"equip atk missing":       fieldSpell("equip", "    equip: {}\n", textLine),
		"equip on instant":        strings.Replace(spellCard(equipData), "spell: instant", "spell: instant", 1),
		"equip on monster":        spellHeader + monsterBody + equipData,
		"environment on equip":    fieldSpell("equip", equipData+envData, textLine),
		"env without data":        fieldSpell("environment", "", textLine),
		"env atk 0":               fieldSpell("environment", "    environment: {atk: 0}\n", textLine),
		"env atk 10":              fieldSpell("environment", "    environment: {atk: 10}\n", textLine),
		"env unknown faction":     fieldSpell("environment", "    environment: {atk: 1, faction: nope}\n", textLine),
		"environment on instant":  spellCard(envData),
		"environment on monster":  spellHeader + monsterBody + envData,
		"equip with effects":      fieldSpell("equip", equipData, textLine+"    effects:\n      script: x.lua\n      list: [{trigger: cast, text: \"x\", text_en: en}]\n"),
		"env with effects":        fieldSpell("environment", envData, textLine+"    effects:\n      script: x.lua\n      list: [{trigger: cast, text: \"x\", text_en: en}]\n"),
		"equip without text":      fieldSpell("equip", equipData, ""),
		"env without text":        fieldSpell("environment", envData, ""),
		"equip blank text":        fieldSpell("equip", equipData, "    text: \"   \"\n    text_en: en\n"),
		"text on monster":         spellHeader + monsterBody + textLine,
		"text on instant":         spellCard(textLine),
		"text over 200 runes":     fieldSpell("equip", equipData, long),
		"equip with monster keys": fieldSpell("equip", equipData, textLine+"    atk: 1\n"),
	}
	for name, yml := range cases {
		_, _, _, err := LoadPool(tokenDir(t, yml))
		if err == nil || !strings.Contains(err.Error(), `card "x"`) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	// exactly 200 runes passes
	ok := "    text: \"" + strings.Repeat("ă", 200) + "\"\n    text_en: en\n"
	if _, _, _, err := LoadPool(tokenDir(t, fieldSpell("equip", equipData, ok))); err != nil {
		t.Errorf("200 runes: %v", err)
	}
}

func TestEquipGrantsLoaded(t *testing.T) {
	cases := map[string]engine.EquipStats{
		"    equip: {undying: 1, faction: dragon}\n":  {Undying: 1, Faction: "dragon"},
		"    equip: {atk: 2, undying: 1}\n":           {ATK: 2, Undying: 1},
		"    equip: {taunt: true, faction: knight}\n": {Taunt: true, Faction: "knight"},
	}
	for data, want := range cases {
		pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("equip", data, textLine)))
		if err != nil {
			t.Fatalf("%q: %v", data, err)
		}
		if got := pool["x"].Equip; got != want {
			t.Errorf("%q: equip = %+v, want %+v", data, got, want)
		}
	}
}

func TestEquipGrantsValidated(t *testing.T) {
	cases := map[string]string{
		"    equip: {}\n":                           "needs equip: {atk}, {undying}, {def}, {taunt: true}, {flying: true} or {immune_effect_destroy: true}",
		"    equip: {taunt: false}\n":               "needs equip: {atk}, {undying}, {def}, {taunt: true}, {flying: true} or {immune_effect_destroy: true}",
		"    equip: {faction: knight}\n":            "needs equip: {atk}, {undying}, {def}, {taunt: true}, {flying: true} or {immune_effect_destroy: true}",
		"    equip: {undying: 0}\n":                 "equip.undying 0 out of range 1-9",
		"    equip: {undying: 10}\n":                "equip.undying 10 out of range 1-9",
		"    equip: {undying: 1, faction: elves}\n": `equip.faction "elves" is not a known faction`,
	}
	for data, want := range cases {
		_, _, _, err := LoadPool(tokenDir(t, fieldSpell("equip", data, textLine)))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err = %v, want %q", data, err, want)
		}
	}
}

// TestEquipTauntLoaded: taunt: true sets the grant; taunt: false is the same as absent.
func TestEquipTauntLoaded(t *testing.T) {
	pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("equip", "    equip: {taunt: true}\n", textLine)))
	if err != nil {
		t.Fatal(err)
	}
	if got := pool["x"].Equip; got != (engine.EquipStats{Taunt: true}) {
		t.Fatalf("equip = %+v", got)
	}
	pool, _, _, err = LoadPool(tokenDir(t, fieldSpell("equip", "    equip: {atk: 2, taunt: false}\n", textLine)))
	if err != nil {
		t.Fatal(err)
	}
	if got := pool["x"].Equip; got != (engine.EquipStats{ATK: 2}) {
		t.Fatalf("equip = %+v", got)
	}
}

// TestEquipImmuneLoaded (EFX-055, Arcane Ward): immune_effect_destroy: true is a grant on its own.
func TestEquipImmuneLoaded(t *testing.T) {
	pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("equip", "    equip: {immune_effect_destroy: true}\n", textLine)))
	if err != nil {
		t.Fatal(err)
	}
	if got := pool["x"].Equip; got != (engine.EquipStats{ImmuneEffectDestroy: true}) {
		t.Fatalf("equip = %+v", got)
	}
}

// TestEquipNeedsAGrant: an equip with no atk, undying, taunt: true or immune_effect_destroy: true is refused.
func TestEquipNeedsAGrant(t *testing.T) {
	for _, data := range []string{"    equip: {}\n", "    equip: {taunt: false}\n", "    equip: {faction: knight}\n", "    equip: {immune_effect_destroy: false}\n"} {
		_, _, _, err := LoadPool(tokenDir(t, fieldSpell("equip", data, textLine)))
		if err == nil || !strings.Contains(err.Error(), "needs equip: {atk}, {undying}, {def}, {taunt: true}, {flying: true} or {immune_effect_destroy: true}") {
			t.Errorf("%q: err = %v", data, err)
		}
	}
}

// sanctuaryYAML is a monster "egg" plus an environment "x" whose sacrifice_weight line is sw.
func sanctuaryYAML(sw string) string {
	return fieldSpell("environment", "    environment: {atk: 1"+sw+"}\n", textLine) + `  - id: egg
    no: 2
    name: Egg
    name_vi: Egg
    atk: 0
    def: 1
    rarity: common
    printings: [{style: normal}]
`
}

func TestEnvironmentSacrificeWeightLoaded(t *testing.T) {
	pool, _, _, err := LoadPool(tokenDir(t, sanctuaryYAML(", sacrifice_weight: {id: egg, weight: 2}")))
	if err != nil {
		t.Fatal(err)
	}
	if got := pool["x"].Environment.SacrificeWeight; got != (engine.SacrificeWeight{ID: "egg", Weight: 2}) {
		t.Fatalf("sacrifice_weight = %+v", got)
	}
}

func TestEnvironmentSacrificeWeightValidated(t *testing.T) {
	cases := map[string]string{
		"weight 1":      ", sacrifice_weight: {id: egg, weight: 1}",
		"weight 4":      ", sacrifice_weight: {id: egg, weight: 4}",
		"no weight":     ", sacrifice_weight: {id: egg}",
		"no id":         ", sacrifice_weight: {weight: 2}",
		"unknown card":  ", sacrifice_weight: {id: nope, weight: 2}",
		"names a spell": ", sacrifice_weight: {id: x, weight: 2}",
		"names a token": ", sacrifice_weight: {id: slime_token, weight: 2}",
	}
	for name, sw := range cases {
		_, _, _, err := LoadPool(tokenDir(t, sanctuaryYAML(sw)+slimeTokenYAML))
		if err == nil || !strings.Contains(err.Error(), `"x"`) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	// strict decoding refuses an unknown key
	if _, _, _, err := LoadPool(tokenDir(t, sanctuaryYAML(", sacrifice_weight: {id: egg, weight: 2, bogus: 1}"))); err == nil {
		t.Error("unknown subkey loaded")
	}
}
