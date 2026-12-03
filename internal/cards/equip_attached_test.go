package cards

import (
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-061: the equip_attached trigger, summon_by_tag and one_per_field on a monster.

const attachedBoth = "    effects:\n      script: x.lua\n      list: [{trigger: equip_attached, text: \"Khi gắn.\", text_en: en}, {trigger: equip_destroyed, text: \"Khi phá.\", text_en: en}]\n"

func monsterWith(extra string) string {
	return spellHeader + `  - id: x
    no: 1
    name: Quái thử
    name_vi: Quái thử
    atk: 1
    def: 1
    rarity: common
    printings: [{style: normal}]
` + extra
}

func TestEquipListsAttachedAndDestroyed(t *testing.T) {
	for name, effects := range map[string]string{
		"both":     attachedBoth,
		"attached": strings.Replace(equipTriggerLines, "equip_destroyed", "equip_attached", 1),
	} {
		pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("equip", forestEquip, textLine+effects)))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		triggers := []string{}
		for _, e := range pool["x"].Effects {
			triggers = append(triggers, e.Trigger)
		}
		want := []string{TriggerEquipAttached}
		if name == "both" {
			want = append(want, TriggerEquipDestroyed)
		}
		if !slices.Equal(triggers, want) {
			t.Errorf("%s: triggers %v, want %v", name, triggers, want)
		}
	}
}

func TestEquipAttachedValidated(t *testing.T) {
	attachedLines := strings.Replace(equipTriggerLines, "equip_destroyed", "equip_attached", 1)
	both := `triggers "equip_attached", "equip_destroyed" and "kill"`
	for name, tc := range map[string]struct{ yml, want string }{
		"on a monster": {monsterWith(attachedLines), `trigger "equip_attached" is for equips only`},
		"on an instant": {strings.Replace(spellCard(""), "{trigger: cast, text: \"Rút 1 lá.\", text_en: en}", "{trigger: equip_attached, text: \"Rút 1 lá.\", text_en: en}", 1),
			`trigger "equip_attached" is for equips only`},
		"on an environment": {fieldSpell("environment", envData, textLine+attachedLines), `trigger "equip_attached" is for equips only`},
		"twice":             {fieldSpell("equip", forestEquip, textLine+strings.Replace(attachedLines, "]\n", ", {trigger: equip_attached, text: \"x\", text_en: en}]\n", 1)), `effect trigger "equip_attached" twice`},
		"other trigger":     {fieldSpell("equip", forestEquip, textLine+strings.Replace(attachedLines, "equip_attached", "destroyed", 1)), both + `, not "destroyed"`},
	} {
		wantLoadError(t, name, tc.yml, tc.want)
	}
}

func TestEquipAttachedKeywordLive(t *testing.T) {
	for _, k := range LiveKeywords() {
		if k.ID == TriggerEquipAttached {
			if k.Label != "Khi gắn" || k.LabelEN != "When attached" || k.Color != "keyword.equip_attached" || k.InText || !k.Live {
				t.Fatalf("keyword %+v", k)
			}
			if !slices.Contains(Triggers, TriggerEquipAttached) {
				t.Fatalf("not a trigger: %v", Triggers)
			}
			return
		}
	}
	t.Fatal("equip_attached is not a live keyword")
}

func TestSummonByTagLoaded(t *testing.T) {
	pool, _, _, err := LoadPool(tokenDir(t, monsterWith("    summon_by_tag: offering\n    one_per_field: true\n")))
	if err != nil {
		t.Fatal(err)
	}
	if c := pool["x"]; c.SummonByTag != "offering" || !c.OnePerField {
		t.Fatalf("card %+v", c)
	}
	pool, _, _, err = LoadPool(tokenDir(t, monsterWith("")))
	if err != nil || pool["x"].SummonByTag != "" || pool["x"].OnePerField {
		t.Fatalf("default: err %v card %+v", err, pool["x"])
	}
}

func TestSummonByTagValidated(t *testing.T) {
	const key = "summon_by_tag: offering\n"
	wantLoadError(t, "unknown tag", monsterWith("    summon_by_tag: nope\n"), `summon_by_tag "nope" is not a known tag`)
	wantLoadError(t, "on an instant", spellCard("    "+key), "cannot have summon_by_tag")
	wantLoadError(t, "on an equip", fieldSpell("equip", equipData+"    "+key, textLine), "cannot have summon_by_tag")
	wantLoadError(t, "on a trap", trapCard("    "+key), "cannot have summon_by_tag")
	// A token has no such key at all.
	tok := spellHeader + "tokens:\n  - id: x_token\n    name: T\n    name_vi: T\n    atk: 1\n    def: 1\n    printings: [{style: normal}]\n    " + key
	if _, _, _, err := LoadPool(tokenDir(t, tok)); err == nil {
		t.Fatal("a token with summon_by_tag loaded")
	}
}

func TestFactionDocLinesForMonsterFlags(t *testing.T) {
	cell := factionDocEffectCell(engine.Card{ID: "x", Name: "X", SummonByTag: "offering", OnePerField: true}, CardMeta{})
	for _, want := range []string{"Chỉ lên sân bằng hiệu ứng của lá Lễ vật.", "Mỗi sân 1 lá."} {
		if !strings.Contains(cell, want) {
			t.Errorf("cell %q lacks %q", cell, want)
		}
	}
}
