package cards

import (
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

const (
	forestEquip       = "    equip: {faction: forest}\n"
	equipTriggerLines = "    effects:\n      script: x.lua\n      list: [{trigger: equip_destroyed, text: \"hồi 4 HP.\"}]\n"
)

func TestEquipWithTriggerLoaded(t *testing.T) {
	pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("equip", forestEquip, textLine+equipTriggerLines)))
	if err != nil {
		t.Fatal(err)
	}
	c := pool["x"]
	if !slices.Equal(c.Effects, []engine.Effect{{Trigger: TriggerEquipDestroyed, Text: "hồi 4 HP."}}) || c.Equip.Faction != "forest" || c.Equip.ATK != 0 {
		t.Fatalf("card = %+v", c)
	}
}

func TestEquipTriggerValidated(t *testing.T) {
	monster := spellHeader + `  - id: x
    no: 1
    name: Quái thử
    atk: 1
    def: 1
    rarity: common
    printings: [{style: normal}]
` + equipTriggerLines
	for name, yml := range map[string]string{
		"no effect, no grant":   fieldSpell("equip", forestEquip, textLine),
		"destroyed on an equip": fieldSpell("equip", forestEquip, textLine+strings.Replace(equipTriggerLines, "equip_destroyed", "destroyed", 1)),
		"two effects":           fieldSpell("equip", forestEquip, textLine+strings.Replace(equipTriggerLines, "]\n", ", {trigger: kill, text: \"x\"}]\n", 1)),
		"on a monster":          monster,
		"on an instant":         spellCard("") + "",
		"on an environment":     fieldSpell("environment", envData, textLine+equipTriggerLines),
	} {
		if name == "on an instant" {
			yml = strings.Replace(spellCard(""), "{trigger: cast, text: \"Rút 1 lá.\"}", "{trigger: equip_destroyed, text: \"Rút 1 lá.\"}", 1)
		}
		_, _, _, err := LoadPool(tokenDir(t, yml))
		if err == nil || !strings.Contains(err.Error(), `"x"`) {
			t.Errorf("%s: err %v, want a load error naming card x", name, err)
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
