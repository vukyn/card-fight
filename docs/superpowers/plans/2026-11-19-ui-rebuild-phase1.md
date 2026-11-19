# Card Fight — Làm lại giao diện, Giai đoạn 1 (thiết kế Storybook): Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Dựng `card-fight/ui/` theo chuẩn platform và toàn bộ component trình bày của bàn đấu (2 skin khung bài) cùng story cho mọi trạng thái trong spec §5.2, để chủ dự án duyệt trước khi nối game.

**Architecture:** Component chỉ nhận props (không gọi mạng, không giữ state game); kiểu dữ liệu TS phản chiếu JSON engine hiện có; fixture dựng sẵn các tình huống ván. Giai đoạn 2 (nối WS/REST, bàn phím thật, phát lại, route ảnh, thay `web/`) là **plan riêng, viết sau khi chủ dự án duyệt** giai đoạn này — props của component có thể đổi theo góp ý.

**Tech Stack:** React 19, Chakra UI v3, Vite 7, TypeScript ~5.9, Storybook 10 (`@storybook/react-vite`, addon-a11y, addon-vitest), Vitest 4 (project `unit` + `storybook`), npm. Bản tham chiếu: `/Users/vuky10/vukyn/repo/pet-platform/cookbook/ui` (package.json, `.storybook/`, `vitest.config.ts`, `src/components/ui/provider.tsx`, `src/theme/index.ts`) và `cookbook/Makefile:31-57`.

**Spec:** `docs/superpowers/specs/2026-11-19-ui-rebuild-design.md` (đã duyệt) + mockup `docs/superpowers/specs/2026-11-19-ui-rebuild-mockups/{layout,card-frame}.html`.

## Global Constraints

