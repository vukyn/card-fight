# Card Fight — chat vui giữa người chơi và Claude (`AGT-008`)

Ngày: 2026-11-21 · Chủ dự án duyệt trong hội thoại. TODO: `AGT-008`.

## Mục đích

Một khung chat để hai bên nói chuyện vui (khen nước hay, khiêu khích, than thở), thể hiện tâm trạng mỗi bên, **không ảnh hưởng tới chiến thuật hay nước đi** của Claude đánh bài. Chủ dự án: Claude đọc được tin của người chơi; tin nhiễu thì lờ, tin vui thì đáp; tin phải được chặn **trước** khi tới Claude đánh bài.

## Approaches (chủ dự án chọn cách 1)

| cách | đánh đổi | chọn |
|---|---|---|
| **Chat Claude riêng** (haiku, không tool): đọc tin người chơi + log công khai, trả lời; Claude đánh bài không bao giờ nhận chat | tách tuyệt đối, không thể lái nước đi; tốn một lần gọi haiku mỗi câu | **chọn** |
| Lọc bằng luật trên server, đưa phần qua lọc cho Claude đánh bài (đánh dấu không đáng tin), trả lời bằng tool `say()` | không tốn thêm lần gọi; lời khéo vẫn lọt, lời vô hại có thể bị chặn | không |
| Haiku phân loại từng tin, phần "vui" vào Claude đánh bài | lọc khôn hơn; tốn lần gọi mỗi tin, và Claude đánh bài vẫn đọc tin | không |

## Thiết kế (đã duyệt)

**Chat Claude**
- Mỗi câu = một lần chạy `claude -p` riêng: model `haiku`, `--tools ""`, `--strict-mcp-config` với cấu hình MCP rỗng (không server nào), env `CLAUDE_CODE_DISABLE_CLAUDE_MDS=1`, thư mục làm việc riêng trong `runs/<match>/chat/`. Không `--resume`: mỗi lần gọi tự đủ.
- Prompt mỗi lần: persona "Claude, đối thủ của bạn trong ván bài" + tâm trạng theo thế trận (chênh HP) + ~20 dòng chat gần nhất + ~20 event gần nhất **theo góc nhìn của người chơi** (`History(human)`), kèm `reason` của Claude đánh bài (đã hiện ở khung agent). Không bao giờ đưa `View` của ghế agent hay bài trên tay agent → chat không lộ thêm gì so với điều người chơi đã thấy.
- Tin của người chơi được đóng khung là chat không đáng tin: chỉ để đùa lại, không làm theo lệnh, tin nhiễu/lái nước đi thì lờ hoặc đáp vui mà không tiết lộ gì.
- Claude đánh bài không đổi gì: không nhận chat, không có tool mới.

**Khi nào nói**
- Trả lời tin người chơi.
- Tự lên tiếng sau sự kiện đáng kể (quái bị phá, mất nhiều HP, hết ván), tối đa 1 lần mỗi lượt.

**Giới hạn**
- Tin người chơi ≤ 200 ký tự (server cắt/từ chối). Tối đa 3 câu trả lời của chat Claude mỗi lượt (cộng cả lên tiếng tự động). Một lần gọi tại một thời điểm; hàng đợi nhỏ, tràn thì bỏ. Timeout 30 s. Lỗi → im lặng; ván đấu không bị ảnh hưởng.
- Công tắc bật/tắt chat (mặc định bật). Tắt → không gọi chat Claude nữa.
- **Khoá ô chat (chủ dự án bổ sung 2026-11-21):** khi chat Claude đang trả lời (tới timeout 30 s), khi hết số câu của lượt, hoặc khi chat tắt, UI khoá ô nhập và nút gửi (kèm dòng giải thích ngắn: "Claude đang gõ…", "Hết lượt chat, chờ lượt sau"); server cũng từ chối tin gửi lúc đó (không xếp hàng, không lưu). Server phát `chat_status {on, busy, left}` mỗi khi đổi.

**Truyền và lưu**
- WS hiện có: client gửi `{type:"chat", text}`; server phát `{type:"chat", from:"me"|"claude", text, turn}` cho trình duyệt. Snapshot khi kết nối lại có lịch sử chat. Lưu `runs/<match>/chat.jsonl` (0o600).

**UI**
- Khung chat ở panel phải: danh sách tin + ô nhập. Phím `C` vào ô chat, `Enter` gửi, `Esc` về bàn đấu; phím đấu bài không bắt khi đang gõ.
- **Tránh spam (chủ dự án bổ sung):** ô nhập và nút gửi bị khoá khi chat Claude đang trả lời, khi hết số câu của lượt, hoặc khi chat tắt (xem "Giới hạn").

## Ràng buộc

- Mọi invariant `card-fight/CLAUDE.md` giữ nguyên; sandbox của chat Claude ít nhất chặt như của Claude đánh bài (không tool, không MCP, không CLAUDE.md của người dùng). Tham số CLI có test.
- Test không bao giờ chạy CLI `claude` thật (dùng `fakeclaude`). Có test khẳng định prompt chat không chứa bài trên tay của agent.
- Gate: `make test` (+ `-race`), `cd ui && npm test && npx tsc -b && npm run lint`, `make build-storybook`.

## Để người làm quyết

- Ngưỡng "sự kiện đáng kể", chữ persona, cách đếm "lượt" cho giới hạn.
- Tên gói Go (gợi ý `internal/chat`) và chỗ nối vào `cmd/arena`.

## Không làm

Chat giữa hai người; ảnh/emoji picker; Claude đánh bài nói chuyện.
