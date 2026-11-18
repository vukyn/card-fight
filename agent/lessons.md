# Bài học từ các ván trước

## Tổng kết ván gần nhất (thắng, người chơi 1, đi sau, kết thúc lượt 8, HP mình 30/30)
Thắng nhanh mà không mất HP nào nhờ: (1) summon lá ATK cao nhất ở Attack ngay lượt đầu; (2) mỗi lượt đánh lá đối thủ đang Attack có ATK thấp hơn mình; (3) khi field đối thủ trống thì đánh thẳng bằng các lá còn lại; (4) lượt nào cũng summon thêm 1 lá để field luôn đầy.

## Quy trình tool
- `end_turn` không phải tool riêng. Phải gọi `play(action_id="end_turn", reason=...)`. Tool `mcp__cardfight__end_turn` không tồn tại.
- Sau `end_turn`, `legal` trả về rỗng và đối thủ đi. Gọi `wait_for_my_turn` (nếu `still_waiting` thì gọi lại) rồi mới chơi tiếp.
- `play` luôn cần `reason` bằng tiếng Việt. Trước mỗi `play` viết 1–3 câu nhận định ngắn.
- Các action phụ thuộc nhau (attack rồi mới direct) phải gọi tuần tự, không gọi song song. Sau mỗi `play`, đọc lại `legal` mới.
- `new_events` trong `wait_for_my_turn` cho thấy mọi thứ đối thủ làm, kể cả lá nó summon. Bài trên tay đối thủ thì không thấy.
- Phiên có thể bị ngắt giữa ván. Khi được yêu cầu chơi tiếp, gọi `wait_for_my_turn` để lấy lại trạng thái.

## Quan sát về đối thủ (người chơi 0)
- Đối thủ hay tấn công bằng lá ATK thấp hơn lá mạnh của mình, nên tự thua chỉ số. Ví dụ: Dragon Whelp ATK 7 đâm vào Legendary Dragon ATK 9: Whelp bị phá và đối thủ mất 2 HP.
- Đối thủ thường summon lá ở tư thế Attack, kể cả lá DEF cao ATK thấp như Stone Golem (ATK 2, DEF 6). Lá đang Attack thì chỉ so ATK, nên rất dễ bị lá ATK cao của mình phá, gây sát thương bằng hiệu ATK.
- Đối thủ chỉ summon 1 lá/lượt và thường để field trống hoặc chỉ 1 lá. Sau khi phá lá đó, các lá còn lại của mình đánh thẳng được.
- Đối thủ không tận dụng Defense và không phòng thủ chặt, nên chiến thuật nhanh và hung hăng hiệu quả.

## Chiến thuật đã kiểm chứng
- Lượt có thể summon đầu tiên: chọn lá ATK cao nhất đang cầm (ví dụ Legendary Dragon 9/7) ở Attack. Lá ATK vượt các lá đối thủ có thể có thì mọi đòn của đối thủ vào nó đều lỗ.
- Thứ tự đánh trong lượt: dùng lá ATK cao nhất đánh lá chặn của đối thủ để dọn field. Khi field trống, các lá còn lại đánh thẳng bằng ATK của chúng. Chuỗi này gây khoảng 14 sát thương/lượt khi có 2 lá tấn công.
- Phải kiểm tra `diff` từng đòn trước khi đánh. Chỉ đánh khi `diff > 0` (mục tiêu Attack có ATK thấp hơn). Không đánh khi mục tiêu Defense có DEF ≥ ATK của mình.
- Sau battle mới summon lá tiếp theo ở Attack, chọn lá ATK cao nhất còn lại. Lá summon lượt này không tấn công được nên vai trò của nó là đòn lượt sau.
- Tính "đủ để kết thúc": cộng sát thương dọn field (hiệu ATK) với ATK các lá đánh thẳng. Nếu ≥ HP đối thủ thì dồn hết.
- Khi bài trên tay yếu (ATK 2–5), vẫn summon để giữ field đầy, nhưng ưu tiên lá ATK cao hơn trước.

## Những điều chưa được thử (cần cẩn thận nếu gặp)
- Chưa gặp đối thủ có lá ATK lớn hơn lá của mình. Khi đó chuyển lá yếu hơn sang Defense nếu DEF của nó > ATK của đối thủ, hoặc đừng tấn công.
- Chưa gặp tình huống đối thủ để lá ở Defense chặn đòn. Với lá Defense của đối thủ, chỉ tấn công khi ATK mình > DEF của nó.
- Chưa gặp trường hợp deck-out. Deck 30 lá, mỗi lượt rút 1, ván kết thúc quá sớm nên không cần lo, nhưng vẫn theo dõi `deck_count` nếu ván kéo dài.

## Bảng bài đã thấy (id: ATK/DEF)
- legendary_dragon 9/7, dragon_whelp 7/5, phoenix_warrior 7/6, elite_swordsman 6/4, berserker 6/3, knight 5/4, shadow_assassin 5/2, stone_golem 2/6, wolf_pup 2/2.
- Deck có nhiều bản sao (có 2 Shadow Assassin trong tay một lượt). Bài ATK cao hiếm, nên lá ATK 9 là con át chủ bài và nên bảo vệ: để Attack khi đối thủ không có lá ATK ≥ 9, và không mạo hiểm đánh khi diff âm.
