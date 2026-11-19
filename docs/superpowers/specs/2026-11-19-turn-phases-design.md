# Card Fight — Phase trong lượt: Thiết kế

Ngày: 2026-11-19 · Liên quan: `RUL-001` (giới hạn tay 5), `RUL-002`, `EFX-001`/`EFX-002` (hiệu ứng lá bài)

## 1. Mục đích

Engine hiện không có khái niệm phase: một lượt là `turn_start` + rút bài, rồi summon / đổi stance / attack trộn tự do, ranh giới duy nhất là cờ `battleLocked` (`internal/engine/actions.go:56,75,121,131`). Chủ dự án muốn:

1. **Phase là trạng thái thật của engine**, để sau này gắn **hiệu ứng lá bài theo phase** ("đầu Draw phase…", "End phase…"). Đây là lý do chính.
2. **End phase áp luật giới hạn tay 5**: tay quá 5 lá thì phải bỏ bớt (đóng `RUL-001`).
3. **Tách Main 1 và Main 2** quanh Battle.
4. **Luật stance mới**: quái vừa summon hoặc **đã tấn công** trong lượt thì không được đổi stance.

## 2. Mục tiêu / Không làm / Thất bại nếu

**Mục tiêu**
- Năm phase tường minh: `draw → main1 → battle → main2 → end`, phase hiện tại có trong `PlayerView`, UI, và dữ liệu agent nhận.
- Mọi lần vào/ra phase đi qua **một** hàm chuyển phase duy nhất, phát event `phase_start` / `phase_end`. Đây là điểm gắn hiệu ứng tương lai.
- Luật bỏ bài End phase và luật stance mới, có test.

**Không làm (lần này)**
- Hiệu ứng lá bài, Spell/Trap, hệ thống hook/handler đăng ký theo phase (`EFX-001/002` vẫn mở).
- Tương thích ngược với `runs/*/log.jsonl` cũ hoặc session agent đang chạy dở. Ván mới dùng luật mới.
- Đổi luật battle (bảng `resolveAttack`) hay summon 1 lần/lượt.

**Thất bại nếu** (dù code chạy)
- Agent kẹt: không có action hợp lệ nào mà ván chưa xong, hoặc kẹt ở End phase vì không biết bỏ bài.
- UI hoặc MCP tự tính luật phase thay vì đọc `LegalActions` (vi phạm invariant "mọi action qua `engine.Apply`").
- Lộ thông tin ẩn: lá đối thủ rút bị lộ qua event phase mới.

## 3. Luật mới (thay mục "Một lượt" trong `docs/HowToPlay.md`)

```
draw → main1 → battle → main2 → end → (đối thủ) draw → …
```

| Phase | Ai điều khiển | Diễn biến | Action hợp lệ | Rời phase |
|---|---|---|---|---|
| `draw` | engine tự chạy | reset cờ theo lượt của người chơi hiện tại; rút 1 lá (người đi trước không rút lượt 1, như cũ); deck rỗng khi phải rút → thua `deck_out` | không có | tự sang `main1` |
| `main1` | người chơi | — | `summon:*`, `stance:*`, `to_battle` (**ẩn ở lượt 1 của ván**), `end_turn` | `to_battle` → `battle`; `end_turn` → `end` |
| `battle` | người chơi | — | `attack:*`, `end_battle`, `end_turn` | `end_battle` → `main2`; `end_turn` → `end` |
| `main2` | người chơi | — | `summon:*`, `stance:*`, `end_turn` | `end_turn` → `end` |
| `end` | engine, trừ khi phải bỏ bài | nếu tay > `MaxHand` (5): chỉ có `discard:i`, lặp tới khi tay = 5; lá bỏ vào mộ | `discard:<handIdx>` khi tay > 5, ngoài ra không có | tay ≤ 5 → tự chuyển lượt (đối thủ vào `draw`) |

Giữ nguyên:
- Summon tối đa **1 lần/lượt**, tính chung Main 1 + Main 2. Field tối đa 3.
- Đổi stance mỗi quái **1 lần/lượt**, tính chung Main 1 + Main 2.
- Quái vừa summon không được tấn công trong lượt đó.

Luật stance mới — quái **không** được đổi stance nếu:
- vừa summon trong lượt này (đã có), **hoặc**
- đã đổi stance trong lượt này (đã có), **hoặc**
- **đã tấn công trong lượt này** (mới; chỉ áp dụng ở Main 2 vì Main 1 đi trước Battle).

Quái **bị** tấn công mà sống sót vẫn đổi stance bình thường ở lượt của chủ nó (chủ dự án chọn phương án (a)).

Lượt 1 của ván: `to_battle` không có trong `LegalActions`, nên lượt 1 chỉ có `main1 → end`.

## 4. Các cách đã cân nhắc