- Chakra v3 only — đọc `docs/chakra-v3.md` (copy ở Task 1) trước khi viết JSX; không bao giờ cú pháp v2.
- Cấu trúc `ui/src` theo `docs/frontend-structure.md`: alias `@/`, barrel `index.ts`, named export, PascalCase component.
- UI không tự tính luật; mọi action hiển thị lấy từ danh sách `legal` truyền vào.
- Không ảnh/khung/nhận diện Yu-Gi-Oh hay game có sẵn nào trong repo; fixture ảnh là ảnh tự tạo (SVG/PNG sinh tại chỗ) trong `ui/.storybook/public/fixtures/`.
- Chữ hiển thị tiếng Việt; định danh code tiếng Anh.
- Tỉ lệ lá 63:88. Skin: `parchment` ("Giấy cổ", mặc định) và `fullart` ("Ảnh tràn viền"). Quái Defense xoay 90°.
- Phím tắt hiển thị: `B` vào battle · `E` kết thúc battle · `T` kết thúc lượt · `K` đổi skin · `L` log · `Space` bỏ qua phát lại · `←↑→↓` · `Enter` · `Esc`.
- Story a11y ở mức `error` (như cookbook); `make build-storybook` (tsc + build + render mọi story headless) xanh sau mỗi task.
- Không đụng Go, `web/`, engine trong giai đoạn này. Commit trên branch `feat/ui-rebuild`, không bao giờ `main`; message kết thúc `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Stage đường dẫn cụ thể, không `git add -A`.

## Review Focus

1. **Tên lá dài / có dấu** (vd. "Hiệp sĩ Rồng Lửa Thượng Cổ") ở cỡ lá trên bàn: phải cắt gọn một dòng, không tràn khung, không đẩy chỉ số. → Task 3 story `LongName` cho cả hai skin.
2. **Ảnh lỗi hoặc thiếu**: `image` trỏ file không tồn tại → hiện hoa văn chìm, không icon ảnh vỡ. → Task 3 story `BrokenImage` + test `CardArt` fallback.
3. **`localStorage` ném lỗi** (chế độ riêng tư) → skin về `parchment`, không crash. → Task 3 unit test `readSkin`.
4. **Event không có lá** (lá đối thủ rút bị ẩn: `card` null) trong log → "Claude rút 1 lá", không crash. → Task 5 unit test `describeEvent`.
5. **Số ô field khác 3** (`fieldSlots` = 1 hoặc 5) và field đầy lá Defense nằm ngang → các ô không đè nhau. → Task 4 story `FieldSlots`.

---

### Task 0: Branch + spec

- [ ] **Step 1:** Ở `card-fight`: `git checkout main && git pull --ff-only && git checkout -b feat/ui-rebuild`.
- [ ] **Step 2:** Thêm `.superpowers/` vào `.gitignore` (dòng mới, nhóm "Scratch").
- [ ] **Step 3: Commit** `docs: ui rebuild spec, mockups and phase 1 plan` gồm `.gitignore`, `docs/superpowers/specs/2026-11-19-ui-rebuild-design.md`, `docs/superpowers/specs/2026-11-19-ui-rebuild-mockups/`, `docs/superpowers/plans/2026-11-19-ui-rebuild-phase1.md`.

---

### Task 1: Scaffold `ui/` + theme + Storybook gate

**Files:**
- Create: `ui/` (package.json, tsconfig*.json, vite.config.ts, vitest.config.ts, eslint.config.js, index.html, `.storybook/{main.ts,preview.tsx,vitest.setup.ts}`, `src/{main.tsx,App.tsx,index.css}`, `src/theme/index.ts`, `src/components/ui/provider.tsx`, `src/theme/Theme.stories.tsx`)
- Create: `docs/frontend-structure.md`, `docs/chakra-v3.md` (copy byte-for-byte từ `cookbook/docs/`)
- Modify: `Makefile` (target `web`, `storybook`, `build-storybook`, `test-storybook`, `test-web`), `.gitignore` (`node_modules/`, `ui/dist/`, `ui/storybook-static/`, `ui/debug-storybook.log`), `mprocs.yaml` (proc `storybook`, autostart false), `CLAUDE.md` (mục "What it is / isn't": UI đang chuyển sang `ui/` React+Chakra+Storybook, `web/` còn chạy tới hết giai đoạn 2; lệnh mới)

**Interfaces:**
- Produces: `Provider` (`@/components/ui/provider`, như cookbook nhưng không cần color mode sáng: bàn đấu chỉ có giao diện tối — `forcedColorMode="dark"`), `system` (`@/theme`), Storybook global toolbar `skin` (`parchment` | `fullart`, mặc định `parchment`) để story lá đọc qua `context.globals.skin`.
- Theme tokens (semantic, tên cố định để các task sau dùng): `table.felt`, `table.feltEdge`, `table.zoneLine`, `cursor.ring` (vàng `#ffd23f`), `stat.atk` (đỏ), `stat.def` (xanh), `parchment.bg`, `parchment.edge`, `parchment.ink`, `panel.bg`, `panel.fg`. Font: `@fontsource/be-vietnam-pro` cho UI, serif hệ thống (Georgia) cho skin parchment.

- [ ] **Step 1:** Tạo `ui/package.json` với dependency tối thiểu từ cookbook: `@chakra-ui/react`, `@emotion/react`, `@fontsource/be-vietnam-pro`, `next-themes`, `react`, `react-dom`, `react-icons`; dev: eslint bộ như cookbook, `@storybook/{addon-a11y,addon-docs,addon-vitest,react-vite}`, `storybook`, `@vitest/browser-playwright`, `playwright`, `vitest`, `vitest-browser-react`, `@vitejs/plugin-react`, `typescript ~5.9.3`, `vite`, `@types/*`. **Không** PWA, dexie, axios, router (chưa cần). Scripts như cookbook (`dev`, `build`, `lint`, `test` = `vitest run --project unit`, `storybook`, `build-storybook`, `test-storybook` = `vitest run --project storybook`).
- [ ] **Step 2:** `vitest.config.ts` hai project `unit` (node, `src/**/*.test.ts`) và `storybook` (như cookbook, Chromium headless). `.storybook/main.ts` như cookbook trừ phần lọc PWA; `preview.tsx` bọc `Provider` + nền `table.felt`, `a11y.test: "error"`, `layout: "fullscreen"`, viewport desktop 1440×900 mặc định, global `skin`.
- [ ] **Step 3:** `Theme.stories.tsx`: hiện bảng màu token + chữ mẫu tiếng Việt có dấu.
- [ ] **Step 4:** `cd ui && npm install && npx playwright install chromium-headless-shell`, rồi `make build-storybook` → xanh (tsc, build, 1 story render). `cd ui && npm run lint` sạch. `go test ./... -count=1` vẫn xanh (không đụng Go).
- [ ] **Step 5: Commit** `feat(ui): scaffold ui with chakra theme and storybook gate` (ghi rõ từng path; `ui/package-lock.json` có).

