# Chọn ô summon (`RUL-003`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Sân có ô cố định theo id, quái chết để trống ô, người chơi chọn ô trống khi summon.

**Architecture:** Task 1 đổi engine (sân `[2][]*Unit` dài `MaxField`, action/event mang id ô) và mọi tài liệu/prompt agent đọc. Task 2 đổi UI theo dữ liệu mới: kiểu, sân cố định, bước chọn ô trong reducer con trỏ, hiệu ứng dùng `slot`.

**Tech Stack:** Go 1.27 (engine thuần, MCP go-sdk), React 19 + Chakra v3, Storybook 10, Vitest.

**Spec:** `docs/superpowers/specs/2026-11-20-summon-slots-design.md`

## Global Constraints

- Branch `feat/summon-slots`; không commit `main`, không push trong task. Message kết thúc `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Stage đường dẫn cụ thể; không bao giờ commit `agent/lessons.md`. Không chạy CLI `claude` thật trong test.
- Invariant `card-fight/CLAUDE.md` giữ nguyên: loopback, sandbox agent (`BuildArgs`), thông tin ẩn (`View`/`ViewEvents`, `TestNoLeakAcrossTools`), shuffle tất định. `engine.Apply` vẫn từ chối mọi thứ ngoài `LegalActions`.
- UI không tự tính luật: menu thế và bước chọn ô chỉ dựng từ `legal`.
- Sân dài đúng `Ruleset.MaxField`; JSON ô trống là `null`; id ô 0-based trong dữ liệu, 1-based khi hiện cho người.
- Id action summon: `summon:<hand>:<slot>:<stance>`; event `summon` có `slot`.
- `RUL-003` đóng ở Task 2 (task cuối) trong `TODO.md`: chuyển khỏi `## Not done` sang `## Done` một đoạn ngắn, dòng index `done`; `awk '/^## Not done/{f=1;next} /^## /{f=0} f && /^- \[x\]/' TODO.md` in ra rỗng.
- Gate mỗi task: `make test` (và `go test ./cmd/... ./internal/... -race` ở Task 1); `cd ui && npm test && npx tsc -b && npm run lint`; `make build-storybook`.

## Review Focus

1. **Quái ô giữa chết rồi summon lại vào ô đó** (`[A,B,C]` → B chết → `[A,null,C]` → summon vào ô 1) → A và C giữ ô 0 và 2. → Task 1 test `TestDestroyLeavesSlotEmpty` + `TestSummonIntoFreedMiddleSlot`.
2. **Tấn công khi ô 0 trống** (đối thủ chỉ có quái ở ô 2) → `target_idx` là 2, không phải 0. → Task 1 test `TestAttackTargetsSlotIds`.
3. **Id cũ `summon:<hand>:<stance>`** (agent cũ nhớ cách cũ) → `Apply` từ chối, lỗi liệt kê legal mới. → Task 1 test `TestOldSummonIDRejected`.
4. **Chỉ còn một ô trống** → chọn thế là summon ngay, không vào bước chọn ô; nhiều ô → bước chọn ô, Esc về menu thế. → Task 2 tests `single empty slot summons at once`, `esc in slot picking returns to the stance menu`.
5. **`null` trong sân** ở mọi chỗ UI đọc sân (render, `cardAt`, `cursorStops`, `boardEffects`, mô tả bubble) → không crash, ô trống không là điểm dừng của chế độ xem. → Task 2 test `view stops skip empty slots` + story `FieldWithGap`.

---

### Task 1: Engine ô cố định + agent

**Files:**
- Modify: `internal/engine/game.go`, `actions.go`, `battle.go`, `phase.go`, `view.go`, `types.go` (+ `actions_test.go`, `view_test.go`, `phase_test.go`, `battle` tests); `internal/mcpserver/tools.go` (+ test); `internal/match/match_test.go`; `internal/agent/claude.md.tmpl` (+ `workdir_test.go`); `agent/strategy.md`; `docs/HowToPlay.md`; `docs/TECHNICAL_OVERVIEW.md`.

**Interfaces:**
- Produces:
  - `game.fields [2][]*Unit`, mỗi slice dài `rules.MaxField`, `nil` = trống. `View(seat)`: `Field []*Unit` JSON `"field"` dài `MaxField` (`null` khi trống).
  - Legal summon: với mỗi lá tay `h`, mỗi ô trống `s` (tăng dần), mỗi stance: id `summon:<h>:<s>:<stance>`, `Action.HandIdx = h`, `Action.FieldIdx = s`.
  - `Event` thêm `Slot *int \`json:"slot,omitempty"\`` — đặt cho event `summon`.
  - Phá quái: ô thành `nil`, không dồn. Mọi vòng lặp sân bỏ qua `nil`.
  - Luật hạn sân: summon được khi còn ít nhất một ô trống (tương đương `len < MaxField` cũ).