| | Cách | Đánh đổi | Kết luận |
|---|---|---|---|
| **A** | Phase là field thật trong `Game`; `LegalActions` lọc theo phase; một hàm `enterPhase` phát `phase_start`/`phase_end`; bỏ `battleLocked` | Phải sửa nhiều test engine vì thứ tự action đổi | **Chọn** — cho điểm chuyển phase thật để gắn hiệu ứng |
| B | Giữ cờ hiện có, suy ra phase để hiển thị | Ít sửa; nhưng không có điểm chuyển phase để gắn hiệu ứng | Loại — đi ngược lý do làm |
| C | Khung hook đăng ký handler theo phase ngay bây giờ | Linh hoạt nhưng chưa có hiệu ứng nào để kiểm chứng hình dạng API | Hoãn tới khi làm `EFX-001` |

## 5. Thiết kế (phương án A)

### 5.1 Engine (`internal/engine`)

- `types.go`
  - `type Phase string` với hằng `PhaseDraw "draw"`, `PhaseMain1 "main1"`, `PhaseBattle "battle"`, `PhaseMain2 "main2"`, `PhaseEnd "end"`.
  - `Ruleset.MaxHand int`, `DefaultRuleset()` đặt `5`.
  - Event mới: `EvPhaseStart "phase_start"`, `EvPhaseEnd "phase_end"` (tên phase ở `Detail`), `EvToBattle "to_battle"`, `EvDiscard "discard"` (lá bỏ ở `Card`, không kèm hand index).
  - Giữ `EvEndBattle` và `EvEndTurn`. **Mỗi action người chơi phát event của chính nó trước tiên** (`to_battle`, `end_battle`, `end_turn`, `discard`, cùng `summon`/`stance`/`attack` như hiện nay); các event phase theo sau. Lý do: `match.Play` (`internal/match/match.go:124-140`) gắn `reason` của agent vào event đầu tiên của một lần apply, và UI hiện reason trên dòng đó (`web/app.js:252`). Giữ nguyên quy ước này thì không phải sửa `match.Play`, và `log.jsonl` / `get_history` vẫn tìm được từng quyết định.
- `game.go`: thay `battleLocked bool` bằng `phase Phase`. `New` vẫn phát `turn_start` cho lượt 1 như mọi lượt khác, rồi `enterPhase(PhaseDraw)` cho người đi trước (thay cho đoạn rút bài hiện tại). Lượt 1 có cùng chuỗi event như mọi lượt, nên UI vẫn in tiêu đề "Lượt 1".
- `actions.go`
  - Action mới: `ActToBattle "to_battle"`, `ActDiscard "discard"` (ID `discard:<handIdx>`, dùng `HandIdx`). Giữ ID `end_battle` và `end_turn`, đổi nghĩa theo bảng mục 3.
  - `LegalActions` rẽ nhánh theo `g.phase` như bảng mục 3. Ở `end` khi tay > `MaxHand`: chỉ có `discard:*`, **không** có `end_turn`.
  - Luật stance: thêm `u.Attacked` vào điều kiện loại ở vòng `stance:*`.
  - Một hàm chuyển phase duy nhất, ví dụ `enterPhase(next Phase)`: phát `phase_end` cho phase cũ (trừ lúc đầu ván), đặt `g.phase`, phát `phase_start`, rồi chạy phần tự động của phase mới:
    - `draw`: reset cờ (`summoned`, `Attacked`, `StanceChanged`), rút bài (deck rỗng → `gameOver`), rồi `enterPhase(main1)`.
    - `end`: nếu tay ≤ `MaxHand` thì chuyển lượt (`current`, `turn++`, phát `turn_start`) và `enterPhase(draw)` cho đối thủ; ngược lại dừng, chờ `discard`.
  - Sau mỗi `discard`, nếu tay ≤ `MaxHand` thì tiếp tục phần tự động của `end` như trên.
  - Thứ tự event một lần chuyển lượt (để UI/agent đọc ổn định): `end_turn` → `phase_end(main2|…)` → `phase_start(end)` → [apply dừng ở đây nếu phải bỏ bài; mỗi apply `discard` sau đó bắt đầu bằng `discard`] → `phase_end(end)` → `turn_start` → `phase_start(draw)` → `draw` → `phase_end(draw)` → `phase_start(main1)`.
  - Event phase mang `Player` = người chơi đang có lượt.
  - `MaxHand == 0` nghĩa là không giới hạn (cho các ruleset viết tay trong test).
- `view.go`
  - `PlayerView`: thay `BattleLocked bool \`json:"battle_locked"\`` bằng `Phase Phase \`json:"phase"\``.
  - `ViewEvents`: event `discard` **công khai** (mộ là thông tin công khai). Event phase không mang lá bài nên không cần lọc. Luật ẩn lá rút (`EvDraw`) giữ nguyên.

