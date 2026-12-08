package cards

import (
	"strings"
	"testing"
)

func TestFactionLoaded(t *testing.T) {
	pool, _, _, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	if got := pool["goblin_king"].Faction; got != "goblin" {
		t.Fatalf("goblin_king faction %q", got)
	}
	if got := pool["slime"].Faction; got != "" {
		t.Fatalf("slime faction %q", got)
	}
	want := map[string]string{
		"dragon_egg": "dragon", "dragon_whelp": "dragon", "legendary_dragon": "dragon",
		"goblin_scout": "goblin", "goblin_warrior": "goblin", "goblin_queen": "goblin", "goblin_king": "goblin",
		"elf_archer": "forest", "dark_elf": "forest", "treant": "forest", "forest_guardian": "forest", "stone_golem": "forest", "wolf_pup": "forest",
		"ancient_forest": "forest", // an environment spell: its card faction is display only
		"squire":         "knight", "elite_swordsman": "knight", "dark_knight": "knight",
		// the ready faction cards (EFX-032..035)
		"dragon_matriarch": "dragon", "fire_dragonkin": "dragon", "goblin_elder": "goblin",
		"forest_cleric": "forest", "thornbush": "forest", "forest_rain": "forest",
		"knights_page": "knight", "cavalier": "knight", "knights_shield": "knight",
		"ancient_oath":     "dragon", // a trap: its card faction is display only (RUL-012)
		"goblin_village":   "goblin", // an environment spell with a Mỗi lượt effect (EFX-044)
		"baby_goblin":      "goblin", // the on-summon trigger's first card (EFX-039)
		"sylvan_sovereign": "forest", // Khi hồi máu (EFX-045)

		// the faction equips (EFX-032, EFX-033)
		"dragon_scale_armor": "dragon", "goblin_axe": "goblin",
		// the five ready cards' instants (EFX-032, EFX-033, EFX-035)
		"dragon_heart": "dragon", "goblin_rally": "goblin", "knighting_ceremony": "knight",
		"celestial_dragonkin": "dragon", // Bay (RUL-013)
		"dragon_sanctuary":    "dragon", // an environment with a sacrifice weight (RUL-014)
		"knight_commander":    "knight", // a named-sacrifice legendary (RUL-016)
		"binding_roots":       "forest", // the attack lock (EFX-038, EFX-046)
		"dragon_tomb":         "dragon", // reads the graveyard in its cast gate (EFX-049)
		"goblin_trap":         "goblin", // a trap on the opponent's Triệu hồi thường (EFX-033)
		"forest_labyrinth":    "forest", // the first continuous spell (RUL-015)
		"knights_challenge":   "knight", // a trap that redirects an attack (EFX-035)
		"declaration_of_war":  "knight", // a cast that grants an extra attack (EFX-035)
		"oath_of_two_blades":  "knight", // special_by_tag (EFX-093)
		"seed_of_life":        "forest", // the first equip with a trigger (EFX-048)
		"vine_trap":           "forest", // a trap that cancels an attack (EFX-034)
		"goblin_drummer":      "goblin", // Đầu lượt (EFX-050)
		// MYT, the first Lạc Hồng wave (CRD-015)
		"lac_viet_warrior": "lac_hong", "coconut_boy": "lac_hong", "mai_an_tiem": "lac_hong",
		"square_rice_cake": "lac_hong", "hung_kings_offering": "lac_hong",
		// the DEF-mod cards (EFX-059)
		"saint_giong": "lac_hong", "golden_bamboo": "lac_hong", "fifty_mountains_fifty_sea": "lac_hong", "rising_mountain": "lac_hong",
		"promise": "lac_hong", // the first ally_battle_destroyed trap (EFX-064)
		// the first Tây Du wave (CRD-016), plain cards
		"sun_wukong": "tay_du", "zhu_bajie": "tay_du", "sha_wujing": "tay_du", "erlang_shen": "tay_du", "nezha": "tay_du",
		"heavenly_soldier": "tay_du", "five_elements_mountain": "tay_du", "peach_of_immortality": "tay_du",
		"red_boy": "tay_du", "minor_demon": "tay_du",
		"jade_emperor": "tay_du", "taishang_laojun": "tay_du", "guanyin": "tay_du", "white_bone_demon": "tay_du",
		"flowing_sand_river": "tay_du", "heavens_net": "tay_du", "seventy_two_transformations": "tay_du", // the traps
		"heavenly_palace": "tay_du", "flower_fruit_mountain": "tay_du", // the environments
		// targeted Trên sân grants (EFX-056)
		"tang_sanzang": "tay_du", "white_dragon_horse": "tay_du", "bull_demon_king": "tay_du", "ruyi_jingu_bang": "tay_du",
		"lac_lord": "lac_hong", "bo_chinh": "lac_hong",
		"lang_lieu": "lac_hong", // the first created card (EFX-065)
		// the first Thu hồi cards (EFX-060, EFX-073)
		"princess_iron_fan": "tay_du", "purple_gold_gourd": "tay_du",
		"flaming_mountains": "tay_du", // the environment turn-start trigger (EFX-071)
		// the first continuous spells with counters (EFX-062)
		"divine_crossbow": "lac_hong", "golden_turtle": "lac_hong", "an_duong_vuong": "lac_hong", "alchemy_furnace": "tay_du",
		// the trap aftermath cards (EFX-070) and the first Cổ Tích cards
		"spider_web": "tay_du", "brick_house_pig": "fairy_tale", "brick_wall": "fairy_tale", "cursed_spindle": "fairy_tale",
		// the Rừng sâu cards (CRD-011)
		"big_bad_wolf": "fairy_tale", "little_red_riding_hood": "fairy_tale", "huntsman": "fairy_tale", "grandmother": "fairy_tale",
		"straw_house_pig": "fairy_tale", "wood_house_pig": "fairy_tale", "dark_forest": "fairy_tale",
		"fairy_godmother": "fairy_tale", "evil_queen": "fairy_tale", "cinderella": "fairy_tale", "prince_charming": "fairy_tale", // CRD-017
		"sleeping_beauty": "fairy_tale", "snow_white": "fairy_tale", "frog_prince": "fairy_tale", "glass_slipper": "fairy_tale",
		"poisoned_apple": "fairy_tale", "magic_mirror": "fairy_tale", "enchanted_castle": "fairy_tale", // CRD-011
		"lac_long_quan": "lac_hong", // the card-level sacrifice weight (RUL-019)
		// the Mực nước cards (RUL-020)
		"thuy_tinh": "lac_hong", "son_tinh": "lac_hong", "tsunami": "lac_hong", "van_lang": "lac_hong", "lac_hau": "lac_hong",
		"hundred_knot_bamboo": "lac_hong", // Khắc nhập (RUL-022)
		// the deck-search monsters (EFX-058)
		"kinh_duong_vuong": "lac_hong", "cao_lo": "lac_hong", "hung_king_xviii": "lac_hong", "golden_silver_horn_kings": "tay_du",
		"trong_thuy": "lac_hong", // summon_to opponent (RUL-021)
		"den_hung":   "lac_hong", // environment DEF, grave to deck (EFX-066)
		// the wedding gifts, Iron Horse and Mi Nuong (EFX-061)
		"nine_tusk_elephant": "lac_hong", "nine_spur_rooster": "lac_hong", "nine_mane_horse": "lac_hong", "iron_horse": "lac_hong", "mi_nuong": "lac_hong",
		"my_chau": "lac_hong", "fiery_golden_eyes": "tay_du", // EFX-063
		"au_co": "lac_hong", "cuoi": "lac_hong", // EFX-057, EFX-067
		"golden_headband":         "tay_du", // EFX-068
		"eighty_one_tribulations": "tay_du", // EFX-069
		// the recycling cards (EFX-092)
		"hatchery_keeper": "dragon", "scavenge": "goblin", "acorn_keeper": "forest", "turtle_claw": "lac_hong", "book_of_life_and_death": "tay_du",
		// CRD-037
		"goblin_shaman": "goblin", "knight_chaplain": "knight", "out_of_the_wolfs_belly": "fairy_tale",
	}
	for id, c := range pool {
		if c.Faction != want[id] {
			t.Errorf("%s faction %q, want %q", id, c.Faction, want[id])
		}
	}
}

