# Card Fight — Làm lại giao diện bàn đấu: Thiết kế

Ngày: 2026-11-19 · Mockup đã duyệt: `docs/superpowers/specs/2026-11-19-ui-rebuild-mockups/` (`layout.html` phương án A, `card-frame.html` phương án A + B)

## 1. Mục đích

Làm lại web đấu bài người vs Claude. Chủ dự án muốn:

1. **Chơi nhanh hơn** — điều khiển hoàn toàn bằng bàn phím (di chuyển, xác nhận), không cần cầm chuột. Số bước mỗi nước đi giữ như hiện nay.
2. **Đẹp hơn** — bố cục kiểu bàn đấu bài TCG, khung bài có chỗ cho ảnh.
3. **Theo chuẩn chung của platform** — React + Chakra v3 + Vite, thiết kế bằng mock trước.
4. **Dễ mở rộng game** — thêm skin, ảnh, hiệu ứng lá sau này mà không phải làm lại.

UI hiện tại là vanilla JS ~470 dòng (`web/`), embed thẳng (`web/embed.go`), không build.

## 2. Mục tiêu / Không làm / Thất bại nếu

**Mục tiêu**
- `ui/` mới theo chuẩn platform, embed qua `internal/web`, thay hẳn `web/`.
- Bố cục A (mockup `layout.html`): bàn đấu lớn + panel phải (chi tiết lá đang trỏ, bong bóng lý do của Claude, log ván).
- Khung bài 2 skin chuyển được: **Giấy cổ** (A) và **Ảnh tràn viền** (B) (mockup `card-frame.html`).
- Bàn phím đầy đủ (mục 5.3); chuột vẫn dùng được.
- Lượt Claude được phát lại từng nước có hiệu ứng (mục 5.4).
- Ảnh lá từ file trong `data/cards/images/` (mục 5.5).
- Thiết kế bằng Storybook trước, chủ dự án duyệt, rồi mới nối vào game thật.

**Không làm (lần này)**
- Đổi luật engine, thêm hiệu ứng lá, action trong lượt đối thủ (phản đòn/bẫy — thuộc `EFX-001/002`). UI chỉ chừa chỗ: con trỏ vẫn đi được trong lượt Claude, và nếu sau này engine gửi action hợp lệ thì menu tự hiện.
- Ảnh từ URL ngoài mạng; ảnh hoặc khung/nhận diện của Yu-Gi-Oh hay game có sẵn nào (không tải, không gắn, không commit). Repo chỉ chứa code đọc file ảnh do chủ dự án tự đặt.
- Vẽ ảnh cho 20 lá hiện có (ghi thành một mục `TODO.md`).
- PWA, mobile-first, đa ngôn ngữ. Giao diện cho desktop; màn hẹp chỉ cần không vỡ.
- Thay đổi giao thức REST/WebSocket/MCP ngoài phần ảnh ở mục 5.5.

**Thất bại nếu** (dù chạy được)
- UI tự tính luật (vd. tự quyết lá nào summon được) thay vì đọc `legal` từ engine.
- Lộ thông tin ẩn: tay đối thủ, lá đối thủ rút.
- Bàn phím có chỗ cụt: không tới được một action hợp lệ nào đó, hoặc kẹt ở End phase bỏ bài.
- Phát lại lượt Claude làm chậm trận hoặc chặn bàn phím của người chơi khi đã tới lượt họ.
- Làm yếu các invariant bảo mật trong repo `CLAUDE.md` (loopback, Host allowlist, WebSocket same-origin, JSON content-type guard).

## 3. Ràng buộc

