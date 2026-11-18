# Card Fight v2 — Agent Arena: Thiết kế

Ngày: 2026-11-18 · Branch: `v2-agent-arena`

## 1. Mục đích

Dựng lại `card-fight` thành một game đấu bài 1-vs-1 chạy trên trình duyệt, nơi **người chơi đấu real time với Claude**. Ba mục tiêu của chủ dự án:

1. Chơi với AI.
2. Thử nghiệm bài tự chế.
3. Thử nghiệm agent chơi game: xem agent suy nghĩ thế nào, chơi giỏi/dở ra sao, và có tiến bộ qua các ván không.

Lấy ý tưởng và (sau này) tài nguyên từ YGOPro, nhưng **không** tái tạo luật Yu-Gi-Oh. Luật giữ đơn giản, mở rộng dần.

## 2. Goals / Non-goals / Anti-goals

**Goals (v2 lần này)**
- Engine luật thuần Go, tách hoàn toàn khỏi I/O, có test.
- Luật = luật `card-fight` hiện tại (mục 5), viết lại sạch.
- Bài và deck định nghĩa bằng YAML.
- UI HTML cơ bản (vanilla JS, không build step), giao tiếp WebSocket.
- Mỗi ván spawn 1 phiên Claude Code CLI dùng subscription trên máy; agent chơi qua MCP tools.
- Panel trong trang hiển thị suy nghĩ + tool call của agent real time.
- Event log mỗi ván; agent tra được; lưu ra file.
- Review sau ván: agent ghi bài học vào `lessons.md`, nạp lại ván sau.

**Non-goals (để TODO)**
- Hiệu ứng lá bài, Spell/Trap, hệ thống script (chọn ngôn ngữ script là việc riêng — xem mục 10).
- Luật Yu-Gi-Oh (LP 8000, phase, tribute, úp bài).
- UI React (chủ dự án tự chuyển sau).
- Import `cards.cdb` của YGOPro.
- Chạy nhiều ván song song / hàng loạt, gọi Claude API bằng API key.
- Multiplayer LAN giữa 2 người (code `internal/network` cũ bị bỏ).

**Anti-goals** (dù chạy được vẫn là thất bại)
- Engine lộ thông tin ẩn cho agent (bài trên tay đối thủ, thứ tự deck).
- Luật nằm rải rác ở UI/MCP thay vì một chỗ trong engine.
- Agent đi được nước sai luật (engine phải từ chối mọi action không nằm trong `LegalActions`).
- Không nhìn thấy agent nghĩ gì (mục tiêu 3 mất ý nghĩa).

## 3. Ràng buộc

- Go (theo `go.mod` hiện tại; nâng version nếu SDK cần).
- Windows là máy chạy chính; spawn process + đường dẫn phải chạy được trên Windows.
- Claude chạy bằng CLI `claude` đã đăng nhập subscription. Không dùng API key.
- Mỗi lần chỉ 1 ván.
- Data bài tự chế, số lượng nhỏ (vài chục–vài trăm lá).
- Tên/hình/text bài Konami không đưa vào repo.

## 4. Các hướng đã cân nhắc

**Cách agent kết nối**
| Hướng | Đánh đổi | Kết quả |
|---|---|---|
| MCP server, phiên Claude Code | Không cần API key, xem agent nghĩ được; khó chạy hàng loạt | **Chọn** |
| Server gọi Claude API trực tiếp | Chạy hàng loạt tốt; cần API key, tốn tiền | Loại — không cần chạy nhiều ván |
| API chung + nhiều client | Linh hoạt nhất; nhiều việc hơn | Giữ tinh thần: engine không biết gì về Claude; MCP chỉ là 1 adapter |

**Xem agent suy nghĩ**
| Hướng | Đánh đổi | Kết quả |
|---|---|---|
| Panel trong trang, `claude -p --output-format stream-json` | Lý do gắn cạnh nước đi; không chat ngang với agent giữa ván | **Chọn** |
| Terminal Claude riêng | Chat được giữa ván; 2 màn hình, UI không lưu lý do | Loại |

**Luật**
| Hướng | Đánh đổi | Kết quả |
|---|---|---|
| Luật `card-fight` viết lại | Nhỏ, ít sai, chiến thuật nông | **Chọn** — phát triển dần |
| Yu-Gi-Oh rút gọn | Sâu hơn; engine gấp 2–3, dễ sai | Loại lúc này |

**Lưu bài**
| Hướng | Đánh đổi | Kết quả |
|---|---|---|
| YAML | Sửa tay, diff git, agent đọc được; nạp vào map lúc khởi động nên không chậm | **Chọn** |
| SQLite (như `cards.cdb`) | Lợi khi ~10k lá + cần tìm kiếm | Loại; sau có tool convert |

**Code cũ**: viết lại trên branch mới, không giữ tương thích. Code cũ gắn chặt `bufio`/stdin và chưa có test.

## 5. Luật chơi (bê nguyên từ `card-fight`, chuẩn hóa)

