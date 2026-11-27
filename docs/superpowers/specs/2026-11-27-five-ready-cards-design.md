# Five engine-ready faction cards (EFX-032, EFX-033, EFX-035)

Status: approved by the owner 2026-11-27 ("duyệt", art for all five supplied).

## Intent

Five owner-approved cards need no engine change any more (`EFX-041` equip grants, `EFX-042` spell
cast cost / counters). Ship them with their art. No new API, no rules change.

## Cards (numbers 39-43, all with owner art on `normal` and `foil`)

| no | id | name / name_vi | type | rarity / faction | behaviour |
|---|---|---|---|---|---|
| 39 | `dragon_scale_armor` | Dragon Scale Armor / Giáp Vảy Rồng | spell equip | rare / dragon | `equip: {undying: 1, faction: dragon}`, text "Chỉ gắn cho quái Phe Rồng. Quái được gắn có Bất tử (1)." No script. |
| 40 | `dragon_heart` | Dragon Heart / Tim Rồng | spell instant | rare / dragon | effect `cast` "Chọn 1 Dragon Whelp của bạn: +1 Trưởng thành." `can_cast`: an own `dragon_whelp` on the field (`own_field`). `on_cast` offers a public decision, one option per own Dragon Whelp `slot:<n>` labelled "Dragon Whelp (ô N)", no skip; `on_choice` `add_counter("growth", slot)`. A Whelp already at 2 still accepts (no change, no event): the spell is spent. |
| 41 | `goblin_axe` | Goblin Axe / Rìu Goblin | spell equip | common / goblin | `equip: {atk: 2, faction: goblin}`, text "Chỉ gắn cho quái Phe Goblin. +2 ATK." No script. |
| 42 | `goblin_rally` | Goblin Rally / Hiệu Triệu Khẩn Cấp | spell instant | rare / goblin | effect `cast` "Chỉ dùng khi bạn không có quái nào trên sân: Triệu hồi ĐB 2 quái Phe Goblin (trừ King, Queen) từ deck ở thế Phòng thủ." `can_cast`: `#own_field() == 0`. `on_cast` offers a **private** step `pick:1`; options = each Goblin id (excluding Goblin King / Goblin Queen) for which `has_card("deck", id)`, labelled with the card name, plus `skip`; the step always opens (a free slot exists since the field is empty). `on_choice` summons it with `summon_card("deck", id, lowest free slot, "defense")` and offers `pick:2` the same way (re-checking the deck and a free slot). Each step may be skipped. The script keeps the list of Goblin ids; a test pins it to every Phe Goblin card in the pool except King and Queen. |
| 43 | `knighting_ceremony` | Knighting Ceremony / Lễ Phong Tước | spell instant | common / knight | effect `cast` "Chọn 1 Squire của bạn: +1 counter Thiện hoặc Ác (bạn chọn)." `can_cast`: an own `squire` on the field. Public decision, two options per own Squire: `good:<n>` "Thiện: Squire (ô N)", `evil:<n>` "Ác: Squire (ô N)", no skip; `on_choice` `add_counter(kind, slot)`. |

Art records `data/cards/art/<id>.md` for each (rules in `data/cards/art/README.md`), with the prompt
given in chat 2026-11-27, Gemini, references: `dragon_whelp.webp` (39, 40), `goblin_warrior.webp`
(41), `goblin_village.webp` (42), `squire.webp` (43); conversions `cwebp -q 88 -crop 0 0 864 1000`
(864×1152 originals) or `-crop 0 0 896 1040` (896×1200), cutting the Gemini ✦ mark.

## Non-goals

Any engine or API change. The remaining faction cards that still need engine work.

## Approaches

Reuse existing calls only. For Goblin Rally the deck cannot be listed, only probed per id in a
private step, so a fixed id list in the script with a pinning test is the one way without new API.

## Left to the builder

Test names; prompt and rules-text wording; prices (rarity defaults).
