# Phe Rừng (series `BAS`)

Every shipped card of the faction, from `data/cards/basic.yaml` (the source of truth: when a card changes there, update this table in the same commit). Effect texts are the card's own Vietnamese text, each prefixed with its keyword. How the faction's cards were designed and shipped is recorded in `docs/decisions.md` under `EFX-034`; the engine rules each card uses are in `CLAUDE.md`.

All 15 cards are shipped (written 2026-11-30, todo-audit).

| no | card | type · rarity · ATK/DEF · cost | effect |
| ---: | --- | --- | --- |
| 3 | Wolf Pup / Sói Con (`wolf_pup`) | monster · common · 2/2 | Bị phá: Triệu hồi ĐB 1 Wolf Pup khác từ deck. |
| 4 | Elf Archer / Tiên Cung Thủ (`elf_archer`) | monster · common · 3/1 | Khi tấn công: quái bị tấn công −3 DEF trong trận này. |
| 6 | Dark Elf / Tiên Hắc Ám (`dark_elf`) | monster · common · 2/5 | Dưới mộ: trả 3 HP, Triệu hồi ĐB lá này từ mộ ở thế Phòng thủ. |
| 9 | Stone Golem / Người Đá (`stone_golem`) | monster · rare · 2/6 | Bị phá: Triệu hồi ĐB 2 token "Rubble" 0/2 ở thế Phòng thủ (nếu còn ô trống). |
| 10 | Forest Guardian / Vệ Binh Rừng (`forest_guardian`) | monster · rare · 3/4 | Mỗi lượt: hiến tế lá này, hồi 4 HP. |
| 14 | Treant / Thần Cây (`treant`) | monster · rare · 3/7 | Mỗi lượt: hiến tế 1 quái khác của bạn, hồi HP bằng DEF của quái đó. |
| 24 | Ancient Forest / Rừng Cổ Thụ (`ancient_forest`) | environment · rare | Mọi quái Phe Rừng trên sân +1 ATK. |
| 29 | Forest Cleric / Tu Sĩ Rừng (`forest_cleric`) | monster · common · 2/3 | Mỗi lượt: hồi 2 HP. |
| 30 | Thornbush / Bụi Gai (`thornbush`) | monster · common · 0/5 | Bị phá: đối thủ mất 2 HP. |
| 31 | Forest Rain / Mưa Rừng (`forest_rain`) | instant · common | Kích hoạt: Hồi 4 HP. |
| 38 | Sylvan Sovereign / Thần Rừng (`sylvan_sovereign`) | monster · legendary · 7/7 · Hiến tế 2 | Khi hồi máu: đối thủ mất số HP bằng số HP bạn vừa hồi. |
| 47 | Binding Roots / Rễ Quấn (`binding_roots`) | instant · rare | Kích hoạt: Chọn 1 quái của đối thủ: nó không tấn công được trong lượt tới của đối thủ. |
| 50 | Forest Labyrinth / Mê Cung Rừng Rậm (`forest_labyrinth`) | continuous spell · epic | Tồn tại tối đa 3 lượt. Khi lá này còn trên sân, quái của đối thủ không được tấn công. Mỗi End phase của bạn: mất 3 HP. |
| 53 | Seed of Life / Hạt Giống Sự Sống (`seed_of_life`) | equip · rare | Khi quái được gắn bị phá: hồi 4 HP. |
| 54 | Vine Trap / Bẫy Dây Leo (`vine_trap`) | trap · rare | Khi bị tấn công: huỷ đòn tấn công đó, quái tấn công chuyển sang thế Phòng thủ. |

Counts: 15 cards: 6 common, 7 rare, 1 epic, 1 legendary; 9 monster, 1 environment, 2 instant, 1 continuous spell, 1 equip, 1 trap.
