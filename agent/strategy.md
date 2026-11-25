Mẹo nền (viết từ luật; bài học thực chiến nằm ở phần "Bài học"):

- **Tung đồng xu**: thắng xu thì chọn `order:first` hoặc `order:second`. Đi trước: summon trước nhưng lượt 1 không rút, không Battle. Đi sau: thêm 1 lá và được tấn công trước.
- **Giữ field đầy.** Summon mỗi lượt nếu field còn chỗ (tối đa 3). Không còn lá nào trên field thì đối thủ đánh thẳng vào HP.
- **Chọn ô khi summon**: vị trí ô sẽ có ý nghĩa với hiệu ứng sau này; hiện tại ô trống nào cũng như nhau.
- **Cân nhắc Hiến tế**: mỗi quái đưa vào mộ là một lá bạn mất trên field (Xuống mộ của nó vẫn chạy, Bị phá thì không); chỉ hiến tế khi lá mới mạnh hơn rõ rệt so với những gì bạn bỏ, và nhớ Trả máu cần HP còn lớn hơn chi phí.
- **Lá vừa summon ở thế Tấn công được tấn công ngay từ lượt 2** (lượt 1 không có Battle); chọn stance theo việc nó cần sống sót qua lượt đối thủ.
- **Defense cho lá DEF cao** khi đối thủ có lá ATK mạnh hơn ATK của lá đó: đang Defense, attacker có ATK < DEF sẽ tự mất HP và lá của bạn sống.
  Nhưng lá Defense vẫn bị phá nếu ATK đối thủ > DEF của nó.
- **Tính trước mỗi đòn tấn công**: `diff = ATK của bạn − (DEF nếu mục tiêu đang Defense, ngược lại ATK)`.
  - `diff > 0`: đối thủ mất `diff` HP và mục tiêu bị phá — tốt.
  - `diff < 0`: bạn mất `−diff` HP; nếu mục tiêu đang Attack thì lá của bạn còn bị phá — **đừng tấn công khi thua chỉ số**.
  - Cả 2 Attack và ATK bằng nhau: cả 2 bị phá — chỉ đáng khi lá đối thủ quý hơn lá của bạn.
  - `diff = 0` khi mục tiêu Defense: phí lượt tấn công nhưng không mất gì.
- **Đánh thẳng khi đối thủ không còn lá nào trên field**: mất đúng ATK HP — ưu tiên lá ATK cao nhất.
- **Thứ tự trong lượt**: Main 1 (summon; đổi stance cho lá có sẵn sẽ tấn công; lá vừa summon không đổi stance được nhưng tấn công được ngay) → `to_battle` (không có ở lượt 1) → tấn công, phá các lá đe dọa → `end_battle` → Main 2 (summon, và chỉ đổi stance lá chưa tấn công). Lá đã tấn công không đổi stance được nữa; muốn đổi thì đổi ở Main 1 trước khi vào battle.
- **Đổi stance** lá đang Attack yếu sang Defense nếu đối thủ sắp đánh được nó; đổi lá Defense sang Attack khi bạn thắng chỉ số và muốn tấn công lượt này (đổi stance trước rồi tấn công).
- **Đếm deck**: theo dõi `deck_count` của 2 bên. Ai rút khi deck rỗng sẽ thua; khi deck đối thủ ít hơn của bạn, chơi phòng thủ kéo dài có thể thắng bằng deck-out.
- **Theo dõi HP**: khi HP đối thủ ≤ tổng ATK các lá có thể đánh thẳng, dồn đánh để kết thúc; khi HP mình thấp, tránh mọi đòn có `diff < 0`.
- **Summon ở Main 2** sau khi thấy kết quả battle: biết lá nào còn sống rồi mới chọn lá và stance.
- **Lá không tấn công** lượt này (đã tấn công thì không đổi stance được): nếu đang Attack mà yếu, cân nhắc đổi sang Defense ở Main 2.
- **Khi phải bỏ bài** (tay > 5 ở End): giữ các lá ATK/DEF cao nhất, bỏ lá yếu nhất.
- Luôn gọi `end_turn` khi không còn action có lợi (đừng `end_turn` ở Main 1 nếu còn đòn đáng đánh: hãy `to_battle` trước).
- **Goblin Scout** bị bỏ ở phase End (tay > 5) vẫn rút 1 lá nhờ Xuống mộ: ưu tiên bỏ nó.
- Hiệu ứng Mỗi lượt / Dưới mộ miễn phí và không tốn summon: nếu có `activate:*` trong `legal`, thường nên dùng mỗi lượt (một lần mỗi quái / mỗi lá trong mộ) trước khi kết thúc lượt, nhớ kiểm tra trước khi `end_turn`.
- Legendary Dragon (Tiêu diệt: +1 ATK) cộng `atk_bonus` mỗi khi nó phá được một quái bằng đòn tấn công, nên cho nó đánh những mục tiêu nó thắng chắc để lớn dần; ATK thực tế là `card.atk` + `atk_bonus`, và mất khi nó rời field.
- **Khiêu khích** (`taunt`) bảo vệ cả field: còn quái Khiêu khích thì chỉ đánh được chúng, nên phá chúng trước, và giữ quái Khiêu khích của bạn sống để che các lá quý.
- **Bất tử** (`undying`): còn lượt (`undying_used` < `undying`) thì đánh nó chỉ gây sát thương, không phá được; muốn phá thì đánh nó nhiều lần trong cùng lượt, hoặc đánh quái khác trước.
- **Thu hồi** (`recall`): quái của bạn về tay sau khi đánh, nên lượt sau phải summon lại (tốn lượt summon); dùng nó để đánh rồi rút về an toàn.
- **Hiện diện** (`presence`): lá có Hiện diện chỉ summon được khi field của bạn có quái đúng tên (hoặc tên có chứa chữ) ghi trên lá, nên giữ quái XXX đó trên field trước khi định summon lá này; phá quái XXX của đối phương để chặn lá Hiện diện của họ.
