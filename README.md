# card-fight — Agent Arena

Game đấu bài 1-vs-1 chạy trên trình duyệt: bạn đấu real time với một agent Claude. Agent là một phiên `claude` CLI được spawn riêng cho mỗi ván và chơi qua MCP tools. Panel bên cạnh hiển thị agent đang làm gì (text, tool call, lý do từng nước đi). Sau ván, agent tự viết lại bài học vào `agent/lessons.md` và dùng ở ván sau.

Thiết kế: `docs/superpowers/specs/2026-11-18-agent-arena-design.md`. Luật: `docs/HowToPlay.md`. Kiến trúc: `docs/TECHNICAL_OVERVIEW.md`.

## Yêu cầu

- Go 1.27.4 trở lên.
- CLI `claude` (Claude Code) đã cài và **đã đăng nhập bằng subscription**. Không cần và không dùng API key.

## Chạy

```
make build-web && make run
```

`build-web` build UI React (`ui/`) và nhúng vào binary (`internal/web/dist`, gitignore); phải chạy trước `go build`/`go run` thì mới có giao diện. Build binary: `make build` (ra `bin/arena`).

Dev UI: chạy `make run` ở một terminal và `make web` ở terminal khác (Vite trên http://127.0.0.1:5173, proxy `/api`, `/ws`, `/cards` sang server Go; không proxy `/mcp`). Hoặc dùng `mprocs` (proc `ui` không tự chạy).

Mở http://127.0.0.1:8080, đăng ký một tài khoản (tên đăng nhập + mật khẩu) hoặc đăng nhập, rồi chọn deck của bạn và deck của Claude, bấm "Bắt đầu đấu với Claude". Nút "Bộ deck" (`#decks`) để tự xây deck 20-30 lá từ những lá bạn đã mở được ở "Cửa hàng"; deck tự xây chỉ dùng cho bạn, Claude luôn dùng deck có sẵn. Nút "Cài đặt" (`#settings`, hoặc phím `S` trong ván) chọn ngôn ngữ tên và nội dung lá bài (Anh/Việt) và ẩn/hiện bong bóng lý do, panel Claude, chat, nhật ký; lựa chọn lưu trong trình duyệt.

Server chỉ nhận Host `127.0.0.1`/`localhost`; WebSocket cần Origin trùng Host.

### Flag

| flag | mặc định | ý nghĩa |
|---|---|---|
| `-addr` | `127.0.0.1:8080` | địa chỉ lắng nghe; chỉ chấp nhận loopback (`127.0.0.1`, `localhost`, `::1`) vì MCP không có xác thực |
| `-data` | `data` | thư mục chứa `cards/` và `decks/` |
| `-agent-dir` | `agent` | thư mục chứa `strategy.md` và `lessons/` |
| `-runs` | `runs` | thư mục log mỗi ván |
| `-claude` | `claude` | đường dẫn/tên binary `claude` |
| `-state` | `state` | thư mục chứa `cardfight.db` (SQLite: tài khoản và phiên đăng nhập); gitignore |
| `-model` | `sonnet` | model của agent |
| `-effort` | `high` | effort của agent (cần `high` để có khối thinking) |
| `-chat` | `true` | khung chat vui với một "chat Claude" riêng (không tool, không đọc được bài, không bao giờ nói chuyện với Claude đánh bài); `-chat=false` để tắt hẳn |
| `-chat-model` | `haiku` | model của chat Claude |
| `-agent-turn-timeout` | `0` | giới hạn thời gian cho mỗi lượt của agent (ví dụ `90s`); `0` = không giới hạn, số âm hoặc dưới `1s` bị từ chối (thoát mã 2). Đồng hồ tính cả lượt, kể cả lúc tung xu trước khi CLI chạy và các cửa sổ bẫy của chính người chơi trong lượt của agent, nên chọn giá trị rộng rãi (ví dụ từ `60s` trở lên). Hết giờ, server tự đánh thay agent: trả lời quyết định đang mở, rồi kết thúc lượt; không có đồng hồ đếm ngược trên UI |

## File nằm ở đâu

- `data/cards/images/` — ảnh lá bài; khai báo bằng `image: <tên-file>` dưới một printing trong `printings:` của lá bài (chỉ tên file, đuôi `.png/.jpg/.jpeg/.webp`). Ảnh phải do bạn tự vẽ hoặc có giấy phép tự do (CC); không dùng artwork của game có sẵn.
- `data/cards/art/` — kho prompt: mỗi lá có ảnh có một file `<card_id>.md` ghi prompt, công cụ, ngày vẽ và ghi chú để vẽ lại sau này (luật chung trong `data/cards/art/README.md`; chỉ giữ prompt, không giữ ảnh cũ).
- `data/cards/effects/` — script hiệu ứng (`.lua`) của lá bài; một lá trỏ tới script bằng `effects: {script: <tên>.lua, list: [{trigger: <từ khoá>, text: "..."}, ...]}` trong file YAML (một lá có thể có nhiều hiệu ứng, script định nghĩa một hook cho mỗi từ khoá; `ctx.trigger` cho biết hook đang chạy cho hiệu ứng nào). Script chạy trong sandbox, API v2: hook `on_destroyed(ctx)`, và cặp `choice_options(ctx)` / `on_choice(ctx, id)` cho hiệu ứng hỏi người sở hữu; `ctx.owner`, `ctx.card`, `ctx.draw(player, n)`, `ctx.offer()`, `ctx.free_slots(player)`, `ctx.summon_token(player, slot, stance, {id})` (`id` names a token declared under `tokens:`; name/ATK/DEF come from the data, and the printing follows the source card); chi tiết trong `CLAUDE.md`.
- `data/cards/*.yaml` — định nghĩa bài. `data/decks/*.yaml` — deck có sẵn (20-30 lá, mỗi lá tối đa 3 bản); deck tự xây của tài khoản nằm trong `state/cardfight.db` và cùng luật, thêm điều kiện chỉ dùng lá đang có. `data/limits.yaml` — danh sách giới hạn: lá chỉ được 2, 1 bản hoặc bị cấm (`ban`).
- `data/packs/*.yaml` — gói bài của cửa hàng, mỗi file một gói (`series`, `size`, bảng tỉ lệ theo slot, `printing` = tỉ lệ từng bản in, tổng 100); server nạp và kiểm tra khi khởi động.
- `state/cardfight.db` (gitignore, flag `-state`) — tài khoản, phiên đăng nhập, bộ sưu tập và deck tự xây. Mật khẩu lưu bằng argon2id, phiên là cookie `cf_session` (HttpOnly, 30 ngày; chỉ lưu SHA-256 của token). Chưa đăng nhập thì mọi `/api/` (trừ `/api/auth/`) và `/ws/` trả 401; `/mcp/` không cần đăng nhập (agent không có tài khoản, chỉ loopback bảo vệ nó).
- `agent/strategy.md` — mẹo chiến thuật viết tay, nạp vào prompt của agent.
- `agent/lessons/` — bài học agent tự ghi sau mỗi ván (được git theo dõi), mỗi phạm vi một file: `general.md` (chung), `as-<deck>.md` (cách chơi deck Claude cầm), `vs-<phe>.md` (cách đánh phe đối thủ). Mỗi ván chỉ đọc ba file khớp với hai deck. Bản cũ nằm ở `agent/lessons.history/<match-id>-<file>.md` (gitignore).
- `agent/lessons/games.md` — nhật ký ván: mỗi ván xong server ghi một dòng (deck hai bên, phe, thắng/thua, lượt, lý do). Không vào prompt; agent tra bằng tool `search_lessons`, cùng các file bài học khác.
- `runs/<match-id>/` (gitignore): `log.jsonl` (event log đầy đủ, kèm `reason` của agent), `agent-stream.jsonl` (stream thô từ claude), `agent/` (thư mục làm việc của agent: `CLAUDE.md` sinh ra + `.mcp.json`), `chat.jsonl` (lịch sử chat), `chat/` (thư mục làm việc của chat Claude).

## Lưu ý

- **Quota**: mỗi ván dùng quota subscription Claude của bạn (một phiên chơi + một phiên review). Mặc định dùng Sonnet cho đỡ tốn.
- **Quota chat**: mỗi câu trả lời của chat Claude là một lần gọi haiku riêng (tối đa 3 lần mỗi lượt); tắt bằng công tắc trong UI hoặc `-chat=false`.
- **Giới hạn đã biết**: CLI trả khối `thinking` ở dạng bị ẩn (redacted/rỗng), nên panel chỉ hiện phần text agent nói ra và `reason` của mỗi nước đi.
- Mỗi lần chỉ chơi 1 ván. Nếu process `claude` chết giữa ván, UI báo `stopped` và có nút "Khởi động lại agent" (resume session). Sau khi ván kết thúc, restart bị từ chối (cố ý).
- Việc còn mở: xem `TODO.md`. Bản ghi đầy đủ của việc đã xong: `docs/decisions.md`.

## Test

```
go test ./cmd/... ./internal/... -race
make test-web   # test UI (vitest)
```
