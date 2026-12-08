# CRD-035: thinner shipped decks

Raised 2026-12-07 by the owner with `RUL-033`: "build lại deck … deck mỏng thì dễ lấy chủ lực lên hơn, ko cần nhiều đánh thuê". `RUL-033` shipped (decks 20-30), and the ten recycling cards of `CRD-034` have all shipped, but no shipped deck runs any of them.

## Owner decisions (2026-12-09)

1. **Size about 24**, each deck 22-26; the core at 3 copies.
2. **At most 3 faction-less (mercenary) cards** per deck, only where they fill a real gap (Spell/Trap removal, card flow).
3. **Each deck carries its own faction's recycling card**: Hatchery Keeper, Acorn Keeper, Goblin Shaman + Scavenge, Knight Chaplain (+ Oath of Two Blades), Out of the Wolf's Belly, Turtle Claw, Book of Life and Death; Gleaning (faction-less) where the faction card does not fit the style.
4. **Measurement splits off** into a new item (`CRD-038`): about 10 games per changed deck, one pilot (the `CRD-030` method). `CRD-035` closes when the lists ship.

## Approaches

- **Rebuild every list from its play style (chosen).** Keep each deck's one style (the header comment of each YAML), cut the watchlist bricks and the dead weight first, then the mercenaries, then lower the copies of situational cards.
- Trim each list proportionally (drop 6 cards, keep the ratios): rejected, it keeps the mercenaries and the bricks the owner asked to drop.
- One fixed template (16 monsters / 8 spells and traps): rejected, the styles differ too much (the water deck is half spells, the pig deck almost all monsters).

5. **Eighty-One Tribulations leaves both Tây Du decks but is not written off** (owner, 2026-12-09: "ghi nhận lại để tối ưu chứ ko phải lá chết luôn của phe"): it gets its own item to rework it (`CRD-039`), and its watchlist row says so.

## Builder's calls (for the owner to check)