- Chuẩn platform (root `CLAUDE.md`): React 19, React Router 7 nếu cần route, Chakra UI v3 (không bao giờ cú pháp v2), Vite 7, TypeScript. Copy `docs/frontend-structure.md` và `docs/chakra-v3.md` từ repo platform (ví dụ `cookbook/docs/`); root `CLAUDE.md` liệt kê các repo giữ bản sao — thêm card-fight vào danh sách đó.
- Track B (Storybook): story render component thật với theme thật; `make build-storybook` là cổng kiểm, gồm render mọi story headless (`test-storybook`, như cookbook `Makefile:45-57`).
- Embed như cookbook: `internal/web/web.go` (`//go:embed all:dist`, `.gitkeep`), `make build-web` phải chạy trước `go build`. Trình quản lý gói: npm (như cookbook).
- Server chỉ chạy loopback; mọi route mới đi qua `hostAllowList`. Route ảnh không được đọc file ngoài thư mục ảnh.
- Dev server Vite gọi API/WS qua `server.proxy` (`changeOrigin: true`, `ws: true`) tới Go server loopback; không nới kiểm tra Origin/Host trong Go để dev chạy được. `go test ./...` phải chạy được khi chưa build UI (chỉ có `internal/web/dist/.gitkeep`), như cookbook.
- Chữ hiển thị tiếng Việt; tên định danh code tiếng Anh.

## 4. Các cách đã cân nhắc

| | Cách | Đánh đổi | Kết luận |
|---|---|---|---|
| **1** | `ui/` React + Chakra + Vite, thiết kế bằng Storybook (như kiokku/cookbook) | Thêm npm + bước build; component thật là mock nên thiết kế không lệch code; skin/hiệu ứng thêm = thêm component + story | **Chọn** |
| 2 | Mock HTML trong `demo/` rồi port sang React | Mock nhanh hơn nhưng hai bản dễ lệch; platform chỉ còn dùng cho service cũ | Loại |
| 3 | Giữ vanilla JS, làm lại CSS + thêm bàn phím | Nhanh, không build; không theo chuẩn chung, khó mở rộng | Loại — ngược mục tiêu |

## 5. Thiết kế

### 5.1 Hai giai đoạn

1. **Thiết kế (Storybook)**: dựng các component trình bày (nhận props, không gọi mạng) và story cho từng trạng thái. **Dừng để chủ dự án duyệt** trước giai đoạn 2.
2. **Nối game**: lớp dữ liệu (REST `/api/decks`, `POST /api/matches`, WS `/ws/matches/{id}`) nối vào component đã duyệt; route ảnh; thay `web/`; cập nhật tài liệu.

### 5.2 Bố cục và component

Bố cục A (mockup `layout.html`), từ trên xuống:
- Hàng đối thủ: HP Claude, số lá trên tay (mặt sau), trạng thái agent.
- Field đối thủ: Mộ · 3 ô quái · Deck (đếm).
- Thanh phase: `Draw · Main 1 · Battle · Main 2 · End`, đánh dấu `view.phase`.
- Field của bạn: Deck · 3 ô quái · Mộ.
- Tay bài (xếp chồng nhẹ, lá đang trỏ nhô lên).
- Hàng của bạn: HP, gợi ý phím, nút phase có ghi phím tắt.
- Panel phải: chi tiết lá đang trỏ (khung lớn), bong bóng lý do Claude gần nhất, luồng suy nghĩ/tool của agent (như panel hiện tại), log ván, nút khởi động lại agent / ván mới.
- Màn hình bắt đầu: chọn deck của bạn và deck của Claude (như hiện tại), điều khiển được bằng bàn phím.

Quái ở Defense nằm ngang (xoay 90°). Ô field trống hiện viền đứt. Số ô field lấy từ dữ liệu (hiện 3), không hard-code trong layout.

Component tối thiểu (tên là đề xuất, người làm có thể đổi): `CardFace` (theo skin), `CardBack`, `FieldZone`, `Hand`, `PhaseBar`, `PlayerStrip`, `ActionMenu`, `CardDetail`, `AgentPanel`, `GameLog`, `DuelTable` (ghép tất cả), `StartScreen`.

