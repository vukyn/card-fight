BÀI HỌC HỢP NHẤT (5 ván: THẮNG Hiệp sĩ vs Rồng lượt 12; THUA Rừng vs Goblin lượt 19; THUA Hiệp sĩ vs Rồng lượt 16; THẮNG Rồng vs Rừng lượt 13 còn 30/30 HP; THUA Rừng vs Hiệp sĩ lượt 10).

A. Thao tác / giao diện
1. hand_idx đổi sau mỗi lá chơi/rút. Chọn action theo `card`/`name` trong `legal` mới nhất, luôn truyền `card` cho summon/set/cast/discard.
2. Sau hiến tế id dạng `summon:<hand>:<slot>:<stance>:<ô hiến tế>`.
3. Quyết định Pup/Slime/Page/Elite/Egg (Triệu hồi ĐB khi bị phá) và cửa sổ bẫy mở giữa lượt đối thủ: gọi wait_for_my_turn/legal rồi chờ tiếp. Khi mình tấn công và đối thủ có bẫy, `decision` của họ hiện, gọi wait_for_my_turn. Wolf Pup hết bản trong deck thì chỉ còn `skip`.
4. Thua battle vẫn mất (ATK−DEF) HP kể cả Phòng thủ. Mồi KHÔNG miễn phí: mỗi mồi bị phá vẫn trừ nguyên ATK−DEF vào HP mình.
5. Cộng aura/buff đối thủ khi tính (Dragon Sanctuary +1 ATK mọi Rồng; Elite Swordsman +1 ATK mọi quái khác, Dark Knight thành 9).
6. Matriarch: `activate:field` rồi `choose:deck:<ô>` (Egg từ deck). Sân đầy thì quái trên tay không summon được (trừ có Hiến tế).

B. Đọc đối thủ
7. AI chỉ tấn công khi thắng chắc, nhắm quái yếu nhất; hay GIỮ 2-5 bài trên tay rồi tung đột ngột; thụ động khi sân thua. NHƯNG AI Hiệp sĩ rất hung hăng khi đã có Elite/Dark Knight và DÙNG đòn đánh thêm của Dark Knight (trả 2 HP).
8. AI Rồng: Dragon Sanctuary, Slime mồi, Ancient Guardian 5/8 Khiêu khích Bất tử, Battle Mage, Matriarch → Egg → Whelp → Legendary Dragon 9/7 (lượt ~12). Fire Dragonkin, Dragon Tomb, Ancient Oath, Dragon Scale Armor. Phải diệt Whelp/Egg/Matriarch sớm hoặc có quái ATK ≥11 trước lượt 12.
9. AI Goblin: Goblin Rally lượt 1, Warrior Khiêu khích + Iron Sword, Drummer (−1 HP/đầu lượt), Goblin Village, Queen 6/5, King 8/6, Battle Mage, Elder.
10. AI Rừng: Vine Trap úp lượt 2, Binding Roots, Gust, toàn quái yếu ATK 2-3. Có quái ATK 5-6 sớm là áp đảo.
11. AI Hiệp sĩ (ván 5): lượt 2 Squire 3/2; lượt 4 úp bẫy + Shadow Assassin 5/2 Thu hồi (đánh rồi về tay); Squire đủ 2 Thiện lượt 4 (không tấn công) → lượt 6 đổi Elite Swordsman 6/4 (dùng Lucky Rummage bỏ Elite để rút, vẫn còn Elite từ tay) + Knight's Page; lượt 8 hiến tế Page lấy Dark Knight 8/4; lượt 10 Dark Knight đánh 2 lần: tổng 4+9+8 = 21 sát thương trong 1 lượt, giết tôi từ 14 HP. Cửa sổ duy nhất để đánh nó: Squire 3/2 lượt 2-4 và Elite/DK lúc mới ra (DEF 4).