---

### Task 2: Kiểu dữ liệu + fixture ván đấu

**Files:**
- Create: `ui/src/types/game.ts`, `ui/src/types/index.ts`, `ui/src/fixtures/cards.ts`, `ui/src/fixtures/scenarios.ts`, `ui/src/fixtures/index.ts`, `ui/src/fixtures/scenarios.test.ts`, `ui/.storybook/public/fixtures/*.svg` (3–5 ảnh minh hoạ tự vẽ đơn giản)

**Interfaces:**
- Produces (khớp JSON hiện có trong `internal/engine/types.go`, `view.go`, `actions.go`, và `GET /api/cards` của spec §5.5):
  - `type PlayerId = 0 | 1`; `type Stance = "attack" | "defense"`; `type Phase = "draw" | "main1" | "battle" | "main2" | "end"`.
  - `interface Card { id: string; name: string; atk: number; def: number }`
  - `interface CardInfo extends Card { image?: string }` (danh mục từ `/api/cards`)
  - `interface Unit { card: Card; stance: Stance; summoned_turn: number; attacked: boolean; stance_changed: boolean }`
  - `interface SideView { hp: number; deck_count: number; hand_count: number; field: Unit[]; discard: Card[]; hand?: Card[] }`
  - `interface PlayerView { you: PlayerId; turn: number; current: PlayerId; phase: Phase; me: SideView; opponent: SideView; over: boolean; winner?: PlayerId }`
  - `type ActionType = "summon" | "change_stance" | "to_battle" | "attack" | "end_battle" | "end_turn" | "discard"`
  - `interface Action { id: string; type: ActionType; hand_idx: number; field_idx: number; attacker_idx: number; target_idx: number; direct?: boolean; stance?: Stance }`
  - `interface GameEvent { seq: number; turn: number; player: PlayerId; type: string; card?: Card; target?: Card; amount?: number; detail?: string; reason?: string }`
  - `type AgentStatus = "starting" | "running" | "stopped" | "reviewing" | "done"` (đối chiếu giá trị thật trong `internal/agent` và `web/app.js` `applyStatus`; dùng đúng chuỗi server gửi).
  - `interface AgentItem { kind: "text" | "tool" | "result"; text: string }` (đối chiếu `web/app.js` `addAgent`; dùng đúng trường server gửi).
  - `type Skin = "parchment" | "fullart"`.
  - `interface Scenario { name: string; view: PlayerView; legal: Action[]; log: GameEvent[]; catalog: Record<string, CardInfo>; agentStatus: AgentStatus; agentItems: AgentItem[] }`
  - `SCENARIOS: Record<"myMain1" | "myBattle" | "myEndDiscard" | "claudeTurnAttack" | "gameOverWin" | "gameOverLose" | "agentStopped" | "fieldFull" | "fieldEmpty", Scenario>`

- [ ] **Step 1: Viết test** `scenarios.test.ts`:
  - `it("every legal action refers to an existing card")` — với mỗi scenario: `summon`/`discard` có `hand_idx < view.me.hand.length`; `change_stance` có `field_idx < view.me.field.length`; `attack` có `attacker_idx < me.field.length` và (`direct` hoặc `target_idx < opponent.field.length`).
  - `it("opponent hand is never revealed")` — mọi scenario `view.opponent.hand === undefined`.
  - `it("myEndDiscard requires discard only")` — `view.phase === "end"`, `me.hand.length === 6`, mọi `legal` có `type === "discard"`.
  - `it("turn 1 has no to_battle")` — mọi scenario có `view.turn === 1` không có `to_battle`.
- [ ] **Step 2:** `npm test` → FAIL (chưa có fixture).
- [ ] **Step 3:** Viết `types/game.ts` và fixture. Lá trong `cards.ts` lấy tên/chỉ số từ `data/cards/basic.yaml`; vài lá có `image: "/fixtures/<file>.svg"`, một lá có `image` trỏ file không tồn tại (cho story ảnh lỗi), một lá tên dài có dấu.
- [ ] **Step 4:** `npm test` → PASS.
- [ ] **Step 5: Commit** `feat(ui): game types and duel fixtures`.

