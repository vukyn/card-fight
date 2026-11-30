package cards

import (
	"os"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
	"gopkg.in/yaml.v3"
)

// tayDuWave is the first Tây Du wave (CRD-016): MYT nos 11-29, Phe Tây Du. Each task of the wave adds its
// rows; the stats, rarities and texts are the owner-approved ones of the wave spec.
type tayDuRow struct {
	no, atk, def int
	rarity, kind string
	flying       bool
	undying      int
	printings    []string
}

var (
	tayDuMonster = []string{"normal", "foil"}
	tayDuSpell   = []string{"normal", "foil", "fullart"}
	// A legendary also gets fullart (owner 2026-11-30).
	tayDuLegendary = tayDuSpell
	tayDuWave      = map[string]tayDuRow{
		"sun_wukong":                  {11, 7, 5, "legendary", "", true, 2, tayDuLegendary},
		"zhu_bajie":                   {12, 5, 6, "epic", "", false, 0, tayDuMonster},
		"sha_wujing":                  {13, 2, 5, "common", "", false, 0, tayDuMonster},
		"flowing_sand_river":          {14, 0, 0, "common", engine.CardTypeTrap, false, 0, tayDuSpell},
		"jade_emperor":                {15, 4, 8, "legendary", "", false, 0, tayDuLegendary},
		"erlang_shen":                 {16, 6, 4, "epic", "", false, 0, tayDuMonster},
		"nezha":                       {17, 4, 2, "rare", "", true, 0, tayDuMonster},
		"taishang_laojun":             {18, 1, 4, "rare", "", false, 0, tayDuMonster},
		"guanyin":                     {19, 2, 6, "epic", "", false, 0, tayDuMonster},
		"heavenly_soldier":            {20, 4, 2, "common", "", false, 0, tayDuMonster},
		"five_elements_mountain":      {21, 0, 0, "rare", engine.CardTypeSpell, false, 0, tayDuSpell},
		"peach_of_immortality":        {22, 0, 0, "rare", engine.CardTypeSpell, false, 0, tayDuSpell},
		"heavenly_palace":             {23, 0, 0, "epic", engine.CardTypeSpell, false, 0, tayDuSpell},
		"heavens_net":                 {24, 0, 0, "rare", engine.CardTypeTrap, false, 0, tayDuSpell},
		"seventy_two_transformations": {25, 0, 0, "rare", engine.CardTypeTrap, false, 0, tayDuSpell},
		"flower_fruit_mountain":       {29, 0, 0, "rare", engine.CardTypeSpell, false, 0, tayDuSpell},
		"red_boy":                     {26, 4, 1, "rare", "", false, 0, tayDuMonster},
		"white_bone_demon":            {27, 2, 2, "common", "", false, 0, tayDuMonster},
		"minor_demon":                 {28, 2, 1, "common", "", false, 0, tayDuMonster},
		"tang_sanzang":                {30, 0, 4, "rare", "", false, 0, tayDuMonster},
		"white_dragon_horse":          {31, 3, 2, "rare", "", true, 0, tayDuMonster},
		"bull_demon_king":             {32, 7, 6, "legendary", "", false, 0, tayDuLegendary},
		"ruyi_jingu_bang":             {33, 0, 0, "epic", engine.CardTypeSpell, false, 0, tayDuSpell},
		"princess_iron_fan":           {36, 3, 3, "rare", "", false, 0, tayDuMonster},
		"purple_gold_gourd":           {37, 0, 0, "epic", engine.CardTypeTrap, false, 0, tayDuSpell},
		"flaming_mountains":           {38, 0, 0, "epic", engine.CardTypeSpell, false, 0, tayDuSpell},
		"alchemy_furnace":             {42, 0, 0, "epic", engine.CardTypeSpell, false, 0, tayDuSpell}, // EFX-062
	}
	// tayDuTokens: id -> name, ATK, DEF (printings normal + fullart).
	tayDuTokens = map[string][3]any{
		"monkey_clone_token":    {"Monkey Clone", 2, 1},
		"celestial_hound_token": {"Celestial Hound", 2, 1},
		"heavenly_guard_token":  {"Heavenly Guard", 1, 2},
	}
)

