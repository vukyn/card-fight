# Phe Rồng (series `BAS`)

Every shipped card of the faction, from `data/cards/basic.yaml` (the source of truth: when a card changes there, update this table in the same commit). Effect texts are the card's own Vietnamese text, each prefixed with its keyword. How the faction's cards were designed and shipped is recorded in `docs/decisions.md` under `EFX-032`; the engine rules each card uses are in `CLAUDE.md`.

All 11 cards are shipped (written 2026-11-30, todo-audit).

| no | card | type · rarity · ATK/DEF · cost | effect |
| ---: | --- | --- | --- |
| 11 | Dragon Egg / Trứng Rồng (`dragon_egg`) | monster · rare · 0/6 | Bị phá: Triệu hồi ĐB Dragon Whelp từ tay hoặc deck. |
| 16 | Dragon Whelp / Rồng Con (`dragon_whelp`) | monster · epic · 7/5 · Hiến tế 1 | Tiêu diệt: +1 counter Trưởng thành (tối đa 2). Mỗi lượt: Khi có 2 counter Trưởng thành: hiến tế lá này, Triệu hồi ĐB Legendary Dragon từ tay hoặc deck. |
| 20 | Legendary Dragon / Rồng Huyền Thoại (`legendary_dragon`) | monster · legendary · 9/7 · Hiến tế 2 | Tiêu diệt: +1 ATK. |
| 26 | Dragon Matriarch / Rồng Mẹ (`dragon_matriarch`) | monster · epic · 6/7 · Hiến tế 1 | Mỗi lượt: Triệu hồi ĐB 1 Dragon Egg từ tay hoặc deck ở thế Phòng thủ. |
| 27 | Fire Dragonkin / Hoả Long Nhân (`fire_dragonkin`) | monster · common · 5/2 | Tiêu diệt: gây 2 sát thương cho đối thủ. |
| 35 | Ancient Oath / Lời Thề Cổ Xưa (`ancient_oath`) | trap · rare | Khi bị tấn công: Nếu mục tiêu là quái Phe Rồng của bạn, quái tấn công −3 ATK trong trận đó. |
| 39 | Dragon Scale Armor / Giáp Vảy Rồng (`dragon_scale_armor`) | equip · rare | Chỉ gắn cho quái Phe Rồng. Quái được gắn có Bất tử (1). |
| 40 | Dragon Heart / Tim Rồng (`dragon_heart`) | instant · rare | Kích hoạt: Chọn 1 Dragon Whelp của bạn: +1 Trưởng thành. |
| 44 | Celestial Dragonkin / Thiên Long Nhân (`celestial_dragonkin`) | monster · rare · 3/3 · Hiện diện (Phe Rồng) | Bay. |
| 45 | Dragon Sanctuary / Thánh Địa Loài Rồng (`dragon_sanctuary`) | environment · epic | Mọi quái Phe Rồng trên sân +1 ATK. Dragon Egg của bạn tính là 2 vật hiến tế. |
| 48 | Dragon Tomb / Long Mộ (`dragon_tomb`) | instant · rare | Kích hoạt: Trả 3 HP: Triệu hồi ĐB 1 quái Phe Rồng từ mộ của bạn. |

Counts: 11 cards: 1 common, 6 rare, 3 epic, 1 legendary; 6 monster, 1 trap, 1 equip, 2 instant, 1 environment.
