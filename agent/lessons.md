BÀI HỌC HỢP NHẤT (2 ván: thắng Hiệp sĩ vs Rồng lượt 12 khi còn 2 HP; thua Rừng vs Goblin lượt 19, đối thủ còn 27 HP).

A. Thao tác / giao diện
1. hand_idx đổi sau mỗi lá chơi/rút. Chọn action trong `legal` mới nhất theo `card`/`name` của nó và luôn truyền `card` cho summon/set/cast/discard (play từ chối nếu ô tay đang giữ lá khác). Một lần gõ nhầm làm ra nhầm quái, một lần `set` báo lỗi vì tay đã dịch.
2. Sau hiến tế id có dạng `summon:<hand>:<slot>:<stance>:<ô hiến tế>`.
3. Quyết định Pup/Slime/Knight's Page (Triệu hồi ĐB khi bị phá; Knight's Page gọi Squire) mở giữa lượt đối thủ: gọi wait_for_my_turn/legal để trả lời rồi chờ tiếp. Bẫy của mình cũng mở cửa sổ giữa lượt đối thủ.
4. Khi bị phá thua trong battle, mình vẫn mất (ATK−DEF) HP ngay cả khi đang Phòng thủ. Mồi Phòng thủ KHÔNG miễn phí: Pup DEF 2 bị Warrior 5 ATK đánh = mất 3 HP mỗi lần.

B. Đọc đối thủ
5. AI đối thủ chỉ tấn công khi thắng được; nó không tấn công quái Treant DEF 7 khi nó chỉ có ATK ≤ 6, nhưng nó GIỮ bài trên tay 4-5 lá nhiều lượt rồi lật thế đột ngột (hiến tế gọi quái lớn + phá Phép/Môi trường của mình). Đừng nghĩ "nó không làm gì" nghĩa là an toàn.
6. AI Rồng (ván trước): Fire Dragonkin 5/2 + Dragon Scale Armor + Iron Sword (7 ATK) đánh lượt 3, Lucky Rummage, Dragon Tomb, Shadow Assassin, Ancient Guardian, bẫy Ancient Oath. Luôn đánh quái yếu nhất của mình bằng quái mạnh nhất. Fire Dragonkin thắng thì mình mất (ATK−DEF)+2 HP. Cần quái ATK ≥ 8 hoặc diệt Dragonkin sớm.
7. AI Goblin (ván này): Goblin Rally (lượt 1 gọi Drummer + Scout), Warrior 3/3 Khiêu khích + Iron Sword (5 ATK), Goblin Drummer (trừ 1 HP mỗi đầu lượt của nó: ~9 HP cả ván!), Goblin Village (môi trường: mỗi lượt hiến tế 1 Goblin để phá Phép/Bẫy/Môi trường của mình; nó đã phá Seed of Life và Ancient Forest), Queen 6/5 (Hiến tế 1 Goblin; lượt 13), Goblin King 8/6 (Hiện diện Queen, +1 ATK mỗi Goblin khác; lượt 17, hiến tế Warrior), Battle Mage 4/5, Goblin Elder, Scout. Lượt 17 nó đánh King 10 ATK vào Treant DEF 7 (mình mất 3 HP, Treant chết) rồi Queen đánh thẳng 6: mình 12 → 2.
8. Vì Goblin Village phá Môi trường/trang bị/bẫy đã đặt, buff Phép dài hạn của Rừng (Seed of Life, Ancient Forest) không đáng tin: dùng ngay hoặc đừng kỳ vọng.

C. Chiến thuật đã kiểm chứng
9. Bất tử N chỉ cản N lần bị phá/lượt: đánh cùng mục tiêu hai lần là phá được; mỗi đòn vẫn gây sát thương HP.
10. Dark Knight (8/4, Hiến tế 1 quái bất kỳ, đánh: mục tiêu −2/−2, trả 2 HP đánh thêm) là quân lật thế; kết hợp Declaration of War cho 3 đòn/lượt. Kích hoạt ở Main 1 trước to_battle. Knight Commander quá khó (cần Elite + Dark Knight trên sân), đừng chờ.
11. Knight's Challenge cần quái Hiệp sĩ KHÁC. Knight's Page chết thì lấy Squire từ deck. Slime chết thì có Baby Slime làm mồi.
12. Khi đối thủ thấp HP, đánh quái bằng ATK cao vẫn gây sát thương: ATK của mình trừ DEF (mục tiêu Phòng thủ) hoặc trừ ATK (mục tiêu Tấn công); tính diff với mod trước khi chọn mục tiêu.
13. Elf Archer (−3 DEF khi đánh): hạ quái đang Phòng thủ rất tốt (đã hạ Drummer DEF 2 và sẽ hạ Queen DEF 5 đang Phòng thủ). Vine Trap huỷ đòn + ép quái tấn công sang Phòng thủ: kết hợp Archer ở lượt sau để phản đòn, nên có Archer sẵn trên sân khi bật bẫy. Khiêu khích của đối thủ chặn mọi mục tiêu khác nên phải phá taunt trước.
14. Đi sau cho thêm 1 lá nhưng đối thủ dựng trước; deck cần nhiều lượt (Hiệp sĩ, Rừng phòng thủ/hồi máu) thua tempo. Nếu thắng xu với deck chậm, cân nhắc order:first.
15. Gust chỉ dùng khi nghi bẫy gây hại.

D. Sai lầm lớn của ván Goblin (tránh lặp lại)
16. Mình thụ động 6 lượt đầu (chỉ dựng mồi và thủ) trong khi Drummer + Warrior bào mòn 17 HP, và không bao giờ dựng quân tấn công. Phải có kế hoạch giành lại tempo: diệt Drummer sớm (Archer + phá taunt), giữ HP > 15 trước lượt 13.
17. Giữ Sylvan Sovereign 7/7 (Hiến tế 2) trong tay chờ vật hiến tế, để Treant đứng một mình làm tường. Khi quái duy nhất chết thì sân trống và mọi quái đánh thẳng. Luôn giữ ≥ 2 quái trên sân; xuống Sovereign ngay khi có 2 thân (Pup/Archer/Guardian đều được), vì nó 7/7 thắng cả Queen 6 và chặn King sớm. Tính tổng ATK đánh thẳng tối đa của đối thủ (kể cả quái vừa được hiến tế gọi trong lượt) trước khi kết thúc lượt.
18. Wolf Pup chuỗi: mỗi lần bị phá vẫn mất HP, deck chỉ có 3 Pup; đừng coi như mồi vô hạn. Forest Guardian đặt Phòng thủ chết không hồi gì: dùng hiến tế hồi 4 HP khi HP mất, hoặc làm vật hiến tế cho Sovereign. Treant có thể hiến tế quái khác để hồi DEF HP.
19. HP ≤ 2 là hết: không còn dùng được hiệu ứng trả HP, mọi sát thương trực tiếp giết mình. Giữ HP làm tài nguyên; nếu HP thấp, ưu tiên dọn sân đối thủ để không còn kẻ tấn công sống rồi mới tính kết liễu.