func TestTayDuWaveData(t *testing.T) {
	pool, meta, tokens, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	for id, w := range tayDuWave {
		c, m := pool[id], meta[id]
		if m.Series.Code != "MYT" || m.No != w.no || m.Rarity != w.rarity || c.Faction != "tay_du" ||
			c.ATK != w.atk || c.DEF != w.def || c.Type != w.kind || c.Flying != w.flying || c.Undying != w.undying {
			t.Errorf("%s: card %+v meta %+v", id, c, m)
		}
		var styles []string
		for _, p := range m.Printings {
			styles = append(styles, p.Style)
			if p.Image != id+".webp" {
				t.Errorf("%s printing %s image %q", id, p.Style, p.Image)
			}
		}
		if len(styles) != len(w.printings) {
			t.Errorf("%s printings %v, want %v", id, styles, w.printings)
			continue
		}
		for i := range styles {
			if styles[i] != w.printings[i] {
				t.Errorf("%s printings %v, want %v", id, styles, w.printings)
			}
		}
	}
	// Prices: Hiến tế on the five heavy cards, Hiện diện on the Heavenly Soldier, nothing else.
	for id, want := range map[string]engine.Cost{
		"sun_wukong": {Sacrifice: 2}, "zhu_bajie": {Sacrifice: 1}, "erlang_shen": {Sacrifice: 1},
		"jade_emperor": {Sacrifice: 2}, "guanyin": {Sacrifice: 1},
	} {
		if pool[id].Cost != want {
			t.Errorf("%s cost %+v, want %+v", id, pool[id].Cost, want)
		}
	}
	if p := pool["heavenly_soldier"].Cost.Presence; p == nil || p.Faction != "tay_du" || len(pool["heavenly_soldier"].Effects) != 0 {
		t.Errorf("Heavenly Soldier presence %+v effects %+v", p, pool["heavenly_soldier"].Effects)
	}
	if p := pool["white_dragon_horse"].Cost.Presence; p == nil || p.Name != "Tang Sanzang" || len(pool["white_dragon_horse"].Effects) != 0 {
		t.Errorf("White Dragon Horse presence %+v effects %+v", p, pool["white_dragon_horse"].Effects)
	}
	if !pool["tang_sanzang"].Taunt || pool["bull_demon_king"].Cost != (engine.Cost{Sacrifice: 2}) {
		t.Errorf("Tang taunt %v, Bull cost %+v", pool["tang_sanzang"].Taunt, pool["bull_demon_king"].Cost)
	}
	for id, w := range tayDuTokens {
		tk, ok := tokens[id]
		if !ok || tk.Name != w[0] || tk.ATK != w[1] || tk.DEF != w[2] || len(tk.Printings) != 2 ||
			tk.Printings[0].Style != "normal" || tk.Printings[1].Style != "fullart" {
			t.Errorf("token %s = %+v (found %v)", id, tk, ok)
		}
		if _, inPool := pool[id]; inPool {
			t.Errorf("token %s is in the pool", id)
		}
	}

	// Both environments: +1 ATK to Tây Du monsters, one Mỗi lượt effect, and the token sits in tokens.
	for _, id := range []string{"heavenly_palace", "flower_fruit_mountain"} {
		c := pool[id]
		if c.Spell != engine.SpellEnvironment || c.Environment.ATK != 1 || c.Environment.Faction != "tay_du" ||
			len(c.Effects) != 1 || c.Effects[0].Trigger != TriggerPerTurn {
			t.Errorf("%s environment %+v effects %+v", id, c.Environment, c.Effects)
		}
	}
	// Flaming Mountains (EFX-071): the same +1 ATK, and Đầu lượt của đối thủ in place of Mỗi lượt.
	if c := pool["flaming_mountains"]; c.Spell != engine.SpellEnvironment || c.Environment.ATK != 1 || c.Environment.Faction != "tay_du" ||
		len(c.Effects) != 1 || c.Effects[0].Trigger != TriggerOppTurnStart {
		t.Errorf("flaming_mountains environment %+v effects %+v", c.Environment, c.Effects)
	}

	// File order is number order (gaps are fine while the wave is built task by task).
	raw, err := os.ReadFile("../../data/cards/myt.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var file cardFileYAML
	if err := yaml.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	prev := 0
	for _, c := range file.Cards {
		if c.No <= prev {
			t.Errorf("myt card %s no %d after %d", c.ID, c.No, prev)
		}
		prev = c.No
	}
}
