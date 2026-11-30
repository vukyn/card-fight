# Phe Goblin (series `BAS`)

Every shipped card of the faction, from `data/cards/basic.yaml` (the source of truth: when a card changes there, update this table in the same commit). Effect texts are the card's own Vietnamese text, each prefixed with its keyword. How the faction's cards were designed and shipped is recorded in `docs/decisions.md` under `EFX-033`; the engine rules each card uses are in `CLAUDE.md`.

All 11 cards are shipped (written 2026-11-30, todo-audit).

| no | card | type · rarity · ATK/DEF · cost | effect |
| ---: | --- | --- | --- |
| 1 | Goblin Scout / Goblin Trinh Sát (`goblin_scout`) | monster · common · 2/1 | Xuống mộ: rút 1 lá. |
| 5 | Goblin Warrior / Goblin Chiến Binh (`goblin_warrior`) | monster · common · 3/3 | Khiêu khích. |
| 12 | Goblin Queen / Goblin Nữ Hoàng (`goblin_queen`) | monster · epic · 6/5 · Hiến tế (1 Phe Goblin) | Mỗi lượt: Triệu hồi ĐB 1 quái Phe Goblin (trừ King, Queen) từ tay. |
| 21 | Goblin King / Goblin Vương (`goblin_king`) | monster · legendary · 8/6 · Hiện diện ("Goblin Queen") | Trên sân: +1 ATK cho mỗi quái Phe Goblin khác trên sân của bạn. |
| 28 | Goblin Elder / Goblin Già Làng (`goblin_elder`) | monster · rare · 2/4 | Mỗi lượt: hiến tế 1 quái Phe Goblin khác của bạn, rút 1 lá. |
| 36 | Goblin Village / Làng Goblin (`goblin_village`) | environment · epic | Mỗi lượt: Chọn 1: Triệu hồi ĐB 1 quái Phe Goblin (trừ King, Queen) từ tay; hoặc hiến tế 1 quái Phe Goblin của bạn, phá 1 lá Phép/Bẫy của đối thủ. |
| 37 | Baby Goblin / Goblin Con (`baby_goblin`) | monster · common · 1/1 | Khi được Triệu hồi thường: Triệu hồi ĐB 1 Baby Goblin khác từ tay hoặc deck. |
| 41 | Goblin Axe / Rìu Goblin (`goblin_axe`) | equip · common | Chỉ gắn cho quái Phe Goblin. +2 ATK. |
| 42 | Goblin Rally / Hiệu Triệu Khẩn Cấp (`goblin_rally`) | instant · rare | Kích hoạt: Chỉ dùng khi bạn không có quái nào trên sân: Triệu hồi ĐB 2 quái Phe Goblin (trừ King, Queen) từ deck ở thế Phòng thủ. |
| 49 | Goblin Trap / Bẫy Goblin (`goblin_trap`) | trap · rare | Khi đối thủ Triệu hồi thường: quái đó trở về tay. Nếu bạn có quái Phe Goblin trên sân, phá huỷ nó thay vì trả về tay. |
| 55 | Goblin Drummer / Goblin Đánh Trống (`goblin_drummer`) | monster · common · 1/2 | Đầu lượt: Gây 1 sát thương cho đối thủ. |

Counts: 11 cards: 5 common, 3 rare, 2 epic, 1 legendary; 7 monster, 1 environment, 1 equip, 1 instant, 1 trap.