- 2 người chơi. HP khởi đầu **30**.
- Deck: 30 lá (`MAX_DECK_SIZE`), xáo bằng RNG có seed.
- Bài: `Name`, `ATK`, `DEF` (0–99).
- Đầu ván: mỗi người rút **3** lá. Tung đồng xu chọn người đi trước. Lượt đếm từ 1.
- **Đầu lượt**: reset cờ theo lượt; rút 1 lá. Deck rỗng khi phải rút → thua ngay (deck-out). **Người đi trước không rút ở lượt 1** (giữ hành vi code cũ; bù lợi thế đi trước) — *quyết định của Claude, flag `Ruleset.FirstPlayerDrawsTurn1=false`.*
- **Main** (thứ tự tự do, trước hoặc sau battle — giữ như cũ):
  - Summon: tối đa 1 lần/lượt; field tối đa **3**; chọn stance Attack/Defense. Lá vừa summon không đổi stance trong lượt đó.
  - Đổi stance: mỗi lá 1 lần/lượt; không áp dụng cho lá vừa summon.
- **Battle**:
  - Không battle ở lượt 1 của cả ván.
  - Attacker: trên field, stance Attack, chưa tấn công lượt này. Mỗi lá tấn công tối đa 1 lần. Lá vừa summon lượt này **không được** tấn công; phải chờ tới lượt sau của chủ (đổi so với code cũ, theo yêu cầu chủ dự án — tránh bất lợi cho đối phương). Flag `Ruleset.SummonedCanAttack=false`.
  - Đối thủ có lá trên field → phải chọn 1 lá làm mục tiêu. Field trống → đánh thẳng, trừ HP bằng ATK.
  - `diff = attacker.ATK − (defender đang Defense ? defender.DEF : defender.ATK)`
    - Cả 2 Attack và ATK bằng nhau → cả 2 bị phá, không mất HP.
    - `diff > 0` → đối thủ mất `diff` HP; defender bị phá (kể cả khi defender đang Defense).
    - `diff < 0` → người tấn công mất `−diff` HP; nếu defender đang Attack thì attacker bị phá, đang Defense thì attacker sống.
    - `diff = 0` (trường hợp còn lại) → không gì xảy ra.
  - `EndBattle`: khóa battle cho phần còn lại của lượt.
- **Kết thúc lượt**: `end_turn` hợp lệ bất cứ lúc nào (tự đóng battle). Code cũ bắt `end_battle` trước — v2 bỏ ràng buộc này cho agent đỡ vướng — *quyết định của Claude.* Chuyển lượt, tăng turn count.
- **Thắng**: HP đối thủ ≤ 0, hoặc đối thủ deck-out.
- Bài bị phá → mộ (discard) của chủ.
- Giới hạn bài trên tay 5 của bản cũ **không được thực thi** ở bản cũ; v2 cũng không thực thi (giữ nguyên hành vi, ghi TODO).

Mọi hằng số (HP, kích thước tay/field/deck) để trong 1 struct `Ruleset` để chỉnh khi thử nghiệm.

## 6. Kiến trúc

```
cmd/arena/main.go          khởi động HTTP server
internal/engine/           luật thuần: state, actions, events, RNG seed — không I/O
internal/cards/            nạp + validate YAML bài và deck
internal/match/            1 ván đang chạy: engine + 2 seat (human / agent), kênh event
internal/server/           HTTP + WebSocket cho UI, phục vụ file tĩnh (embed)
internal/mcp/              MCP server (HTTP) cho agent
internal/agent/            spawn + quản lý process `claude`, parse stream-json
web/                       index.html + app.js + style.css (vanilla)
data/cards/*.yaml, data/decks/*.yaml
agent/                     CLAUDE.md template, strategy.md, lessons.md
runs/<match-id>/           thư mục làm việc của mỗi ván (gitignore)
```

**Engine API** (trung tâm, mọi thứ khác gọi qua đây):
- `New(ruleset, deckA, deckB, seed) *Game`
- `LegalActions(player) []Action` — danh sách đầy đủ, có ID ổn định trong lượt.
- `Apply(player, action) ([]Event, error)` — từ chối action không hợp lệ.
- `View(player) PlayerView` — chỉ chứa thông tin người đó được biết: tay mình, field 2 bên, mộ 2 bên, HP, số lá deck/tay đối thủ. Không có tay đối thủ, không có thứ tự deck.
- `Log() []Event`.
- Action types: `summon{handIdx, stance}`, `change_stance{fieldIdx}`, `attack{attackerIdx, targetIdx|direct}`, `end_battle`, `end_turn`.
- Event là struct có `type`, `turn`, `player`, payload; serialize JSON được. Event cũng là nguồn cho UI, log và replay.

**Match** giữ 1 game, 2 seat. Seat human nhận action từ WebSocket; seat agent nhận từ MCP. Khi có event → broadcast cho UI và đánh thức agent đang chờ.

## 7. Agent