Story bắt buộc (cổng duyệt giai đoạn 1): lượt của bạn ở Main 1; Battle với con trỏ trên quái và mục tiêu đang chọn; End phase phải bỏ bài; lượt Claude đang phát lại một đòn tấn công; hết ván thắng/thua; agent dừng (stopped) với nút khởi động lại; lá có ảnh / không ảnh / ảnh lỗi; tên lá dài; field đầy và field trống; cả 2 skin cho mỗi story liên quan đến lá.

### 5.3 Bàn phím

Mô hình: một con trỏ duy nhất đi trên các "điểm dừng" của bàn.

| Phím | Tác dụng |
|---|---|
| `←` `→` | đi giữa các lá/ô trong cùng hàng |
| `↑` `↓` | đi giữa các hàng: tay bài ↔ field của bạn ↔ field đối thủ ↔ hàng nút phase |
| `Enter` | trên lá/ô: mở `ActionMenu` các action hợp lệ của lá đó; trong menu: xác nhận |
| `Esc` | đóng menu / huỷ chọn mục tiêu |
| `B` · `E` · `T` | `to_battle` · `end_battle` · `end_turn` (chỉ khi có trong `legal`) |
| `K` | đổi skin |
| `L` | đưa con trỏ vào log (cuộn) |

Quy tắc:
- Trong lượt của bạn, con trỏ **chỉ dừng ở chỗ có action hợp lệ** (lá trên tay có `summon:*`/`discard:*`, quái có `stance:*`/`attack:*`, nút phase có trong `legal`). Trong lượt Claude, con trỏ đi được mọi lá nhìn thấy để xem chi tiết, không có menu.
- Tấn công: `Enter` trên quái → menu → "Tấn công" → con trỏ sang field đối thủ, chỉ dừng ở mục tiêu hợp lệ (hoặc mục "Đánh trực tiếp" khi field trống) → `Enter` gửi `attack:<a>:<t>`.
- End phase phải bỏ bài: con trỏ tự về tay bài, `Enter` = bỏ lá đó (vẫn qua menu một bước xác nhận, để tránh bỏ nhầm). Dòng nhắc bỏ bài như hiện nay.
- Khi `legal` đổi (sau mỗi nước), con trỏ giữ vị trí nếu còn hợp lệ, không thì nhảy tới điểm dừng hợp lệ gần nhất.
- Chuột: click = đưa con trỏ tới đó + `Enter`.
- Mọi danh sách action đến từ `legal`; UI chỉ nhóm theo lá và gắn nhãn. Mỗi action trong `legal` đã là JSON có cấu trúc (`type`, `hand_idx`, `field_idx`, `attacker_idx`, `target_idx`, `direct`, `stance`; xem `internal/engine/actions.go`, UI cũ dùng ở `web/app.js:229-231`) — không parse chuỗi `id`, chỉ gửi lại `id` khi chơi.
- Lá/ô không có action (quái đã tấn công, Mộ, Deck, ô trống) không phải điểm dừng trong lượt của bạn — vẫn nhìn thấy trên bàn; chi tiết xem được trong lượt Claude hoặc bằng chuột (hover → panel chi tiết).
- Phím tắt chữ chỉ hoạt động trên màn hình bàn đấu, không ở màn hình chọn deck. `Space` chỉ bỏ qua phát lại khi đang phát lại; ngoài ra không làm gì (không kích hoạt nút). Log (`L`) cuộn bằng `↑↓`, `Esc` trả con trỏ về bàn.

### 5.4 Phát lại lượt Claude