func TestFactionUnknownRejected(t *testing.T) {
	yml := strings.Replace(slimeYAML, "    rarity: common\n", "    rarity: common\n    faction: elves\n", 1)
	_, _, err := poolFrom(t, yml)
	wantErr(t, err, "a.yaml", "slime", "faction", "elves")
}

func TestTokenFactionRejected(t *testing.T) {
	yml := strings.Replace(slimeTokenYAML, "    def: 1\n", "    def: 1\n    faction: goblin\n", 1)
	_, _, _, err := LoadPool(tokenDir(t, slimeYAML+yml))
	wantErr(t, err, "a.yaml", "faction")
}

// A card-level faction is trimmed like the cost form.
func TestFactionTrimmed(t *testing.T) {
	yml := strings.Replace(slimeYAML, "    rarity: common\n", "    rarity: common\n    faction: \" goblin \"\n", 1)
	pool, _, err := poolFrom(t, yml)
	if err != nil {
		t.Fatal(err)
	}
	if got := pool["slime"].Faction; got != "goblin" {
		t.Fatalf("faction %q", got)
	}
}

func TestLiveFactions(t *testing.T) {
	got := LiveFactions()
	ids := []string{"dragon", "goblin", "forest", "knight", "lac_hong", "tay_du", "fairy_tale"}
	labels := []string{"Rồng", "Goblin", "Rừng", "Hiệp sĩ", "Lạc Hồng", "Tây Du", "Cổ Tích"}
	if len(got) != 7 {
		t.Fatalf("got %+v", got)
	}
	for i, f := range got {
		if f.ID != ids[i] || f.Label != labels[i] || f.Color != "faction."+ids[i] {
			t.Errorf("faction %d = %+v", i, f)
		}
	}
}