**Agent không có tool file** (không Read/Write/Bash) — mọi thứ đi qua MCP. Lý do: chặn agent đọc log chứa bài ẩn của người chơi. *Quyết định của Claude.*

**Thư mục mỗi ván** `runs/<match-id>/` (server-only):
- `log.jsonl` — event log đầy đủ (ghi khi ván diễn ra).
- `agent-stream.jsonl` — stream thô từ Claude (để debug).
- `agent/` — working dir của agent, chỉ chứa:
  - `CLAUDE.md` — sinh từ template, **gộp sẵn**: luật (mục 5), định dạng action, cách dùng tools, quy trình vòng lặp, nội dung `agent/strategy.md` và `agent/lessons.md`. Agent không cần đọc file nào khác.
  - `.mcp.json` — trỏ tới MCP endpoint của server, kèm match-id/token.

**Spawn**: `claude -p "<prompt bắt đầu>" --output-format stream-json --verbose --mcp-config .mcp.json --allowedTools "mcp__cardfight__*"` với working dir là `runs/<match-id>/agent/`. Prompt bắt đầu: "Bạn là người chơi X. Gọi wait_for_my_turn và chơi tới hết ván."

**Model và thinking**: model cấu hình được (flag/biến môi trường), mặc định Sonnet để tiết kiệm quota subscription; bật extended thinking khi spawn. Bước đầu tiên của plan là spike kiểm tra `stream-json` có trả block `thinking` không. Nếu thinking bị ẩn/tóm tắt, panel vẫn hiện `text` + `reason` của `play` — đủ để thấy lý do. *Quyết định của Claude.*

**MCP tools**
- `wait_for_my_turn()` — block tới khi tới lượt agent hoặc ván kết thúc; trả `View` + `LegalActions` + các event xảy ra từ lần trước.
- `get_state()` — `View` hiện tại.
- `legal_actions()`.
- `play(action_id, reason)` — `reason` là 1 câu agent giải thích, hiện trên UI và ghi vào log.
- `get_history(since_turn?)` — event log của ván, **đã lọc theo góc nhìn agent** (bài người chơi rút hiện là "rút 1 lá", không lộ tên).
- `submit_lessons(text)` — chỉ dùng ở bước review; server ghi đè `agent/lessons.md`.

**Stream lên UI**: server đọc stdout stream-json từng dòng, đẩy các block `thinking`, `text`, `tool_use`, `tool_result` qua WebSocket tới panel.

**Review sau ván**: khi ván kết thúc, server chạy `claude -p --resume <session_id> "<prompt review>"`. Prompt review kèm lessons hiện tại và kết quả ván; agent gọi `get_history`, rồi gọi `submit_lessons` với **bản lessons hợp nhất mới** (viết lại toàn bộ, không append), giới hạn ~1500 từ để không phình context. Một file lessons chung cho mọi ván. Server lưu bản cũ thành `agent/lessons.history/<match-id>.md` để chủ dự án so sánh/khôi phục. Review cũng stream lên panel. *Quyết định của Claude.*

## 8. UI (web/index.html)

```
+------------------------------------------+---------------------+
| Claude  HP 30  Deck 24  Tay 3            | Agent đang nghĩ...  |
| [ field đối thủ: 3 ô ]                   | > thinking ...      |
|------------------------------------------| > play(atk 1->0)    |
| [ field của bạn: 3 ô ]                   |   "đánh Goblin..."  |
| Bạn  HP 27  Deck 25                      |                     |
| [ tay bài ]                              |---------------------|
| [Summon][Stance][Attack][End battle][End]| Log ván             |
+------------------------------------------+---------------------+
```
- Nút chỉ bật khi action tương ứng nằm trong `LegalActions` của người chơi (UI không tự tính luật).
- Màn hình bắt đầu: chọn deck cho mình và cho agent, nút "Bắt đầu đấu với Claude".

## 9. Lỗi và giới hạn

- Agent gửi action sai → `play` trả lỗi + danh sách hợp lệ; agent thử lại.
- Process `claude` chết hoặc treo → UI báo, có nút "khởi động lại agent" (resume session).
- Timeout mỗi lượt của agent: cấu hình được, mặc định không giới hạn (đây là thử nghiệm, chờ được).

## 10. TODO (đưa vào `TODO.md`)

- Chọn ngôn ngữ script hiệu ứng: YAML khai báo + effect dựng sẵn / Lua (`gopher-lua`) / Starlark. Hướng nghiêng: YAML khai báo trước, Lua làm lối thoát.
- Hiệu ứng lá bài, Spell/Trap.
- Thực thi giới hạn tay 5 (hoặc bỏ hằng số).
- Mở rộng luật dần (tribute, úp bài, phase…).
- Tool convert `cards.cdb` → YAML.
- UI React.
- Replay ván từ `log.jsonl`.

## 11. Để builder quyết

- Thư viện WebSocket, MCP Go SDK, router.
- Lược đồ YAML chi tiết của bài/deck.
- Định dạng JSON chính xác của View/Action/Event.
- Style UI.