- Server đã gửi theo từng nước: mỗi lần `play` thành công, WS gửi `{"type":"entries"}` rồi ngay sau đó `{"type":"state", view, legal}` (`internal/server/ws.go:151-155`). Một **bước phát lại = một cặp (entries, state)**. UI không tự tính trạng thái trung gian — mỗi bước hiện đúng `view` server gửi kèm, nên HP và lá trên bàn đổi theo từng nước mà không cần đổi giao thức hay viết luật phía client.
- Chỉ cặp nào có event của Claude (`event.player` = ghế agent) mới vào hàng đợi phát lại. Nước của bạn hiện ngay. Cặp do `end_turn` của Claude sinh ra (gồm `turn_start`/`draw` của bạn) là bước cuối của hàng đợi; lá bạn rút hiện như hiện nay (lá của chính bạn), lá Claude rút vẫn ẩn theo `ViewEvents`.
- Mỗi bước hiện ~700 ms: lá được dùng sáng viền, `attack` có mũi tên tới mục tiêu (hoặc tới HP khi đánh thẳng), `damage`/`destroy` có hiệu ứng ngắn, `reason` (nằm trên event đầu của cặp) hiện trong bong bóng ở panel phải.
- Tìm ô nguồn/đích cho mũi tên: tra `card.id` trong `view` của bước **trước** (lá bị phá đã mất ở `view` sau). Hai lá trùng id trên cùng field thì lấy ô đầu tiên khớp — chấp nhận lệch hiển thị hiếm gặp, không đổi giao thức để thêm chỉ số ô.
- Khi tới lượt bạn mà hàng đợi còn: tua nhanh hết (không bắt chờ). Phím `Space` bỏ qua phát lại.
- Tải lại trang giữa ván: không phát lại lịch sử, chỉ hiện trạng thái hiện tại (như snapshot hiện nay).

### 5.5 Ảnh lá

- `cards.Card` thêm trường tuỳ chọn `image` (YAML `image: dire_wolf.webp`). **Không** thêm vào `engine.Card`: engine, event, `View` và mọi thứ MCP gửi agent giữ nguyên (không tốn token agent, không đổi test lộ thông tin).
- Route mới `GET /api/cards` trả danh mục lá `[{id, name, atk, def, image}]` từ `cards` đã load. UI tải một lần, tra ảnh theo `card.id` có sẵn trong `view`/event. Lá đối thủ trên tay vẫn ẩn như cũ (UI chỉ có số lượng).
- File ở `<data>/cards/images/` (`<data>` = cờ `-data`, mặc định `data`). Server đọc lúc chạy (không embed), nên thêm ảnh không cần build lại.
- Route `GET /cards/img/{file}`: chỉ tên file trơn (không `/`, không `..`), đuôi `.png` `.jpg` `.jpeg` `.webp`; khác thì 404. Phục vụ bằng `http.ServeFile`/`os.Root` trong thư mục ảnh, sau `hostAllowList`.
- `cards` load: nếu `image` khai báo mà file không tồn tại → cảnh báo trong log, không lỗi (UI hiện hoa văn chìm).
- UI: tỉ lệ lá 63:88 (chuẩn lá bài in); ảnh nên ~ 4:3 trở lên, nhưng cắt `cover` nên tỉ lệ nào cũng được; skin Giấy cổ cắt ảnh vừa ô (`object-fit: cover`), skin Ảnh tràn viền phủ cả lá; ảnh lỗi/thiếu → hoa văn chìm.

### 5.6 Skin

- Skin là một bộ trình bày cho `CardFace` (và `CardBack`); dữ liệu, bàn phím, bố cục không đổi theo skin.
- Lựa chọn lưu trong `localStorage` (bọc try/catch); mặc định Giấy cổ.
- Ô chữ hiệu ứng: cả hai skin có một vùng chữ nhỏ cho mô tả hiệu ứng, **ẩn khi lá không có hiệu ứng** (hiện chưa lá nào có; chưa thêm trường dữ liệu — chỉ chừa vùng trong component để `EFX-002` dùng).
- Thêm skin thứ ba = thêm một component mặt lá + story, không sửa nơi khác.

### 5.7 Tài liệu và dọn dẹp