- **Cut first:** Eighty-One Tribulations (dead, both Tây Du decks), Magic Mirror to 1 and Hundred-Knot Bamboo to 1 or 0 (weak), Heavenly Soldier and White Dragon Horse to 2 (brick), Bo Chinh to 1, Wayfinding wherever only one environment is run, Grave Calling, Fortune Reading, Arcane Ward, Iron Sword, Ancient Guardian, Battle Mage, Shadow Assassin (pure bodies that took a faction slot).
- **Kept mercenaries** are Gust (the only Spell/Trap removal for most factions), Lucky Rummage, Guardian Veil, Cataclysm (goblin with Goblin Rally, forest's stall), Nullify (crossbow's protection), Slime (token fodder for swarm/heaven/pilgrims), Gleaning.
- **Palace and water** have no new faction recycling card that fits (Wolf's Belly needs Red Riding Hood / Grandmother; water already runs Đền Hùng): the palace keeps Prince Charming as its way back and takes Gleaning; water keeps Đền Hùng.
- Chains that pull from the deck keep enough copies to work: Wolf Pup 3, Baby Goblin 3, Straw→Wood→Brick House Pig 3/2/3, Dragon Egg 3 (Matriarch), Squire 3 (Page, Elite Swordsman, Knight Chaplain).

## The lists

Format: `card ×n`; **new** marks a card the deck did not run; mercenaries last.

| deck | size | list | mercenaries |
| --- | ---: | --- | --- |
| `dragon` | 24 | dragon_egg ×3, dragon_matriarch ×2, fire_dragonkin ×3, celestial_dragonkin ×3, dragon_whelp ×2, legendary_dragon ×1, **hatchery_keeper ×2**, dragon_scale_armor ×1, dragon_heart ×1, dragon_sanctuary ×1, dragon_tomb ×1, ancient_oath ×2 | gust ×1, lucky_rummage ×1 |
| `forest` | 25 | wolf_pup ×3, elf_archer ×2, dark_elf ×2, stone_golem ×2, forest_guardian ×2, treant ×1, forest_cleric ×1, sylvan_sovereign ×1, **acorn_keeper ×2**, ancient_forest ×1, forest_rain ×1, binding_roots ×1, forest_labyrinth ×1, seed_of_life ×1, vine_trap ×2 | cataclysm ×1, gust ×1 |
| `goblin` | 25 | goblin_scout ×3, goblin_warrior ×3, baby_goblin ×3, goblin_drummer ×2, goblin_elder ×2, goblin_queen ×2, goblin_king ×1, **goblin_shaman ×2**, goblin_axe ×1, goblin_rally ×1, goblin_village ×1, goblin_trap ×2, **scavenge ×1** | cataclysm ×1 |
| `knight` | 24 | squire ×3, knights_page ×3, cavalier ×3, elite_swordsman ×2, dark_knight ×2, knight_commander ×1, **knight_chaplain ×2**, **oath_of_two_blades ×1**, knights_shield ×1, knighting_ceremony ×1, knights_challenge ×2, declaration_of_war ×1 | gust ×1, guardian_veil ×1 |
| `fairy_tale_forest` | 25 | big_bad_wolf ×2, little_red_riding_hood ×3, huntsman ×2, grandmother ×2, straw_house_pig ×3, wood_house_pig ×2, brick_house_pig ×3, dark_forest ×2, **out_of_the_wolfs_belly ×2**, brick_wall ×2, cursed_spindle ×2 | — |
| `fairy_tale_palace` | 24 | fairy_godmother ×2, evil_queen ×1, cinderella ×3, prince_charming ×2, sleeping_beauty ×2, snow_white ×3, frog_prince ×2, glass_slipper ×1, poisoned_apple ×2, magic_mirror ×1, enchanted_castle ×2 | **gleaning ×1**, lucky_rummage ×1, gust ×1 |
| `lac_hong_crossbow` | 25 | divine_crossbow ×2, cao_lo ×3, golden_turtle ×3, an_duong_vuong ×1, my_chau ×2, trong_thuy ×1, coconut_boy ×2, son_tinh ×2, mai_an_tiem ×2, square_rice_cake ×2, **turtle_claw ×2** | guardian_veil ×1, nullify ×1, **gleaning ×1** |
| `lac_hong_growth` | 24 | saint_giong ×2, lac_viet_warrior ×3, cuoi ×3, mai_an_tiem ×2, lang_lieu ×3, golden_bamboo ×3, iron_horse ×2, hundred_knot_bamboo ×1, den_hung ×1, promise ×2, **turtle_claw ×1** | guardian_veil ×1 |
| `lac_hong_swarm` | 24 | au_co ×3, lac_lord ×3, bo_chinh ×1, lac_viet_warrior ×2, cuoi ×2, coconut_boy ×1, kinh_duong_vuong ×2, lac_long_quan ×1, fifty_mountains_fifty_sea ×2, golden_bamboo ×2, promise ×2, **turtle_claw ×1** | slime ×2 |
| `lac_hong_water` | 25 | son_tinh ×3, thuy_tinh ×2, mi_nuong ×2, nine_tusk_elephant ×1, nine_spur_rooster ×1, nine_mane_horse ×1, hung_king_xviii ×1, hung_kings_offering ×2, square_rice_cake ×1, tsunami ×2, van_lang ×1, den_hung ×1, lac_hau ×3, coconut_boy ×1, rising_mountain ×2 | wayfinding ×1 |
| `tay_du_demons` | 24 | bull_demon_king ×2, princess_iron_fan ×3, red_boy ×3, white_bone_demon ×3, minor_demon ×3, golden_silver_horn_kings ×1, purple_gold_gourd ×2, flaming_mountains ×1, spider_web ×3, **book_of_life_and_death ×1** | gust ×1, lucky_rummage ×1 |
| `tay_du_heaven` | 24 | jade_emperor ×2, erlang_shen ×2, nezha ×3, guanyin ×1, taishang_laojun ×2, heavenly_soldier ×2, alchemy_furnace ×1, heavenly_palace ×2, five_elements_mountain ×2, fiery_golden_eyes ×1, heavens_net ×2, **book_of_life_and_death ×1** | slime ×1, gust ×1, guardian_veil ×1 |
| `tay_du_pilgrims` | 24 | tang_sanzang ×3, sun_wukong ×2, zhu_bajie ×1, sha_wujing ×3, white_dragon_horse ×2, heavenly_soldier ×2, golden_headband ×1, ruyi_jingu_bang ×2, peach_of_immortality ×2, seventy_two_transformations ×1, flower_fruit_mountain ×1, **book_of_life_and_death ×1** | **gleaning ×1**, slime ×1, lucky_rummage ×1 |

Mercenaries: 2, 2, 1, 2, 0, 3, 3, 1, 2, 1, 2, 3, 3 (was 2 to 10).

## What moves

- `data/decks/*.yaml`: the 13 lists, each header comment rewritten to the new list (style, copies, why the mercenaries).
- `internal/cards/cards_test.go` `TestDeckExpansionOrderUnchanged`: the four BAS deck orders (dragon, forest, goblin, knight) re-pinned. A new guard: every shipped deck is 22-26 cards with at most 3 faction-less cards, and runs a recycling card (the list above).
- `docs/card-watchlist.md`: the copy counts it quotes; the pool-gap note "no recycling at all" closes.
- `docs/factions/shared.md` § Recycling: the stale numbers (Acorn Keeper 41, Gleaning 77, Oath of Two Blades 52) and "the four decks … each get one" becomes done.
- `TODO.md`: close `CRD-035`, open `CRD-038` (the measurement); `docs/decisions.md` record.
- Untouched: the agent lessons (`agent/lessons/as-*.md` name old copy counts; the agent rewrites them after play), engine, cards.