---

### Task 3: Lá bài — `CardFace` 2 skin, `CardBack`, skin hook

**Files:**
- Create: `ui/src/components/card/{CardFace.tsx,CardBack.tsx,CardArt.tsx,ParchmentFace.tsx,FullArtFace.tsx,index.ts}`, `ui/src/components/card/CardFace.stories.tsx`, `ui/src/hooks/useSkin.ts`, `ui/src/utils/skinStorage.ts`, `ui/src/utils/skinStorage.test.ts`, `ui/src/consts/skins.ts`

**Interfaces:**
- Consumes: `Card`, `CardInfo`, `Skin`, `Stance` (Task 2); tokens (Task 1).
- Produces:
  - `CardFace(props: { card: Card; image?: string; skin: Skin; size: "board" | "hand" | "detail"; stance?: Stance; state?: "idle" | "cursor" | "selected" | "dimmed" | "used"; effectText?: string })` — `stance === "defense"` xoay 90° trong một hộp giữ chỗ ngang (không đè lá bên cạnh). `effectText` rỗng → vùng chữ hiệu ứng ẩn.
  - `CardArt(props: { src?: string; alt: string; fit: "frame" | "bleed" })` — `onError` hoặc thiếu `src` → hoa văn chìm.
  - `CardBack(props: { size: "board" | "hand"; count?: number })`.
  - `SKINS: { id: Skin; label: string }[]` = `[{id:"parchment",label:"Giấy cổ"},{id:"fullart",label:"Ảnh tràn viền"}]`.
  - `readSkin(storage?: Storage): Skin`, `writeSkin(skin: Skin, storage?: Storage): void` — mọi lỗi storage nuốt im, `readSkin` trả `"parchment"` khi lỗi/giá trị lạ. Khoá `"cardfight.skin"`.
  - `useSkin(): { skin: Skin; setSkin(s: Skin): void; cycleSkin(): void }`.
- Kích thước 63:88: `board` cao 112px, `hand` cao 128px, `detail` rộng 100% panel.

- [ ] **Step 1: Viết test** `skinStorage.test.ts`: storage trống → `"parchment"`; ghi `"fullart"` rồi đọc → `"fullart"`; giá trị `"xyz"` → `"parchment"`; storage có `getItem`/`setItem` ném lỗi → `readSkin` trả `"parchment"` và `writeSkin` không ném.
- [ ] **Step 2:** `npm test` → FAIL.
- [ ] **Step 3:** Cài `skinStorage`, `useSkin`, component. Skin `parchment` theo mockup `card-frame.html` phương án A (nền kem, viền nâu đồng, dải tên, ảnh trong khung, ATK/DEF nhãn tròn); `fullart` theo phương án B (ảnh phủ lá, lớp mờ tên trên, chip ATK đỏ / DEF xanh dưới). Chỉ số ghi "ATK"/"DEF" ở cỡ `detail`, chỉ số trơn ở cỡ nhỏ. Tên một dòng, cắt `…`.
- [ ] **Step 4:** `CardFace.stories.tsx` (skin lấy từ global toolbar, mỗi story có thêm story so sánh hai skin cạnh nhau): `WithImage`, `NoImage`, `BrokenImage`, `LongName`, `Defense`, `States` (idle/cursor/selected/dimmed/used), `Sizes`, `Back`.
- [ ] **Step 5:** `npm test` PASS; `make build-storybook` xanh (a11y error-level không lỗi).
- [ ] **Step 6: Commit** `feat(ui): card faces with parchment and full-art skins`.

---

### Task 4: Bàn — `FieldZone`, `Hand`, `PhaseBar`, `PlayerStrip`, `ActionMenu`, `ReplayArrow`

**Files:**
- Create: `ui/src/components/board/{FieldRow.tsx,FieldZone.tsx,PileZone.tsx,Hand.tsx,PhaseBar.tsx,PlayerStrip.tsx,ActionMenu.tsx,ReplayArrow.tsx,index.ts}` + `*.stories.tsx` cùng thư mục; `ui/src/utils/actionLabel.ts`, `ui/src/utils/actionLabel.test.ts`