- Repo `CLAUDE.md`: bỏ "no npm, no Chakra/React, no build step"; ghi layout mới (`ui/`, `internal/web`), lệnh `make build-web` / `make build-storybook`, track Storybook, route ảnh và quy tắc đường dẫn.
- Root platform `CLAUDE.md`: card-fight vào danh sách Storybook track và danh sách repo giữ bản sao `frontend-structure.md` / `chakra-v3.md` (thay đổi ở repo workspace, PR riêng).
- `README.md`, `docs/HowToPlay.md` (mục "Chơi trong giao diện": phím tắt), `docs/TECHNICAL_OVERVIEW.md`, `mprocs.yaml` (thêm `ui` dev + storybook).
- `TODO.md`: mục mới vẽ/chọn ảnh cho 20 lá.
- `.gitignore`: `ui/node_modules/`, `internal/web/dist/*` (giữ `.gitkeep`), `storybook-static/`, `.superpowers/`.
- Xoá `web/` khi giai đoạn 2 xong.

## 6. Kiểm thử

- Giai đoạn 1: `make build-storybook` (tsc + build + render mọi story headless) xanh; story đủ danh sách mục 5.2.
- Unit test TS (vitest): bộ chọn điểm dừng con trỏ từ `legal` (mỗi loại action có điểm dừng; không điểm dừng nào thiếu action), hàng đợi phát lại (tua nhanh khi tới lượt bạn), lưu skin khi `localStorage` lỗi.
- Go: route ảnh (tên hợp lệ 200; `..`, `/`, đuôi lạ, file thiếu → 404; qua Host allowlist), `cards` load với/không `image`, `GET /api/cards` trả `image`; `TestNoLeakAcrossTools` và view MCP không đổi.
- Smoke giai đoạn 2: chơi một ván bằng bàn phím với `claude` giả (như lần làm phase), kiểm tra mọi action trong `legal` tới được bằng phím.

## 6b. Chốt sau khi duyệt Storybook giai đoạn 1 (2026-11-19)

Chủ dự án trả lời các câu hỏi duyệt:
1. Đánh trực tiếp: con trỏ dừng ở **ô HP của Claude** (giữ như hiện tại).
2. Quái trên field có action hợp lệ: **làm mờ quái không có action**, giống tay bài.
3. Độ mờ (`brightness 0.5`) đọc được — giữ.
4. Gợi ý phím xuống 2 dòng ở 1280×720 — chấp nhận.
5. Số ô field: **hard-code 3** ở giai đoạn 2 (server không gửi `max_field`; không đổi giao thức).
6. Menu action mở **phía trên** lá/hàng đang chọn, không che các lá bên cạnh trên tay.
7. Panel agent **hiện** stderr và exit code khi agent dừng.

## 7. Quyết định của người viết (chủ dự án kiểm khi đọc)

- npm (như cookbook), không pnpm.
- Phím tắt `B/E/T/K/L/Space` và mô hình một con trỏ theo hàng.
- Bỏ bài vẫn qua menu xác nhận một bước.
- Phát lại ~700 ms/nước; tải lại trang không phát lại lịch sử.
- Skin mặc định Giấy cổ, lưu `localStorage`.
- Ảnh không embed, đọc từ `<data>/cards/images/`; chỉ file trong máy.
- Vùng chữ hiệu ứng chừa sẵn nhưng chưa thêm trường dữ liệu.
- Phát lại dùng cặp (entries, state) server đã gửi cho từng nước — không đổi giao thức, không viết luật phía client.
- Ảnh không đi qua engine/MCP; UI tra qua `GET /api/cards` theo `card.id`.
- Mũi tên phát lại tra ô theo `card.id` trong view bước trước; lá trùng id lấy ô đầu tiên.
- Tỉ lệ lá 63:88.
- Lá/ô không có action không là điểm dừng trong lượt của bạn; xem chi tiết bằng chuột hoặc trong lượt Claude.

## 8. Để người làm tự quyết

- Cấu trúc thư mục `ui/src` theo `frontend-structure.md`; tên component cụ thể.
- Bảng màu, font, token theme (trong giới hạn mockup và Chakra v3).
- Thư viện hiệu ứng chuyển động (CSS thuần hoặc thư viện nhỏ) nếu cần cho mũi tên/phát lại.
- Chia giai đoạn 2 thành bao nhiêu bước.
