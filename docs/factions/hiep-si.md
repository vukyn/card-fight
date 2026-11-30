# Phe Hiệp sĩ (series `BAS`)

Every shipped card of the faction, from `data/cards/basic.yaml` (the source of truth: when a card changes there, update this table in the same commit). Effect texts are the card's own Vietnamese text, each prefixed with its keyword. How the faction's cards were designed and shipped is recorded in `docs/decisions.md` under `EFX-035`; the engine rules each card uses are in `CLAUDE.md`.

All 10 cards are shipped (written 2026-11-30, todo-audit).

| no | card | type · rarity · ATK/DEF · cost | effect |
| ---: | --- | --- | --- |
| 7 | Squire / Hiệp Sĩ Tập Sự (`squire`) | monster · common · 3/2 | Cuối lượt: Nếu lượt này không tấn công: +1 counter Thiện (tối đa 2). Tiêu diệt: +1 counter Ác (tối đa 2). Mỗi lượt: Khi có 2 counter Thiện hoặc Ác: hiến tế lá này, Triệu hồi ĐB Elite Swordsman (Thiện) hoặc Dark Knight (Ác) từ tay hoặc deck. |
| 15 | Elite Swordsman / Kiếm Sĩ Tinh Nhuệ (`elite_swordsman`) | monster · epic · 6/4 · Hiến tế 1 | Bị phá: Triệu hồi ĐB 1 Squire từ tay, mộ hoặc deck. Trên sân: +1 ATK cho mọi quái khác của bạn. |
| 17 | Dark Knight / Hiệp Sĩ Bóng Tối (`dark_knight`) | monster · epic · 8/4 · Hiến tế 1 | Khi tấn công: quái bị tấn công −2 ATK / −2 DEF trong trận đó. Mỗi lượt: trả 2 HP: được tấn công thêm 1 lần. |
| 32 | Knight's Page / Thị Đồng (`knights_page`) | monster · common · 2/2 | Bị phá: Triệu hồi ĐB 1 Squire từ deck. |
| 33 | Cavalier / Kỵ Binh (`cavalier`) | monster · rare · 5/3 | Khi tấn công: quái bị tấn công −3 DEF trong trận đó. |
| 34 | Knight's Shield / Khiên Hiệp Sĩ (`knights_shield`) | equip · rare | Chỉ gắn cho quái Phe Hiệp sĩ. Quái được gắn có Khiêu khích. |
| 43 | Knighting Ceremony / Lễ Phong Tước (`knighting_ceremony`) | instant · common | Kích hoạt: Chọn 1 Squire của bạn: +1 counter Thiện hoặc Ác. |
| 46 | Knight Commander / Thống Lĩnh Hiệp Sĩ (`knight_commander`) | monster · legendary · 9/8 · Hiến tế (1 "Elite Swordsman" + 1 "Dark Knight") | Chỉ Triệu hồi thường. Khi tấn công: quái bị tấn công −2 ATK / −2 DEF trong trận đó. Trên sân: +1 ATK cho mọi quái khác của bạn. |
| 51 | Knight's Challenge / Lời Thách Đấu (`knights_challenge`) | trap · rare | Khi bị tấn công: chọn 1 quái Phe Hiệp sĩ khác của bạn làm mục tiêu mới của đòn đánh đó (kể cả khi đối thủ đánh thẳng). |
| 52 | Declaration of War / Lời Tuyên Chiến (`declaration_of_war`) | instant · rare | Kích hoạt: Chọn 1 quái Phe Hiệp sĩ của bạn: nó được tấn công thêm 1 lần lượt này. |

Counts: 10 cards: 3 common, 4 rare, 2 epic, 1 legendary; 6 monster, 1 equip, 2 instant, 1 trap.
