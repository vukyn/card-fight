# Card Fight — chọn ô summon, ô sân cố định (`RUL-003`)

Ngày: 2026-11-20 · Chủ dự án duyệt trong hội thoại. TODO: `RUL-003`.

## Mục đích

Vị trí ô sẽ có ý nghĩa chiến thuật (hiệu ứng theo ô/cột sau này, `EFX-002`). Hiện sân là slice dồn: summon nối vào cuối, quái chết làm các quái sau dồn sang trái, nên không thể nói "ô 2". Chủ dự án: "đảm bảo từng ô có id riêng, để summon hoặc khi chết thì không phải đẩy dồn ô mà ô đó chỉ trống thôi", và cho người chơi chọn ô trống khi summon.

## Thiết kế (đã duyệt)

**Engine**
- Sân luôn dài đúng `MaxField` (hiện 3); chỉ số = id ô (0..MaxField-1). Ô trống là `null` trong JSON của `view`.
- Quái bị phá → ô đó trống, không dồn.
- Action summon: `summon:<hand>:<slot>:<stance>` (ví dụ `summon:0:1:attack`), chỉ liệt kê ô trống. `attacker_idx` / `target_idx` / `field_idx` là id ô.
- Event `summon` có thêm `slot` (id ô). Người chơi thấy ô đánh số từ 1.

**Agent**: vẫn đọc `view` + gọi `play` qua MCP như cũ; prompt (`claude.md.tmpl`), mô tả tool, `agent/strategy.md`, `docs/HowToPlay.md`, `docs/TECHNICAL_OVERVIEW.md` cập nhật id và sân có `null`.

**UI**
- Sân vẽ đủ ô cố định; con trỏ, mục tiêu, hiệu ứng dùng id ô.
- Bàn phím (chủ dự án chọn "thế trước, ô sau"): Enter trên lá tay → menu Tấn công / Phòng thủ → con trỏ nhảy tới ô trống đầu tiên, `←`/`→` giữa các ô trống, Enter summon; Esc về menu thế. Chỉ một ô trống → summon ngay, không có bước chọn ô.
- Chuột: sau khi chọn thế, bấm ô trống.
- Hiệu ứng summon (`WEB-010`) lấy ô đích từ `slot` của event.

## Approaches (thứ tự chọn)

| cách | đánh đổi | chọn |
|---|---|---|
| Thế trước, ô sau; bỏ bước ô khi chỉ 1 ô trống | giữ menu như cũ; nhanh nhất | **chủ dự án chọn** |
| Ô trước, thế sau | cùng số phím; đổi thói quen hiện tại | không |
| Luôn chọn ô | luồng đồng nhất; thêm một phím | không |

## Ràng buộc

- Mọi invariant `card-fight/CLAUDE.md` giữ nguyên (loopback, sandbox agent, thông tin ẩn, `TestNoLeakAcrossTools`). UI không tự tính luật: menu và bước chọn ô chỉ dựng từ `legal`.
- Không đổi định dạng ngoài những gì nêu trên.
- Gate: `make test`, `cd ui && npm test && npx tsc -b && npm run lint`, `make build-storybook`.

## Không làm

Hiệu ứng theo vị trí ô (kề, cột) — `EFX-002`.
