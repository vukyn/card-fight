# Card Fight — Làm lại giao diện, Giai đoạn 2 (nối game): Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Nối các component giai đoạn 1 vào game thật — REST/WS, bàn phím, phát lại lượt Claude, ảnh lá — rồi thay hẳn `web/` bằng `ui/` embed vào binary.

**Architecture:** Server thêm danh mục lá có ảnh (`GET /api/cards`) và route ảnh đọc từ `<data>/cards/images/`; engine/MCP không đổi. UI có ba lớp thuần, test được bằng unit test: client giao thức (WS + REST), bộ con trỏ (`cursorStops` + reducer, chỉ đọc `legal`), hàng đợi phát lại (cặp entries→state). Một màn `DuelScreen` ghép ba lớp đó vào `DuelTable`/`StartScreen` đã duyệt. Cuối cùng build UI vào `internal/web` (như cookbook) và xoá `web/`.

**Tech Stack:** Go 1.27.4 stdlib `net/http` + `os.Root`; React 19, Chakra v3, Vite 7, Vitest 4, Storybook 10 (đã có ở `ui/`).

**Spec:** `docs/superpowers/specs/2026-11-19-ui-rebuild-design.md` (§5.1–5.7, §6, **§6b chốt sau duyệt**). Giai đoạn 1: `docs/superpowers/plans/2026-11-19-ui-rebuild-phase1.md`, PR #5.

## Global Constraints

