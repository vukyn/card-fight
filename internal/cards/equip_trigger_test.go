package cards

import (
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

const (
	forestEquip       = "    equip: {faction: forest}\n"
	equipTriggerLines = "    effects:\n      script: x.lua\n      list: [{trigger: equip_destroyed, text: \"hồi 4 HP.\", text_en: en}]\n"
)

func TestEquipWithTriggerLoaded(t *testing.T) {
	pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("equip", forestEquip, textLine+equipTriggerLines)))
	if err != nil {
		t.Fatal(err)
	}
	c := pool["x"]
	if !slices.Equal(c.Effects, []engine.Effect{{Trigger: TriggerEquipDestroyed, Text: "en"}}) || c.Equip.Faction != "forest" || c.Equip.ATK != 0 {
		t.Fatalf("card = %+v", c)
	}
}

func TestEquipTriggerValidated(t *testing.T) {
	monster := spellHeader + `  - id: x
    no: 1
    name: Quái thử
    name_vi: Quái thử
    atk: 1
    def: 1
    rarity: common
    printings: [{style: normal}]
` + equipTriggerLines
	onEquip := `is an equip spell and its effects may only use triggers "equip_attached", "equip_destroyed" and "kill"`
	forEquips := `trigger "equip_destroyed" is for equips only`
	for name, tc := range map[string]struct{ yml, want string }{
		"no effect, no grant":   {fieldSpell("equip", forestEquip, textLine), "needs equip: {atk}, {undying}, {def}, {taunt: true}, {flying: true} or {immune_effect_destroy: true}"},
		"destroyed on an equip": {fieldSpell("equip", forestEquip, textLine+strings.Replace(equipTriggerLines, "equip_destroyed", "destroyed", 1)), onEquip + `, not "destroyed"`},
		// EFX-053: a cast effect on an equip used to read "trigger cast is for equips only".
		"cast on an equip":  {fieldSpell("equip", forestEquip, textLine+strings.Replace(equipTriggerLines, "equip_destroyed", "cast", 1)), onEquip + `, not "cast"`},
		"same effect twice": {fieldSpell("equip", forestEquip, textLine+strings.Replace(equipTriggerLines, "]\n", ", {trigger: equip_destroyed, text: \"x\", text_en: en}]\n", 1)), "effect trigger \"equip_destroyed\" twice"},
		"on a monster":      {monster, forEquips},
		"on an instant":     {strings.Replace(spellCard(""), "{trigger: cast, text: \"Rút 1 lá.\", text_en: en}", "{trigger: equip_destroyed, text: \"Rút 1 lá.\", text_en: en}", 1), forEquips},
		"on an environment": {fieldSpell("environment", envData, textLine+equipTriggerLines), forEquips},
	} {
		_, _, _, err := LoadPool(tokenDir(t, tc.yml))
		if err == nil || !strings.Contains(err.Error(), `"x"`) || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err %v, want a load error naming card x with %q", name, err, tc.want)
		}
	}
}

func TestEquipDestroyedKeywordLive(t *testing.T) {
	for _, k := range LiveKeywords() {
		if k.ID == TriggerEquipDestroyed {
			if k.Label != "Khi quái được gắn bị phá" || k.Color != "keyword.equip_destroyed" || k.InText {
				t.Fatalf("keyword %+v", k)
			}
			return
		}
	}
	t.Fatal("equip_destroyed is not a live keyword")
}