### 5.2 MCP (`internal/mcpserver`)

Không thêm tool. `play` nhận các action ID mới. Cập nhật mô tả tool nếu có nhắc `end_battle` / `battle_locked`. `wait_for_my_turn` phải trả `your_turn` khi agent đang ở End phase chờ bỏ bài (vẫn là lượt của agent).

### 5.3 Agent (`internal/agent/claude.md.tmpl`, `agent/strategy.md`)

- Mô tả 5 phase, action ID mới (`to_battle`, `discard:i`), nghĩa mới của `end_battle` (sang Main 2, vẫn summon/đổi stance được), và luật End phase: tay > 5 thì **phải** chọn `discard` tới khi còn 5.
- Giữ nhắc nhở `AGT-001`: các ID này là `action_id` của `play`, không phải tool.
- `strategy.md`: thêm gợi ý chơi Main 2 (summon sau battle để giữ lá, đổi stance quái chưa tấn công sang Defense), và chọn lá bỏ ở End phase.

### 5.4 UI (`web/`)

- Thanh phase hiển thị 5 phase, đánh dấu phase hiện tại (từ `view.phase`).
- Nút: "Vào battle" (`to_battle`), "Kết thúc battle" (`end_battle`), "Kết thúc lượt" (`end_turn`), và ở End phase cho phép chọn lá trên tay để bỏ (`discard:i`). Mọi nút vẫn chỉ bật khi action nằm trong danh sách hợp lệ engine gửi.
- Log ván: hiển thị `to_battle`, `discard`, `phase_start` (dòng mảnh, ví dụ "— Main 2 —"); `phase_end` không cần dòng riêng. Giữ nhánh render `end_battle`, `end_turn`; reason vẫn nằm trên dòng của action.

### 5.5 Tài liệu

- `docs/HowToPlay.md`: viết lại mục "Một lượt" theo mục 3; bỏ dòng "Giới hạn tay 5 chưa được thực thi".
- `TODO.md`: đóng `RUL-001` (bỏ bài ở End phase); ghi lại luật stance mới; `EFX-001` ghi chú rằng điểm gắn hiệu ứng là hàm chuyển phase.
- `docs/TECHNICAL_OVERVIEW.md` / repo `CLAUDE.md`: cập nhật nếu có nhắc `battle_locked` / `end_battle`.

## 6. Kiểm thử

Test engine (bảng, theo seed cố định như test hiện có):
- Thứ tự phase một lượt đầy đủ và chuỗi event chuyển lượt đúng như mục 5.1.
- Lượt 1: không có `to_battle`; `end_turn` từ `main1` sang lượt đối thủ.
- `LegalActions` từng phase khớp bảng mục 3 (thay `TestLegalActionsOrder` hiện có ở `actions_test.go:183`).
- `end_battle` đưa vào Main 2: summon được nếu chưa summon, không còn `attack:*`.
- Quái đã tấn công: không có `stance:i` ở Main 2. Quái bị tấn công còn sống: vẫn có.
- End phase tay 7: chỉ có `discard:*`, phải bỏ đúng 2 lá rồi mới chuyển lượt; lá bỏ vào mộ; event `discard` thấy được từ cả hai phía.
- Deck-out ở Draw phase vẫn kết thúc ván đúng người thắng.
- `ViewEvents` không lộ lá rút của đối thủ qua các event mới.

Test MCP/server: `TestNoLeakAcrossTools` vẫn xanh; một test chơi qua `play` với `to_battle`/`discard`.

Mọi test phải fail khi gỡ luật nó bảo vệ (đã làm vậy với cap lessons/body).

## 7. Quyết định của người viết (chủ dự án duyệt khi đọc)

- Draw phase không có action, engine tự chạy rồi sang Main 1.
- Người chơi tự chọn lá bỏ ở End phase (không tự động bỏ lá cũ nhất).
- `end_turn` hợp lệ ở `main1`, `battle`, `main2`; nhảy thẳng sang `end`. Không có `end_turn` ở `end` khi đang phải bỏ bài.
- Giữ ID `end_battle` (đổi nghĩa thành "sang Main 2") thay vì đặt tên mới, để prompt agent và UI ít đổi.
- Mỗi action người chơi phát event riêng đứng đầu lần apply (giữ `end_battle`, thêm `to_battle`), để `reason` của agent luôn có chỗ hiển thị.
- Lượt 1 cũng có `turn_start`.
- `discard` là event công khai.

## 8. Để người làm tự quyết

- Tên và chữ ký cụ thể của hàm chuyển phase; tách file `phase.go` hay không.
- Cách trình bày thanh phase trong UI (miễn đọc được và không tự tính luật).
- Cách viết lại test engine cũ cho luật phase (sửa hay thay).