- Branch tiếp `feat/ui-rebuild` (PR #5 nháp); không commit `main`, không push trong task (controller push). Message kết thúc `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Stage đường dẫn cụ thể.
- Invariant repo `CLAUDE.md` giữ nguyên: loopback-only, `hostAllowList` bọc mọi route mới, WebSocket same-origin (không `InsecureSkipVerify`), JSON content-type guard + 64 KiB, `/mcp/` không auth. Engine, MCP, view agent **không đổi**; `TestNoLeakAcrossTools` không đổi.
- UI không tự tính luật: mọi action/điểm dừng/nút lấy từ `legal`; thứ duy nhất UI suy ra là nhóm action theo `hand_idx`/`field_idx`/`attacker_idx`/`target_idx`/`direct`. Không parse chuỗi `id` — chỉ gửi lại `id`.
- Số ô field hard-code `FIELD_SLOTS = 3` (spec §6b.5). Đánh trực tiếp dừng ở ô HP Claude (`row: "oppHp"`, §6b.1). Quái/lá không có action làm mờ (§6b.2). Menu mở phía trên (§6b.6). Panel agent hiện stderr + exit code (§6b.7).
- Phím: `←↑→↓` di chuyển · `Enter` chọn/xác nhận · `Esc` huỷ · `B` `to_battle` · `E` `end_battle` · `T` `end_turn` · `K` đổi skin · `L` vào log · `Space` bỏ qua phát lại. Phím chữ chỉ ở màn bàn đấu.
- Phát lại ~700 ms/bước; tua hết khi tới lượt bạn hoặc `Space`; tải lại trang không phát lại lịch sử; `log` hiển thị chỉ gồm entry đã phát.
- Ảnh: `image` trong YAML là tên file trơn; route `GET /cards/img/{file}` chỉ nhận tên trơn (không `/`, `\`, `..`, không rỗng), đuôi `.png .jpg .jpeg .webp`, khác → 404; `GET /api/cards` trả `image` là URL sẵn dùng `/cards/img/<file>` (hoặc vắng).
- Vite dev server bind `127.0.0.1`, proxy chỉ `/api`, `/ws`, `/cards` tới Go — **không bao giờ `/mcp`**.
- Go test luôn `./cmd/... ./internal/...` (không `./...`). Chakra v3 only. `make build-storybook` xanh sau mỗi task chạm `ui/`.

## Review Focus

1. **Bàn phím có chỗ cụt**: một action trong `legal` không tới được bằng phím (vd. `discard` ở End, `attack:i:direct`, `stance:i` của quái đã có lá khác bị chọn). → Task 3 test `every legal action is reachable` duyệt mọi `SCENARIOS` + dữ liệu sinh ngẫu nhiên từ fixture.
2. **`legal` đổi giữa chừng** (WS gửi state mới khi menu đang mở hoặc đang chọn mục tiêu) → menu đóng, con trỏ về điểm dừng hợp lệ gần nhất, không gửi action cũ. → Task 3 test `legal change closes menu and re-anchors`.
3. **Lượt Claude dồn dập khi tới lượt bạn** (hàng đợi còn bước nhưng `legal` đã có action của bạn) → tua hết ngay, phím của bạn không bị chặn. → Task 4 test `fast-forwards when my legal arrives`.
4. **Mất kết nối WS / server khởi động lại** → hiển thị trạng thái mất kết nối, tự nối lại, snapshot thay toàn bộ state (không nhân đôi log). → Task 2 test `reconnect replaces state from snapshot`.
5. **Tên file ảnh độc hại** (`../x.png`, `a/b.png`, `%2e%2e%2fx.png`, `x.svg`, file thiếu) → 404, không đọc ngoài thư mục; Host lạ → 403. → Task 1 test `TestCardImageRoute`.

---

### Task 1: Server — ảnh lá + danh mục `/api/cards`

**Files:**
- Modify: `internal/cards/cards.go` (`cardYAML.Image string \`yaml:"image"\``), add `LoadImages`; `internal/cards/cards_test.go`
- Modify: `internal/server/server.go` (`Config.ImagesDir string`, `Config.Images map[string]string`; routes `GET /api/cards`, `GET /cards/img/{file}`), Create: `internal/server/cards.go` (handlers), Test: `internal/server/cards_test.go`
- Modify: `cmd/arena/main.go` (load images, pass `ImagesDir = <data>/cards/images`)

**Interfaces:**
- Produces: `func cards.LoadImages(dir string) (map[string]string, error)` — card id → tên file như khai báo trong YAML (chỉ lá có `image`); file khai báo mà không tồn tại trong `<dir>/images/` → `log.Printf` cảnh báo, vẫn giữ trong map (UI hiện hoa văn chìm).
- `GET /api/cards` → `200 [{"id","name","atk","def","image"?}]` sắp theo `id`; `image` = `"/cards/img/" + file` khi có.
- `GET /cards/img/{file}` → `http.ServeFileFS` trên `os.DirFS`/`os.Root` của `ImagesDir`; kiểm tra tên như Global Constraints; 404 khi sai hoặc thiếu; header `Cache-Control: no-cache`.

- [ ] **Step 1: Viết test fail**
  - `TestLoadImages`: YAML 2 lá, 1 có `image: wolf.webp` → map `{"wolf": "wolf.webp"}`; lá không có `image` vắng khỏi map.
  - `TestCardsEndpoint`: server với pool 2 lá + images `{"wolf":"wolf.webp"}` → JSON có `"image":"/cards/img/wolf.webp"` cho wolf, không có khoá `image` cho lá kia; sắp theo id.
  - `TestCardImageRoute` (bảng): `wolf.webp` có file → 200 + đúng byte; `missing.webp` → 404; `../secret.png`, `a/b.png`, `%2e%2e%2fsecret.png`, `x.svg`, `.png`, `` → 404; file `secret.png` đặt ở thư mục cha của `ImagesDir` không bao giờ trả về; Host `evil.com` → 403.
- [ ] **Step 2:** `go test ./internal/cards/ ./internal/server/ -run 'LoadImages|CardsEndpoint|CardImageRoute'` → FAIL.
- [ ] **Step 3:** Cài đặt theo Interfaces; dùng `os.OpenRoot(ImagesDir)` (Go ≥1.24) hoặc `os.DirFS` + `fs.ValidPath` + kiểm tra tên trơn trước khi mở.
- [ ] **Step 4:** `make test` → PASS (toàn bộ, kể cả `TestNoLeakAcrossTools` không đổi).
- [ ] **Step 5: Commit** `feat(server): card catalog endpoint and image route`.

---

### Task 2: UI — client giao thức (REST + WebSocket)

**Files:**
- Create: `ui/src/apis/{http.ts,decks.ts,cards.ts,matches.ts,index.ts}`, `ui/src/consts/endpoints.ts`, `ui/src/types/protocol.ts`, `ui/src/utils/matchSocket.ts`, `ui/src/utils/matchSocket.test.ts`, `ui/src/utils/matchState.ts`, `ui/src/utils/matchState.test.ts`
- Modify: `ui/vite.config.ts` (`server: { host: "127.0.0.1", proxy: { "/api": GO, "/cards": GO, "/ws": { target: GO_WS, ws: true } } }`, `GO = "http://127.0.0.1:8080"`, `changeOrigin: true`)

**Interfaces:**
- `types/protocol.ts` (khớp `internal/server/ws.go`): `ServerMsg = { type:"snapshot"; view: PlayerView; legal: Action[]; entries: GameEvent[]; agent: AgentItem[]; agent_status: AgentState | null } | { type:"state"; view; legal } | { type:"entries"; entries: GameEvent[] } | { type:"agent"; item: AgentItem } | { type:"agent_status"; status: AgentState } | { type:"error"; message: string }`; `ClientMsg = { type:"play"; action_id: string } | { type:"restart_agent" }`.
- `apis`: `getDecks(): Promise<DeckOption[]>`, `getCards(): Promise<Record<string, CardInfo>>`, `createMatch(req: {human_deck; agent_deck; force?: boolean}): Promise<{ id: string } | { conflict: string }>` (409 → `{conflict: error}`; lỗi khác ném `Error(message)`).
- `MatchState` = `{ view?: PlayerView; legal: Action[]; log: GameEvent[]; agent: AgentState | null; agentItems: AgentItem[]; error?: string; connection: "connecting" | "open" | "lost" }`; `reduceMatch(s: MatchState, m: ServerMsg): MatchState` — `snapshot` thay toàn bộ (không nối log), `state` thay view+legal, `entries` nối log, `agent` nối item, `agent_status` thay agent, `error` đặt error.
- `createMatchSocket(id: string, onMsg: (m: ServerMsg) => void, onConn: (c: MatchState["connection"]) => void, deps?: { WebSocket?: typeof WebSocket; retryMs?: number }): { send(m: ClientMsg): void; close(): void }` — URL `${ws|wss}://${location.host}/ws/matches/${id}`; tự nối lại sau `retryMs` (mặc định 1000) khi đóng bất thường; `close()` không nối lại.

- [ ] **Step 1: Viết test fail** — `matchState.test.ts`: snapshot thay log cũ (log 5 → snapshot log 2 → còn 2); entries nối; state thay legal; agent_status thay; error đặt. `matchSocket.test.ts` (fake WebSocket class): gửi `play` đúng JSON; đóng bất thường → gọi `onConn("lost")` rồi tạo socket mới sau `retryMs` (fake timers); `close()` → không tạo lại; `reconnect replaces state from snapshot` (kết hợp reducer).
- [ ] **Step 2:** `cd ui && npm test` → FAIL; cài; → PASS. `npx tsc -b`, `npm run lint` sạch.
- [ ] **Step 3: Commit** `feat(ui): match protocol client and state reducer`.

---

### Task 3: UI — mô hình con trỏ + bàn phím

**Files:**
- Create: `ui/src/consts/table.ts` (`FIELD_SLOTS = 3`), `ui/src/utils/cursor.ts`, `ui/src/utils/cursor.test.ts`, `ui/src/hooks/useDuelKeys.ts`

**Interfaces:**
- Consumes: `CursorPos` (`row: "hand" | "myField" | "oppField" | "oppHp" | "buttons"`, `idx`) từ `@/components/duel`; `Action`, `PlayerView`.
- `type CursorMode = { kind: "browse" } | { kind: "menu"; at: CursorPos; actions: Action[]; focusedIdx: number } | { kind: "target"; attackerIdx: number; targets: CursorPos[]; idx: number }`
- `type CursorState = { pos: CursorPos; mode: CursorMode }`
- `cursorStops(view: PlayerView, legal: Action[], myTurnBrowse: boolean): Record<CursorPos["row"], number[]>` — khi `legal` rỗng và `myTurnBrowse` false (lượt Claude): mọi lá nhìn thấy (tay, field hai bên) là điểm dừng để xem; khi `legal` khác rỗng: `hand` = `hand_idx` của `summon`/`discard`; `myField` = `field_idx` của `change_stance` + `attacker_idx` của `attack`; `buttons` = vị trí của `to_battle`/`end_battle`/`end_turn` có trong `legal` (thứ tự cố định `to_battle, end_battle, end_turn`); `oppField`/`oppHp` không là điểm dừng ở `browse`.
- `actionsAt(pos: CursorPos, legal: Action[]): Action[]` — action của lá/ô đó (attack gộp thành một mục "Tấn công" mở chế độ `target`).
- `cursorReducer(s: CursorState, e: CursorEvent, ctx: { view: PlayerView; legal: Action[] }): { state: CursorState; send?: string /* action id */ }` với `CursorEvent = "left" | "right" | "up" | "down" | "enter" | "esc" | { legalChanged: true }`. Quy tắc theo spec §5.3: `enter` trên điểm dừng → `menu` (một action duy nhất không phải attack/discard vẫn mở menu, để xác nhận); `enter` trong menu trên mục attack → `target` với targets = `target_idx` của các attack cùng `attacker_idx` (`oppField`) hoặc `oppHp` nếu `direct`; `enter` trong `target` → `send` id tương ứng; `esc` lùi một bậc; End phase chỉ `discard` → con trỏ tự về tay; `legalChanged` → đóng menu/target, giữ `pos` nếu còn là điểm dừng, không thì điểm dừng gần nhất (cùng hàng trước, rồi hàng gần nhất).
- `useDuelKeys(handlers: { onCursor(e: CursorEvent): void; onShortcut(k: "B" | "E" | "T" | "K" | "L" | "Space"): void }, enabled: boolean): void` — `keydown` trên `window`, bỏ qua khi focus ở `input/select/textarea`, `preventDefault` cho phím mũi tên/Space.

- [ ] **Step 1: Viết test fail** `cursor.test.ts`:
  - `every legal action is reachable`: với mỗi `SCENARIOS` có `legal` khác rỗng, BFS qua `cursorReducer` từ mọi điểm dừng (tối đa 40 sự kiện) thu tập `send` — phải bằng đúng tập `legal.map(a => a.id)` trừ `to_battle/end_battle/end_turn` (đi bằng phím tắt), và các id đó cũng tới được qua `buttons`.
  - `direct attack targets the HP box`: scenario `myBattleDirect` → target mode có đúng một target `{row:"oppHp"}`; `enter` gửi `attack:<i>:direct`.
  - `end phase forces hand`: `myEndDiscard` → `pos.row === "hand"`, menu chỉ có `discard:<idx>`.
  - `legal change closes menu and re-anchors`: mở menu ở tay idx 2, `legalChanged` với `legal` không còn idx 2 → `mode.kind === "browse"`, `pos` là điểm dừng hợp lệ, không `send`.
  - `claude turn browse`: `legal` rỗng → di chuyển qua mọi lá nhìn thấy, `enter` không mở menu, không `send`.
  - `no stop on inactive units`: quái `stance_changed` không có attack → không phải điểm dừng `myField`.
- [ ] **Step 2:** `npm test` → FAIL; cài; → PASS.
- [ ] **Step 3: Commit** `feat(ui): legal-driven cursor model and key bindings`.

---

### Task 4: UI — hàng đợi phát lại lượt Claude

**Files:**
- Create: `ui/src/utils/replay.ts`, `ui/src/utils/replay.test.ts`, `ui/src/hooks/useReplay.ts`

**Interfaces:**
- `type Step = { entries: GameEvent[]; view: PlayerView; legal: Action[] }` — một cặp WS `entries` + `state` liền sau.
- `type ReplayState = { shown: { view?: PlayerView; legal: Action[]; log: GameEvent[] }; queue: Step[]; current?: Step }`
- `replayReducer(s: ReplayState, e: { type: "step"; step: Step; agentSeat: PlayerId } | { type: "tick" } | { type: "skip" } | { type: "snapshot"; view; legal; log }): ReplayState` — bước có event của `agentSeat` → vào `queue`; bước khác → nếu queue rỗng áp dụng ngay, không thì xếp sau (giữ thứ tự); `tick` → đưa bước đầu queue thành `current` và áp `shown` (log nối `entries`, view/legal của bước); `skip` → áp hết queue; khi một bước có `legal` khác rỗng cho người chơi (lượt bạn) được nhận → áp hết queue ngay (fast-forward); `snapshot` → xoá queue, `shown` = snapshot.
- `useReplay(stepMs = 700)` — giữ `ReplayState`, `setInterval` gửi `tick` khi `queue` khác rỗng, trả `{ shown, current, push(step), skip(), reset(snapshot) }`. `current.entries[0]` là `replay.event` cho `DuelTable` (bong bóng + mũi tên).
- Ghép cặp entries→state: client gom `entries` chờ `state` kế tiếp rồi `push`; `state` đứng một mình (sau `error`) → `push` bước rỗng entries.

- [ ] **Step 1: Viết test fail** `replay.test.ts` (fake timers): 3 bước của Claude → `shown` đổi lần lượt sau mỗi `tick`, log chỉ chứa entry đã phát; `fast-forwards when my legal arrives`: queue 2 bước + bước lượt bạn có `legal` → `shown` = bước cuối ngay, queue rỗng; `skip` áp hết; `snapshot` xoá queue; bước của bạn khi queue rỗng → áp ngay không chờ tick.
- [ ] **Step 2:** `npm test` → FAIL; cài; → PASS.
- [ ] **Step 3: Commit** `feat(ui): replay queue for the agent's moves`.

---

### Task 5: UI — `DuelScreen` + `App` nối mọi thứ

**Files:**
- Create: `ui/src/pages/{StartPage.tsx,DuelPage.tsx,index.ts}`, `ui/src/hooks/useMatch.ts`, `ui/src/components/duel/ConfirmDialog.tsx` (+ story), `ui/src/pages/DuelPage.stories.tsx` (story tương tác với transport giả)
- Modify: `ui/src/App.tsx` (hash `#<matchId>` → `DuelPage`, không có → `StartPage`, như `web/app.js:82,359`), `ui/src/components/duel/StartScreen.tsx` (nhận `onPick`, `onStart`, có thể dùng chuột + Tab + mũi tên; nút Start thật), `ui/src/components/duel/DuelTable.tsx` (nhận `onPointer(pos)` — một listener uỷ quyền trên gốc bàn dùng `data-region/data-zone/data-hand-idx/data-hp/data-key`; listbox action không ở tab order khi bàn giữ focus)

**Interfaces:**
- Consumes: Task 2 (`createMatchSocket`, `reduceMatch`, apis), Task 3 (`cursorReducer`, `cursorStops`, `useDuelKeys`), Task 4 (`useReplay`), `useSkin`, `FIELD_SLOTS`.
- `useMatch(id: string, deps?: { socket?: typeof createMatchSocket }): { state: MatchState; play(id: string): void; restart(): void }`
- `DuelPage({ matchId })`: tải `getCards()` một lần; nối socket; snapshot → `replay.reset`; cặp entries+state → `replay.push`; render `DuelTable` với `shown.view/legal/log`, `replay.current`, con trỏ từ `cursorReducer`, `fieldSlots={FIELD_SLOTS}`, `skin`; phím `K` → `cycleSkin`, `L` → focus log (`↑↓` cuộn, `Esc` về bàn), `Space` → `replay.skip()`, `B/E/T` → `play` nếu có trong `legal`; `send` từ reducer → `play`; nút "Ván mới" → `ConfirmDialog` nếu ván chưa xong → `createMatch({force:true})`; mất kết nối → dải thông báo "Mất kết nối, đang nối lại…".
- `StartPage`: `getDecks()`; chọn deck của bạn / của Claude (bàn phím + chuột); `createMatch`; `conflict` → `ConfirmDialog` ("<lỗi>. Dừng ván/agent cũ và tạo ván mới?") → `force:true`; thành công → `location.hash = id`.
- `ConfirmDialog({ open, title, body, onConfirm, onCancel })` — Chakra v3 Dialog, `Enter` xác nhận, `Esc` huỷ, focus vào nút xác nhận.

- [ ] **Step 1:** Story `DuelPage/Interactive` với transport giả phát lại kịch bản (snapshot → lượt bạn); play function dùng `userEvent.keyboard`: `{ArrowDown}…{Enter}` summon một lá → transport nhận `{"type":"play","action_id":"summon:…"}`; `T` → `end_turn`; transport đẩy 2 bước của Claude → mũi tên/bong bóng hiện, `Space` tua; `K` đổi skin (`data-skin` đổi); End phase bỏ bài bằng phím. Story `StartPage/Conflict`: 409 → dialog → Enter → gọi `createMatch` với `force:true`.
- [ ] **Step 2:** `make build-storybook` → FAIL (chưa có trang); cài; → PASS. `npm test`, `npx tsc -b`, `npm run lint`, `npm run build` sạch.
- [ ] **Step 3: Commit** `feat(ui): duel and start pages wired to the match server`.

---

### Task 6: Embed `ui/` vào binary, bỏ `web/`, tài liệu

**Files:**
- Create: `internal/web/web.go` (`//go:embed all:dist`, `FS() fs.FS` như `cookbook/internal/web/web.go`), `internal/web/web_test.go`, `internal/web/dist/.gitkeep`
- Modify: `internal/server/server.go:96` (phục vụ `web.FS()`; mọi đường không khớp file và không bắt đầu bằng `/api/`, `/ws/`, `/mcp/`, `/cards/` → `index.html`), server tests đang dùng `web.Files`; `Makefile` (`build-web` như `cookbook/Makefile:34-40`, `build` chạy `build-web` trước `go build`), `.gitignore` (`internal/web/dist/*`, `!internal/web/dist/.gitkeep`, `ui/dist/`), `mprocs.yaml` (proc `ui` = `make web`)
- Delete: `web/` (index.html, app.js, style.css, embed.go)
- Modify docs: `CLAUDE.md` (bỏ "In transition"/legacy `web/`; layout `ui/`, `internal/web`; lệnh `make build-web` trước `go build`; route ảnh + quy tắc tên; Vite loopback + proxy không `/mcp`), `README.md` (cách chạy mới, thư mục ảnh), `docs/HowToPlay.md` ("Chơi trong giao diện": bảng phím, skin), `docs/TECHNICAL_OVERVIEW.md` (UI mới, `/api/cards`, `/cards/img`), `TODO.md` (mục mới: vẽ/chọn ảnh cho 20 lá, ảnh tự vẽ hoặc giấy phép tự do — không dùng artwork game có sẵn)

**Interfaces:**
- Consumes: mọi task trước.
- Produces: `web.FS()`; `go test ./cmd/... ./internal/...` chạy được khi chỉ có `.gitkeep` (test web chấp nhận dist rỗng như cookbook).

- [ ] **Step 1: Viết test fail** `internal/server`: `TestSPAFallback` — `GET /` và `GET /some/path` → 200 `index.html` (dist giả trong test qua `fstest.MapFS` truyền vào `Config.UI fs.FS`); `GET /api/nope` → 404 JSON không phải index; `GET /assets/x.js` có file → đúng file. `internal/web/web_test.go`: `FS()` không panic khi chỉ có `.gitkeep`.
- [ ] **Step 2:** `make test` → FAIL; cài (server nhận `Config.UI fs.FS`, `main.go` truyền `web.FS()`); → PASS.
- [ ] **Step 3:** `make build-web && go build ./cmd/arena` → chạy được; xoá `web/`; `grep -rn 'web.Files\|web/app.js' --include='*.go' --include='*.md' . | grep -v docs/superpowers` → rỗng.
- [ ] **Step 4:** Cập nhật tài liệu như danh sách Files.
- [ ] **Step 5: Commit** `feat: serve the React UI from the binary, remove legacy web/`.

---

### Task 7: Smoke test bằng bàn phím với `claude` giả

- [ ] **Step 1:** `go build -o <scratch>/fakeclaude ./internal/agent/testdata/fakeclaude`; `make build-web`; chạy `go run ./cmd/arena -addr 127.0.0.1:18100 -claude <scratch>/fakeclaude -runs <scratch>/runs` (scratch = thư mục scratchpad của phiên). **Không** chạy `claude` thật.
- [ ] **Step 2:** Trình duyệt (tab mới), chỉ dùng bàn phím: chọn deck, bắt đầu; summon, đổi thế, `B`, tấn công (cả mục tiêu và trực tiếp nếu tình huống cho phép), `E`, Main 2, `T`; ghế agent đi qua MCP `/mcp/<id>` bằng JSON-RPC (`play` có `reason`) từ script trong scratch để thấy phát lại + bong bóng + mũi tên; `Space` tua; End phase bỏ bài; `K` đổi skin; `L` cuộn log; tải lại trang giữa ván (khôi phục, không phát lại lịch sử); hết ván → "Ván mới" + dialog. Đặt một ảnh tự tạo `data/cards/images/<x>.webp` cho một lá (không commit) để thấy ảnh hiện. Console không lỗi. Chụp ảnh vào scratch.
- [ ] **Step 3:** Dừng server, `lsof -ti :18100 | xargs kill -9`; `git status` sạch (không ảnh thử, không `agent/lessons.md`).
- [ ] **Step 4:** Ghi kết quả vào báo cáo; chơi thật với `claude` là việc của chủ dự án.
