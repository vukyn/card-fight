## Card Fight — Cách chơi (v2)

Game đấu bài 1-vs-1 trên trình duyệt: bạn (người chơi 0) đấu với agent Claude (người chơi 1). Luật đầy đủ nằm ở mục 5 của `docs/superpowers/specs/2026-11-18-agent-arena-design.md`; mọi hằng số nằm trong struct `engine.Ruleset`.

### Mục tiêu

Đưa HP đối thủ về 0 hoặc thấp hơn, hoặc để đối thủ phải rút khi deck đã hết (deck-out).

### Thiết lập

- HP khởi đầu **30**. Deck **30** lá, được xáo bằng RNG có seed.
- Bài có `Name`, `ATK`, `DEF` (0–99).
- Đầu ván mỗi người rút **3** lá. Tung đồng xu chọn người đi trước. Lượt đếm từ 1.

### Một lượt

1. **Đầu lượt**: reset cờ theo lượt, rút 1 lá. Deck rỗng khi phải rút thì thua ngay. **Người đi trước không rút ở lượt 1.**
2. **Main** (thứ tự tự do, trước hoặc sau battle):
   - **Summon**: tối đa 1 lần/lượt, field tối đa **3** lá, chọn stance Attack hoặc Defense.
   - **Đổi stance**: mỗi lá 1 lần/lượt.
   - Lá **vừa summon** không được đổi stance trong lượt đó.
3. **Battle**:
   - **Không có battle ở lượt 1** của cả ván.
   - Attacker phải ở field, stance Attack, chưa tấn công trong lượt. Mỗi lá tấn công tối đa 1 lần.
   - Lá **vừa summon** không được tấn công trong lượt đó; phải chờ lượt sau của chủ.
   - Field đối thủ có lá thì phải chọn 1 lá làm mục tiêu. Field trống thì đánh thẳng, trừ HP bằng ATK.
   - `end_battle` khóa battle cho phần còn lại của lượt.
4. **Kết thúc lượt**: `end_turn` dùng được bất cứ lúc nào (tự đóng battle).

### Bảng battle

`diff = ATK attacker − (DEF defender nếu defender đang Defense, ngược lại ATK defender)`

| tình huống | kết quả |
|---|---|
| cả 2 Attack và ATK bằng nhau | cả 2 bị phá, không ai mất HP |
| `diff > 0` | đối thủ mất `diff` HP; defender bị phá (kể cả khi đang Defense) |
| `diff < 0`, defender đang Attack | attacker mất `-diff` HP và bị phá |
| `diff < 0`, defender đang Defense | attacker mất `-diff` HP nhưng sống |
| `diff = 0` (còn lại, tức defender đang Defense) | không có gì xảy ra |

Bài bị phá vào mộ của chủ. Giới hạn tay 5 chưa được thực thi (xem `TODO.md`, `RUL-001`).

### Chơi trong giao diện

1. `go run ./cmd/arena`, mở http://127.0.0.1:8080.
2. Chọn deck của bạn và deck của Claude, bấm "Bắt đầu đấu với Claude".
3. Bàn: field và thông tin Claude ở trên, field và tay bạn ở dưới. Nút hành động (Summon, đổi stance, Attack, End battle, End turn) chỉ bật khi hành động đó nằm trong danh sách hợp lệ do engine gửi; giao diện không tự tính luật.
4. Panel phải: luồng suy nghĩ/tool call của agent kèm lý do mỗi nước đi; bên dưới là log ván. Tải lại trang giữa ván vẫn khôi phục đủ trạng thái và stream.
5. Nếu agent bị dừng, bấm "Khởi động lại agent". Hết ván, agent tự review và cập nhật `agent/lessons.md`.