C. Chiến thuật đã kiểm chứng
12. TEMPO thắng ván: ván Rồng thắng nhờ đi trước, lượt 1 đặt mồi, lượt 3 hiến tế lấy Matriarch 6/7 + Dragon Scale Armor, lượt 5 Egg → Ancient Guardian. Từ lượt 5 đánh mỗi lượt bằng cả 2 quái; sân đối thủ trống thì đánh thẳng. 30→0 trong 13 lượt không mất HP.
13. Đòn đầu hạ quái chắn, đòn sau đánh thẳng trong cùng lượt.
14. Bẫy Vine Trap tiêu đòn đầu: tấn công thử bằng quái Bất tử/DEF cao. Gust giữ để phá Môi trường/bẫy gây hại.
15. Bất tử N chỉ cản N lần bị phá/lượt; sát thương HP vẫn tính. Dark Knight −2/−2, Cavalier/Archer −3 DEF giúp qua DEF cao. Elite 8 ATK vs Guardian DEF 8 chỉ hòa.
16. Dark Knight 8/4 (Hiến tế 1) là quân lật thế; kích hoạt ở Main 1 trước to_battle. Knight Commander quá khó.
17. Knight's Challenge cần quái Hiệp sĩ KHÁC. Page chết → Squire từ deck. Elite chết → Squire từ tay/mộ/deck. Slime chết → Baby Slime.
18. Đi sau cho thêm 1 lá nhưng deck chậm (Hiệp sĩ, Rừng) thua tempo; đi trước ổn nếu có quái hiến tế được sớm. Nhưng đi trước với tay đầu toàn thủ/phép yếu (ván 5) là rất bất lợi: không có áp lực nào, đối thủ tự do tiến hóa.

D. Sai lầm lớn cần tránh
19. THỤ ĐỘNG là nguyên nhân thua 3 ván (Hiệp sĩ vs Rồng, Rừng vs Goblin, Rừng vs Hiệp sĩ). Phải có kế hoạch giành tempo và áp lực HP sớm, diệt quái tiến hóa (Squire/Egg/Matriarch/Drummer) trước khi lớn.
20. KẸT TAY HIẾN TẾ: tay toàn lá hiến tế mà sân trống = chết. Luôn giữ ≥2 quái trên sân và ≥1 mồi không-hiến-tế trong tay. Trước end_turn tính tổng sát thương tối đa của đối thủ (Σ ATK có aura, Dark Knight đánh ×2, Thu hồi, bay).
21. Mồi yếu làm bia lặp lại là con đường chết chậm (27→3 HP; ván 5: 30→0 trong 3 lượt trước Elite + Dark Knight dù luôn có 2-3 mồi). Mồi ATK/DEF ≤5 không chặn nổi quái ATK 8-9 (đặc biệt Dark Knight −2 DEF). Khi tổng sát thương đối thủ/lượt ≥ HP của mình thì thêm mồi vô ích: cần giải pháp thực (hồi máu lớn, Binding Roots, Forest Labyrinth, hạ quái ngay, hoặc Cataclysm).
22. Trang bị gắn vào quái dễ chết mất cả 2 lá. Giữ HP làm tài nguyên (HP ≤2 không dùng được hiệu ứng trả HP; Dark Elf cần HP>3 nên vô dụng khi HP thấp).
23. Ván Rừng: Wolf Pup hồi sinh nhưng deck chỉ có ~3-4 Pup, hết là hết; Forest Cleric (hồi 2) và Forest Rain không bù nổi 20+ sát thương/lượt. Giữ Forest Rain cho lúc HP thấp thay vì dùng lúc 26/30 (lãng phí 0 giá trị thực). Thornbush DEF 5 chỉ gây 2 HP khi chết, không đủ răn đe. Rummage nên dùng sớm (lượt 3-5) để đào quái tấn công thay vì giữ tới lượt 7.
24. Viết reason/lời bình không nêu tên lá ẩn/bẫy úp; đối thủ đọc được.
25. Khi tay không có quái ATK ≥4 trong 3 lượt đầu: ưu tiên đào bài (Rummage), giữ quái DEF cao cho Khiêu khích, và đặt mục tiêu giết Squire/Page ngay khi lộ để chặn đường tiến hóa; đừng chỉ ngồi chờ.