- [ ] **Step 1: Test fail**: `TestSummonChoosesSlot` (`summon:0:2:attack` → ô 2 có quái, ô 0/1 `nil`); `TestDestroyLeavesSlotEmpty`; `TestSummonIntoFreedMiddleSlot`; `TestAttackTargetsSlotIds`; `TestOldSummonIDRejected`; `TestLegalSummonListsOnlyEmptySlots`; `TestViewFieldHasFixedLength` (JSON có `null`); `TestSummonEventCarriesSlot`. Sửa test cũ dùng id/ chỉ số cũ.
- [ ] **Step 2:** `make test` → FAIL (ghi lại); cài; → PASS; `go test ./cmd/... ./internal/... -race` PASS; `TestNoLeakAcrossTools` vẫn xanh.
- [ ] **Step 3:** Cập nhật `claude.md.tmpl` (id summon mới, sân có `null`, id ô), mô tả tool `play` trong `tools.go`, `agent/strategy.md` (một câu: chọn ô), `docs/HowToPlay.md`, `docs/TECHNICAL_OVERVIEW.md`. Gate xanh (UI không đổi ở task này nên gate UI giữ xanh).
- [ ] **Step 4: Commit** `feat(engine): fixed field slots; summon names its slot (RUL-003)`.

### Task 2: UI chọn ô

**Files:**
- Modify: `ui/src/types/game.ts`; `ui/src/fixtures/*` (scenarios + `legalFor`); `ui/src/components/board/FieldZone.tsx` (+ stories); `ui/src/components/duel/DuelTable.tsx` (+ stories); `ui/src/utils/cursor.ts` (+ test); `ui/src/utils/pointer.ts` (+ test); `ui/src/utils/boardEffects.ts` (+ test); `ui/src/utils/describeEvent.ts` (+ test); `ui/src/pages/DuelPage.stories.tsx`; `card-fight/CLAUDE.md` (Keyboard model); `TODO.md` (đóng `RUL-003`).

**Interfaces:**
- Consumes: Task 1 JSON — `field: (Unit | null)[]`, action `summon` có `hand_idx` + `field_idx`, event `slot?: number`.
- Produces:
  - `PlayerView` field type `(Unit | null)[]`; `GameEvent.slot?: number`.
  - Menu ở lá tay: một mục mỗi thế (mục đại diện = action summon đầu tiên của thế đó) cộng `discard` nếu có. Chọn một thế: lấy các action summon cùng `hand_idx` + stance; một ô → `send` ngay; nhiều ô → `CursorMode { kind: "slot"; handIdx: number; stance: string; slots: number[]; idx: number; menuAt: CursorPos }`, `pos` = `{ row: "myField", idx: slots[idx] }`; `left`/`right` giữa `slots`; `enter` → `send` action có `field_idx === slots[idx]` (kiểm lại còn trong `legal`, không còn → về browse như menu cũ); `esc` → về `menu` tại `menuAt`, focus đúng thế đã chọn.
  - `toTableProps` cho mode `slot` trả `slotPicking: { slots: number[] }` để `DuelTable` tô các ô trống chọn được.
  - `pointer`: ở mode `slot`, bấm một ô trong `slots` → summon vào đó; bấm chỗ khác → huỷ về browse rồi xử lý như bấm thường.
  - `cursorStops` ở mọi chế độ bỏ ô `null` (chế độ xem cũng vậy).
  - `boardEffects`: `summon` lấy `to` từ `entry.slot` (bỏ dò ô đổi); `attack`/`destroy` tra ô theo `before` như cũ (giờ ổn định vì không dồn).
  - `describeEvent` summon: thêm "vào ô N" (N = `slot + 1`) khi có `slot`.
  - `DuelTable`/`FieldZone`: luôn vẽ `MaxField` ô; ô `null` hiện ô trống.

- [ ] **Step 1: Test fail** (`cursor.test.ts`): `stance menu has one entry per stance`; `single empty slot summons at once`; `slot picking walks only empty slots`; `enter in slot picking sends that slot's summon`; `esc in slot picking returns to the stance menu`; `stale slot action is dropped`; `view stops skip empty slots`. `pointer.test.ts`: `click an empty slot while picking summons there`. `boardEffects.test.ts`: `summon lands in the event slot`. `describeEvent.test.ts`: summon có "vào ô 2".
- [ ] **Step 2:** `npm test` → FAIL (ghi lại); cài; → PASS.
- [ ] **Step 3:** Stories: `FieldZone` `FieldWithGap` (ô giữa trống); `DuelPage` `SummonPicksSlot` (Enter lá tay → Tấn công → con trỏ ở ô trống đầu, `→`, Enter → `plays()` = `["summon:<h>:<slot>:attack"]`) và `SummonSingleSlot` (một ô trống → không có bước chọn ô). Fixtures dùng id mới.
- [ ] **Step 4:** Cập nhật "Keyboard model" trong `card-fight/CLAUDE.md`. Gate xanh; đóng `RUL-003`.
- [ ] **Step 5: Commit** `feat(ui): pick the summon slot; fixed field slots (RUL-003)`.