**Interfaces:**
- Consumes: `CardFace`, `CardBack` (Task 3); types (Task 2).
- Produces:
  - `FieldRow(props: { units: Unit[]; slots: number; owner: "me" | "opponent"; skin: Skin; catalog: Record<string, CardInfo>; cursorIdx?: number; targetIdxs?: number[]; usedIdxs?: number[] })` — luôn vẽ `slots` ô; ô trống viền đứt.
  - `PileZone(props: { kind: "deck" | "discard"; count: number; top?: Card })`.
  - `Hand(props: { cards: Card[]; skin: Skin; catalog: Record<string, CardInfo>; cursorIdx?: number; actionableIdxs?: number[] })` — xếp chồng nhẹ, lá `cursorIdx` nhô lên.
  - `PhaseBar(props: { phase: Phase; over: boolean })` — 5 mục `Draw · Main 1 · Battle · Main 2 · End`, mục hiện tại nổi bật, mờ khi `over`.
  - `PlayerStrip(props: { who: "me" | "opponent"; label: string; hp: number; handCount?: number; isTurn: boolean; buttons?: { key: string; label: string; enabled: boolean; focused: boolean }[] })` — nút phase ghi phím tắt, vd. "Kết thúc lượt (T)".
  - `ActionMenu(props: { actions: Action[]; focusedIdx: number; title: string })` — nhãn qua `actionLabel`.
  - `actionLabel(a: Action): string` — `summon`+`attack` "Summon (tấn công)", `summon`+`defense` "Summon (phòng thủ)", `change_stance` "Đổi thế", `attack` `direct` "Đánh trực tiếp" / khác "Tấn công", `to_battle` "Vào battle", `end_battle` "Kết thúc battle", `end_turn` "Kết thúc lượt", `discard` "Bỏ lá này".
  - `ReplayArrow(props: { from: DOMRect; to: DOMRect })` — mũi tên phủ (SVG tuyệt đối), chỉ trình bày.

- [ ] **Step 1: Viết test** `actionLabel.test.ts` cho mọi `ActionType` với đúng chuỗi trên.
- [ ] **Step 2:** `npm test` → FAIL; cài `actionLabel` → PASS.
- [ ] **Step 3:** Cài component; story: `FieldRow` (`Empty`, `Mixed` có Defense, `Full`, `FieldSlots` với `slots` 1/3/5 và đủ lá Defense, `Targeting` với `targetIdxs`), `PileZone`, `Hand` (3 lá, 6 lá, cursor), `PhaseBar` (mỗi phase + `over`), `PlayerStrip` (lượt mình/đối thủ, nút bật/tắt/focus), `ActionMenu` (menu summon 2 dòng, menu tấn công), `ReplayArrow`.
- [ ] **Step 4:** `make build-storybook` xanh.
- [ ] **Step 5: Commit** `feat(ui): board zones, hand, phase bar, action menu`.

---

### Task 5: Panel phải — `CardDetail`, `ReasonBubble`, `AgentPanel`, `GameLog`

**Files:**
- Create: `ui/src/components/panel/{CardDetail.tsx,ReasonBubble.tsx,AgentPanel.tsx,GameLog.tsx,SidePanel.tsx,index.ts}` + stories; `ui/src/utils/describeEvent.ts`, `ui/src/utils/describeEvent.test.ts`

**Interfaces:**
- Consumes: `CardFace` (Task 3), types (Task 2).
- Produces:
  - `describeEvent(e: GameEvent, you: PlayerId): { text: string; kind: "line" | "phase" | "hidden" }` — chuyển nguyên bảng chữ của `web/app.js` `addLog` (dòng 253-280): `"Bạn"` khi `e.player === you`, ngược lại `"Claude"`; `phase_start` → `kind: "phase"`, text `"— Main 2 —"` (nhãn phase như `PhaseBar`); `phase_end` → `kind: "hidden"`; `draw` không có `card` → `"Claude rút 1 lá"`; type lạ → `type + " " + detail`.
  - `CardDetail(props: { card?: Card; image?: string; skin: Skin; note?: string })` — không có lá → chữ "Di chuyển con trỏ tới một lá để xem".
  - `ReasonBubble(props: { reason?: string; actionText?: string })`.
  - `AgentPanel(props: { status: AgentStatus; items: AgentItem[]; stderr?: string; onRestart?: () => void; onNewGame?: () => void })`.
  - `GameLog(props: { events: GameEvent[]; you: PlayerId; focused: boolean })` — reason in nghiêng sau dòng action.
  - `SidePanel(props: { detail: ReactNode; bubble: ReactNode; agent: ReactNode; log: ReactNode })` — bố cục panel phải.

