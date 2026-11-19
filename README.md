# card-fight — Agent Arena

Game đấu bài 1-vs-1 chạy trên trình duyệt: bạn đấu real time với một agent Claude. Agent là một phiên `claude` CLI được spawn riêng cho mỗi ván và chơi qua MCP tools. Panel bên cạnh hiển thị agent đang làm gì (text, tool call, lý do từng nước đi). Sau ván, agent tự viết lại bài học vào `agent/lessons.md` và dùng ở ván sau.

Thiết kế: `docs/superpowers/specs/2026-11-18-agent-arena-design.md`. Luật: `docs/HowToPlay.md`. Kiến trúc: `docs/TECHNICAL_OVERVIEW.md`.

## Yêu cầu

- Go 1.27.4 trở lên.
- CLI `claude` (Claude Code) đã cài và **đã đăng nhập bằng subscription**. Không cần và không dùng API key.

## Chạy

```
go run ./cmd/arena
```

Mở http://127.0.0.1:8080, chọn deck của bạn và deck của Claude, bấm "Bắt đầu đấu với Claude".

Server chỉ nhận Host `127.0.0.1`/`localhost`; WebSocket cần Origin trùng Host.

### Flag

| flag | mặc định | ý nghĩa |
|---|---|---|
| `-addr` | `127.0.0.1:8080` | địa chỉ lắng nghe; chỉ chấp nhận loopback (`127.0.0.1`, `localhost`, `::1`) vì MCP không có xác thực |
| `-data` | `data` | thư mục chứa `cards/` và `decks/` |
| `-agent-dir` | `agent` | thư mục chứa `strategy.md`, `lessons.md` |
| `-runs` | `runs` | thư mục log mỗi ván |
| `-claude` | `claude` | đường dẫn/tên binary `claude` |
| `-model` | `sonnet` | model của agent |
| `-effort` | `high` | effort của agent (cần `high` để có khối thinking) |

## File nằm ở đâu

- `data/cards/*.yaml` — định nghĩa bài. `data/decks/*.yaml` — deck (30 lá).
- `agent/strategy.md` — mẹo chiến thuật viết tay, nạp vào prompt của agent.
- `agent/lessons.md` — bài học agent tự ghi sau mỗi ván (được git theo dõi). Bản cũ nằm ở `agent/lessons.history/<match-id>.md` (gitignore).
- `runs/<match-id>/` (gitignore): `log.jsonl` (event log đầy đủ, kèm `reason` của agent), `agent-stream.jsonl` (stream thô từ claude), `agent/` (thư mục làm việc của agent: `CLAUDE.md` sinh ra + `.mcp.json`).

## Lưu ý

- **Quota**: mỗi ván dùng quota subscription Claude của bạn (một phiên chơi + một phiên review). Mặc định dùng Sonnet cho đỡ tốn.
- **Giới hạn đã biết**: CLI trả khối `thinking` ở dạng bị ẩn (redacted/rỗng), nên panel chỉ hiện phần text agent nói ra và `reason` của mỗi nước đi.
- Mỗi lần chỉ chơi 1 ván. Nếu process `claude` chết giữa ván, UI báo `stopped` và có nút "Khởi động lại agent" (resume session). Sau khi ván kết thúc, restart bị từ chối (cố ý).
- Việc còn mở: xem `TODO.md`.

## Test

```
go test ./cmd/... ./internal/... -race
```
