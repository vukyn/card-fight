# Card Fight — Đợt 1: log, khung agent, animation, đánh cùng lượt summon

Ngày: 2026-11-20 · Chủ dự án duyệt trong hội thoại. TODO: `WEB-008`, `WEB-007`, `WEB-009`, `RUL-004`.
Nền: `docs/superpowers/specs/2026-11-19-ui-rebuild-design.md` (UI hiện có, bàn phím, phát lại).

## Mục đích

Chủ dự án thấy một ván khó theo dõi: log là một khối chữ, khung agent bị JSON làm loãng, bàn đấu
nhảy cóc thay vì chuyển động, và luật bắt quái mới summon phải chờ một lượt mới được đánh.

## Thiết kế (đã duyệt)

| Mục | Thay đổi |
|---|---|
| `WEB-008` log | Tên lá **đậm vàng**; "Bạn" / "Claude" mỗi bên một màu; số sát thương **đỏ đậm**; dòng phase mờ làm vạch ngăn; lý do nghiêng mờ. Nội dung chữ giữ nguyên. |
| `WEB-007` khung agent | Badge model cố định ở header (lấy từ dòng `init` của luồng agent). Gạt **Cơ bản / Nâng cao**, trình duyệt nhớ. Cơ bản (mặc định): chỉ lời agent + "nước đi — lý do". Nâng cao: đầy đủ như hiện nay (tool call, JSON, thinking). |
| `WEB-009` animation | Mũi tên tấn công dùng chung cho cả đòn của bạn. Quái/ô HP nhận sát thương rung + hiện "-N". Quái bị phá bay xuống mộ. Lá rút bay từ deck lên tay. ~300–400 ms mỗi hiệu ứng, **không bao giờ khoá phím**. |
| `RUL-004` luật | Đổi mặc định `Ruleset.SummonedCanAttack` thành `true`: từ lượt 2 quái summon ở thế Tấn công được đánh ngay. Lượt 1 vẫn không có Battle. Cập nhật prompt agent, `agent/strategy.md`, `docs/HowToPlay.md`, test engine, `legalFor` trong fixtures UI. |

## Ràng buộc

- Mọi invariant trong `card-fight/CLAUDE.md` giữ nguyên. UI không tự tính luật; animation chỉ là trình bày giữa hai `view` server gửi, không suy ra trạng thái.
- Engine/MCP/view agent: chỉ `RUL-004` đổi một giá trị mặc định; không đổi định dạng dữ liệu.
- Chế độ Cơ bản không hiện `tool_result` (giảm `WEB-004` nhưng không đóng nó — Nâng cao vẫn hiện).
- `prefers-reduced-motion`: tắt rung/bay, chỉ giữ đổi trạng thái tức thì (quyết định của người viết).
- `make build-storybook` (a11y error), `npm test`, `make test` xanh.

## Cách làm (người viết chọn — chủ dự án trao phần "làm thế nào")

- Log: `describeEvent` trả thêm các đoạn có loại (`card`, `actor`, `damage`, `phase`, …) để `GameLog` tô; chuỗi chữ ghép lại vẫn y như cũ (test cũ giữ nguyên).
- Agent panel: lọc theo `item.kind` + `tool_use` của `play` để rút "nước đi — lý do"; chế độ lưu `localStorage` (bọc try/catch như skin).
- Animation: so `view` trước và sau mỗi lần áp (đã có `Step.before` cho lượt Claude; thêm tương tự cho nước của bạn) để biết lá nào mất khỏi field → mộ, lá nào vào tay, ô nào nhận sát thương (từ event `damage`/`destroy`/`draw`). CSS transition/keyframes Chakra v3; không thêm thư viện nếu CSS đủ.
- Mũi tên cho đòn của bạn: tái dùng `ReplayArrow` + `resolveArrow` với event `attack` của chính bạn, mờ sau 1.5 s như mũi tên của Claude.

## Không làm (đợt này)

Chọn ô summon (`RUL-003`), chat (`AGT-008`), collection/shop/deck builder (`COL-*`).
