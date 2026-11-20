# Card Fight — Đợt 2: quái bay từ tay xuống sân, chế độ xem bài

Ngày: 2026-11-20 · Chủ dự án duyệt trong hội thoại. TODO: `WEB-010`, `WEB-011`.
Nền: `docs/superpowers/specs/2026-11-20-ui-batch1-design.md` (hiệu ứng `WEB-009`), `2026-11-19-ui-rebuild-design.md` (bàn phím).

## Mục đích

- Summon hiện là lá "nhảy" lên sân; chủ dự án muốn thấy lá đi từ tay xuống sân như các hiệu ứng `WEB-009`.
- Trong lượt của mình, con trỏ chỉ dừng ở lá có nước đi, nên không xem được sân đối phương hay quái mình không hành động được. Chủ dự án muốn xem bài đối phương đang chơi mà không cần chuột.

## Approaches (chế độ xem)

| cách | đánh đổi | chọn |
|---|---|---|
| Phím `V` riêng bật chế độ xem | thêm một phím; chế độ chơi giữ nhanh như cũ | **chủ dự án chọn** |
| Mọi lá luôn là điểm dừng | không thêm phím; đi qua nhiều lá hơn khi chơi | không |

## Thiết kế (đã duyệt)

| Mục | Thay đổi |
|---|---|
| `WEB-010` summon | Hiệu ứng `summon` mới. Bạn summon: **mặt lá** bay từ vị trí lá đó trên tay (theo `view` trước) tới ô sân nó vào. Claude summon: **mặt sau** bay từ tay Claude xuống ô sân rồi lật thành mặt lá (lá đã công khai trên sân). Lá đích hiện dần khi bản sao đáp. ~350 ms, không khoá phím, tắt khi `prefers-reduced-motion`. Nhiều bước áp cùng lúc → chỉ bước cuối, như `WEB-009`. |
| `WEB-011` xem bài | `V` bật/tắt chế độ xem. Trong đó con trỏ đi qua mọi lá đang thấy: tay bạn, sân bạn, sân Claude (tay Claude không — chỉ có mặt sau). Khung chi tiết hiện lá đang trỏ. `Enter` không làm gì. `V`/`Esc` về chế độ chơi, con trỏ về vị trí cũ (gần nhất nếu vị trí cũ không còn). Chế độ chơi không đổi. Dòng nhắc "V: xem bài" trên bàn; nhãn "Đang xem bài" khi bật. Rê chuột giữ như cũ. Dùng được ở mọi lượt. |

## Ràng buộc

- Mọi invariant trong `card-fight/CLAUDE.md` giữ nguyên. UI không tự tính luật; hiệu ứng chỉ trình bày giữa hai `view` server gửi. Chế độ xem không lộ thêm thông tin: nó chỉ trỏ vào lá `view` đã có.
- Không đổi engine/MCP/WS.
- `make build-storybook` (a11y error), `npm test`, `make test` xanh.

## Để người làm quyết

- Điểm xuất phát của lá bay từ tay bạn: vị trí lá trong hàng tay trước nước đi (ước lượng từ khung hàng tay và số lá trước đó là được — lá đã rời tay khi đo).
- Ô đích: ô trong `view` sau có lá trùng id mà ô đó ở `view` trước không phải lá ấy; dự phòng ô cuối có id đó.
- Phím tắt mới cập nhật mục "Keyboard model" trong `card-fight/CLAUDE.md`.

## Không làm

Chọn ô summon (`RUL-003`), chat (`AGT-008`), `COL-*`.