- [ ] **Step 1: Viết test** `describeEvent.test.ts`: `summon` của bạn → `"Bạn summon Slime (attack)"`; `draw` không `card`, `player` 1, `you` 0 → `"Claude rút 1 lá"`; `phase_start` `detail:"main2"` → `{kind:"phase", text:"— Main 2 —"}`; `phase_end` → `kind:"hidden"`; `discard` có lá → `"Bạn bỏ Slime"`; type lạ `"foo"` detail `"x"` → `"foo x"`.
- [ ] **Step 2:** `npm test` → FAIL; cài → PASS.
- [ ] **Step 3:** Component + story: `CardDetail` (có ảnh/không/không lá), `ReasonBubble`, `AgentPanel` (running có luồng, stopped có nút khởi động lại + stderr, done), `GameLog` (ván dài cuộn, focus), `SidePanel` ghép.
- [ ] **Step 4:** `make build-storybook` xanh.
- [ ] **Step 5: Commit** `feat(ui): side panel with card detail, agent stream and log`.

---

### Task 6: `DuelTable`, `StartScreen` và story kịch bản — cổng duyệt

**Files:**
- Create: `ui/src/components/duel/{DuelTable.tsx,StartScreen.tsx,index.ts}`, `ui/src/components/duel/DuelTable.stories.tsx`, `ui/src/components/duel/StartScreen.stories.tsx`; Modify: `ui/src/App.tsx` (render story-free placeholder `StartScreen` tĩnh để `npm run build` có trang)

**Interfaces:**
- Consumes: mọi component Task 3–5, `SCENARIOS` (Task 2).
- Produces:
  - `DuelTable(props: { view: PlayerView; legal: Action[]; catalog: Record<string, CardInfo>; skin: Skin; fieldSlots: number; cursor?: CursorPos; menu?: { actions: Action[]; focusedIdx: number }; targeting?: { attackerIdx: number; targetIdxs: number[] }; replay?: { usedCard?: Card; from?: CursorPos; to?: CursorPos | "hp"; reason?: string }; log: GameEvent[]; agentStatus: AgentStatus; agentItems: AgentItem[]; detail?: Card })`
  - `type CursorPos = { row: "hand" | "myField" | "oppField" | "buttons"; idx: number }`
  - `StartScreen(props: { decks: string[]; humanDeck: string; agentDeck: string; focused: "human" | "agent" | "start"; error?: string })`
  - Bố cục theo mockup `layout.html` phương án A (spec §5.2). `fieldSlots` mặc định 3. Dòng nhắc bỏ bài khi mọi `legal` là `discard` và tới lượt bạn (chỉ đọc `legal`).
- [ ] **Step 1:** Story `DuelTable` cho từng `SCENARIOS` key (`MyMain1`, `MyBattleTargeting`, `MyEndDiscard`, `ClaudeTurnReplayAttack`, `GameOverWin`, `GameOverLose`, `AgentStopped`, `FieldFull`, `FieldEmpty`), mỗi story trạng thái con trỏ/menu cố định qua props; skin theo toolbar. `StartScreen`: mặc định, focus từng ô, lỗi.
- [ ] **Step 2:** `make build-storybook` xanh; `cd ui && npm run build` xanh; `npm run lint` sạch; `go test ./... -count=1` xanh.
- [ ] **Step 3:** Chạy `make storybook` (port 6006), mở từng story `DuelTable` và `CardFace` ở cả hai skin bằng trình duyệt, chụp ảnh vào scratch; sửa chỗ vỡ bố cục. Dừng storybook và giải phóng cổng (`lsof -ti :6006 | xargs kill -9`).
- [ ] **Step 4: Commit** `feat(ui): duel table and start screen scenarios`.
- [ ] **Step 5: DỪNG — chủ dự án duyệt.** Mở PR nháp (draft) để chủ dự án xem Storybook (`make storybook`). Không viết plan giai đoạn 2 trước khi có góp ý.
