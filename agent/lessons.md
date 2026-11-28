BÀI HỌC HỢP NHẤT (3 ván: thắng Hiệp sĩ vs Rồng lượt 12 còn 2 HP; thua Rừng vs Goblin lượt 19; thua Hiệp sĩ vs Rồng lượt 16, đối thủ còn 23 HP).

A. Thao tác / giao diện
1. hand_idx đổi sau mỗi lá chơi/rút. Chọn action trong `legal` mới nhất theo `card`/`name` và luôn truyền `card` cho summon/set/cast/discard.
2. Sau hiến tế id có dạng `summon:<hand>:<slot>:<stance>:<ô hiến tế>`.
3. Quyết định Pup/Slime/Page/Elite (Triệu hồi ĐB khi bị phá) và cửa sổ bẫy mở giữa lượt đối thủ: gọi wait_for_my_turn/legal để trả lời rồi chờ tiếp. Quyết định Elite đi nhiều bước: nguồn (grave/deck/skip) → ô → tư thế.
4. Khi quái thua trong battle, mình vẫn mất (ATK−DEF) HP ngay cả khi Phòng thủ. Mồi KHÔNG miễn phí: Slime/Baby Slime/Page/Squire bị Whelp 8 hay Matriarch 7 đánh = mất 4-6 HP mỗi lần.
5. Aura/buff đối thủ phải cộng vào khi tính: Dragon Sanctuary +1 ATK mọi Rồng (Matriarch 6→7, Whelp 7→8, Legendary 9→10, +1 mỗi kill). Mình từng cho Cavalier (ATK 6) đứng trước Matriarch 7 ATK và mất nó.

B. Đọc đối thủ
6. AI chỉ tấn công khi thắng chắc (không đánh Elite 8 bằng Matriarch 7), nhưng luôn nhắm quái yếu nhất của mình để ăn máu/counter. Nó GIỮ 4-5 lá trên tay rồi tung đột ngột.
7. AI Rồng (2 ván): Dragon Sanctuary lượt 2, Slime mồi, Ancient Guardian 5/8 Khiêu khích Bất tử 1 (lượt 4, phong tỏa cả sân), Battle Mage (2 sát thương trực tiếp/lượt), Matriarch (hiến tế, gọi Egg từ deck mỗi lượt), Egg hiến tế (tính 2 với Sanctuary) → Whelp lượt 10; Whelp đánh mồi lấy 2 counter → Legendary Dragon 9/7 lượt 12 (ATK 10-11 với Sanctuary). Cũng có Fire Dragonkin 5/2 (+2 sát thương khi kill), Lucky Rummage, Dragon Tomb, bẫy Ancient Oath, Dragon Scale Armor, Iron Sword. Muốn thắng phải diệt Whelp/Egg/Matriarch sớm hoặc có quái ATK ≥ 11 trước lượt 12; mỗi mồi yếu mình đặt trước Whelp cho nó 1 counter.
8. AI Goblin: Goblin Rally lượt 1 (Drummer + Scout), Warrior 3/3 Khiêu khích + Iron Sword, Drummer (−1 HP mỗi đầu lượt của nó), Goblin Village (hiến tế Goblin để phá Phép/Bẫy/Môi trường của mình), Queen 6/5, King 8/6, Battle Mage, Elder. Buff Phép dài hạn dễ bị phá.

C. Chiến thuật đã kiểm chứng
9. Bất tử N chỉ cản N lần bị phá/lượt; sát thương HP vẫn tính. Đánh cùng mục tiêu 2 lần/lượt để phá (Dark Knight trả 2 HP đánh thêm; Dark Knight −2/−2 và Cavalier/Archer −3 DEF giúp qua DEF cao). Elite 8 ATK vs Guardian DEF 8 chỉ hòa (diff 0, không phá, không tiêu Bất tử).
10. Dark Knight 8/4 (Hiến tế 1) là quân lật thế; kích hoạt ở Main 1 trước to_battle; kết hợp Declaration of War. Knight Commander quá khó, đừng chờ.
11. Knight's Challenge cần quái Hiệp sĩ KHÁC. Knight's Page chết → Squire từ deck. Elite chết → Squire từ tay/mộ/deck. Slime chết → Baby Slime làm mồi.
12. Elf Archer/Cavalier chỉ hạ DEF, hữu ích khi mục tiêu Phòng thủ. Vine Trap huỷ đòn + ép Phòng thủ.
13. Đi sau cho thêm 1 lá nhưng deck chậm (Hiệp sĩ, Rừng) thua tempo. Thắng xu với deck chậm thì cân nhắc order:first (ván này đối thủ thắng xu chọn đi sau và mình đi trước, vẫn thua vì thụ động).
14. Gust chỉ dùng khi nghi bẫy gây hại.

D. Sai lầm lớn cần tránh
15. THỤ ĐỘNG: lượt 3 mình mở bằng Elite + Iron Sword (8 ATK) đánh 6 HP rất tốt, nhưng từ lượt 5 đến 13 chỉ dựng mồi và thủ, để đối thủ dựng Guardian→Matriarch→Whelp→Legendary. Phải có kế hoạch giành tempo: lượt 5 đã có Slime/Squire làm mồi, nên gọi Dark Knight sớm (đánh Guardian 2 lần) và áp lực HP/diệt Matriarch/Egg trước khi Whelp lên. Cùng lỗi ở ván Goblin (thủ 6 lượt, Drummer bào 17 HP).
16. KẸT TAY HIẾN TẾ: cuối ván tay có Dark Knight + Elite + Shield (đều cần Hiến tế hoặc quái Hiệp sĩ trên sân), sân trống, không summon được gì → chết. Luôn giữ ≥ 2 quái trên sân VÀ ít nhất 1 mồi không-hiến-tế trong tay; đừng bỏ qua Squire từ Page/Elite chỉ vì HP thấp nếu kết quả là sân trống. Trước khi kết thúc lượt, tính tổng ATK đánh thẳng tối đa của đối thủ (HP 7 vs Matriarch 7 trên sân trống = chết).
17. Đừng cho mồi yếu đứng làm bia lặp đi lặp lại: 27→3 HP chủ yếu do Slime/Baby Slime/Page/Squire bị đánh liên tục (6+6+6+2+4). Thay vào đó dùng quái DEF cao hoặc Knight's Shield (Khiêu khích) trên quái bền, hoặc để mồi hiến tế ngay cho quái lớn trong cùng lượt (Slime → Dark Knight cùng lượt cần mồi đã có sẵn từ lượt trước, nên chuẩn bị 2 mồi cùng lúc).
18. Iron Sword gắn Elite mất theo Elite (mất cả 2 lá). Elite chết còn gọi được Squire nhưng mất aura +1 ATK. Gắn trang bị vào quái khó chết hoặc chờ.
19. Giữ HP làm tài nguyên: HP ≤ 2 không dùng được hiệu ứng trả HP; sát thương trực tiếp (Battle Mage 2/lượt, Fire Dragonkin +2) cộng dồn. Đừng chấp nhận đổi HP lấy mồi quá nhiều.
20. Ván Rừng thua: giữ Sovereign 7/7 chờ vật hiến tế khiến sân trống; Wolf Pup/Guardian không phải mồi vô hạn; Treant hiến tế quái khác hồi DEF HP. Luôn giữ ≥ 2 quái trên sân, xuống quái lớn ngay khi đủ vật hiến tế.